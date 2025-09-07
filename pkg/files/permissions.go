// Package files provides functionality for managing file permissions in containers.
// It handles permission checking, modification, and validation for files and directories.
package files

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/languages"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
	"github.com/go-sandbox-mcp/pkg/sessions"
)

// PermissionManager manages file permissions in containers.
// It provides functionality for checking, modifying, and validating file and directory permissions.
type PermissionManager struct {
	config     *config.SandboxConfig      // Configuration for sandbox behavior
	logger     *logging.Logger            // Logger for permission operations
	metrics    *metrics.MetricsCollector  // Metrics collector for permission operation statistics
	sessionMgr *sessions.SessionManager   // Manager for sandbox sessions
	langOps    *languages.LanguageOperations // Operations for language-specific permission operations
	stateMgr   *sessions.StateManager     // Manager for session state
	mutex      sync.RWMutex              // Mutex for thread-safe access to permission operations
}

// FilePermission represents the permissions of a file in a container.
// It includes information about the file's mode, owner, group, and access rights.
type FilePermission struct {
	Path         string            `json:"path"`         // Path of the file
	Mode         string            `json:"mode"`         // File permissions in octal format
	Owner        string            `json:"owner"`        // Owner of the file
	Group        string            `json:"group"`        // Group of the file
	IsExecutable bool              `json:"isExecutable"` // Whether the file is executable
	IsWritable   bool              `json:"isWritable"`   // Whether the file is writable
	IsReadable   bool              `json:"isReadable"`   // Whether the file is readable
	Metadata     map[string]string `json:"metadata"`     // Additional metadata about the file
}

// PermissionRequest represents a request to change file permissions.
// It contains all the information needed to modify the permissions of a file or directory.
type PermissionRequest struct {
	SessionID   string            `json:"sessionId"`   // ID of the session to change permissions in
	Path        string            `json:"path"`        // Path of the file or directory to change permissions for
	Mode        string            `json:"mode,omitempty"` // New permissions in octal format
	Owner       string            `json:"owner,omitempty"` // New owner of the file
	Group       string            `json:"group,omitempty"` // New group of the file
	Recursive   bool              `json:"recursive"`   // Whether to apply permissions recursively
	Metadata    map[string]string `json:"metadata"`    // Additional metadata for the request
}

// PermissionResponse represents the response to a permission change request.
// It contains the results of the permission modification operation.
type PermissionResponse struct {
	Success     bool              `json:"success"`     // Whether the operation was successful
	Path        string            `json:"path"`        // Path of the file or directory that was modified
	Mode        string            `json:"mode,omitempty"` // New permissions if they were changed
	Owner       string            `json:"owner,omitempty"` // New owner if it was changed
	Group       string            `json:"group,omitempty"` // New group if it was changed
	Error       string            `json:"error,omitempty"` // Error message if the operation failed
	Metadata    map[string]string `json:"metadata,omitempty"` // Additional metadata about the operation
}

// PermissionCheckRequest represents a request to check if an operation is allowed on a file.
// It contains the information needed to verify file access permissions.
type PermissionCheckRequest struct {
	SessionID string `json:"sessionId"` // ID of the session to check permissions in
	Path      string `json:"path"`      // Path of the file to check permissions for
	Operation string `json:"operation"` // Operation to check (read, write, execute)
}

// PermissionCheckResponse represents the response to a permission check request.
// It contains the result of the permission verification.
type PermissionCheckResponse struct {
	Success   bool   `json:"success"`   // Whether the operation was successful
	Path      string `json:"path"`      // Path of the file that was checked
	Operation string `json:"operation"` // Operation that was checked
	Allowed   bool   `json:"allowed"`   // Whether the operation is allowed
	Error     string `json:"error,omitempty"` // Error message if the check failed
}

// NewPermissionManager creates a new permission manager with the provided dependencies.
// It initializes the manager for permission operations.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for permission operations
//   - metrics: Metrics collector for permission operation statistics
//   - sessionMgr: Manager for sandbox sessions
//   - langOps: Operations for language-specific permission operations
//   - stateMgr: Manager for session state
//
// Returns:
//   - *PermissionManager: A new permission manager instance
func NewPermissionManager(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	langOps *languages.LanguageOperations,
	stateMgr *sessions.StateManager,
) *PermissionManager {
	// Create a new permission manager instance
	pm := &PermissionManager{
		config:     cfg,
		logger:     logger,
		metrics:    metrics,
		sessionMgr: sessionMgr,
		langOps:    langOps,
		stateMgr:   stateMgr,
	}

	logger.Info("Permission manager initialized successfully")
	return pm
}

// GetFilePermissions retrieves the permissions of a file in a container.
// It delegates to the language operations to perform the actual permission retrieval.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to get the file permissions for
//   - path: Path of the file to get permissions for
//
// Returns:
//   - *FilePermission: The file permissions if found
//   - error: Error if getting the file permissions fails
func (pm *PermissionManager) GetFilePermissions(ctx context.Context, sessionID, path string) (*FilePermission, error) {
	pm.logger.Debugf("Getting file permissions in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Get the file permissions
	permissions, err := pm.langOps.GetFilePermissions(ctx, session.ContainerID, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get file permissions: %w", err)
	}

	pm.logger.Debugf("Got file permissions for session %s: %s", sessionID, path)
	return &FilePermission{
		Path:         path,
		Mode:         permissions.Mode,
		Owner:        permissions.Owner,
		Group:        permissions.Group,
		IsExecutable: permissions.IsExecutable,
		IsWritable:   permissions.IsWritable,
		IsReadable:   permissions.IsReadable,
		Metadata:     permissions.Metadata,
	}, nil
}

// SetFilePermissions sets the permissions of a file in a container.
// It delegates to the language operations to perform the actual permission modification.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The permission change request
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if setting the file permissions fails
func (pm *PermissionManager) SetFilePermissions(ctx context.Context, request *PermissionRequest) (*PermissionResponse, error) {
	pm.logger.Debugf("Setting file permissions in session %s: %s", request.SessionID, request.Path)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate the permission request
	if err := pm.validatePermissionRequest(request); err != nil {
		return nil, fmt.Errorf("invalid permission request: %w", err)
	}

	// Set the file permissions
	if err := pm.langOps.SetFilePermissions(ctx, session.ContainerID, request.Path, request.Mode, request.Owner, request.Group, request.Recursive); err != nil {
		return nil, fmt.Errorf("failed to set file permissions: %w", err)
	}

	// Record metrics for the permission change operation
	pm.metrics.RecordFilePermissionChange(session.Language)

	pm.logger.Debugf("Set file permissions for session %s: %s", request.SessionID, request.Path)
	return &PermissionResponse{
		Success:  true,
		Path:     request.Path,
		Mode:     request.Mode,
		Owner:    request.Owner,
		Group:    request.Group,
		Metadata: request.Metadata,
	}, nil
}

// CheckFilePermission checks if an operation is allowed on a file in a container.
// It delegates to the language operations to perform the actual permission check.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The permission check request
//
// Returns:
//   - *PermissionCheckResponse: The response containing the check result
//   - error: Error if checking the file permission fails
func (pm *PermissionManager) CheckFilePermission(ctx context.Context, request *PermissionCheckRequest) (*PermissionCheckResponse, error) {
	pm.logger.Debugf("Checking file permission in session %s: %s for operation %s", request.SessionID, request.Path, request.Operation)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate the operation
	if !pm.isValidOperation(request.Operation) {
		return nil, fmt.Errorf("invalid operation: %s", request.Operation)
	}

	// Check the file permission
	allowed, err := pm.langOps.CheckFilePermission(ctx, session.ContainerID, request.Path, request.Operation)
	if err != nil {
		return nil, fmt.Errorf("failed to check file permission: %w", err)
	}

	pm.logger.Debugf("Checked file permission for session %s: %s for operation %s, allowed: %v",
		request.SessionID, request.Path, request.Operation, allowed)
	return &PermissionCheckResponse{
		Success:   true,
		Path:      request.Path,
		Operation: request.Operation,
		Allowed:   allowed,
	}, nil
}

// MakeFileExecutable makes a file executable in a container.
// It delegates to the language operations to perform the actual permission modification.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to make the file executable in
//   - path: Path of the file to make executable
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if making the file executable fails
func (pm *PermissionManager) MakeFileExecutable(ctx context.Context, sessionID, path string) (*PermissionResponse, error) {
	pm.logger.Debugf("Making file executable in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Make the file executable
	if err := pm.langOps.MakeFileExecutable(ctx, session.ContainerID, path); err != nil {
		return nil, fmt.Errorf("failed to make file executable: %w", err)
	}

	// Record metrics for the permission change operation
	pm.metrics.RecordFilePermissionChange(session.Language)

	pm.logger.Debugf("Made file executable for session %s: %s", sessionID, path)
	return &PermissionResponse{
		Success: true,
		Path:    path,
	}, nil
}

// MakeFileWritable makes a file writable in a container.
// It delegates to the language operations to perform the actual permission modification.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to make the file writable in
//   - path: Path of the file to make writable
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if making the file writable fails
func (pm *PermissionManager) MakeFileWritable(ctx context.Context, sessionID, path string) (*PermissionResponse, error) {
	pm.logger.Debugf("Making file writable in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Make the file writable
	if err := pm.langOps.MakeFileWritable(ctx, session.ContainerID, path); err != nil {
		return nil, fmt.Errorf("failed to make file writable: %w", err)
	}

	// Record metrics for the permission change operation
	pm.metrics.RecordFilePermissionChange(session.Language)

	pm.logger.Debugf("Made file writable for session %s: %s", sessionID, path)
	return &PermissionResponse{
		Success: true,
		Path:    path,
	}, nil
}

// MakeFileReadOnly makes a file read-only in a container.
// It delegates to the language operations to perform the actual permission modification.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to make the file read-only in
//   - path: Path of the file to make read-only
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if making the file read-only fails
func (pm *PermissionManager) MakeFileReadOnly(ctx context.Context, sessionID, path string) (*PermissionResponse, error) {
	pm.logger.Debugf("Making file read-only in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Make the file read-only
	if err := pm.langOps.MakeFileReadOnly(ctx, session.ContainerID, path); err != nil {
		return nil, fmt.Errorf("failed to make file read-only: %w", err)
	}

	// Record metrics for the permission change operation
	pm.metrics.RecordFilePermissionChange(session.Language)

	pm.logger.Debugf("Made file read-only for session %s: %s", sessionID, path)
	return &PermissionResponse{
		Success: true,
		Path:    path,
	}, nil
}

// SetFileOwner sets the owner of a file in a container.
// It delegates to the language operations to perform the actual owner modification.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to set the file owner in
//   - path: Path of the file to set the owner for
//   - owner: New owner of the file
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if setting the file owner fails
func (pm *PermissionManager) SetFileOwner(ctx context.Context, sessionID, path, owner string) (*PermissionResponse, error) {
	pm.logger.Debugf("Setting file owner in session %s: %s to %s", sessionID, path, owner)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Set the file owner
	if err := pm.langOps.SetFileOwner(ctx, session.ContainerID, path, owner); err != nil {
		return nil, fmt.Errorf("failed to set file owner: %w", err)
	}

	// Record metrics for the permission change operation
	pm.metrics.RecordFilePermissionChange(session.Language)

	pm.logger.Debugf("Set file owner for session %s: %s to %s", sessionID, path, owner)
	return &PermissionResponse{
		Success: true,
		Path:    path,
		Owner:   owner,
	}, nil
}

// SetFileGroup sets the group of a file in a container.
// It delegates to the language operations to perform the actual group modification.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to set the file group in
//   - path: Path of the file to set the group for
//   - group: New group of the file
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if setting the file group fails
func (pm *PermissionManager) SetFileGroup(ctx context.Context, sessionID, path, group string) (*PermissionResponse, error) {
	pm.logger.Debugf("Setting file group in session %s: %s to %s", sessionID, path, group)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Set the file group
	if err := pm.langOps.SetFileGroup(ctx, session.ContainerID, path, group); err != nil {
		return nil, fmt.Errorf("failed to set file group: %w", err)
	}

	// Record metrics for the permission change operation
	pm.metrics.RecordFilePermissionChange(session.Language)

	pm.logger.Debugf("Set file group for session %s: %s to %s", sessionID, path, group)
	return &PermissionResponse{
		Success: true,
		Path:    path,
		Group:   group,
	}, nil
}

// SetDefaultFilePermissions sets the default file permissions for a session.
// It delegates to the language operations to perform the actual default permission modification.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to set the default file permissions for
//   - mode: Default file permissions in octal format
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if setting the default file permissions fails
func (pm *PermissionManager) SetDefaultFilePermissions(ctx context.Context, sessionID, mode string) (*PermissionResponse, error) {
	pm.logger.Debugf("Setting default file permissions in session %s: %s", sessionID, mode)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate the mode
	if !pm.isValidMode(mode) {
		return nil, fmt.Errorf("invalid permission mode: %s", mode)
	}

	// Set the default file permissions
	if err := pm.langOps.SetDefaultFilePermissions(ctx, session.ContainerID, mode); err != nil {
		return nil, fmt.Errorf("failed to set default file permissions: %w", err)
	}

	// Update the session metadata
	pm.stateMgr.UpdateSessionMetadata(sessionID, map[string]string{
		"defaultFilePermissions": mode,
	})

	pm.logger.Debugf("Set default file permissions for session %s: %s", sessionID, mode)
	return &PermissionResponse{
		Success: true,
		Mode:    mode,
	}, nil
}

// GetDefaultFilePermissions retrieves the default file permissions for a session.
// It delegates to the language operations to perform the actual default permission retrieval.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to get the default file permissions for
//
// Returns:
//   - *FilePermission: The default file permissions if found
//   - error: Error if getting the default file permissions fails
func (pm *PermissionManager) GetDefaultFilePermissions(ctx context.Context, sessionID string) (*FilePermission, error) {
	pm.logger.Debugf("Getting default file permissions in session %s", sessionID)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Get the default file permissions
	permissions, err := pm.langOps.GetDefaultFilePermissions(ctx, session.ContainerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get default file permissions: %w", err)
	}

	pm.logger.Debugf("Got default file permissions for session %s: %s", sessionID, permissions.Mode)
	return &FilePermission{
		Mode:         permissions.Mode,
		IsExecutable: permissions.IsExecutable,
		IsWritable:   permissions.IsWritable,
		IsReadable:   permissions.IsReadable,
		Metadata:     permissions.Metadata,
	}, nil
}

// ApplyFilePermissionsToDirectory applies permissions to all files in a directory in a container.
// It delegates to the language operations to perform the actual permission modification.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The permission change request
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if applying the file permissions to the directory fails
func (pm *PermissionManager) ApplyFilePermissionsToDirectory(ctx context.Context, request *PermissionRequest) (*PermissionResponse, error) {
	pm.logger.Debugf("Applying file permissions to directory in session %s: %s", request.SessionID, request.Path)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate the permission request
	if err := pm.validatePermissionRequest(request); err != nil {
		return nil, fmt.Errorf("invalid permission request: %w", err)
	}

	// Apply the file permissions to the directory
	if err := pm.langOps.ApplyFilePermissionsToDirectory(ctx, session.ContainerID, request.Path, request.Mode, request.Owner, request.Group); err != nil {
		return nil, fmt.Errorf("failed to apply file permissions to directory: %w", err)
	}

	// Record metrics for the permission change operation
	pm.metrics.RecordFilePermissionChange(session.Language)

	pm.logger.Debugf("Applied file permissions to directory for session %s: %s", request.SessionID, request.Path)
	return &PermissionResponse{
		Success:  true,
		Path:     request.Path,
		Mode:     request.Mode,
		Owner:    request.Owner,
		Group:    request.Group,
		Metadata: request.Metadata,
	}, nil
}

// RestoreFilePermissions restores file permissions from a backup in a container.
// It delegates to the language operations to perform the actual permission restoration.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to restore the file permissions in
//   - path: Path of the file to restore permissions for
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if restoring the file permissions fails
func (pm *PermissionManager) RestoreFilePermissions(ctx context.Context, sessionID, path string) (*PermissionResponse, error) {
	pm.logger.Debugf("Restoring file permissions in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Restore the file permissions from backup
	if err := pm.langOps.RestoreFilePermissions(ctx, session.ContainerID, path); err != nil {
		return nil, fmt.Errorf("failed to restore file permissions: %w", err)
	}

	// Record metrics for the permission change operation
	pm.metrics.RecordFilePermissionChange(session.Language)

	pm.logger.Debugf("Restored file permissions for session %s: %s", sessionID, path)
	return &PermissionResponse{
		Success: true,
		Path:    path,
	}, nil
}

// BackupFilePermissions creates a backup of file permissions in a container.
// It delegates to the language operations to perform the actual permission backup.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to backup the file permissions in
//   - path: Path of the file to backup permissions for
//
// Returns:
//   - *PermissionResponse: The response indicating success or failure
//   - error: Error if backing up the file permissions fails
func (pm *PermissionManager) BackupFilePermissions(ctx context.Context, sessionID, path string) (*PermissionResponse, error) {
	pm.logger.Debugf("Backing up file permissions in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := pm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Backup the file permissions
	if err := pm.langOps.BackupFilePermissions(ctx, session.ContainerID, path); err != nil {
		return nil, fmt.Errorf("failed to backup file permissions: %w", err)
	}

	pm.logger.Debugf("Backed up file permissions for session %s: %s", sessionID, path)
	return &PermissionResponse{
		Success: true,
		Path:    path,
	}, nil
}

// validatePermissionRequest validates a permission request for correctness and security.
// It checks that the mode, owner, and group are valid if provided.
//
// Parameters:
//   - request: The permission request to validate
//
// Returns:
//   - error: Error if the request is invalid
func (pm *PermissionManager) validatePermissionRequest(request *PermissionRequest) error {
	// Check if the mode is valid if provided
	if request.Mode != "" && !pm.isValidMode(request.Mode) {
		return fmt.Errorf("invalid permission mode: %s", request.Mode)
	}

	// Check if the owner is valid if provided
	if request.Owner != "" && !pm.isValidOwner(request.Owner) {
		return fmt.Errorf("invalid owner: %s", request.Owner)
	}

	// Check if the group is valid if provided
	if request.Group != "" && !pm.isValidGroup(request.Group) {
		return fmt.Errorf("invalid group: %s", request.Group)
	}

	return nil
}

// isValidMode checks if a permission mode is valid.
// It supports both octal format (e.g., "755") and symbolic format (e.g., "u=rwx,g=rx,o=rx").
//
// Parameters:
//   - mode: The permission mode to validate
//
// Returns:
//   - bool: True if the mode is valid, false otherwise
func (pm *PermissionManager) isValidMode(mode string) bool {
	// Check if the mode is in octal format (e.g., "755")
	if len(mode) == 3 {
		for _, c := range mode {
			if c < '0' || c > '7' {
				return false
			}
		}
		return true
	}

	// Check if the mode is in symbolic format (e.g., "u=rwx,g=rx,o=rx")
	if strings.Contains(mode, "=") || strings.Contains(mode, "+") || strings.Contains(mode, "-") {
		return true
	}

	return false
}

// isValidOwner checks if an owner name is valid.
// It performs basic validation to ensure the owner name is well-formed.
//
// Parameters:
//   - owner: The owner name to validate
//
// Returns:
//   - bool: True if the owner is valid, false otherwise
func (pm *PermissionManager) isValidOwner(owner string) bool {
	// Basic validation for owner name
	// In a real implementation, you would check against the system's user database
	return owner != "" && !strings.Contains(owner, " ") && !strings.Contains(owner, ":")
}

// isValidGroup checks if a group name is valid.
// It performs basic validation to ensure the group name is well-formed.
//
// Parameters:
//   - group: The group name to validate
//
// Returns:
//   - bool: True if the group is valid, false otherwise
func (pm *PermissionManager) isValidGroup(group string) bool {
	// Basic validation for group name
	// In a real implementation, you would check against the system's group database
	return group != "" && !strings.Contains(group, " ") && !strings.Contains(group, ":")
}

// isValidOperation checks if an operation is valid for permission checking.
// It supports "read", "write", and "execute" operations.
//
// Parameters:
//   - op: The operation to validate
//
// Returns:
//   - bool: True if the operation is valid, false otherwise
func (pm *PermissionManager) isValidOperation(op string) bool {
	switch op {
	case "read", "write", "execute":
		return true
	default:
		return false
	}
}

// parseMode parses a permission mode string into an os.FileMode.
// It supports both octal and symbolic formats.
//
// Parameters:
//   - mode: The permission mode string to parse
//
// Returns:
//   - os.FileMode: The parsed file mode
//   - error: Error if parsing the mode fails
func (pm *PermissionManager) parseMode(mode string) (os.FileMode, error) {
	// Parse octal mode
	if len(mode) == 3 {
		modeInt, err := strconv.ParseInt(mode, 8, 32)
		if err != nil {
			return 0, fmt.Errorf("failed to parse mode: %w", err)
		}
		return os.FileMode(modeInt), nil
	}

	// Parse symbolic mode
	// This is a simplified implementation
	// In a real implementation, you would need to parse the full symbolic mode syntax
	if strings.Contains(mode, "rwx") {
		return os.FileMode(0755), nil
	}
	if strings.Contains(mode, "rw") {
		return os.FileMode(0644), nil
	}

	return 0, fmt.Errorf("unsupported mode format: %s", mode)
}

// modeToString converts a file mode to a string representation.
// It formats the mode as a 4-digit octal number.
//
// Parameters:
//   - mode: The file mode to convert
//
// Returns:
//   - string: The string representation of the file mode
func (pm *PermissionManager) modeToString(mode os.FileMode) string {
	return fmt.Sprintf("%04o", mode.Perm())
}

// isExecutable checks if a file mode is executable.
// It checks if any of the execute bits (user, group, or other) are set.
//
// Parameters:
//   - mode: The file mode to check
//
// Returns:
//   - bool: True if the file mode is executable, false otherwise
func (pm *PermissionManager) isExecutable(mode os.FileMode) bool {
	return mode.Perm()&0111 != 0
}

// isWritable checks if a file mode is writable.
// It checks if any of the write bits (user, group, or other) are set.
//
// Parameters:
//   - mode: The file mode to check
//
// Returns:
//   - bool: True if the file mode is writable, false otherwise
func (pm *PermissionManager) isWritable(mode os.FileMode) bool {
	return mode.Perm()&0222 != 0
}

// isReadable checks if a file mode is readable.
// It checks if any of the read bits (user, group, or other) are set.
//
// Parameters:
//   - mode: The file mode to check
//
// Returns:
//   - bool: True if the file mode is readable, false otherwise
func (pm *PermissionManager) isReadable(mode os.FileMode) bool {
	return mode.Perm()&0444 != 0
}