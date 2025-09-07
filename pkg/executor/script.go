// Package executor provides functionality for executing scripts in Docker containers.
// It handles script execution, tracking, monitoring, and streaming of script output.
package executor

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/languages"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
	"github.com/go-sandbox-mcp/pkg/sessions"
)

// ScriptExecutor handles script execution in Docker containers.
// It manages the lifecycle of script executions, including tracking, monitoring,
// and providing real-time output streaming for scripts running in sandboxed environments.
type ScriptExecutor struct {
	config        *config.SandboxConfig      // Configuration for sandbox behavior
	logger        *logging.Logger            // Logger for script execution operations
	metrics       *metrics.MetricsCollector  // Metrics collector for execution statistics
	sessionMgr    *sessions.SessionManager   // Manager for sandbox sessions
	langOps       *languages.LanguageOperations // Operations for language-specific script execution
	stateMgr      *sessions.StateManager     // Manager for session state persistence
	executions    map[string]*ScriptExecution // Map of execution ID to script execution information
	mutex         sync.RWMutex              // Mutex for thread-safe access to executions map
}

// ScriptExecution represents an ongoing script execution in a container.
// It tracks the state, output, and metadata of a script execution.
type ScriptExecution struct {
	ID           string              // Unique identifier for the execution
	SessionID    string              // ID of the session the execution belongs to
	ScriptPath   string              // Path where the script is located in the container
	ScriptName   string              // Name of the script being executed
	Args         []string            // Arguments for the script
	ContainerID  string              // ID of the container where the script is running
	State        ExecutionState      // Current state of the execution
	Output       strings.Builder     // Standard output from the script
	Error        strings.Builder     // Standard error from the script
	ExitCode     int                 // Exit code of the script (0 for success)
	StartTime    time.Time           // Timestamp when the execution started
	EndTime      time.Time           // Timestamp when the execution ended
	Timeout      time.Duration       // Timeout for the execution
	CancelFunc   context.CancelFunc  // Function to cancel the execution
	Metadata     map[string]string   // Additional metadata about the execution
	Mutex        sync.RWMutex       // Mutex for thread-safe access to execution fields
}

// ScriptRequest represents a script execution request from the client.
// It contains all the information needed to execute a script in a container.
type ScriptRequest struct {
	SessionID   string            `json:"sessionId"`   // ID of the session to execute the script in
	ScriptName  string            `json:"scriptName"`  // Name of the script to execute
	ScriptPath  string            `json:"scriptPath"`  // Path where the script should be placed in the container
	Script      string            `json:"scriptContent"` // Content of the script to execute
	Args        []string          `json:"args"`        // Arguments for the script
	Input       string            `json:"input"`       // Input to provide to the script
	Timeout     int               `json:"timeout"`     // Timeout for the script in seconds
	Metadata    map[string]string `json:"metadata"`    // Additional metadata for the execution
	Environment map[string]string `json:"environment"` // Environment variables to set for the script
}

// ScriptResponse represents the response to a script execution request.
// It contains the results of the script execution, including output and exit code.
type ScriptResponse struct {
	ExecutionID string          `json:"executionId"` // ID of the execution
	SessionID   string          `json:"sessionId"`   // ID of the session
	ScriptName  string          `json:"scriptName"`  // Name of the script that was executed
	ScriptPath  string          `json:"scriptPath"`  // Path where the script was executed
	Args        []string        `json:"args"`        // Arguments for the script
	ExitCode    int             `json:"exitCode"`    // Exit code of the script
	Output      string          `json:"output"`      // Standard output from the script
	Error       string          `json:"error"`       // Standard error from the script
	Duration    int64           `json:"duration"`    // Duration of the execution in milliseconds
	State       ExecutionState  `json:"state"`       // State of the execution
}

// NewScriptExecutor creates a new script executor with the provided dependencies.
// It initializes the execution store and sets up the necessary components.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for script execution operations
//   - metrics: Metrics collector for execution statistics
//   - sessionMgr: Manager for sandbox sessions
//   - langOps: Operations for language-specific script execution
//   - stateMgr: Manager for session state persistence
//
// Returns:
//   - *ScriptExecutor: A new script executor instance
func NewScriptExecutor(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	langOps *languages.LanguageOperations,
	stateMgr *sessions.StateManager,
) *ScriptExecutor {
	// Create a new script executor instance
	se := &ScriptExecutor{
		config:     cfg,
		logger:     logger,
		metrics:    metrics,
		sessionMgr: sessionMgr,
		langOps:    langOps,
		stateMgr:   stateMgr,
		executions: make(map[string]*ScriptExecution),
	}

	logger.Info("Script executor initialized successfully")
	return se
}

// ExecuteScript executes a script in a container associated with a session.
// It validates the session, sets up the execution context, and starts the script execution.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The script execution request
//
// Returns:
//   - *ScriptResponse: The response to the script execution request
//   - error: Error if the script execution fails
func (se *ScriptExecutor) ExecuteScript(ctx context.Context, request *ScriptRequest) (*ScriptResponse, error) {
	se.logger.Debugf("Executing script: %s for session: %s", request.ScriptName, request.SessionID)

	// Get the session associated with the request
	session, err := se.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is in an active state
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Check if the session has expired
	if time.Now().After(session.ExpiresAt) {
		return nil, fmt.Errorf("session is expired")
	}

	// Get the language-specific timeout for the script
	languageTimeout, err := se.langOps.GetLanguageTimeout(session.Language)
	if err != nil {
		se.logger.Warnf("Failed to get language timeout: %v", err)
		languageTimeout = 300 // Default to 5 minutes
	}

	// Determine the timeout for the execution
	// Use the language-specific timeout, but allow the request to override it
	timeout := time.Duration(languageTimeout) * time.Second
	if request.Timeout > 0 {
		timeout = time.Duration(request.Timeout) * time.Second
	}

	// Create an execution context with the determined timeout
	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Determine the script path in the container
	scriptPath := request.ScriptPath
	if scriptPath == "" {
		// Generate a default script path in the /tmp directory if none is provided
		scriptPath = filepath.Join("/tmp", request.ScriptName)
	}

	// Create a new execution with the request details
	executionID := se.generateExecutionID()
	execution := &ScriptExecution{
		ID:          executionID,
		SessionID:   request.SessionID,
		ScriptName:  request.ScriptName,
		ScriptPath:  scriptPath,
		Args:        request.Args,
		ContainerID: session.ContainerID,
		State:       ExecutionStateCreated,
		Timeout:     timeout,
		CancelFunc:  cancel,
		Metadata:    make(map[string]string),
	}

	// Copy metadata from the request to the execution
	if request.Metadata != nil {
		for k, v := range request.Metadata {
			execution.Metadata[k] = v
		}
	}

	// Store the execution in the execution map
	se.mutex.Lock()
	se.executions[executionID] = execution
	se.mutex.Unlock()

	// Start the script execution in a separate goroutine
	// This allows the script to run asynchronously while the function returns immediately
	go se.executeScript(execCtx, execution, request.Script, request.Input, request.Environment)

	// Record metrics for the script execution
	se.metrics.RecordScriptExecuted(session.Language, request.ScriptName)

	se.logger.Debugf("Started script execution: %s for script: %s", executionID, request.ScriptName)
	return &ScriptResponse{
		ExecutionID: executionID,
		SessionID:   request.SessionID,
		ScriptName:  request.ScriptName,
		ScriptPath:  scriptPath,
		Args:        request.Args,
		State:       ExecutionStateCreated,
	}, nil
}

// GetScriptExecution retrieves a script execution by its ID.
// This returns the script execution information if it exists.
//
// Parameters:
//   - executionID: ID of the script execution to retrieve
//
// Returns:
//   - *ScriptExecution: The script execution information if found
//   - error: Error if the script execution is not found
func (se *ScriptExecutor) GetScriptExecution(executionID string) (*ScriptExecution, error) {
	// Acquire a read lock to ensure thread-safe access to the executions map
	se.mutex.RLock()
	defer se.mutex.RUnlock()

	// Retrieve the script execution from the map
	execution, exists := se.executions[executionID]
	if !exists {
		return nil, fmt.Errorf("script execution not found: %s", executionID)
	}

	return execution, nil
}

// GetScriptExecutionsBySession retrieves all script executions associated with a specific session.
// This returns a map of execution ID to script execution information for the session.
//
// Parameters:
//   - sessionID: ID of the session to get script executions for
//
// Returns:
//   - map[string]*ScriptExecution: Map of execution ID to script execution information
func (se *ScriptExecutor) GetScriptExecutionsBySession(sessionID string) map[string]*ScriptExecution {
	// Acquire a read lock to ensure thread-safe access to the executions map
	se.mutex.RLock()
	defer se.mutex.RUnlock()

	// Create a new map to store the script executions for the session
	executions := make(map[string]*ScriptExecution)
	for id, execution := range se.executions {
		if execution.SessionID == sessionID {
			executions[id] = execution
		}
	}

	return executions
}

// CancelScriptExecution cancels a running script execution by calling its cancel function.
// This stops the script execution and updates the execution state.
//
// Parameters:
//   - executionID: ID of the script execution to cancel
//
// Returns:
//   - error: Error if the cancellation fails
func (se *ScriptExecutor) CancelScriptExecution(executionID string) error {
	se.logger.Debugf("Cancelling script execution: %s", executionID)

	// Get the script execution to cancel
	execution, err := se.GetScriptExecution(executionID)
	if err != nil {
		return fmt.Errorf("failed to get script execution: %w", err)
	}

	// Check if the script execution is already in a terminal state
	if execution.State == ExecutionStateCompleted || execution.State == ExecutionStateFailed || execution.State == ExecutionStateCancelled {
		return fmt.Errorf("script execution is already completed: %s", execution.State)
	}

	// TODO: Implement a more sophisticated cancellation mechanism
	// This should include graceful termination of the script process

	// Cancel the script execution by calling the context cancel function
	execution.CancelFunc()

	// Update the script execution state to indicate it was cancelled
	execution.Mutex.Lock()
	execution.State = ExecutionStateCancelled
	execution.EndTime = time.Now()
	execution.Mutex.Unlock()

	se.logger.Infof("Cancelled script execution: %s", executionID)
	return nil
}

// GetScriptExecutionOutput retrieves the standard output and error output of a script execution.
// This returns the accumulated output from the script execution.
//
// Parameters:
//   - executionID: ID of the script execution to get output for
//
// Returns:
//   - string: Standard output from the script
//   - string: Standard error from the script
//   - error: Error if getting the output fails
func (se *ScriptExecutor) GetScriptExecutionOutput(executionID string) (string, string, error) {
	// Get the script execution to retrieve output from
	execution, err := se.GetScriptExecution(executionID)
	if err != nil {
		return "", "", fmt.Errorf("failed to get script execution: %w", err)
	}

	// Acquire a read lock to ensure thread-safe access to the script execution output
	execution.Mutex.RLock()
	defer execution.Mutex.RUnlock()

	return execution.Output.String(), execution.Error.String(), nil
}

// GetScriptExecutionStatus retrieves the status and exit code of a script execution.
// This returns the current state of the script execution and its exit code if it has completed.
//
// Parameters:
//   - executionID: ID of the script execution to get status for
//
// Returns:
//   - ExecutionState: Current state of the script execution
//   - int: Exit code of the script execution (0 for success)
//   - error: Error if getting the status fails
func (se *ScriptExecutor) GetScriptExecutionStatus(executionID string) (ExecutionState, int, error) {
	// Get the script execution to retrieve status from
	execution, err := se.GetScriptExecution(executionID)
	if err != nil {
		return "", 0, fmt.Errorf("failed to get script execution: %w", err)
	}

	// Acquire a read lock to ensure thread-safe access to the script execution status
	execution.Mutex.RLock()
	defer execution.Mutex.RUnlock()

	return execution.State, execution.ExitCode, nil
}

// CleanupScriptExecutions removes completed script executions that are older than a specified duration.
// This prevents memory leaks by cleaning up script execution data that is no longer needed.
func (se *ScriptExecutor) CleanupScriptExecutions() {
	se.logger.Debugf("Cleaning up script executions")

	// Acquire a write lock to ensure thread-safe access to the executions map
	se.mutex.Lock()
	defer se.mutex.Unlock()

	// Get the current time for comparison
	now := time.Now()
	cleaned := 0

	// Iterate through all script executions and remove those that are completed and older than 1 hour
	for id, execution := range se.executions {
		// Acquire a read lock to access the script execution state and end time
		execution.Mutex.RLock()
		state := execution.State
		endTime := execution.EndTime
		execution.Mutex.RUnlock()

		// Check if the script execution is in a terminal state and older than 1 hour
		if (state == ExecutionStateCompleted || state == ExecutionStateFailed || state == ExecutionStateCancelled) &&
			!endTime.IsZero() && now.Sub(endTime) > time.Hour {
			delete(se.executions, id)
			cleaned++
		}
	}

	// Log the number of cleaned script executions if any were found
	if cleaned > 0 {
		se.logger.Infof("Cleaned up %d script executions", cleaned)
	}
}

// executeScript is the internal method that actually executes a script in a container.
// It updates the execution state, handles output, and records the results.
//
// Parameters:
//   - ctx: Context for the operation
//   - execution: The script execution to run
//   - scriptContent: Content of the script to execute
//   - input: Input to provide to the script
//   - environment: Environment variables to set for the script
func (se *ScriptExecutor) executeScript(ctx context.Context, execution *ScriptExecution, scriptContent, input string, environment map[string]string) {
	se.logger.Debugf("Executing script: %s in container: %s", execution.ScriptName, execution.ContainerID)

	// Update the script execution state to indicate it is now running
	execution.Mutex.Lock()
	execution.State = ExecutionStateRunning
	execution.StartTime = time.Now()
	execution.Mutex.Unlock()

	// Create output writers to capture stdout and stderr from the script
	outputWriter := &executionWriter{execution: execution, isError: false}
	errorWriter := &executionWriter{execution: execution, isError: true}

	// Execute the script using the language operations
	// This actually runs the script in the container and captures its output
	result, err := se.langOps.RunScript(ctx, execution.ContainerID, execution.ScriptPath, scriptContent, execution.Args, outputWriter)
	if err != nil {
		se.logger.Errorf("Failed to execute script: %v", err)

		// Update the script execution state to indicate failure
		execution.Mutex.Lock()
		execution.State = ExecutionStateFailed
		execution.EndTime = time.Now()
		execution.Error.WriteString(fmt.Sprintf("Failed to execute script: %v", err))
		execution.Mutex.Unlock()

		// Record metrics for the failed script
		se.metrics.RecordScriptFailed(execution.ScriptName, err.Error())

		return
	}

	// Update the script execution state to indicate successful completion
	execution.Mutex.Lock()
	execution.State = ExecutionStateCompleted
	execution.ExitCode = result.ExitCode
	execution.EndTime = time.Now()
	execution.Mutex.Unlock()

	// Get the session associated with the script execution
	session, err := se.sessionMgr.GetSession(execution.SessionID)
	if err == nil {
		// Add the script execution to the session state for persistence
		se.stateMgr.AddSessionCommand(
			execution.SessionID,
			execution.ScriptName,
			execution.Args,
			result.ExitCode,
			execution.Output.String(),
			execution.Error.String(),
			execution.EndTime.Sub(execution.StartTime),
			execution.StartTime,
		)
	}

	// Record metrics for the completed script
	se.metrics.RecordScriptCompleted(session.Language, execution.ScriptName, execution.EndTime.Sub(execution.StartTime))

	se.logger.Debugf("Script execution completed: %s with exit code: %d", execution.ID, result.ExitCode)
}

// generateExecutionID generates a unique identifier for a script execution.
// It uses the current Unix timestamp in nanoseconds to ensure uniqueness.
//
// Returns:
//   - string: A unique script execution ID
func (se *ScriptExecutor) generateExecutionID() string {
	// TODO: Implement a more sophisticated ID generation mechanism
	// This should include a UUID or a more robust method to ensure uniqueness
	return fmt.Sprintf("script-exec-%d", time.Now().UnixNano())
}

// StreamScriptOutput starts streaming the output of a running script execution in real-time.
// This allows clients to receive script output as it is generated.
//
// Parameters:
//   - ctx: Context for the operation
//   - executionID: ID of the script execution to stream output for
//   - outputChan: Channel to send standard output to
//   - errorChan: Channel to send standard error to
//
// Returns:
//   - error: Error if starting the stream fails
func (se *ScriptExecutor) StreamScriptOutput(ctx context.Context, executionID string, outputChan chan<- string, errorChan chan<- string) error {
	se.logger.Debugf("Streaming script output for execution: %s", executionID)

	// Get the script execution to stream output for
	execution, err := se.GetScriptExecution(executionID)
	if err != nil {
		return fmt.Errorf("failed to get script execution: %w", err)
	}

	// Check if the script execution is currently running
	execution.Mutex.RLock()
	state := execution.State
	execution.Mutex.RUnlock()

	if state != ExecutionStateRunning {
		return fmt.Errorf("script execution is not running: %s", state)
	}

	// TODO: Implement a more sophisticated streaming mechanism
	// This should include support for different output formats and more efficient buffering

	// Start a goroutine to stream the output
	// This allows the streaming to happen asynchronously while the function returns immediately
	go se.streamScriptOutput(execution, outputChan, errorChan)

	se.logger.Debugf("Started streaming for script execution: %s", executionID)
	return nil
}

// streamScriptOutput is the internal method that streams output from a script execution.
// It reads the script execution output and sends it to the provided channels.
//
// Parameters:
//   - execution: The script execution to stream output from
//   - outputChan: Channel to send standard output to
//   - errorChan: Channel to send standard error to
func (se *ScriptExecutor) streamScriptOutput(execution *ScriptExecution, outputChan chan<- string, errorChan chan<- string) {
	// Ensure the channels are closed when the function returns
	defer close(outputChan)
	defer close(errorChan)

	// Check if the script execution is still running
	execution.Mutex.RLock()
	state := execution.State
	execution.Mutex.RUnlock()

	if state != ExecutionStateRunning {
		return
	}

	// Create readers for the output and error streams
	// This allows reading the output in chunks
	outputReader := strings.NewReader(execution.Output.String())
	errorReader := strings.NewReader(execution.Error.String())

	// Stream output in a loop until the script execution completes
	for {
		select {
		case <-time.After(100 * time.Millisecond):
			// Check if the script execution is still running
			execution.Mutex.RLock()
			state := execution.State
			execution.Mutex.RUnlock()

			if state != ExecutionStateRunning {
				// Send any remaining output before returning
				remainingOutput := make([]byte, 1024)
				for {
					n, err := outputReader.Read(remainingOutput)
					if n > 0 {
						outputChan <- string(remainingOutput[:n])
					}
					if err != nil {
						break
					}
				}

				// Send any remaining error before returning
				remainingError := make([]byte, 1024)
				for {
					n, err := errorReader.Read(remainingError)
					if n > 0 {
						errorChan <- string(remainingError[:n])
					}
					if err != nil {
						break
					}
				}

				return
			}

			// Send new output chunks to the output channel
			newOutput := make([]byte, 1024)
			n, err := outputReader.Read(newOutput)
			if n > 0 {
				outputChan <- string(newOutput[:n])
			}
			if err != nil && err != io.EOF {
				break
			}

			// Send new error chunks to the error channel
			newError := make([]byte, 1024)
			n, err = errorReader.Read(newError)
			if n > 0 {
				errorChan <- string(newError[:n])
			}
			if err != nil && err != io.EOF {
				break
			}
		}
	}
}

// GetScriptExecutionCount returns the total number of script executions currently tracked.
// This includes script executions in all states (created, running, completed, etc.).
//
// Returns:
//   - int: The total number of script executions
func (se *ScriptExecutor) GetScriptExecutionCount() int {
	// Acquire a read lock to ensure thread-safe access to the executions map
	se.mutex.RLock()
	defer se.mutex.RUnlock()

	return len(se.executions)
}

// GetScriptExecutionCountByState returns the number of script executions in a specific state.
// This allows monitoring the distribution of script executions across different states.
//
// Parameters:
//   - state: The script execution state to count
//
// Returns:
//   - int: The number of script executions in the specified state
func (se *ScriptExecutor) GetScriptExecutionCountByState(state ExecutionState) int {
	// Acquire a read lock to ensure thread-safe access to the executions map
	se.mutex.RLock()
	defer se.mutex.RUnlock()

	count := 0
	for _, execution := range se.executions {
		// Acquire a read lock to access the script execution state
		execution.Mutex.RLock()
		if execution.State == state {
			count++
		}
		execution.Mutex.RUnlock()
	}

	return count
}

// GetScriptExecutionCountBySession returns the number of script executions associated with a specific session.
// This allows tracking the activity level of individual sessions.
//
// Parameters:
//   - sessionID: ID of the session to count script executions for
//
// Returns:
//   - int: The number of script executions for the specified session
func (se *ScriptExecutor) GetScriptExecutionCountBySession(sessionID string) int {
	// Acquire a read lock to ensure thread-safe access to the executions map
	se.mutex.RLock()
	defer se.mutex.RUnlock()

	count := 0
	for _, execution := range se.executions {
		if execution.SessionID == sessionID {
			count++
		}
	}

	return count
}

// GetScriptExecutionCountByScript returns the number of script executions for a specific script.
// This allows tracking the usage frequency of different scripts.
//
// Parameters:
//   - scriptName: The script name to count executions for
//
// Returns:
//   - int: The number of script executions for the specified script
func (se *ScriptExecutor) GetScriptExecutionCountByScript(scriptName string) int {
	// Acquire a read lock to ensure thread-safe access to the executions map
	se.mutex.RLock()
	defer se.mutex.RUnlock()

	count := 0
	for _, execution := range se.executions {
		if execution.ScriptName == scriptName {
			count++
		}
	}

	return count
}

// GetScriptExecutionStats returns comprehensive statistics about all script executions.
// This includes total counts, counts by state, and average execution duration.
//
// Returns:
//   - map[string]interface{}: A map containing script execution statistics
func (se *ScriptExecutor) GetScriptExecutionStats() map[string]interface{} {
	// Create a map to store the statistics
	stats := make(map[string]interface{})

	// Get the total number of script executions
	stats["total"] = se.GetScriptExecutionCount()

	// Get the number of script executions in each state
	statsByState := make(map[string]int)
	for _, state := range []ExecutionState{ExecutionStateCreated, ExecutionStateRunning, ExecutionStateCompleted, ExecutionStateFailed, ExecutionStateCancelled, ExecutionStateTimeout} {
		statsByState[string(state)] = se.GetScriptExecutionCountByState(state)
	}
	stats["byState"] = statsByState

	// Calculate the average execution duration for completed script executions
	totalDuration := time.Duration(0)
	completedCount := 0

	// Iterate through all script executions to calculate the average duration
	se.mutex.RLock()
	for _, execution := range se.executions {
		// Acquire a read lock to access the script execution state and times
		execution.Mutex.RLock()
		if execution.State == ExecutionStateCompleted && !execution.EndTime.IsZero() && !execution.StartTime.IsZero() {
			totalDuration += execution.EndTime.Sub(execution.StartTime)
			completedCount++
		}
		execution.Mutex.RUnlock()
	}
	se.mutex.RUnlock()

	// Calculate the average duration, avoiding division by zero
	if completedCount > 0 {
		stats["averageDuration"] = totalDuration / time.Duration(completedCount)
	} else {
		stats["averageDuration"] = time.Duration(0)
	}

	return stats
}

// StartCleanupRoutine starts a background goroutine that periodically cleans up old script executions.
// This runs automatically to prevent resource leaks from completed script executions.
//
// Parameters:
//   - interval: The interval at which to run the cleanup routine
func (se *ScriptExecutor) StartCleanupRoutine(interval time.Duration) {
	// Create a ticker that triggers cleanup at the specified interval
	ticker := time.NewTicker(interval)

	// Start a goroutine to handle cleanup when the ticker fires
	go func() {
		for range ticker.C {
			se.CleanupScriptExecutions()
		}
	}()
}