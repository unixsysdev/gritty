// Package executor provides functionality for managing timeouts for command and script executions.
// It handles timeout registration, monitoring, and expiration for sandboxed environments.
package executor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
	"github.com/go-sandbox-mcp/pkg/sessions"
)

// TimeoutManager manages timeouts for command and script executions in Docker containers.
// It provides functionality for registering, monitoring, and handling timeouts to prevent
// long-running processes from consuming resources indefinitely.
type TimeoutManager struct {
	config           *config.SandboxConfig      // Configuration for sandbox behavior
	logger           *logging.Logger            // Logger for timeout operations
	metrics          *metrics.MetricsCollector  // Metrics collector for timeout statistics
	sessionMgr       *sessions.SessionManager   // Manager for sandbox sessions
	containerMgr     *docker.ContainerManager   // Manager for container operations
	timeouts         map[string]*TimeoutInfo    // Map of timeout ID to timeout information
	mutex            sync.RWMutex              // Mutex for thread-safe access to timeouts map
	cleanupTicker    *time.Ticker              // Ticker for periodic cleanup of expired timeouts
	timeoutChan      chan string                // Channel for timeout events
}

// TimeoutInfo represents information about a timeout for an execution.
// It tracks the timeout details, state, and associated metadata.
type TimeoutInfo struct {
	ExecutionID    string              // ID of the execution the timeout is for
	SessionID      string              // ID of the session the execution belongs to
	ContainerID    string              // ID of the container where the execution is running
	Timeout        time.Duration       // Duration of the timeout
	StartTime      time.Time           // Timestamp when the timeout was created
	ExpiresAt      time.Time           // Timestamp when the timeout will expire
	Type           TimeoutType         // Type of execution (command or script)
	CancelFunc     context.CancelFunc  // Function to cancel the timeout
	State          TimeoutState        // Current state of the timeout
	Metadata       map[string]string   // Additional metadata about the timeout
	Mutex          sync.RWMutex        // Mutex for thread-safe access to timeout fields
}

// TimeoutType represents the type of execution a timeout is for.
type TimeoutType string

const (
	// TimeoutTypeCommand indicates that the timeout is for a command execution
	TimeoutTypeCommand TimeoutType = "command"
	// TimeoutTypeScript indicates that the timeout is for a script execution
	TimeoutTypeScript TimeoutType = "script"
)

// TimeoutState represents the current state of a timeout.
type TimeoutState string

const (
	// TimeoutStateActive indicates that the timeout is currently active and monitoring
	TimeoutStateActive    TimeoutState = "active"
	// TimeoutStateExpired indicates that the timeout has expired
	TimeoutStateExpired   TimeoutState = "expired"
	// TimeoutStateCancelled indicates that the timeout was cancelled before expiring
	TimeoutStateCancelled TimeoutState = "cancelled"
)

// TimeoutRequest represents a timeout registration request from the client.
// It contains all the information needed to create a timeout for an execution.
type TimeoutRequest struct {
	ExecutionID string            `json:"executionId"` // ID of the execution to timeout
	SessionID   string            `json:"sessionId"`   // ID of the session the execution belongs to
	ContainerID string            `json:"containerId"` // ID of the container where the execution is running
	Timeout     time.Duration     `json:"timeout"`     // Duration of the timeout
	Type        TimeoutType       `json:"type"`        // Type of execution (command or script)
	Metadata    map[string]string `json:"metadata"`    // Additional metadata for the timeout
}

// TimeoutResponse represents the response to a timeout registration request.
// It contains the details of the created timeout.
type TimeoutResponse struct {
	TimeoutID    string         `json:"timeoutId"`   // ID of the created timeout
	ExecutionID  string         `json:"executionId"` // ID of the execution the timeout is for
	SessionID    string         `json:"sessionId"`   // ID of the session the execution belongs to
	Timeout      time.Duration  `json:"timeout"`     // Duration of the timeout
	ExpiresAt    time.Time      `json:"expiresAt"`   // Timestamp when the timeout will expire
	Type         TimeoutType    `json:"type"`        // Type of execution (command or script)
	State        TimeoutState   `json:"state"`       // Current state of the timeout
}

// NewTimeoutManager creates a new timeout manager with the provided dependencies.
// It initializes the timeout store and starts the background routines for monitoring and cleanup.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for timeout operations
//   - metrics: Metrics collector for timeout statistics
//   - sessionMgr: Manager for sandbox sessions
//   - containerMgr: Manager for container operations
//
// Returns:
//   - *TimeoutManager: A new timeout manager instance
func NewTimeoutManager(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	containerMgr *docker.ContainerManager,
) *TimeoutManager {
	// Create a new timeout manager instance
	tm := &TimeoutManager{
		config:        cfg,
		logger:        logger,
		metrics:       metrics,
		sessionMgr:    sessionMgr,
		containerMgr:  containerMgr,
		timeouts:      make(map[string]*TimeoutInfo),
		timeoutChan:   make(chan string, 100), // Buffered channel to handle timeout events
	}

	// Start the cleanup routine for expired and cancelled timeouts
	tm.startCleanupRoutine()

	// Start the timeout handler for processing timeout events
	tm.startTimeoutHandler()

	logger.Info("Timeout manager initialized successfully")
	return tm
}

// RegisterTimeout registers a timeout for an execution.
// It creates a timeout context, stores the timeout information, and starts monitoring the timeout.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The timeout registration request
//
// Returns:
//   - *TimeoutResponse: The response to the timeout registration request
//   - error: Error if the timeout registration fails
func (tm *TimeoutManager) RegisterTimeout(ctx context.Context, request *TimeoutRequest) (*TimeoutResponse, error) {
	tm.logger.Debugf("Registering timeout for execution: %s", request.ExecutionID)

	// Create a context with the specified timeout duration
	// This context will automatically expire after the timeout duration
	timeoutCtx, cancel := context.WithTimeout(ctx, request.Timeout)

	// Calculate when the timeout will expire
	expiresAt := time.Now().Add(request.Timeout)

	// Generate a unique ID for the timeout
	timeoutID := tm.generateTimeoutID()

	// Create timeout information with the request details
	timeoutInfo := &TimeoutInfo{
		ExecutionID: request.ExecutionID,
		SessionID:   request.SessionID,
		ContainerID: request.ContainerID,
		Timeout:     request.Timeout,
		StartTime:   time.Now(),
		ExpiresAt:   expiresAt,
		Type:        request.Type,
		CancelFunc:  cancel,
		State:       TimeoutStateActive,
		Metadata:    make(map[string]string),
	}

	// Copy metadata from the request to the timeout information
	if request.Metadata != nil {
		for k, v := range request.Metadata {
			timeoutInfo.Metadata[k] = v
		}
	}

	// Store the timeout information in the timeouts map
	tm.mutex.Lock()
	tm.timeouts[timeoutID] = timeoutInfo
	tm.mutex.Unlock()

	// Start a goroutine to monitor the timeout
	// This allows the timeout to be monitored asynchronously while the function returns immediately
	go tm.monitorTimeout(timeoutCtx, timeoutID)

	// Record metrics for the timeout registration
	switch request.Type {
	case TimeoutTypeCommand:
		tm.metrics.RecordCommandTimeoutRegistered(request.Timeout)
	case TimeoutTypeScript:
		tm.metrics.RecordScriptTimeoutRegistered(request.Timeout)
	}

	tm.logger.Debugf("Registered timeout: %s for execution: %s", timeoutID, request.ExecutionID)
	return &TimeoutResponse{
		TimeoutID:   timeoutID,
		ExecutionID: request.ExecutionID,
		SessionID:   request.SessionID,
		Timeout:     request.Timeout,
		ExpiresAt:   expiresAt,
		Type:        request.Type,
		State:       TimeoutStateActive,
	}, nil
}

// GetTimeout retrieves a timeout by its ID.
// This returns the timeout information if it exists.
//
// Parameters:
//   - timeoutID: ID of the timeout to retrieve
//
// Returns:
//   - *TimeoutInfo: The timeout information if found
//   - error: Error if the timeout is not found
func (tm *TimeoutManager) GetTimeout(timeoutID string) (*TimeoutInfo, error) {
	// Acquire a read lock to ensure thread-safe access to the timeouts map
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	// Retrieve the timeout from the map
	timeoutInfo, exists := tm.timeouts[timeoutID]
	if !exists {
		return nil, fmt.Errorf("timeout not found: %s", timeoutID)
	}

	return timeoutInfo, nil
}

// GetTimeoutByExecution retrieves an active timeout by its execution ID.
// This returns the timeout information if an active timeout exists for the execution.
//
// Parameters:
//   - executionID: ID of the execution to get the timeout for
//
// Returns:
//   - *TimeoutInfo: The timeout information if found
//   - error: Error if no active timeout is found for the execution
func (tm *TimeoutManager) GetTimeoutByExecution(executionID string) (*TimeoutInfo, error) {
	// Acquire a read lock to ensure thread-safe access to the timeouts map
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	// Iterate through all timeouts to find one that matches the execution ID and is active
	for _, timeoutInfo := range tm.timeouts {
		// Acquire a read lock to access the timeout information
		timeoutInfo.Mutex.RLock()
		if timeoutInfo.ExecutionID == executionID && timeoutInfo.State == TimeoutStateActive {
			timeoutInfo.Mutex.RUnlock()
			return timeoutInfo, nil
		}
		timeoutInfo.Mutex.RUnlock()
	}

	return nil, fmt.Errorf("active timeout not found for execution: %s", executionID)
}

// GetTimeoutsBySession retrieves all timeouts associated with a specific session.
// This returns a map of timeout ID to timeout information for the session.
//
// Parameters:
//   - sessionID: ID of the session to get timeouts for
//
// Returns:
//   - map[string]*TimeoutInfo: Map of timeout ID to timeout information
func (tm *TimeoutManager) GetTimeoutsBySession(sessionID string) map[string]*TimeoutInfo {
	// Acquire a read lock to ensure thread-safe access to the timeouts map
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	// Create a new map to store the timeouts for the session
	timeouts := make(map[string]*TimeoutInfo)
	for id, timeoutInfo := range tm.timeouts {
		// Acquire a read lock to access the timeout information
		timeoutInfo.Mutex.RLock()
		if timeoutInfo.SessionID == sessionID {
			timeouts[id] = timeoutInfo
		}
		timeoutInfo.Mutex.RUnlock()
	}

	return timeouts
}

// CancelTimeout cancels an active timeout by calling its cancel function.
// This stops the timeout monitoring and updates the timeout state.
//
// Parameters:
//   - timeoutID: ID of the timeout to cancel
//
// Returns:
//   - error: Error if the cancellation fails
func (tm *TimeoutManager) CancelTimeout(timeoutID string) error {
	tm.logger.Debugf("Cancelling timeout: %s", timeoutID)

	// Get the timeout to cancel
	timeoutInfo, err := tm.GetTimeout(timeoutID)
	if err != nil {
		return fmt.Errorf("failed to get timeout: %w", err)
	}

	// Check if the timeout is already in a terminal state
	timeoutInfo.Mutex.RLock()
	state := timeoutInfo.State
	timeoutInfo.Mutex.RUnlock()

	if state == TimeoutStateCancelled || state == TimeoutStateExpired {
		return fmt.Errorf("timeout is already %s: %s", state, timeoutID)
	}

	// Cancel the timeout by calling the context cancel function
	timeoutInfo.CancelFunc()

	// Update the timeout state to indicate it was cancelled
	timeoutInfo.Mutex.Lock()
	timeoutInfo.State = TimeoutStateCancelled
	timeoutInfo.Mutex.Unlock()

	// Send the timeout ID to the timeout channel to trigger event handling
	tm.timeoutChan <- timeoutID

	// Record metrics for the timeout cancellation
	switch timeoutInfo.Type {
	case TimeoutTypeCommand:
		tm.metrics.RecordCommandTimeoutCancelled()
	case TimeoutTypeScript:
		tm.metrics.RecordScriptTimeoutCancelled()
	}

	tm.logger.Infof("Cancelled timeout: %s", timeoutID)
	return nil
}

// ExtendTimeout extends the duration of an active timeout.
// This creates a new context with the extended duration and updates the timeout information.
//
// Parameters:
//   - timeoutID: ID of the timeout to extend
//   - extension: The duration to extend the timeout by
//
// Returns:
//   - error: Error if the extension fails
func (tm *TimeoutManager) ExtendTimeout(timeoutID string, extension time.Duration) error {
	tm.logger.Debugf("Extending timeout: %s by %v", timeoutID, extension)

	// Get the timeout to extend
	timeoutInfo, err := tm.GetTimeout(timeoutID)
	if err != nil {
		return fmt.Errorf("failed to get timeout: %w", err)
	}

	// Check if the timeout is already in a terminal state
	timeoutInfo.Mutex.RLock()
	state := timeoutInfo.State
	timeoutInfo.Mutex.RUnlock()

	if state == TimeoutStateCancelled || state == TimeoutStateExpired {
		return fmt.Errorf("timeout is already %s: %s", state, timeoutID)
	}

	// Create a new context with the extended timeout duration
	newCtx, cancel := context.WithTimeout(context.Background(), timeoutInfo.Timeout+extension)

	// Update the timeout information with the new duration and cancel function
	timeoutInfo.Mutex.Lock()
	timeoutInfo.CancelFunc = cancel
	timeoutInfo.ExpiresAt = time.Now().Add(timeoutInfo.Timeout + extension)
	timeoutInfo.Timeout = timeoutInfo.Timeout + extension
	timeoutInfo.Mutex.Unlock()

	// Start a new goroutine to monitor the extended timeout
	go tm.monitorTimeout(newCtx, timeoutID)

	// Record metrics for the timeout extension
	switch timeoutInfo.Type {
	case TimeoutTypeCommand:
		tm.metrics.RecordCommandTimeoutExtended(extension)
	case TimeoutTypeScript:
		tm.metrics.RecordScriptTimeoutExtended(extension)
	}

	tm.logger.Infof("Extended timeout: %s by %v", timeoutID, extension)
	return nil
}

// CleanupTimeouts removes expired and cancelled timeouts that are older than a specified duration.
// This prevents memory leaks by cleaning up timeout data that is no longer needed.
func (tm *TimeoutManager) CleanupTimeouts() {
	tm.logger.Debugf("Cleaning up timeouts")

	// Acquire a write lock to ensure thread-safe access to the timeouts map
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	// Get the current time for comparison
	now := time.Now()
	cleaned := 0

	// Iterate through all timeouts and remove those that are expired or cancelled and older than 1 hour
	for id, timeoutInfo := range tm.timeouts {
		// Acquire a read lock to access the timeout state and expiration time
		timeoutInfo.Mutex.RLock()
		state := timeoutInfo.State
		expiresAt := timeoutInfo.ExpiresAt
		timeoutInfo.Mutex.RUnlock()

		// Check if the timeout is in a terminal state and older than 1 hour
		if (state == TimeoutStateExpired || state == TimeoutStateCancelled) &&
			now.Sub(expiresAt) > time.Hour {
			delete(tm.timeouts, id)
			cleaned++
		}
	}

	// Log the number of cleaned timeouts if any were found
	if cleaned > 0 {
		tm.logger.Infof("Cleaned up %d timeouts", cleaned)
	}
}

// monitorTimeout is the internal method that monitors a timeout and triggers expiration.
// It waits for the context to be done (either cancelled or timed out) and handles the expiration.
//
// Parameters:
//   - ctx: Context for the timeout monitoring
//   - timeoutID: ID of the timeout to monitor
func (tm *TimeoutManager) monitorTimeout(ctx context.Context, timeoutID string) {
	select {
	case <-ctx.Done():
		// The context was cancelled or timed out
		tm.logger.Debugf("Timeout context done for timeout: %s", timeoutID)

		// Get the timeout information
		timeoutInfo, err := tm.GetTimeout(timeoutID)
		if err != nil {
			tm.logger.Errorf("Failed to get timeout info: %v", err)
			return
		}

		// Check if the timeout is already cancelled
		timeoutInfo.Mutex.RLock()
		state := timeoutInfo.State
		timeoutInfo.Mutex.RUnlock()

		if state == TimeoutStateCancelled {
			return
		}

		// Update the timeout state to indicate it has expired
		timeoutInfo.Mutex.Lock()
		timeoutInfo.State = TimeoutStateExpired
		timeoutInfo.Mutex.Unlock()

		// Send the timeout ID to the timeout channel to trigger event handling
		tm.timeoutChan <- timeoutID

		// Record metrics for the timeout expiration
		switch timeoutInfo.Type {
		case TimeoutTypeCommand:
			tm.metrics.RecordCommandTimeoutExpired()
		case TimeoutTypeScript:
			tm.metrics.RecordScriptTimeoutExpired()
		}

		// Handle the timeout expiration by stopping the container and terminating the session
		tm.handleTimeoutExpiration(timeoutID)

	case <-time.After(timeoutInfo.Timeout):
		// This case should not happen as the context should handle the timeout
		// This is a fallback in case there's an issue with the context
		tm.logger.Warnf("Timeout monitor timed out for timeout: %s", timeoutID)
	}
}

// handleTimeoutExpiration handles the expiration of a timeout by stopping the container and terminating the session.
// This ensures that resources are properly cleaned up when a timeout expires.
//
// Parameters:
//   - timeoutID: ID of the expired timeout
func (tm *TimeoutManager) handleTimeoutExpiration(timeoutID string) {
	tm.logger.Debugf("Handling timeout expiration for timeout: %s", timeoutID)

	// Get the timeout information
	timeoutInfo, err := tm.GetTimeout(timeoutID)
	if err != nil {
		tm.logger.Errorf("Failed to get timeout info: %v", err)
		return
	}

	// Get the session associated with the timeout
	session, err := tm.sessionMgr.GetSession(timeoutInfo.SessionID)
	if err != nil {
		tm.logger.Errorf("Failed to get session: %v", err)
		return
	}

	// TODO: Implement a more sophisticated timeout handling mechanism
	// This should include graceful termination of the execution before stopping the container

	// Stop the container associated with the execution
	// This force-stops the container after a 10-second grace period
	if err := tm.containerMgr.StopContainer(context.Background(), timeoutInfo.ContainerID, 10*time.Second); err != nil {
		tm.logger.Errorf("Failed to stop container: %v", err)
	}

	// Terminate the session associated with the execution
	// This marks the session as terminated and cleans up resources
	if err := tm.sessionMgr.TerminateSession(context.Background(), timeoutInfo.SessionID); err != nil {
		tm.logger.Errorf("Failed to terminate session: %v", err)
	}

	tm.logger.Infof("Handled timeout expiration for timeout: %s", timeoutID)
}

// startCleanupRoutine starts a background goroutine that periodically cleans up expired and cancelled timeouts.
// This runs automatically to prevent resource leaks from old timeout data.
func (tm *TimeoutManager) startCleanupRoutine() {
	// Create a ticker that triggers cleanup every minute
	tm.cleanupTicker = time.NewTicker(1 * time.Minute)

	// Start a goroutine to handle cleanup when the ticker fires
	go func() {
		for range tm.cleanupTicker.C {
			tm.CleanupTimeouts()
		}
	}()
}

// startTimeoutHandler starts a background goroutine that processes timeout events.
// This handles events from the timeout channel, such as expirations and cancellations.
func (tm *TimeoutManager) startTimeoutHandler() {
	// Start a goroutine to handle timeout events from the channel
	go func() {
		for timeoutID := range tm.timeoutChan {
			tm.handleTimeoutEvent(timeoutID)
		}
	}()
}

// handleTimeoutEvent processes a timeout event from the timeout channel.
// This handles different types of timeout events based on the timeout state.
//
// Parameters:
//   - timeoutID: ID of the timeout to handle the event for
func (tm *TimeoutManager) handleTimeoutEvent(timeoutID string) {
	tm.logger.Debugf("Handling timeout event for timeout: %s", timeoutID)

	// Get the timeout information
	timeoutInfo, err := tm.GetTimeout(timeoutID)
	if err != nil {
		tm.logger.Errorf("Failed to get timeout info: %v", err)
		return
	}

	// Handle the event based on the timeout state
	timeoutInfo.Mutex.RLock()
	state := timeoutInfo.State
	timeoutInfo.Mutex.RUnlock()

	switch state {
	case TimeoutStateExpired:
		// Handle timeout expiration by stopping the container and terminating the session
		tm.handleTimeoutExpiration(timeoutID)
	case TimeoutStateCancelled:
		// Timeout was cancelled, no further action needed
		tm.logger.Debugf("Timeout was cancelled: %s", timeoutID)
	default:
		// Log a warning for unexpected timeout states
		tm.logger.Warnf("Unexpected timeout state: %s for timeout: %s", state, timeoutID)
	}
}

// generateTimeoutID generates a unique identifier for a timeout.
// It uses the current Unix timestamp in nanoseconds to ensure uniqueness.
//
// Returns:
//   - string: A unique timeout ID
func (tm *TimeoutManager) generateTimeoutID() string {
	// TODO: Implement a more sophisticated ID generation mechanism
	// This should include a UUID or a more robust method to ensure uniqueness
	return fmt.Sprintf("timeout-%d", time.Now().UnixNano())
}

// GetTimeoutCount returns the total number of timeouts currently tracked.
// This includes timeouts in all states (active, expired, cancelled).
//
// Returns:
//   - int: The total number of timeouts
func (tm *TimeoutManager) GetTimeoutCount() int {
	// Acquire a read lock to ensure thread-safe access to the timeouts map
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	return len(tm.timeouts)
}

// GetTimeoutCountByState returns the number of timeouts in a specific state.
// This allows monitoring the distribution of timeouts across different states.
//
// Parameters:
//   - state: The timeout state to count
//
// Returns:
//   - int: The number of timeouts in the specified state
func (tm *TimeoutManager) GetTimeoutCountByState(state TimeoutState) int {
	// Acquire a read lock to ensure thread-safe access to the timeouts map
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	count := 0
	for _, timeoutInfo := range tm.timeouts {
		// Acquire a read lock to access the timeout state
		timeoutInfo.Mutex.RLock()
		if timeoutInfo.State == state {
			count++
		}
		timeoutInfo.Mutex.RUnlock()
	}

	return count
}

// GetTimeoutCountByType returns the number of timeouts of a specific type.
// This allows tracking the usage frequency of different timeout types.
//
// Parameters:
//   - timeoutType: The timeout type to count
//
// Returns:
//   - int: The number of timeouts of the specified type
func (tm *TimeoutManager) GetTimeoutCountByType(timeoutType TimeoutType) int {
	// Acquire a read lock to ensure thread-safe access to the timeouts map
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	count := 0
	for _, timeoutInfo := range tm.timeouts {
		// Acquire a read lock to access the timeout type
		timeoutInfo.Mutex.RLock()
		if timeoutInfo.Type == timeoutType {
			count++
		}
		timeoutInfo.Mutex.RUnlock()
	}

	return count
}

// GetTimeoutCountBySession returns the number of timeouts associated with a specific session.
// This allows tracking the activity level of individual sessions.
//
// Parameters:
//   - sessionID: ID of the session to count timeouts for
//
// Returns:
//   - int: The number of timeouts for the specified session
func (tm *TimeoutManager) GetTimeoutCountBySession(sessionID string) int {
	// Acquire a read lock to ensure thread-safe access to the timeouts map
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	count := 0
	for _, timeoutInfo := range tm.timeouts {
		// Acquire a read lock to access the timeout session ID
		timeoutInfo.Mutex.RLock()
		if timeoutInfo.SessionID == sessionID {
			count++
		}
		timeoutInfo.Mutex.RUnlock()
	}

	return count
}

// GetTimeoutStats returns comprehensive statistics about all timeouts.
// This includes total counts, counts by state, and counts by type.
//
// Returns:
//   - map[string]interface{}: A map containing timeout statistics
func (tm *TimeoutManager) GetTimeoutStats() map[string]interface{} {
	// Create a map to store the statistics
	stats := make(map[string]interface{})

	// Get the total number of timeouts
	stats["total"] = tm.GetTimeoutCount()

	// Get the number of timeouts in each state
	statsByState := make(map[string]int)
	for _, state := range []TimeoutState{TimeoutStateActive, TimeoutStateExpired, TimeoutStateCancelled} {
		statsByState[string(state)] = tm.GetTimeoutCountByState(state)
	}
	stats["byState"] = statsByState

	// Get the number of timeouts of each type
	statsByType := make(map[string]int)
	for _, timeoutType := range []TimeoutType{TimeoutTypeCommand, TimeoutTypeScript} {
		statsByType[string(timeoutType)] = tm.GetTimeoutCountByType(timeoutType)
	}
	stats["byType"] = statsByType

	return stats
}

// Stop stops the timeout manager and cleans up all resources.
// This stops the cleanup ticker, closes the timeout channel, and cancels all active timeouts.
func (tm *TimeoutManager) Stop() {
	// Stop the cleanup ticker to prevent further cleanup operations
	if tm.cleanupTicker != nil {
		tm.cleanupTicker.Stop()
	}

	// Close the timeout channel to stop processing timeout events
	close(tm.timeoutChan)

	// Cancel all active timeouts to ensure proper cleanup
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	for timeoutID, timeoutInfo := range tm.timeouts {
		// Acquire a read lock to access the timeout state
		timeoutInfo.Mutex.RLock()
		state := timeoutInfo.State
		timeoutInfo.Mutex.RUnlock()

		// Cancel the timeout if it is still active
		if state == TimeoutStateActive {
			timeoutInfo.CancelFunc()
		}
	}

	tm.logger.Info("Timeout manager stopped")
}