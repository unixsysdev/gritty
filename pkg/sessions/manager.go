// Package sessions manages sandbox sessions for the MCP Docker Sandbox Server.
// It provides functionality for creating, managing, and terminating sessions,
// as well as tracking session state and metadata.
package sessions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/languages"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/mcp"
	"github.com/go-sandbox-mcp/pkg/metrics"
)

// SessionState represents the state of a session in its lifecycle.
// Sessions progress through these states as they are created, activated, used, and eventually terminated.
type SessionState string

const (
	// SessionStateCreated indicates a session has been created but not yet activated.
	SessionStateCreated SessionState = "created"
	// SessionStateActive indicates a session is currently active and ready for use.
	SessionStateActive SessionState = "active"
	// SessionStateInactive indicates a session has been temporarily deactivated.
	SessionStateInactive SessionState = "inactive"
	// SessionStateExpired indicates a session has passed its expiration time.
	SessionStateExpired SessionState = "expired"
	// SessionStateTerminated indicates a session has been terminated and cleaned up.
	SessionStateTerminated SessionState = "terminated"
)

// Session represents a sandbox session with its associated metadata and state.
// Each session is tied to a specific Docker container and language environment.
type Session struct {
	ID             string                // Unique identifier for the session
	Token          string                // Authentication token for the session
	Language       string                // Programming language environment for the session
	ContainerID    string                // ID of the associated Docker container
	State          SessionState          // Current state of the session
	CreatedAt      time.Time             // Timestamp when the session was created
	LastActiveAt   time.Time             // Timestamp when the session was last active
	ExpiresAt      time.Time             // Timestamp when the session will expire
	Owner          string                // Owner/creator of the session
	Metadata       map[string]string     // Additional metadata associated with the session
	ResourceLimits *docker.ResourceLimit // Resource limits applied to the session
	Mutex          sync.RWMutex          // Mutex for thread-safe access to session data
}

// SessionManager manages sandbox sessions throughout their lifecycle.
// It provides methods for creating, finding, updating, and terminating sessions,
// as well as automatic cleanup of expired sessions.
type SessionManager struct {
	config        *config.SandboxConfig         // Configuration for sandbox behavior
	logger        *logging.Logger              // Logger for session operations
	metrics       *metrics.MetricsCollector    // Metrics collector for tracking session statistics
	langOps       *languages.LanguageOperations // Language operations for container management
	sessions      map[string]*Session          // Map of session ID to session object
	mutex         sync.RWMutex                 // Mutex for thread-safe access to sessions map
	cleanupTicker *time.Ticker                 // Ticker for periodic cleanup of expired sessions
}

// NewSessionManager creates a new session manager with the provided dependencies.
// It initializes the session store and starts the background cleanup routine.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for session operations
//   - metrics: Metrics collector for tracking session statistics
//   - langOps: Language operations for container management
//
// Returns:
//   - *SessionManager: A new session manager instance
func NewSessionManager(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	langOps *languages.LanguageOperations,
) *SessionManager {
	// Create a new session manager instance
	sm := &SessionManager{
		config:   cfg,
		logger:   logger,
		metrics:  metrics,
		langOps:  langOps,
		sessions: make(map[string]*Session),
	}

	// TODO: Initialize the session manager with default configuration settings
	// This should include setting up default session timeouts and resource limits

	// Start the background cleanup routine for expired sessions
	sm.startCleanupRoutine()

	// Log successful initialization
	logger.Info("Session manager initialized successfully")
	return sm
}

// CreateSession creates a new sandbox session for the specified language.
// It generates a unique session ID and token, creates a Docker container,
// and initializes the session with appropriate metadata and resource limits.
//
// Parameters:
//   - ctx: Context for the operation
//   - language: Programming language environment for the session
//   - owner: Owner/creator of the session
//   - options: Container options for the session (can be nil for defaults)
//   - ttl: Time-to-live for the session
//
// Returns:
//   - *Session: The newly created session
//   - error: Error if session creation fails
func (sm *SessionManager) CreateSession(ctx context.Context, language, owner string, options *languages.ContainerOptions, ttl time.Duration) (*Session, error) {
	sm.logger.Debugf("Creating session for language: %s", language)

	// Check if the requested language is enabled and supported
	if !sm.langOps.IsLanguageEnabled(language) {
		return nil, fmt.Errorf("language is not enabled: %s", language)
	}

	// Generate a unique session ID for tracking
	sessionID, err := sm.generateSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}

	// Generate a secure authentication token for the session
	token, err := sm.generateSessionToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session token: %w", err)
	}

	// Prepare container options with a unique name based on session ID
	if options == nil {
		options = &languages.ContainerOptions{
			Name:       fmt.Sprintf("sandbox-%s", sessionID),
			AutoRemove: false,
		}
	} else {
		options.Name = fmt.Sprintf("sandbox-%s", sessionID)
	}

	// TODO: Validate the container options to ensure they meet security requirements
	// This should include checking for potentially dangerous options

	// Create a Docker container for the session using the language operations
	container, err := sm.langOps.CreateContainer(ctx, language, options)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	// Get the resource limits for the specified language
	resourceLimits, err := sm.langOps.GetLanguageResourceLimits(language)
	if err != nil {
		sm.logger.Warnf("Failed to get language resource limits: %v", err)
	}

	// Convert language-specific resource limits to Docker resource limits
	dockerResourceLimits := &docker.ResourceLimit{
		CPUShares:      resourceLimits.CPUShares,
		Memory:         resourceLimits.Memory,
		MemorySwap:     resourceLimits.MemorySwap,
		CPUQuota:       resourceLimits.CPUQuota,
		CPUPeriod:      resourceLimits.CPUPeriod,
		BlkioWeight:    resourceLimits.BlkioWeight,
		PIDsLimit:      resourceLimits.PIDsLimit,
	}

	// Calculate the expiration time based on the provided TTL
	expiresAt := time.Now().Add(ttl)

	// Create a new session object with all the necessary information
	session := &Session{
		ID:             sessionID,
		Token:          token,
		Language:       language,
		ContainerID:    container.ID,
		State:          SessionStateCreated,
		CreatedAt:      time.Now(),
		LastActiveAt:   time.Now(),
		ExpiresAt:      expiresAt,
		Owner:          owner,
		Metadata:       make(map[string]string),
		ResourceLimits: dockerResourceLimits,
	}

	// Set default metadata for the session
	session.Metadata["created.by"] = owner
	session.Metadata["created.at"] = time.Now().Format(time.RFC3339)
	session.Metadata["language"] = language

	// Store the session in the session map
	sm.mutex.Lock()
	sm.sessions[sessionID] = session
	sm.mutex.Unlock()

	// Record metrics for session creation
	sm.metrics.RecordSessionCreated(language)

	sm.logger.Infof("Created session %s for language %s", sessionID, language)
	return session, nil
}

// GetSession retrieves a session by its unique ID.
// It returns the session object if found, or an error if the session doesn't exist.
//
// Parameters:
//   - sessionID: The unique identifier of the session to retrieve
//
// Returns:
//   - *Session: The session object if found
//   - error: Error if the session is not found
func (sm *SessionManager) GetSession(sessionID string) (*Session, error) {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Look up the session in the sessions map
	session, exists := sm.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}

	// Return the found session
	return session, nil
}

// GetSessionByToken retrieves a session by its authentication token.
// This is used for authentication and authorization of API requests.
//
// Parameters:
//   - token: The authentication token of the session to retrieve
//
// Returns:
//   - *Session: The session object if found
//   - error: Error if no session with the given token is found
func (sm *SessionManager) GetSessionByToken(token string) (*Session, error) {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Iterate through all sessions to find one with the matching token
	for _, session := range sm.sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		session.Mutex.RLock()
		if session.Token == token {
			session.Mutex.RUnlock()
			return session, nil
		}
		session.Mutex.RUnlock()
	}

	// Return an error if no session with the given token is found
	return nil, fmt.Errorf("session not found for token: %s", token)
}

// GetSessionByContainer retrieves a session by its associated Docker container ID.
// This is useful for mapping Docker events back to their corresponding sessions.
//
// Parameters:
//   - containerID: The ID of the Docker container associated with the session
//
// Returns:
//   - *Session: The session object if found
//   - error: Error if no session with the given container ID is found
func (sm *SessionManager) GetSessionByContainer(containerID string) (*Session, error) {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Iterate through all sessions to find one with the matching container ID
	for _, session := range sm.sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		session.Mutex.RLock()
		if session.ContainerID == containerID {
			session.Mutex.RUnlock()
			return session, nil
		}
		session.Mutex.RUnlock()
	}

	// Return an error if no session with the given container ID is found
	return nil, fmt.Errorf("session not found for container: %s", containerID)
}

// ActivateSession marks a session as active, indicating it's ready for use.
// This updates the session state and records the activation time.
//
// Parameters:
//   - sessionID: The ID of the session to activate
//
// Returns:
//   - error: Error if the session activation fails
func (sm *SessionManager) ActivateSession(sessionID string) error {
	sm.logger.Debugf("Activating session: %s", sessionID)

	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Update the session state to active and record the last active time
	session.Mutex.Lock()
	session.State = SessionStateActive
	session.LastActiveAt = time.Now()
	session.Mutex.Unlock()

	// TODO: Validate that the associated container is running and ready
	// This should include checking the container status and health

	// Record metrics for session activation
	sm.metrics.RecordSessionActivated(session.Language)

	sm.logger.Infof("Activated session: %s", sessionID)
	return nil
}

// DeactivateSession marks a session as inactive, temporarily disabling its use.
// This updates the session state and records the deactivation time.
//
// Parameters:
//   - sessionID: The ID of the session to deactivate
//
// Returns:
//   - error: Error if the session deactivation fails
func (sm *SessionManager) DeactivateSession(sessionID string) error {
	sm.logger.Debugf("Deactivating session: %s", sessionID)

	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Update the session state to inactive and record the last active time
	session.Mutex.Lock()
	session.State = SessionStateInactive
	session.LastActiveAt = time.Now()
	session.Mutex.Unlock()

	// TODO: Optionally pause or stop the associated container to save resources
	// This should be configurable based on the deactivation policy

	sm.logger.Infof("Deactivated session: %s", sessionID)
	return nil
}

// ExtendSession extends the lifetime of a session by updating its expiration time.
// This is useful for keeping active sessions alive beyond their original TTL.
//
// Parameters:
//   - sessionID: The ID of the session to extend
//   - ttl: The additional time to extend the session's lifetime
//
// Returns:
//   - error: Error if the session extension fails
func (sm *SessionManager) ExtendSession(sessionID string, ttl time.Duration) error {
	sm.logger.Debugf("Extending session: %s", sessionID)

	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// TODO: Validate the extension request against session policies
	// This should include checking maximum extension limits and authorization

	// Update the expiration time by adding the TTL to the current time
	session.Mutex.Lock()
	session.ExpiresAt = time.Now().Add(ttl)
	session.Mutex.Unlock()

	sm.logger.Infof("Extended session: %s", sessionID)
	return nil
}

// TerminateSession terminates a session and cleans up its associated resources.
// This removes the Docker container and marks the session as terminated.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: The ID of the session to terminate
//
// Returns:
//   - error: Error if the session termination fails
func (sm *SessionManager) TerminateSession(ctx context.Context, sessionID string) error {
	sm.logger.Debugf("Terminating session: %s", sessionID)

	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Remove the associated Docker container
	// The force flag is set to true to ensure removal even if the container is running
	if err := sm.langOps.RemoveContainer(ctx, session.ContainerID, true); err != nil {
		sm.logger.Warnf("Failed to remove container: %v", err)
	}

	// Update the session state to terminated
	session.Mutex.Lock()
	session.State = SessionStateTerminated
	session.Mutex.Unlock()

	// Remove the session from the sessions map
	sm.mutex.Lock()
	delete(sm.sessions, sessionID)
	sm.mutex.Unlock()

	// Record metrics for session termination
	sm.metrics.RecordSessionTerminated(session.Language)

	sm.logger.Infof("Terminated session: %s", sessionID)
	return nil
}

// ListSessions returns a copy of all active sessions.
// This provides a snapshot of current sessions for monitoring and management.
//
// Returns:
//   - map[string]*Session: A map of session ID to session object
func (sm *SessionManager) ListSessions() map[string]*Session {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Create a copy of the sessions map to avoid concurrent modification issues
	sessions := make(map[string]*Session)
	for k, v := range sm.sessions {
		sessions[k] = v
	}

	return sessions
}

// ListSessionsByState returns all sessions in a specific state.
// This is useful for filtering sessions by their lifecycle stage.
//
// Parameters:
//   - state: The state to filter sessions by
//
// Returns:
//   - map[string]*Session: A map of session ID to session object for sessions in the specified state
func (sm *SessionManager) ListSessionsByState(state SessionState) map[string]*Session {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Create a map to store sessions matching the specified state
	sessions := make(map[string]*Session)
	for k, v := range sm.sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		v.Mutex.RLock()
		if v.State == state {
			sessions[k] = v
		}
		v.Mutex.RUnlock()
	}

	return sessions
}

// ListSessionsByLanguage returns all sessions for a specific language environment.
// This is useful for tracking usage of different programming languages.
//
// Parameters:
//   - language: The programming language to filter sessions by
//
// Returns:
//   - map[string]*Session: A map of session ID to session object for sessions using the specified language
func (sm *SessionManager) ListSessionsByLanguage(language string) map[string]*Session {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Create a map to store sessions matching the specified language
	sessions := make(map[string]*Session)
	for k, v := range sm.sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		v.Mutex.RLock()
		if v.Language == language {
			sessions[k] = v
		}
		v.Mutex.RUnlock()
	}

	return sessions
}

// ListSessionsByOwner returns all sessions owned by a specific user or entity.
// This is useful for tracking resource usage per user.
//
// Parameters:
//   - owner: The owner to filter sessions by
//
// Returns:
//   - map[string]*Session: A map of session ID to session object for sessions owned by the specified owner
func (sm *SessionManager) ListSessionsByOwner(owner string) map[string]*Session {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Create a map to store sessions matching the specified owner
	sessions := make(map[string]*Session)
	for k, v := range sm.sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		v.Mutex.RLock()
		if v.Owner == owner {
			sessions[k] = v
		}
		v.Mutex.RUnlock()
	}

	return sessions
}

// GetSessionCount returns the total number of active sessions.
// This provides a quick way to check current system load.
//
// Returns:
//   - int: The total number of sessions
func (sm *SessionManager) GetSessionCount() int {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Return the length of the sessions map
	return len(sm.sessions)
}

// GetSessionCountByState returns the number of sessions in a specific state.
// This is useful for monitoring the distribution of session states.
//
// Parameters:
//   - state: The state to count sessions by
//
// Returns:
//   - int: The number of sessions in the specified state
func (sm *SessionManager) GetSessionCountByState(state SessionState) int {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Count sessions matching the specified state
	count := 0
	for _, session := range sm.sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		session.Mutex.RLock()
		if session.State == state {
			count++
		}
		session.Mutex.RUnlock()
	}

	return count
}

// GetSessionCountByLanguage returns the number of sessions for a specific language.
// This is useful for tracking usage patterns of different programming languages.
//
// Parameters:
//   - language: The language to count sessions by
//
// Returns:
//   - int: The number of sessions for the specified language
func (sm *SessionManager) GetSessionCountByLanguage(language string) int {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Count sessions matching the specified language
	count := 0
	for _, session := range sm.sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		session.Mutex.RLock()
		if session.Language == language {
			count++
		}
		session.Mutex.RUnlock()
	}

	return count
}

// GetSessionCountByOwner returns the number of sessions owned by a specific user or entity.
// This is useful for tracking resource usage per user.
//
// Parameters:
//   - owner: The owner to count sessions by
//
// Returns:
//   - int: The number of sessions owned by the specified owner
func (sm *SessionManager) GetSessionCountByOwner(owner string) int {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Count sessions matching the specified owner
	count := 0
	for _, session := range sm.sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		session.Mutex.RLock()
		if session.Owner == owner {
			count++
		}
		session.Mutex.RUnlock()
	}

	return count
}

// UpdateSessionMetadata updates the metadata of a session with the provided key-value pairs.
// This is useful for storing additional information about sessions.
//
// Parameters:
//   - sessionID: The ID of the session to update
//   - metadata: A map of key-value pairs to update in the session metadata
//
// Returns:
//   - error: Error if the metadata update fails
func (sm *SessionManager) UpdateSessionMetadata(sessionID string, metadata map[string]string) error {
	sm.logger.Debugf("Updating metadata for session: %s", sessionID)

	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// TODO: Validate the metadata to ensure it doesn't contain sensitive information
	// This should include filtering out keys that could expose system details

	// Update the session metadata with the provided key-value pairs
	session.Mutex.Lock()
	for k, v := range metadata {
		session.Metadata[k] = v
	}
	session.Mutex.Unlock()

	sm.logger.Debugf("Updated metadata for session: %s", sessionID)
	return nil
}

// GetSessionMetadata retrieves the metadata of a session.
// This returns a copy of the metadata to avoid concurrent modification issues.
//
// Parameters:
//   - sessionID: The ID of the session to get metadata for
//
// Returns:
//   - map[string]string: A copy of the session metadata
//   - error: Error if the metadata retrieval fails
func (sm *SessionManager) GetSessionMetadata(sessionID string) (map[string]string, error) {
	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Acquire a read lock on the session to ensure thread-safe access to its data
	session.Mutex.RLock()
	defer session.Mutex.RUnlock()

	// Create a copy of the metadata to avoid concurrent modification issues
	metadata := make(map[string]string)
	for k, v := range session.Metadata {
		metadata[k] = v
	}

	return metadata, nil
}

// SetSessionMetadata sets a specific metadata key-value pair for a session.
// This is useful for updating individual metadata fields.
//
// Parameters:
//   - sessionID: The ID of the session to update
//   - key: The metadata key to set
//   - value: The value to set for the key
//
// Returns:
//   - error: Error if the metadata setting fails
func (sm *SessionManager) SetSessionMetadata(sessionID, key, value string) error {
	sm.logger.Debugf("Setting metadata for session: %s, key: %s", sessionID, key)

	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// TODO: Validate the key and value to ensure they don't contain sensitive information
	// This should include checking for reserved keys and sanitizing values

	// Set the metadata key-value pair
	session.Mutex.Lock()
	session.Metadata[key] = value
	session.Mutex.Unlock()

	sm.logger.Debugf("Set metadata for session: %s, key: %s", sessionID, key)
	return nil
}

// DeleteSessionMetadata deletes a specific metadata key from a session.
// This is useful for removing metadata that is no longer needed.
//
// Parameters:
//   - sessionID: The ID of the session to update
//   - key: The metadata key to delete
//
// Returns:
//   - error: Error if the metadata deletion fails
func (sm *SessionManager) DeleteSessionMetadata(sessionID, key string) error {
	sm.logger.Debugf("Deleting metadata for session: %s, key: %s", sessionID, key)

	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// TODO: Validate that the key can be safely deleted
	// This should include checking for protected keys that should not be removed

	// Delete the metadata key
	session.Mutex.Lock()
	delete(session.Metadata, key)
	session.Mutex.Unlock()

	sm.logger.Debugf("Deleted metadata for session: %s, key: %s", sessionID, key)
	return nil
}

// IsSessionExists checks if a session with the given ID exists.
// This is useful for quick existence checks without retrieving the full session.
//
// Parameters:
//   - sessionID: The ID of the session to check
//
// Returns:
//   - bool: True if the session exists, false otherwise
func (sm *SessionManager) IsSessionExists(sessionID string) bool {
	// Acquire a read lock to ensure thread-safe access to the sessions map
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// Check if the session exists in the sessions map
	_, exists := sm.sessions[sessionID]
	return exists
}

// IsSessionActive checks if a session is in the active state.
// This is useful for determining if a session is ready for use.
//
// Parameters:
//   - sessionID: The ID of the session to check
//
// Returns:
//   - bool: True if the session is active, false otherwise
func (sm *SessionManager) IsSessionActive(sessionID string) bool {
	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return false
	}

	// Acquire a read lock on the session to ensure thread-safe access to its data
	session.Mutex.RLock()
	defer session.Mutex.RUnlock()

	// Check if the session is in the active state
	return session.State == SessionStateActive
}

// IsSessionExpired checks if a session has expired based on its expiration time.
// This is useful for determining if a session should be terminated.
//
// Parameters:
//   - sessionID: The ID of the session to check
//
// Returns:
//   - bool: True if the session has expired, false otherwise
func (sm *SessionManager) IsSessionExpired(sessionID string) bool {
	// Retrieve the session by its ID
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return false
	}

	// Acquire a read lock on the session to ensure thread-safe access to its data
	session.Mutex.RLock()
	defer session.Mutex.RUnlock()

	// Check if the current time is after the session's expiration time
	return time.Now().After(session.ExpiresAt)
}

// startCleanupRoutine starts a background goroutine that periodically cleans up expired sessions.
// This runs automatically to prevent resource leaks from expired sessions.
func (sm *SessionManager) startCleanupRoutine() {
	// Create a ticker that triggers cleanup every minute
	// TODO: Make the cleanup interval configurable through the configuration
	sm.cleanupTicker = time.NewTicker(1 * time.Minute)

	// Start a goroutine to handle cleanup when the ticker fires
	go func() {
		for range sm.cleanupTicker.C {
			sm.cleanupExpiredSessions()
		}
	}()
}

// cleanupExpiredSessions checks all sessions and terminates those that have expired.
// This runs periodically to ensure resources are properly freed.
func (sm *SessionManager) cleanupExpiredSessions() {
	sm.logger.Debugf("Cleaning up expired sessions")

	// Get a snapshot of all current sessions
	sessions := sm.ListSessions()
	now := time.Now()
	cleaned := 0

	// Check each session for expiration
	for sessionID, session := range sessions {
		// Acquire a read lock on the session to ensure thread-safe access to its data
		session.Mutex.RLock()
		if now.After(session.ExpiresAt) {
			session.Mutex.RUnlock()
			// Terminate the expired session
			// We use context.Background() here since this is a background operation
			if err := sm.TerminateSession(context.Background(), sessionID); err != nil {
				sm.logger.Warnf("Failed to terminate expired session %s: %v", sessionID, err)
			} else {
				cleaned++
			}
		} else {
			session.Mutex.RUnlock()
		}
	}

	// Log the number of cleaned sessions if any were found
	if cleaned > 0 {
		sm.logger.Infof("Cleaned up %d expired sessions", cleaned)
	}
}

// generateSessionID generates a unique session ID using cryptographically secure random bytes.
// This ensures that session IDs are unpredictable and unique across sessions.
//
// Returns:
//   - string: A unique session ID encoded as a hexadecimal string
//   - error: Error if the random number generation fails
func (sm *SessionManager) generateSessionID() (string, error) {
	// Create a byte slice to hold random data
	bytes := make([]byte, 16)
	// Fill the byte slice with cryptographically secure random data
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// Encode the random bytes as a hexadecimal string
	return hex.EncodeToString(bytes), nil
}

// generateSessionToken generates a unique session token using cryptographically secure random bytes.
// This token is used for authentication and authorization of API requests.
//
// Returns:
//   - string: A unique session token encoded as a hexadecimal string
//   - error: Error if the random number generation fails
func (sm *SessionManager) generateSessionToken() (string, error) {
	// Create a byte slice to hold random data
	// We use 32 bytes for tokens to provide additional entropy compared to session IDs
	bytes := make([]byte, 32)
	// Fill the byte slice with cryptographically secure random data
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// Encode the random bytes as a hexadecimal string
	return hex.EncodeToString(bytes), nil
}

// Stop stops the session manager and cleans up all resources.
// This should be called when the application is shutting down.
func (sm *SessionManager) Stop() {
	// Stop the cleanup ticker to prevent further cleanup attempts
	if sm.cleanupTicker != nil {
		sm.cleanupTicker.Stop()
	}

	// Terminate all active sessions to free up resources
	sessions := sm.ListSessions()
	for sessionID := range sessions {
		if err := sm.TerminateSession(context.Background(), sessionID); err != nil {
			sm.logger.Warnf("Failed to terminate session %s: %v", sessionID, err)
		}
	}

	sm.logger.Info("Session manager stopped")
}

// GetSessionStats returns statistics about current sessions.
// This provides aggregated data for monitoring and reporting purposes.
//
// Returns:
//   - map[string]interface{}: A map containing session statistics
func (sm *SessionManager) GetSessionStats() map[string]interface{} {
	// Create a map to hold the statistics
	stats := make(map[string]interface{})
	
	// Get the total number of sessions
	stats["total"] = sm.GetSessionCount()
	
	// Get the count of sessions in each state
	statsByState := make(map[string]int)
	for _, state := range []SessionState{SessionStateCreated, SessionStateActive, SessionStateInactive, SessionStateExpired, SessionStateTerminated} {
		statsByState[string(state)] = sm.GetSessionCountByState(state)
	}
	stats["byState"] = statsByState
	
	// Get the count of sessions for each language
	statsByLanguage := make(map[string]int)
	languages := sm.langOps.GetAllLanguages()
	for language := range languages {
		statsByLanguage[language] = sm.GetSessionCountByLanguage(language)
	}
	stats["byLanguage"] = statsByLanguage
	
	return stats
}