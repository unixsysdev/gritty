// Package sessions provides functionality for managing sandbox session state persistence.
// It handles saving, loading, and managing session data to disk for recovery and analysis.
package sessions

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
)

// StateManager handles persistent storage of session state data.
// It provides methods for saving, loading, and managing session state on disk,
// ensuring that session information can be recovered after server restarts.
type StateManager struct {
	config      *config.SandboxConfig      // Configuration for sandbox behavior
	logger      *logging.Logger            // Logger for state operations
	metrics     *metrics.MetricsCollector  // Metrics collector for tracking state operations
	statePath   string                     // Path to the directory where session state is stored
	sessions    map[string]*SessionStateData // Map of session ID to session state data
	mutex       sync.RWMutex               // Mutex for thread-safe access to sessions map
	autoSave    bool                       // Flag indicating whether auto-save is enabled
	saveTicker  *time.Ticker               // Ticker for periodic auto-saving of session state
}

// SessionStateData represents the persistent state of a session that is stored on disk.
// This includes all information needed to restore a session after a server restart.
type SessionStateData struct {
	ID            string                 `json:"id"`             // Unique identifier for the session
	Token         string                 `json:"token"`          // Authentication token for the session
	Language      string                 `json:"language"`       // Programming language environment for the session
	ContainerID   string                 `json:"containerId"`    // ID of the associated Docker container
	State         SessionState           `json:"state"`          // Current state of the session
	CreatedAt     time.Time              `json:"createdAt"`      // Timestamp when the session was created
	LastActiveAt  time.Time              `json:"lastActiveAt"`   // Timestamp when the session was last active
	ExpiresAt     time.Time              `json:"expiresAt"`      // Timestamp when the session will expire
	Owner         string                 `json:"owner"`          // Owner/creator of the session
	Metadata      map[string]string      `json:"metadata"`       // Additional metadata associated with the session
	ResourceUsage map[string]interface{} `json:"resourceUsage"`  // Resource usage statistics for the session
	Files         map[string]FileState   `json:"files"`          // Map of file path to file state
	Commands      []CommandState         `json:"commands"`       // List of commands executed in the session
}

// FileState represents the state of a file within a session.
// This information is used to track file changes and restore file state if needed.
type FileState struct {
	Path         string    `json:"path"`          // Path to the file within the container
	Size         int64     `json:"size"`          // Size of the file in bytes
	ModifiedAt   time.Time `json:"modifiedAt"`    // Timestamp when the file was last modified
	Checksum     string    `json:"checksum"`      // Checksum of the file content for integrity verification
	Permissions  string    `json:"permissions"`   // File permissions in octal format (e.g., "0644")
	IsExecutable bool      `json:"isExecutable"` // Flag indicating whether the file is executable
}

// CommandState represents the state of a command executed within a session.
// This information is used to track command execution history and results.
type CommandState struct {
	Command     string        `json:"command"`     // The command that was executed
	Args        []string      `json:"args"`        // Arguments passed to the command
	ExitCode    int           `json:"exitCode"`    // Exit code returned by the command
	Output      string        `json:"output"`      // Standard output from the command
	Error       string        `json:"error"`       // Standard error from the command
	Duration    time.Duration `json:"duration"`    // Duration of the command execution
	ExecutedAt  time.Time     `json:"executedAt"`  // Timestamp when the command was executed
}

// NewStateManager creates a new session state manager with the provided configuration.
// It initializes the state storage directory and loads any existing session states from disk.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for state operations
//   - metrics: Metrics collector for tracking state operations
//   - statePath: Path to the directory where session state is stored
//   - autoSave: Flag indicating whether auto-save should be enabled
//   - autoSaveInterval: Interval for auto-saving session state
//
// Returns:
//   - *StateManager: A new session state manager instance
func NewStateManager(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	statePath string,
	autoSave bool,
	autoSaveInterval time.Duration,
) *StateManager {
	// Create a new state manager instance
	sm := &StateManager{
		config:    cfg,
		logger:    logger,
		metrics:   metrics,
		statePath: statePath,
		sessions:  make(map[string]*SessionStateData),
		autoSave:  autoSave,
	}

	// TODO: Validate the state path to ensure it's secure and accessible
	// This should include checking for proper permissions and path traversal prevention

	// Create the state directory if it doesn't exist
	// The directory is created with permissions 0755 (owner read/write/execute, group/others read/execute)
	if err := os.MkdirAll(statePath, 0755); err != nil {
		logger.Errorf("Failed to create state directory: %v", err)
	}

	// Load any existing session states from disk
	// This allows for recovery of sessions after a server restart
	if err := sm.loadState(); err != nil {
		logger.Warnf("Failed to load state: %v", err)
	} else {
		logger.Infof("Loaded state for %d sessions", len(sm.sessions))
	}

	// Start the auto-save routine if enabled
	// This periodically saves all session states to disk to prevent data loss
	if autoSave {
		sm.startAutoSave(autoSaveInterval)
	}

	logger.Info("Session state manager initialized successfully")
	return sm
}

// SaveSessionState saves the current state of a session to memory and disk.
// This creates a snapshot of the session that can be restored later.
//
// Parameters:
//   - sessionID: The ID of the session to save
//   - session: The session object to save
//
// Returns:
//   - error: Error if the session state save fails
func (sm *StateManager) SaveSessionState(sessionID string, session *Session) error {
	sm.logger.Debugf("Saving state for session: %s", sessionID)

	// Create a new session state data object with the current session information
	stateData := &SessionStateData{
		ID:           session.ID,
		Token:        session.Token,
		Language:     session.Language,
		ContainerID:  session.ContainerID,
		State:        session.State,
		CreatedAt:    session.CreatedAt,
		LastActiveAt: session.LastActiveAt,
		ExpiresAt:    session.ExpiresAt,
		Owner:        session.Owner,
		Metadata:     make(map[string]string),
		Files:        make(map[string]FileState),
		Commands:     make([]CommandState, 0),
	}

	// TODO: Sanitize sensitive information from the session state before saving
	// This should include filtering out tokens, passwords, and other sensitive data

	// Copy metadata from the session to the state data
	// We use a read lock to ensure thread-safe access to the session metadata
	session.Mutex.RLock()
	for k, v := range session.Metadata {
		stateData.Metadata[k] = v
	}
	session.Mutex.RUnlock()

	// Store the session state data in memory
	sm.mutex.Lock()
	sm.sessions[sessionID] = stateData
	sm.mutex.Unlock()

	// Save the session state to disk for persistence
	if err := sm.saveSessionStateToDisk(sessionID); err != nil {
		return fmt.Errorf("failed to save session state to disk: %w", err)
	}

	// Record metrics for session state saving
	sm.metrics.RecordSessionStateSaved(session.Language)

	sm.logger.Debugf("Saved state for session: %s", sessionID)
	return nil
}

// LoadSessionState retrieves the saved state of a session from memory.
// This returns the session state data that was previously saved.
//
// Parameters:
//   - sessionID: The ID of the session to load
//
// Returns:
//   - *SessionStateData: The session state data if found
//   - error: Error if the session state is not found
func (sm *StateManager) LoadSessionState(sessionID string) (*SessionStateData, error) {
	sm.logger.Debugf("Loading state for session: %s", sessionID)

	// Retrieve the session state data from memory
	// We use a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session state not found: %s", sessionID)
	}

	sm.logger.Debugf("Loaded state for session: %s", sessionID)
	return stateData, nil
}

// DeleteSessionState removes the saved state of a session from memory and disk.
// This is typically called when a session is terminated to clean up resources.
//
// Parameters:
//   - sessionID: The ID of the session state to delete
//
// Returns:
//   - error: Error if the session state deletion fails
func (sm *StateManager) DeleteSessionState(sessionID string) error {
	sm.logger.Debugf("Deleting state for session: %s", sessionID)

	// Remove the session state from memory
	sm.mutex.Lock()
	delete(sm.sessions, sessionID)
	sm.mutex.Unlock()

	// Remove the session state file from disk
	stateFilePath := sm.getSessionStateFilePath(sessionID)
	if err := os.Remove(stateFilePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete session state file: %w", err)
	}

	sm.logger.Debugf("Deleted state for session: %s", sessionID)
	return nil
}

// UpdateSessionResourceUsage updates the resource usage statistics for a session.
// This is typically called periodically to track resource consumption.
//
// Parameters:
//   - sessionID: The ID of the session to update
//   - resourceUsage: A map of resource usage metrics
//
// Returns:
//   - error: Error if the resource usage update fails
func (sm *StateManager) UpdateSessionResourceUsage(sessionID string, resourceUsage map[string]interface{}) error {
	sm.logger.Debugf("Updating resource usage for session: %s", sessionID)

	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session state not found: %s", sessionID)
	}

	// TODO: Validate the resource usage data to ensure it contains valid metrics
	// This should include checking for required fields and proper data types

	// Update the resource usage statistics
	sm.mutex.Lock()
	stateData.ResourceUsage = resourceUsage
	sm.mutex.Unlock()

	// Save the updated session state to disk
	if err := sm.saveSessionStateToDisk(sessionID); err != nil {
		return fmt.Errorf("failed to save session state to disk: %w", err)
	}

	sm.logger.Debugf("Updated resource usage for session: %s", sessionID)
	return nil
}

// AddSessionFile adds a file to the session state, tracking its metadata.
// This is used to maintain a record of files created or modified within a session.
//
// Parameters:
//   - sessionID: The ID of the session to add the file to
//   - path: Path to the file within the container
//   - size: Size of the file in bytes
//   - modifiedAt: Timestamp when the file was last modified
//   - checksum: Checksum of the file content for integrity verification
//   - permissions: File permissions in octal format
//   - isExecutable: Flag indicating whether the file is executable
//
// Returns:
//   - error: Error if the file addition fails
func (sm *StateManager) AddSessionFile(sessionID, path string, size int64, modifiedAt time.Time, checksum, permissions string, isExecutable bool) error {
	sm.logger.Debugf("Adding file to session: %s, path: %s", sessionID, path)

	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session state not found: %s", sessionID)
	}

	// TODO: Validate the file path to prevent path traversal attacks
	// This should include checking for absolute paths and parent directory references

	// Create a new file state object with the provided file information
	fileState := FileState{
		Path:         path,
		Size:         size,
		ModifiedAt:   modifiedAt,
		Checksum:     checksum,
		Permissions:  permissions,
		IsExecutable: isExecutable,
	}

	// Add the file state to the session state
	sm.mutex.Lock()
	stateData.Files[path] = fileState
	sm.mutex.Unlock()

	// Save the updated session state to disk
	if err := sm.saveSessionStateToDisk(sessionID); err != nil {
		return fmt.Errorf("failed to save session state to disk: %w", err)
	}

	sm.logger.Debugf("Added file to session: %s, path: %s", sessionID, path)
	return nil
}

// UpdateSessionFile updates the metadata of an existing file in the session state.
// This is used when a file is modified to track its new state.
//
// Parameters:
//   - sessionID: The ID of the session containing the file
//   - path: Path to the file within the container
//   - size: New size of the file in bytes
//   - modifiedAt: New timestamp when the file was last modified
//   - checksum: New checksum of the file content
//   - permissions: New file permissions in octal format
//   - isExecutable: New flag indicating whether the file is executable
//
// Returns:
//   - error: Error if the file update fails
func (sm *StateManager) UpdateSessionFile(sessionID, path string, size int64, modifiedAt time.Time, checksum, permissions string, isExecutable bool) error {
	sm.logger.Debugf("Updating file in session: %s, path: %s", sessionID, path)

	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session state not found: %s", sessionID)
	}

	// Check if the file already exists in the session state
	sm.mutex.RLock()
	_, exists = stateData.Files[path]
	sm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("file not found in session: %s, path: %s", sessionID, path)
	}

	// Create an updated file state object with the new file information
	fileState := FileState{
		Path:         path,
		Size:         size,
		ModifiedAt:   modifiedAt,
		Checksum:     checksum,
		Permissions:  permissions,
		IsExecutable: isExecutable,
	}

	// Update the file state in the session state
	sm.mutex.Lock()
	stateData.Files[path] = fileState
	sm.mutex.Unlock()

	// Save the updated session state to disk
	if err := sm.saveSessionStateToDisk(sessionID); err != nil {
		return fmt.Errorf("failed to save session state to disk: %w", err)
	}

	sm.logger.Debugf("Updated file in session: %s, path: %s", sessionID, path)
	return nil
}

// DeleteSessionFile removes a file from the session state.
// This is typically called when a file is deleted within a session.
//
// Parameters:
//   - sessionID: The ID of the session containing the file
//   - path: Path to the file within the container
//
// Returns:
//   - error: Error if the file deletion fails
func (sm *StateManager) DeleteSessionFile(sessionID, path string) error {
	sm.logger.Debugf("Deleting file from session: %s, path: %s", sessionID, path)

	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session state not found: %s", sessionID)
	}

	// Check if the file exists in the session state
	sm.mutex.RLock()
	_, exists = stateData.Files[path]
	sm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("file not found in session: %s, path: %s", sessionID, path)
	}

	// Delete the file from the session state
	sm.mutex.Lock()
	delete(stateData.Files, path)
	sm.mutex.Unlock()

	// Save the updated session state to disk
	if err := sm.saveSessionStateToDisk(sessionID); err != nil {
		return fmt.Errorf("failed to save session state to disk: %w", err)
	}

	sm.logger.Debugf("Deleted file from session: %s, path: %s", sessionID, path)
	return nil
}

// AddSessionCommand adds a command execution record to the session state.
// This is used to maintain a history of commands executed within a session.
//
// Parameters:
//   - sessionID: The ID of the session to add the command to
//   - command: The command that was executed
//   - args: Arguments passed to the command
//   - exitCode: Exit code returned by the command
//   - output: Standard output from the command
//   - error: Standard error from the command
//   - duration: Duration of the command execution
//   - executedAt: Timestamp when the command was executed
//
// Returns:
//   - error: Error if the command addition fails
func (sm *StateManager) AddSessionCommand(sessionID, command string, args []string, exitCode int, output, error string, duration time.Duration, executedAt time.Time) error {
	sm.logger.Debugf("Adding command to session: %s, command: %s", sessionID, command)

	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session state not found: %s", sessionID)
	}

	// TODO: Sanitize sensitive information from the command output and error
	// This should include filtering out passwords, tokens, and other sensitive data

	// Create a new command state object with the command execution information
	commandState := CommandState{
		Command:    command,
		Args:       args,
		ExitCode:   exitCode,
		Output:     output,
		Error:      error,
		Duration:   duration,
		ExecutedAt: executedAt,
	}

	// Add the command state to the session state
	sm.mutex.Lock()
	stateData.Commands = append(stateData.Commands, commandState)
	sm.mutex.Unlock()

	// Save the updated session state to disk
	if err := sm.saveSessionStateToDisk(sessionID); err != nil {
		return fmt.Errorf("failed to save session state to disk: %w", err)
	}

	sm.logger.Debugf("Added command to session: %s, command: %s", sessionID, command)
	return nil
}

// GetSessionFiles retrieves all files tracked in the session state.
// This returns a copy of the file states to avoid concurrent modification issues.
//
// Parameters:
//   - sessionID: The ID of the session to get files for
//
// Returns:
//   - map[string]FileState: A map of file path to file state
//   - error: Error if the file retrieval fails
func (sm *StateManager) GetSessionFiles(sessionID string) (map[string]FileState, error) {
	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session state not found: %s", sessionID)
	}

	// Create a copy of the file states to avoid concurrent modification issues
	sm.mutex.RLock()
	files := make(map[string]FileState)
	for k, v := range stateData.Files {
		files[k] = v
	}
	sm.mutex.RUnlock()

	return files, nil
}

// GetSessionCommands retrieves all command execution records from the session state.
// This returns a copy of the command states to avoid concurrent modification issues.
//
// Parameters:
//   - sessionID: The ID of the session to get commands for
//
// Returns:
//   - []CommandState: A slice of command state objects
//   - error: Error if the command retrieval fails
func (sm *StateManager) GetSessionCommands(sessionID string) ([]CommandState, error) {
	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session state not found: %s", sessionID)
	}

	// Create a copy of the command states to avoid concurrent modification issues
	sm.mutex.RLock()
	commands := make([]CommandState, len(stateData.Commands))
	copy(commands, stateData.Commands)
	sm.mutex.RUnlock()

	return commands, nil
}

// GetSessionResourceUsage retrieves the resource usage statistics for a session.
// This returns a copy of the resource usage data to avoid concurrent modification issues.
//
// Parameters:
//   - sessionID: The ID of the session to get resource usage for
//
// Returns:
//   - map[string]interface{}: A map of resource usage metrics
//   - error: Error if the resource usage retrieval fails
func (sm *StateManager) GetSessionResourceUsage(sessionID string) (map[string]interface{}, error) {
	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session state not found: %s", sessionID)
	}

	// Create a copy of the resource usage data to avoid concurrent modification issues
	sm.mutex.RLock()
	resourceUsage := make(map[string]interface{})
	for k, v := range stateData.ResourceUsage {
		resourceUsage[k] = v
	}
	sm.mutex.RUnlock()

	return resourceUsage, nil
}

// IsSessionStateExists checks if a session state with the given ID exists.
// This is useful for quick existence checks without retrieving the full state.
//
// Parameters:
//   - sessionID: The ID of the session state to check
//
// Returns:
//   - bool: True if the session state exists, false otherwise
func (sm *StateManager) IsSessionStateExists(sessionID string) bool {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Check if the session state exists in the sessions map
	_, exists := sm.sessions[sessionID]
	return exists
}

// GetAllSessionStates returns a copy of all session states.
// This provides a snapshot of current session states for monitoring and management.
//
// Returns:
//   - map[string]*SessionStateData: A map of session ID to session state data
func (sm *StateManager) GetAllSessionStates() map[string]*SessionStateData {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Create a copy of the session states to avoid concurrent modification issues
	states := make(map[string]*SessionStateData)
	for k, v := range sm.sessions {
		states[k] = v
	}

	return states
}

// GetSessionStateCount returns the total number of session states.
// This provides a quick way to check current system load.
//
// Returns:
//   - int: The total number of session states
func (sm *StateManager) GetSessionStateCount() int {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Return the length of the sessions map
	return len(sm.sessions)
}

// loadState loads all session states from disk into memory.
// This is typically called during initialization to restore session states from a previous run.
//
// Returns:
//   - error: Error if the state loading fails
func (sm *StateManager) loadState() error {
	// Read all files in the state directory
	entries, err := os.ReadDir(sm.statePath)
	if err != nil {
		return fmt.Errorf("failed to read state directory: %w", err)
	}

	// Load each session state from disk
	for _, entry := range entries {
		// Skip directories and non-JSON files
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			// Extract the session ID from the filename
			sessionID := strings.TrimSuffix(entry.Name(), ".json")
			// Load the session state from disk
			if err := sm.loadSessionStateFromDisk(sessionID); err != nil {
				sm.logger.Warnf("Failed to load session state from disk: %v", err)
			}
		}
	}

	return nil
}

// loadSessionStateFromDisk loads a specific session state from disk into memory.
// This is used to restore a single session state from a JSON file.
//
// Parameters:
//   - sessionID: The ID of the session state to load
//
// Returns:
//   - error: Error if the session state loading fails
func (sm *StateManager) loadSessionStateFromDisk(sessionID string) error {
	// Get the file path for the session state
	stateFilePath := sm.getSessionStateFilePath(sessionID)

	// Read the state file from disk
	data, err := os.ReadFile(stateFilePath)
	if err != nil {
		return fmt.Errorf("failed to read state file: %w", err)
	}

	// Parse the JSON data into a session state data object
	var stateData SessionStateData
	if err := json.Unmarshal(data, &stateData); err != nil {
		return fmt.Errorf("failed to parse state data: %w", err)
	}

	// Store the session state data in memory
	sm.mutex.Lock()
	sm.sessions[sessionID] = &stateData
	sm.mutex.Unlock()

	return nil
}

// saveSessionStateToDisk saves a specific session state from memory to disk.
// This is used to persist session state data to a JSON file.
//
// Parameters:
//   - sessionID: The ID of the session state to save
//
// Returns:
//   - error: Error if the session state saving fails
func (sm *StateManager) saveSessionStateToDisk(sessionID string) error {
	// Retrieve the session state data from memory
	sm.mutex.RLock()
	stateData, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("session state not found: %s", sessionID)
	}

	// Marshal the session state data into JSON with indentation for readability
	data, err := json.MarshalIndent(stateData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state data: %w", err)
	}

	// Write the JSON data to the state file
	// The file is created with permissions 0644 (owner read/write, group/others read)
	stateFilePath := sm.getSessionStateFilePath(sessionID)
	if err := os.WriteFile(stateFilePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}

// getSessionStateFilePath constructs the file path for a session state file.
// This combines the state directory path with the session ID and .json extension.
//
// Parameters:
//   - sessionID: The ID of the session
//
// Returns:
//   - string: The file path for the session state
func (sm *StateManager) getSessionStateFilePath(sessionID string) string {
	return filepath.Join(sm.statePath, sessionID+".json")
}

// startAutoSave starts a background goroutine that periodically saves all session states to disk.
// This helps prevent data loss in case of unexpected shutdowns.
//
// Parameters:
//   - interval: The interval at which to auto-save session states
func (sm *StateManager) startAutoSave(interval time.Duration) {
	// Create a ticker that triggers auto-save at the specified interval
	sm.saveTicker = time.NewTicker(interval)

	// Start a goroutine to handle auto-save when the ticker fires
	go func() {
		for range sm.saveTicker.C {
			sm.saveAllState()
		}
	}()
}

// saveAllState saves all session states to disk.
// This is typically called by the auto-save routine or during shutdown.
func (sm *StateManager) saveAllState() {
	sm.logger.Debugf("Auto-saving all session states")

	// Get a snapshot of all current session states
	sm.mutex.RLock()
	sessions := make(map[string]*SessionStateData)
	for k, v := range sm.sessions {
		sessions[k] = v
	}
	sm.mutex.RUnlock()

	// Save each session state to disk
	for sessionID := range sessions {
		if err := sm.saveSessionStateToDisk(sessionID); err != nil {
			sm.logger.Warnf("Failed to auto-save session state %s: %v", sessionID, err)
		}
	}
}

// Stop stops the session state manager and cleans up all resources.
// This should be called when the application is shutting down.
func (sm *StateManager) Stop() {
	// Stop the auto-save ticker to prevent further save attempts
	if sm.saveTicker != nil {
		sm.saveTicker.Stop()
	}

	// Save all session states to disk one final time
	sm.saveAllState()

	sm.logger.Info("Session state manager stopped")
}