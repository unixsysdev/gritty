// Package executor provides functionality for executing commands in Docker containers.
// It handles command execution, tracking, monitoring, and streaming of command output.
package executor

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/languages"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/mcp"
	"github.com/go-sandbox-mcp/pkg/metrics"
	"github.com/go-sandbox-mcp/pkg/sessions"
)

// CommandExecutor handles command execution in Docker containers.
// It manages the lifecycle of command executions, including tracking, monitoring,
// and providing real-time output streaming for commands running in sandboxed environments.
type CommandExecutor struct {
	config        *config.SandboxConfig      // Configuration for sandbox behavior
	logger        *logging.Logger            // Logger for command execution operations
	metrics       *metrics.MetricsCollector  // Metrics collector for execution statistics
	sessionMgr    *sessions.SessionManager   // Manager for sandbox sessions
	langOps       *languages.LanguageOperations // Operations for language-specific command execution
	stateMgr      *sessions.StateManager     // Manager for session state persistence
	executions    map[string]*Execution      // Map of execution ID to execution information
	mutex         sync.RWMutex              // Mutex for thread-safe access to executions map
}

// Execution represents an ongoing command execution in a container.
// It tracks the state, output, and metadata of a command execution.
type Execution struct {
	ID           string              // Unique identifier for the execution
	SessionID    string              // ID of the session the execution belongs to
	Command      string              // The command being executed
	Args         []string            // Arguments for the command
	ContainerID  string              // ID of the container where the command is running
	State        ExecutionState      // Current state of the execution
	Output       strings.Builder     // Standard output from the command
	Error        strings.Builder     // Standard error from the command
	ExitCode     int                 // Exit code of the command (0 for success)
	StartTime    time.Time           // Timestamp when the execution started
	EndTime      time.Time           // Timestamp when the execution ended
	Timeout      time.Duration       // Timeout for the execution
	CancelFunc   context.CancelFunc  // Function to cancel the execution
	Metadata     map[string]string   // Additional metadata about the execution
	Mutex        sync.RWMutex       // Mutex for thread-safe access to execution fields
}

// ExecutionState represents the state of a command execution.
type ExecutionState string

const (
	// ExecutionStateCreated indicates that the execution has been created but not yet started
	ExecutionStateCreated    ExecutionState = "created"
	// ExecutionStateRunning indicates that the execution is currently running
	ExecutionStateRunning    ExecutionState = "running"
	// ExecutionStateCompleted indicates that the execution completed successfully
	ExecutionStateCompleted  ExecutionState = "completed"
	// ExecutionStateFailed indicates that the execution failed with an error
	ExecutionStateFailed     ExecutionState = "failed"
	// ExecutionStateCancelled indicates that the execution was cancelled by the user
	ExecutionStateCancelled  ExecutionState = "cancelled"
	// ExecutionStateTimeout indicates that the execution timed out
	ExecutionStateTimeout    ExecutionState = "timeout"
)

// CommandRequest represents a command execution request from the client.
// It contains all the information needed to execute a command in a container.
type CommandRequest struct {
	SessionID string            `json:"sessionId"` // ID of the session to execute the command in
	Command   string            `json:"command"`   // The command to execute
	Args      []string          `json:"args"`      // Arguments for the command
	Input     string            `json:"input"`     // Input to provide to the command
	Timeout   int               `json:"timeout"`   // Timeout for the command in seconds
	Metadata  map[string]string `json:"metadata"`  // Additional metadata for the execution
}

// CommandResponse represents the response to a command execution request.
// It contains the results of the command execution, including output and exit code.
type CommandResponse struct {
	ExecutionID string          `json:"executionId"` // ID of the execution
	SessionID   string          `json:"sessionId"`   // ID of the session
	Command     string          `json:"command"`     // The command that was executed
	Args        []string        `json:"args"`        // Arguments for the command
	ExitCode    int             `json:"exitCode"`    // Exit code of the command
	Output      string          `json:"output"`      // Standard output from the command
	Error       string          `json:"error"`       // Standard error from the command
	Duration    int64           `json:"duration"`    // Duration of the execution in milliseconds
	State       ExecutionState  `json:"state"`       // State of the execution
}

// NewCommandExecutor creates a new command executor with the provided dependencies.
// It initializes the execution store and sets up the necessary components.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for command execution operations
//   - metrics: Metrics collector for execution statistics
//   - sessionMgr: Manager for sandbox sessions
//   - langOps: Operations for language-specific command execution
//   - stateMgr: Manager for session state persistence
//
// Returns:
//   - *CommandExecutor: A new command executor instance
func NewCommandExecutor(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	langOps *languages.LanguageOperations,
	stateMgr *sessions.StateManager,
) *CommandExecutor {
	// Create a new command executor instance
	ce := &CommandExecutor{
		config:     cfg,
		logger:     logger,
		metrics:    metrics,
		sessionMgr: sessionMgr,
		langOps:    langOps,
		stateMgr:   stateMgr,
		executions: make(map[string]*Execution),
	}

	logger.Info("Command executor initialized successfully")
	return ce
}

// ExecuteCommand executes a command in a container associated with a session.
// It validates the session, sets up the execution context, and starts the command execution.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The command execution request
//
// Returns:
//   - *CommandResponse: The response to the command execution request
//   - error: Error if the command execution fails
func (ce *CommandExecutor) ExecuteCommand(ctx context.Context, request *CommandRequest) (*CommandResponse, error) {
	ce.logger.Debugf("Executing command: %s for session: %s", request.Command, request.SessionID)

	// Get the session associated with the request
	session, err := ce.sessionMgr.GetSession(request.SessionID)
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

	// Get the language-specific timeout for the command
	languageTimeout, err := ce.langOps.GetLanguageTimeout(session.Language)
	if err != nil {
		ce.logger.Warnf("Failed to get language timeout: %v", err)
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

	// Create a new execution with the request details
	executionID := ce.generateExecutionID()
	execution := &Execution{
		ID:          executionID,
		SessionID:   request.SessionID,
		Command:     request.Command,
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
	ce.mutex.Lock()
	ce.executions[executionID] = execution
	ce.mutex.Unlock()

	// Start the command execution in a separate goroutine
	// This allows the command to run asynchronously while the function returns immediately
	go ce.executeCommand(execCtx, execution, request.Input)

	// Record metrics for the command execution
	ce.metrics.RecordCommandExecuted(session.Language, request.Command)

	ce.logger.Debugf("Started execution: %s for command: %s", executionID, request.Command)
	return &CommandResponse{
		ExecutionID: executionID,
		SessionID:   request.SessionID,
		Command:     request.Command,
		Args:        request.Args,
		State:       ExecutionStateCreated,
	}, nil
}

// GetExecution retrieves an execution by its ID.
// This returns the execution information if it exists.
//
// Parameters:
//   - executionID: ID of the execution to retrieve
//
// Returns:
//   - *Execution: The execution information if found
//   - error: Error if the execution is not found
func (ce *CommandExecutor) GetExecution(executionID string) (*Execution, error) {
	// Acquire a read lock to ensure thread-safe access to the executions map
	ce.mutex.RLock()
	defer ce.mutex.RUnlock()

	// Retrieve the execution from the map
	execution, exists := ce.executions[executionID]
	if !exists {
		return nil, fmt.Errorf("execution not found: %s", executionID)
	}

	return execution, nil
}

// GetExecutionsBySession retrieves all executions associated with a specific session.
// This returns a map of execution ID to execution information for the session.
//
// Parameters:
//   - sessionID: ID of the session to get executions for
//
// Returns:
//   - map[string]*Execution: Map of execution ID to execution information
func (ce *CommandExecutor) GetExecutionsBySession(sessionID string) map[string]*Execution {
	// Acquire a read lock to ensure thread-safe access to the executions map
	ce.mutex.RLock()
	defer ce.mutex.RUnlock()

	// Create a new map to store the executions for the session
	executions := make(map[string]*Execution)
	for id, execution := range ce.executions {
		if execution.SessionID == sessionID {
			executions[id] = execution
		}
	}

	return executions
}

// CancelExecution cancels a running execution by calling its cancel function.
// This stops the command execution and updates the execution state.
//
// Parameters:
//   - executionID: ID of the execution to cancel
//
// Returns:
//   - error: Error if the cancellation fails
func (ce *CommandExecutor) CancelExecution(executionID string) error {
	ce.logger.Debugf("Cancelling execution: %s", executionID)

	// Get the execution to cancel
	execution, err := ce.GetExecution(executionID)
	if err != nil {
		return fmt.Errorf("failed to get execution: %w", err)
	}

	// Check if the execution is already in a terminal state
	if execution.State == ExecutionStateCompleted || execution.State == ExecutionStateFailed || execution.State == ExecutionStateCancelled {
		return fmt.Errorf("execution is already completed: %s", execution.State)
	}

	// TODO: Implement a more sophisticated cancellation mechanism
	// This should include graceful termination of the command process

	// Cancel the execution by calling the context cancel function
	execution.CancelFunc()

	// Update the execution state to indicate it was cancelled
	execution.Mutex.Lock()
	execution.State = ExecutionStateCancelled
	execution.EndTime = time.Now()
	execution.Mutex.Unlock()

	ce.logger.Infof("Cancelled execution: %s", executionID)
	return nil
}

// GetExecutionOutput retrieves the standard output and error output of an execution.
// This returns the accumulated output from the command execution.
//
// Parameters:
//   - executionID: ID of the execution to get output for
//
// Returns:
//   - string: Standard output from the command
//   - string: Standard error from the command
//   - error: Error if getting the output fails
func (ce *CommandExecutor) GetExecutionOutput(executionID string) (string, string, error) {
	// Get the execution to retrieve output from
	execution, err := ce.GetExecution(executionID)
	if err != nil {
		return "", "", fmt.Errorf("failed to get execution: %w", err)
	}

	// Acquire a read lock to ensure thread-safe access to the execution output
	execution.Mutex.RLock()
	defer execution.Mutex.RUnlock()

	return execution.Output.String(), execution.Error.String(), nil
}

// GetExecutionStatus retrieves the status and exit code of an execution.
// This returns the current state of the execution and its exit code if it has completed.
//
// Parameters:
//   - executionID: ID of the execution to get status for
//
// Returns:
//   - ExecutionState: Current state of the execution
//   - int: Exit code of the execution (0 for success)
//   - error: Error if getting the status fails
func (ce *CommandExecutor) GetExecutionStatus(executionID string) (ExecutionState, int, error) {
	// Get the execution to retrieve status from
	execution, err := ce.GetExecution(executionID)
	if err != nil {
		return "", 0, fmt.Errorf("failed to get execution: %w", err)
	}

	// Acquire a read lock to ensure thread-safe access to the execution status
	execution.Mutex.RLock()
	defer execution.Mutex.RUnlock()

	return execution.State, execution.ExitCode, nil
}

// CleanupExecutions removes completed executions that are older than a specified duration.
// This prevents memory leaks by cleaning up execution data that is no longer needed.
func (ce *CommandExecutor) CleanupExecutions() {
	ce.logger.Debugf("Cleaning up executions")

	// Acquire a write lock to ensure thread-safe access to the executions map
	ce.mutex.Lock()
	defer ce.mutex.Unlock()

	// Get the current time for comparison
	now := time.Now()
	cleaned := 0

	// Iterate through all executions and remove those that are completed and older than 1 hour
	for id, execution := range ce.executions {
		// Acquire a read lock to access the execution state and end time
		execution.Mutex.RLock()
		state := execution.State
		endTime := execution.EndTime
		execution.Mutex.RUnlock()

		// Check if the execution is in a terminal state and older than 1 hour
		if (state == ExecutionStateCompleted || state == ExecutionStateFailed || state == ExecutionStateCancelled) &&
			!endTime.IsZero() && now.Sub(endTime) > time.Hour {
			delete(ce.executions, id)
			cleaned++
		}
	}

	// Log the number of cleaned executions if any were found
	if cleaned > 0 {
		ce.logger.Infof("Cleaned up %d executions", cleaned)
	}
}

// executeCommand is the internal method that actually executes a command in a container.
// It updates the execution state, handles input/output, and records the results.
//
// Parameters:
//   - ctx: Context for the operation
//   - execution: The execution to run
//   - input: Input to provide to the command
func (ce *CommandExecutor) executeCommand(ctx context.Context, execution *Execution, input string) {
	ce.logger.Debugf("Executing command: %s in container: %s", execution.Command, execution.ContainerID)

	// Update the execution state to indicate it is now running
	execution.Mutex.Lock()
	execution.State = ExecutionStateRunning
	execution.StartTime = time.Now()
	execution.Mutex.Unlock()

	// Create an input reader if input is provided
	var inputReader io.Reader
	if input != "" {
		inputReader = strings.NewReader(input)
	}

	// Create output writers to capture stdout and stderr from the command
	outputWriter := &executionWriter{execution: execution, isError: false}
	errorWriter := &executionWriter{execution: execution, isError: true}

	// Execute the command using the language operations
	// This actually runs the command in the container and captures its output
	result, err := ce.langOps.ExecuteCommand(ctx, execution.ContainerID, execution.Command, execution.Args, inputReader, outputWriter)
	if err != nil {
		ce.logger.Errorf("Failed to execute command: %v", err)

		// Update the execution state to indicate failure
		execution.Mutex.Lock()
		execution.State = ExecutionStateFailed
		execution.EndTime = time.Now()
		execution.Error.WriteString(fmt.Sprintf("Failed to execute command: %v", err))
		execution.Mutex.Unlock()

		// Record metrics for the failed command
		ce.metrics.RecordCommandFailed(execution.Command, err.Error())

		return
	}

	// Update the execution state to indicate successful completion
	execution.Mutex.Lock()
	execution.State = ExecutionStateCompleted
	execution.ExitCode = result.ExitCode
	execution.EndTime = time.Now()
	execution.Mutex.Unlock()

	// Get the session associated with the execution
	session, err := ce.sessionMgr.GetSession(execution.SessionID)
	if err == nil {
		// Add the command execution to the session state for persistence
		ce.stateMgr.AddSessionCommand(
			execution.SessionID,
			execution.Command,
			execution.Args,
			result.ExitCode,
			execution.Output.String(),
			execution.Error.String(),
			execution.EndTime.Sub(execution.StartTime),
			execution.StartTime,
		)
	}

	// Record metrics for the completed command
	ce.metrics.RecordCommandCompleted(session.Language, execution.Command, execution.EndTime.Sub(execution.StartTime))

	ce.logger.Debugf("Command execution completed: %s with exit code: %d", execution.ID, result.ExitCode)
}

// generateExecutionID generates a unique identifier for an execution.
// It uses the current Unix timestamp in nanoseconds to ensure uniqueness.
//
// Returns:
//   - string: A unique execution ID
func (ce *CommandExecutor) generateExecutionID() string {
	// TODO: Implement a more sophisticated ID generation mechanism
	// This should include a UUID or a more robust method to ensure uniqueness
	return fmt.Sprintf("exec-%d", time.Now().UnixNano())
}

// executionWriter is an io.Writer implementation that writes to an execution's output or error buffer.
// This allows capturing the output of a command execution as it runs.
type executionWriter struct {
	execution *Execution // The execution to write to
	isError   bool       // Flag indicating whether to write to the error buffer
}

// Write writes data to the execution's output or error buffer.
// This implements the io.Writer interface.
//
// Parameters:
//   - p: The data to write
//
// Returns:
//   - int: The number of bytes written
//   - error: Error if the write fails
func (ew *executionWriter) Write(p []byte) (n int, err error) {
	// Acquire a write lock to ensure thread-safe access to the execution buffers
	ew.execution.Mutex.Lock()
	defer ew.execution.Mutex.Unlock()

	// Write to the appropriate buffer based on the isError flag
	if ew.isError {
		return ew.execution.Error.Write(p)
	}
	return ew.execution.Output.Write(p)
}

// StreamCommand starts streaming the output of a running execution in real-time.
// This allows clients to receive command output as it is generated.
//
// Parameters:
//   - ctx: Context for the operation
//   - executionID: ID of the execution to stream output for
//   - outputChan: Channel to send standard output to
//   - errorChan: Channel to send standard error to
//
// Returns:
//   - error: Error if starting the stream fails
func (ce *CommandExecutor) StreamCommand(ctx context.Context, executionID string, outputChan chan<- string, errorChan chan<- string) error {
	ce.logger.Debugf("Streaming command output for execution: %s", executionID)

	// Get the execution to stream output for
	execution, err := ce.GetExecution(executionID)
	if err != nil {
		return fmt.Errorf("failed to get execution: %w", err)
	}

	// Check if the execution is currently running
	execution.Mutex.RLock()
	state := execution.State
	execution.Mutex.RUnlock()

	if state != ExecutionStateRunning {
		return fmt.Errorf("execution is not running: %s", state)
	}

	// TODO: Implement a more sophisticated streaming mechanism
	// This should include support for different output formats and more efficient buffering

	// Start a goroutine to stream the output
	// This allows the streaming to happen asynchronously while the function returns immediately
	go ce.streamOutput(execution, outputChan, errorChan)

	ce.logger.Debugf("Started streaming for execution: %s", executionID)
	return nil
}

// streamOutput is the internal method that streams output from an execution.
// It reads the execution output and sends it line by line to the provided channels.
//
// Parameters:
//   - execution: The execution to stream output from
//   - outputChan: Channel to send standard output to
//   - errorChan: Channel to send standard error to
func (ce *CommandExecutor) streamOutput(execution *Execution, outputChan chan<- string, errorChan chan<- string) {
	// Ensure the channels are closed when the function returns
	defer close(outputChan)
	defer close(errorChan)

	// Check if the execution is still running
	execution.Mutex.RLock()
	state := execution.State
	execution.Mutex.RUnlock()

	if state != ExecutionStateRunning {
		return
	}

	// Create buffered readers for the output and error streams
	// This allows reading the output line by line
	outputReader := bufio.NewReader(strings.NewReader(execution.Output.String()))
	errorReader := bufio.NewReader(strings.NewReader(execution.Error.String()))

	// Stream output in a loop until the execution completes
	for {
		select {
		case <-time.After(100 * time.Millisecond):
			// Check if the execution is still running
			execution.Mutex.RLock()
			state := execution.State
			execution.Mutex.RUnlock()

			if state != ExecutionStateRunning {
				// Send any remaining output before returning
				for {
					line, err := outputReader.ReadString('\n')
					if err != nil {
						break
					}
					outputChan <- line
				}

				// Send any remaining error before returning
				for {
					line, err := errorReader.ReadString('\n')
					if err != nil {
						break
					}
					errorChan <- line
				}

				return
			}

			// Send new output lines to the output channel
			for {
				line, err := outputReader.ReadString('\n')
				if err != nil {
					break
				}
				outputChan <- line
			}

			// Send new error lines to the error channel
			for {
				line, err := errorReader.ReadString('\n')
				if err != nil {
					break
				}
				errorChan <- line
			}
		}
	}
}

// GetExecutionCount returns the total number of executions currently tracked.
// This includes executions in all states (created, running, completed, etc.).
//
// Returns:
//   - int: The total number of executions
func (ce *CommandExecutor) GetExecutionCount() int {
	// Acquire a read lock to ensure thread-safe access to the executions map
	ce.mutex.RLock()
	defer ce.mutex.RUnlock()

	return len(ce.executions)
}

// GetExecutionCountByState returns the number of executions in a specific state.
// This allows monitoring the distribution of executions across different states.
//
// Parameters:
//   - state: The execution state to count
//
// Returns:
//   - int: The number of executions in the specified state
func (ce *CommandExecutor) GetExecutionCountByState(state ExecutionState) int {
	// Acquire a read lock to ensure thread-safe access to the executions map
	ce.mutex.RLock()
	defer ce.mutex.RUnlock()

	count := 0
	for _, execution := range ce.executions {
		// Acquire a read lock to access the execution state
		execution.Mutex.RLock()
		if execution.State == state {
			count++
		}
		execution.Mutex.RUnlock()
	}

	return count
}

// GetExecutionCountBySession returns the number of executions associated with a specific session.
// This allows tracking the activity level of individual sessions.
//
// Parameters:
//   - sessionID: ID of the session to count executions for
//
// Returns:
//   - int: The number of executions for the specified session
func (ce *CommandExecutor) GetExecutionCountBySession(sessionID string) int {
	// Acquire a read lock to ensure thread-safe access to the executions map
	ce.mutex.RLock()
	defer ce.mutex.RUnlock()

	count := 0
	for _, execution := range ce.executions {
		if execution.SessionID == sessionID {
			count++
		}
	}

	return count
}

// GetExecutionCountByCommand returns the number of executions for a specific command.
// This allows tracking the usage frequency of different commands.
//
// Parameters:
//   - command: The command to count executions for
//
// Returns:
//   - int: The number of executions for the specified command
func (ce *CommandExecutor) GetExecutionCountByCommand(command string) int {
	// Acquire a read lock to ensure thread-safe access to the executions map
	ce.mutex.RLock()
	defer ce.mutex.RUnlock()

	count := 0
	for _, execution := range ce.executions {
		if execution.Command == command {
			count++
		}
	}

	return count
}

// GetExecutionStats returns comprehensive statistics about all executions.
// This includes total counts, counts by state, and average execution duration.
//
// Returns:
//   - map[string]interface{}: A map containing execution statistics
func (ce *CommandExecutor) GetExecutionStats() map[string]interface{} {
	// Create a map to store the statistics
	stats := make(map[string]interface{})

	// Get the total number of executions
	stats["total"] = ce.GetExecutionCount()

	// Get the number of executions in each state
	statsByState := make(map[string]int)
	for _, state := range []ExecutionState{ExecutionStateCreated, ExecutionStateRunning, ExecutionStateCompleted, ExecutionStateFailed, ExecutionStateCancelled, ExecutionStateTimeout} {
		statsByState[string(state)] = ce.GetExecutionCountByState(state)
	}
	stats["byState"] = statsByState

	// Calculate the average execution duration for completed executions
	totalDuration := time.Duration(0)
	completedCount := 0

	// Iterate through all executions to calculate the average duration
	ce.mutex.RLock()
	for _, execution := range ce.executions {
		// Acquire a read lock to access the execution state and times
		execution.Mutex.RLock()
		if execution.State == ExecutionStateCompleted && !execution.EndTime.IsZero() && !execution.StartTime.IsZero() {
			totalDuration += execution.EndTime.Sub(execution.StartTime)
			completedCount++
		}
		execution.Mutex.RUnlock()
	}
	ce.mutex.RUnlock()

	// Calculate the average duration, avoiding division by zero
	if completedCount > 0 {
		stats["averageDuration"] = totalDuration / time.Duration(completedCount)
	} else {
		stats["averageDuration"] = time.Duration(0)
	}

	return stats
}

// StartCleanupRoutine starts a background goroutine that periodically cleans up old executions.
// This runs automatically to prevent resource leaks from completed executions.
//
// Parameters:
//   - interval: The interval at which to run the cleanup routine
func (ce *CommandExecutor) StartCleanupRoutine(interval time.Duration) {
	// Create a ticker that triggers cleanup at the specified interval
	ticker := time.NewTicker(interval)

	// Start a goroutine to handle cleanup when the ticker fires
	go func() {
		for range ticker.C {
			ce.CleanupExecutions()
		}
	}()
}