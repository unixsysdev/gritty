// Package files provides functionality for managing directory operations in containers.
// It handles directory listing, creation, deletion, copying, moving, and synchronization.
package files

import (
	"context"
	"fmt"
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

// DirectoryManager manages directory operations between the host system and Docker containers.
// It provides functionality for listing, creating, deleting, copying, moving, and synchronizing directories.
type DirectoryManager struct {
	config     *config.SandboxConfig      // Configuration for sandbox behavior
	logger     *logging.Logger            // Logger for directory operations
	metrics    *metrics.MetricsCollector  // Metrics collector for directory operation statistics
	sessionMgr *sessions.SessionManager   // Manager for sandbox sessions
	langOps    *languages.LanguageOperations // Operations for language-specific directory operations
	stateMgr   *sessions.StateManager     // Manager for session state
	mutex      sync.RWMutex              // Mutex for thread-safe access to directory operations
}

// DirectoryInfo represents detailed information about a directory in a container.
// It includes metadata about the directory's contents and properties.
type DirectoryInfo struct {
	Path         string            `json:"path"`         // Path of the directory
	Size         int64             `json:"size"`         // Total size of the directory in bytes
	FileCount    int               `json:"fileCount"`    // Number of files in the directory
	DirCount     int               `json:"dirCount"`     // Number of subdirectories
	Permissions  string            `json:"permissions"`  // Directory permissions in octal format
	ModifiedTime time.Time         `json:"modifiedTime"` // Timestamp when the directory was last modified
	Metadata     map[string]string `json:"metadata"`     // Additional metadata about the directory
}

// DirectoryListRequest represents a request to list the contents of a directory.
// It contains all the information needed to perform the directory listing.
type DirectoryListRequest struct {
	SessionID   string            `json:"sessionId"`   // ID of the session to list the directory in
	Path        string            `json:"path"`        // Path of the directory to list
	Recursive   bool              `json:"recursive"`   // Whether to list subdirectories recursively
	IncludeDirs bool              `json:"includeDirs"` // Whether to include directories in the listing
	Filter      string            `json:"filter"`      // Filter pattern for file names
	Metadata    map[string]string `json:"metadata"`    // Additional metadata for the request
}

// DirectoryListResponse represents the response to a directory listing request.
// It contains the results of the directory listing operation.
type DirectoryListResponse struct {
	Success    bool                `json:"success"`     // Whether the operation was successful
	Path       string              `json:"path"`        // Path of the directory that was listed
	Entries    []DirectoryEntry    `json:"entries"`     // List of directory entries
	Error      string              `json:"error,omitempty"` // Error message if the operation failed
	Metadata   map[string]string   `json:"metadata,omitempty"` // Additional metadata about the listing
}

// DirectoryEntry represents a single entry in a directory listing.
// It contains information about a file or subdirectory.
type DirectoryEntry struct {
	Name         string            `json:"name"`         // Name of the file or directory
	Path         string            `json:"path"`         // Full path of the file or directory
	Type         string            `json:"type"`         // Type of entry (file or directory)
	Size         int64             `json:"size"`         // Size of the file in bytes
	Permissions  string            `json:"permissions"`  // Permissions in octal format
	ModifiedTime time.Time         `json:"modifiedTime"` // Timestamp when the entry was last modified
	Metadata     map[string]string `json:"metadata"`     // Additional metadata about the entry
}

// DirectoryCopyRequest represents a request to copy a directory.
// It contains all the information needed to perform the directory copy operation.
type DirectoryCopyRequest struct {
	SessionID     string            `json:"sessionId"`     // ID of the session to copy the directory in
	SourcePath    string            `json:"sourcePath"`    // Source path of the directory to copy
	DestPath      string            `json:"destPath"`      // Destination path for the copied directory
	Overwrite     bool              `json:"overwrite"`     // Whether to overwrite existing files
	PreservePerms bool              `json:"preservePerms"` // Whether to preserve file permissions
	Metadata      map[string]string `json:"metadata"`      // Additional metadata for the request
}

// DirectoryCopyResponse represents the response to a directory copy request.
// It contains the results of the directory copy operation.
type DirectoryCopyResponse struct {
	Success    bool              `json:"success"`     // Whether the operation was successful
	SourcePath string            `json:"sourcePath"`  // Source path of the directory that was copied
	DestPath   string            `json:"destPath"`    // Destination path of the copied directory
	Size       int64             `json:"size,omitempty"` // Total size of the copied files in bytes
	FileCount  int               `json:"fileCount,omitempty"` // Number of files copied
	DirCount   int               `json:"dirCount,omitempty"` // Number of directories copied
	Duration   int64             `json:"duration,omitempty"` // Duration of the copy operation in milliseconds
	Error      string            `json:"error,omitempty"` // Error message if the operation failed
	Metadata   map[string]string `json:"metadata,omitempty"` // Additional metadata about the copy
}

// DirectoryMoveRequest represents a request to move a directory.
// It contains all the information needed to perform the directory move operation.
type DirectoryMoveRequest struct {
	SessionID     string            `json:"sessionId"`     // ID of the session to move the directory in
	SourcePath    string            `json:"sourcePath"`    // Source path of the directory to move
	DestPath      string            `json:"destPath"`      // Destination path for the moved directory
	Overwrite     bool              `json:"overwrite"`     // Whether to overwrite existing files
	PreservePerms bool              `json:"preservePerms"` // Whether to preserve file permissions
	Metadata      map[string]string `json:"metadata"`      // Additional metadata for the request
}

// DirectoryMoveResponse represents the response to a directory move request.
// It contains the results of the directory move operation.
type DirectoryMoveResponse struct {
	Success    bool              `json:"success"`     // Whether the operation was successful
	SourcePath string            `json:"sourcePath"`  // Source path of the directory that was moved
	DestPath   string            `json:"destPath"`    // Destination path of the moved directory
	Size       int64             `json:"size,omitempty"` // Total size of the moved files in bytes
	FileCount  int               `json:"fileCount,omitempty"` // Number of files moved
	DirCount   int               `json:"dirCount,omitempty"` // Number of directories moved
	Duration   int64             `json:"duration,omitempty"` // Duration of the move operation in milliseconds
	Error      string            `json:"error,omitempty"` // Error message if the operation failed
	Metadata   map[string]string `json:"metadata,omitempty"` // Additional metadata about the move
}

// DirectorySyncRequest represents a request to synchronize a directory.
// It contains all the information needed to perform the directory synchronization.
type DirectorySyncRequest struct {
	SessionID     string            `json:"sessionId"`     // ID of the session to sync the directory in
	SourcePath    string            `json:"sourcePath"`    // Source path of the directory to sync from
	DestPath      string            `json:"destPath"`      // Destination path for the synced directory
	Direction     TransferDirection `json:"direction"`     // Direction of the sync (host to container or vice versa)
	Delete        bool              `json:"delete"`        // Whether to delete files not in the source
	PreservePerms bool              `json:"preservePerms"` // Whether to preserve file permissions
	Metadata      map[string]string `json:"metadata"`      // Additional metadata for the request
}

// DirectorySyncResponse represents the response to a directory sync request.
// It contains the results of the directory synchronization operation.
type DirectorySyncResponse struct {
	Success       bool              `json:"success"`       // Whether the operation was successful
	SourcePath    string            `json:"sourcePath"`    // Source path of the directory that was synced
	DestPath      string            `json:"destPath"`      // Destination path of the synced directory
	Direction     TransferDirection `json:"direction"`     // Direction of the sync operation
	Size          int64             `json:"size,omitempty"` // Total size of the synced files in bytes
	FileCount     int               `json:"fileCount,omitempty"` // Number of files synced
	DirCount      int               `json:"dirCount,omitempty"` // Number of directories synced
	DeletedCount  int               `json:"deletedCount,omitempty"` // Number of files deleted
	UpdatedCount  int               `json:"updatedCount,omitempty"` // Number of files updated
	CreatedCount  int               `json:"createdCount,omitempty"` // Number of files created
	Duration      int64             `json:"duration,omitempty"` // Duration of the sync operation in milliseconds
	Error         string            `json:"error,omitempty"` // Error message if the operation failed
	Metadata      map[string]string `json:"metadata,omitempty"` // Additional metadata about the sync
}

// NewDirectoryManager creates a new directory manager with the provided dependencies.
// It initializes the manager for directory operations.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for directory operations
//   - metrics: Metrics collector for directory operation statistics
//   - sessionMgr: Manager for sandbox sessions
//   - langOps: Operations for language-specific directory operations
//   - stateMgr: Manager for session state
//
// Returns:
//   - *DirectoryManager: A new directory manager instance
func NewDirectoryManager(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	langOps *languages.LanguageOperations,
	stateMgr *sessions.StateManager,
) *DirectoryManager {
	// Create a new directory manager instance
	dm := &DirectoryManager{
		config:     cfg,
		logger:     logger,
		metrics:    metrics,
		sessionMgr: sessionMgr,
		langOps:    langOps,
		stateMgr:   stateMgr,
	}

	logger.Info("Directory manager initialized successfully")
	return dm
}

// ListDirectory lists the contents of a directory in a container.
// It delegates to the language operations to perform the actual directory listing.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The directory listing request
//
// Returns:
//   - *DirectoryListResponse: The response containing the directory contents
//   - error: Error if the directory listing fails
func (dm *DirectoryManager) ListDirectory(ctx context.Context, request *DirectoryListRequest) (*DirectoryListResponse, error) {
	dm.logger.Debugf("Listing directory in session %s: %s", request.SessionID, request.Path)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// List the contents of the directory
	entries, err := dm.langOps.ListDirectoryContents(ctx, session.ContainerID, request.Path, request.Recursive, request.IncludeDirs, request.Filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list directory contents: %w", err)
	}

	// Convert the entries to the DirectoryEntry format
	directoryEntries := make([]DirectoryEntry, len(entries))
	for i, entry := range entries {
		directoryEntries[i] = DirectoryEntry{
			Name:         entry.Name,
			Path:         entry.Path,
			Type:         entry.Type,
			Size:         entry.Size,
			Permissions:  entry.Permissions,
			ModifiedTime: entry.ModifiedTime,
			Metadata:     entry.Metadata,
		}
	}

	// Record metrics for the directory listing operation
	dm.metrics.RecordDirectoryList(session.Language, len(directoryEntries))

	dm.logger.Debugf("Listed %d entries in directory for session %s: %s", len(directoryEntries), request.SessionID, request.Path)
	return &DirectoryListResponse{
		Success:  true,
		Path:     request.Path,
		Entries:  directoryEntries,
		Metadata: request.Metadata,
	}, nil
}

// GetDirectoryInfo retrieves detailed information about a directory in a container.
// It includes metadata about the directory's contents and properties.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to get the directory info for
//   - path: Path of the directory to get info for
//
// Returns:
//   - *DirectoryInfo: The directory information if found
//   - error: Error if getting the directory info fails
func (dm *DirectoryManager) GetDirectoryInfo(ctx context.Context, sessionID, path string) (*DirectoryInfo, error) {
	dm.logger.Debugf("Getting directory info in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Get the directory information
	info, err := dm.langOps.GetDirectoryInfo(ctx, session.ContainerID, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get directory info: %w", err)
	}

	// Convert the info to the DirectoryInfo format
	dirInfo := &DirectoryInfo{
		Path:         info.Path,
		Size:         info.Size,
		FileCount:    info.FileCount,
		DirCount:     info.DirCount,
		Permissions:  info.Permissions,
		ModifiedTime: info.ModifiedTime,
		Metadata:     info.Metadata,
	}

	dm.logger.Debugf("Got directory info for session %s: %s", sessionID, path)
	return dirInfo, nil
}

// CreateDirectory creates a directory in a container with optional permissions.
// It delegates to the language operations to perform the actual directory creation.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to create the directory in
//   - path: Path of the directory to create
//   - permissions: Directory permissions to set (in octal format)
//   - recursive: Whether to create parent directories if they don't exist
//
// Returns:
//   - *DirectoryResponse: The response indicating success or failure
//   - error: Error if the directory creation fails
func (dm *DirectoryManager) CreateDirectory(ctx context.Context, sessionID, path string, permissions string, recursive bool) (*DirectoryResponse, error) {
	dm.logger.Debugf("Creating directory in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Create the directory
	if err := dm.langOps.CreateDirectory(ctx, session.ContainerID, path, permissions, recursive); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	// Record metrics for the directory creation operation
	dm.metrics.RecordDirectoryCreate(session.Language)

	dm.logger.Debugf("Created directory in session %s: %s", sessionID, path)
	return &DirectoryResponse{
		Success:    true,
		Path:       path,
		Permission: permissions,
	}, nil
}

// DeleteDirectory deletes a directory from a container.
// It delegates to the language operations to perform the actual directory deletion.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to delete the directory from
//   - path: Path of the directory to delete
//   - recursive: Whether to delete the directory and its contents recursively
//
// Returns:
//   - *DirectoryResponse: The response indicating success or failure
//   - error: Error if the directory deletion fails
func (dm *DirectoryManager) DeleteDirectory(ctx context.Context, sessionID, path string, recursive bool) (*DirectoryResponse, error) {
	dm.logger.Debugf("Deleting directory in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Delete the directory
	if err := dm.langOps.DeleteDirectory(ctx, session.ContainerID, path, recursive); err != nil {
		return nil, fmt.Errorf("failed to delete directory: %w", err)
	}

	// Record metrics for the directory deletion operation
	dm.metrics.RecordDirectoryDelete(session.Language)

	dm.logger.Debugf("Deleted directory in session %s: %s", sessionID, path)
	return &DirectoryResponse{
		Success: true,
		Path:    path,
	}, nil
}

// CopyDirectory copies a directory within a container.
// It delegates to the language operations to perform the actual directory copy.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The directory copy request
//
// Returns:
//   - *DirectoryCopyResponse: The response containing the copy results
//   - error: Error if the directory copy fails
func (dm *DirectoryManager) CopyDirectory(ctx context.Context, request *DirectoryCopyRequest) (*DirectoryCopyResponse, error) {
	dm.logger.Debugf("Copying directory in session %s: %s to %s", request.SessionID, request.SourcePath, request.DestPath)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Record the start time for measuring duration
	startTime := time.Now()

	// Copy the directory
	result, err := dm.langOps.CopyDirectory(ctx, session.ContainerID, request.SourcePath, request.DestPath, request.Overwrite, request.PreservePerms)
	if err != nil {
		return nil, fmt.Errorf("failed to copy directory: %w", err)
	}

	// Calculate the duration of the copy operation
	duration := time.Since(startTime).Milliseconds()

	// Record metrics for the directory copy operation
	dm.metrics.RecordDirectoryCopy(session.Language, result.Size)

	dm.logger.Debugf("Copied directory in session %s: %s to %s (%d bytes, %d files, %d dirs)",
		request.SessionID, request.SourcePath, request.DestPath, result.Size, result.FileCount, result.DirCount)
	return &DirectoryCopyResponse{
		Success:    true,
		SourcePath: request.SourcePath,
		DestPath:   request.DestPath,
		Size:       result.Size,
		FileCount:  result.FileCount,
		DirCount:   result.DirCount,
		Duration:   duration,
		Metadata:   request.Metadata,
	}, nil
}

// MoveDirectory moves a directory within a container.
// It delegates to the language operations to perform the actual directory move.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The directory move request
//
// Returns:
//   - *DirectoryMoveResponse: The response containing the move results
//   - error: Error if the directory move fails
func (dm *DirectoryManager) MoveDirectory(ctx context.Context, request *DirectoryMoveRequest) (*DirectoryMoveResponse, error) {
	dm.logger.Debugf("Moving directory in session %s: %s to %s", request.SessionID, request.SourcePath, request.DestPath)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Record the start time for measuring duration
	startTime := time.Now()

	// Move the directory
	result, err := dm.langOps.MoveDirectory(ctx, session.ContainerID, request.SourcePath, request.DestPath, request.Overwrite, request.PreservePerms)
	if err != nil {
		return nil, fmt.Errorf("failed to move directory: %w", err)
	}

	// Calculate the duration of the move operation
	duration := time.Since(startTime).Milliseconds()

	// Record metrics for the directory move operation
	dm.metrics.RecordDirectoryMove(session.Language, result.Size)

	dm.logger.Debugf("Moved directory in session %s: %s to %s (%d bytes, %d files, %d dirs)",
		request.SessionID, request.SourcePath, request.DestPath, result.Size, result.FileCount, result.DirCount)
	return &DirectoryMoveResponse{
		Success:    true,
		SourcePath: request.SourcePath,
		DestPath:   request.DestPath,
		Size:       result.Size,
		FileCount:  result.FileCount,
		DirCount:   result.DirCount,
		Duration:   duration,
		Metadata:   request.Metadata,
	}, nil
}

// SyncDirectory synchronizes a directory between host and container.
// It delegates to the language operations to perform the actual directory synchronization.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The directory sync request
//
// Returns:
//   - *DirectorySyncResponse: The response containing the sync results
//   - error: Error if the directory sync fails
func (dm *DirectoryManager) SyncDirectory(ctx context.Context, request *DirectorySyncRequest) (*DirectorySyncResponse, error) {
	dm.logger.Debugf("Syncing directory in session %s: %s to %s (%s)", request.SessionID, request.SourcePath, request.DestPath, request.Direction)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Record the start time for measuring duration
	startTime := time.Now()

	// Synchronize the directory
	result, err := dm.langOps.SyncDirectory(ctx, session.ContainerID, request.SourcePath, request.DestPath, request.Direction, request.Delete, request.PreservePerms)
	if err != nil {
		return nil, fmt.Errorf("failed to sync directory: %w", err)
	}

	// Calculate the duration of the sync operation
	duration := time.Since(startTime).Milliseconds()

	// Record metrics for the directory sync operation
	switch request.Direction {
	case TransferDirectionHostToContainer:
		dm.metrics.RecordDirectorySyncHostToContainer(result.Size)
	case TransferDirectionContainerToHost:
		dm.metrics.RecordDirectorySyncContainerToHost(result.Size)
	}

	dm.logger.Debugf("Synced directory in session %s: %s to %s (%s) (%d bytes, %d files, %d dirs, %d updated, %d created, %d deleted)",
		request.SessionID, request.SourcePath, request.DestPath, request.Direction,
		result.Size, result.FileCount, result.DirCount, result.UpdatedCount, result.CreatedCount, result.DeletedCount)
	return &DirectorySyncResponse{
		Success:      true,
		SourcePath:   request.SourcePath,
		DestPath:     request.DestPath,
		Direction:    request.Direction,
		Size:         result.Size,
		FileCount:    result.FileCount,
		DirCount:     result.DirCount,
		DeletedCount: result.DeletedCount,
		UpdatedCount: result.UpdatedCount,
		CreatedCount: result.CreatedCount,
		Duration:     duration,
		Metadata:     request.Metadata,
	}, nil
}

// WatchDirectory sets up monitoring for changes to a directory in a container.
// It delegates to the language operations to perform the actual directory watching.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to watch the directory in
//   - path: Path of the directory to watch
//   - events: Channel to receive directory change events
//
// Returns:
//   - error: Error if setting up the directory watch fails
func (dm *DirectoryManager) WatchDirectory(ctx context.Context, sessionID, path string, events <-chan languages.DirectoryChangeEvent) error {
	dm.logger.Debugf("Watching directory in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return fmt.Errorf("session is not active: %s", session.State)
	}

	// Set up directory monitoring
	if err := dm.langOps.WatchDirectory(ctx, session.ContainerID, path, events); err != nil {
		return fmt.Errorf("failed to watch directory: %w", err)
	}

	dm.logger.Debugf("Watching directory in session %s: %s", sessionID, path)
	return nil
}

// GetDirectoryTree retrieves a tree representation of a directory in a container.
// It delegates to the language operations to perform the actual tree generation.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to get the directory tree for
//   - path: Path of the directory to get the tree for
//   - maxDepth: Maximum depth of the tree to generate
//
// Returns:
//   - map[string]interface{}: The directory tree representation
//   - error: Error if getting the directory tree fails
func (dm *DirectoryManager) GetDirectoryTree(ctx context.Context, sessionID, path string, maxDepth int) (map[string]interface{}, error) {
	dm.logger.Debugf("Getting directory tree in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Get the directory tree representation
	tree, err := dm.langOps.GetDirectoryTree(ctx, session.ContainerID, path, maxDepth)
	if err != nil {
		return nil, fmt.Errorf("failed to get directory tree: %w", err)
	}

	dm.logger.Debugf("Got directory tree in session %s: %s", sessionID, path)
	return tree, nil
}

// FindFiles finds files in a directory that match a specific pattern.
// It delegates to the language operations to perform the actual file search.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to search for files in
//   - path: Path of the directory to search in
//   - pattern: Pattern to match against file names
//   - recursive: Whether to search subdirectories recursively
//
// Returns:
//   - []string: List of file paths that match the pattern
//   - error: Error if the file search fails
func (dm *DirectoryManager) FindFiles(ctx context.Context, sessionID, path, pattern string, recursive bool) ([]string, error) {
	dm.logger.Debugf("Finding files in session %s: %s pattern: %s", sessionID, path, pattern)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Find files matching the pattern
	files, err := dm.langOps.FindFiles(ctx, session.ContainerID, path, pattern, recursive)
	if err != nil {
		return nil, fmt.Errorf("failed to find files: %w", err)
	}

	dm.logger.Debugf("Found %d files in session %s: %s pattern: %s", len(files), sessionID, path, pattern)
	return files, nil
}

// GetDirectoryUsage retrieves the disk usage statistics for a directory in a container.
// It delegates to the language operations to perform the actual usage calculation.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to get the directory usage for
//   - path: Path of the directory to get the usage for
//
// Returns:
//   - map[string]interface{}: The directory usage statistics
//   - error: Error if getting the directory usage fails
func (dm *DirectoryManager) GetDirectoryUsage(ctx context.Context, sessionID, path string) (map[string]interface{}, error) {
	dm.logger.Debugf("Getting directory usage in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Get the directory usage statistics
	usage, err := dm.langOps.GetDirectoryUsage(ctx, session.ContainerID, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get directory usage: %w", err)
	}

	dm.logger.Debugf("Got directory usage in session %s: %s", sessionID, path)
	return usage, nil
}

// CompareDirectories compares the contents of two directories in a container.
// It delegates to the language operations to perform the actual directory comparison.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to compare directories in
//   - path1: Path of the first directory to compare
//   - path2: Path of the second directory to compare
//
// Returns:
//   - map[string]interface{}: The directory comparison results
//   - error: Error if the directory comparison fails
func (dm *DirectoryManager) CompareDirectories(ctx context.Context, sessionID, path1, path2 string) (map[string]interface{}, error) {
	dm.logger.Debugf("Comparing directories in session %s: %s and %s", sessionID, path1, path2)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Compare the directories
	comparison, err := dm.langOps.CompareDirectories(ctx, session.ContainerID, path1, path2)
	if err != nil {
		return nil, fmt.Errorf("failed to compare directories: %w", err)
	}

	dm.logger.Debugf("Compared directories in session %s: %s and %s", sessionID, path1, path2)
	return comparison, nil
}

// ArchiveDirectory creates an archive of a directory in a container.
// It delegates to the language operations to perform the actual archiving.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to archive the directory in
//   - path: Path of the directory to archive
//   - archivePath: Path where the archive will be created
//   - format: Archive format (e.g., "tar", "zip", "gzip")
//
// Returns:
//   - *DirectoryResponse: The response indicating success or failure
//   - error: Error if the directory archiving fails
func (dm *DirectoryManager) ArchiveDirectory(ctx context.Context, sessionID, path, archivePath, format string) (*DirectoryResponse, error) {
	dm.logger.Debugf("Archiving directory in session %s: %s to %s (%s)", sessionID, path, archivePath, format)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Archive the directory
	if err := dm.langOps.ArchiveDirectory(ctx, session.ContainerID, path, archivePath, format); err != nil {
		return nil, fmt.Errorf("failed to archive directory: %w", err)
	}

	dm.logger.Debugf("Archived directory in session %s: %s to %s (%s)", sessionID, path, archivePath, format)
	return &DirectoryResponse{
		Success: true,
		Path:    archivePath,
	}, nil
}

// ExtractArchive extracts an archive to a directory in a container.
// It delegates to the language operations to perform the actual extraction.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to extract the archive in
//   - archivePath: Path of the archive to extract
//   - destPath: Destination path for the extracted files
//
// Returns:
//   - *DirectoryResponse: The response indicating success or failure
//   - error: Error if the archive extraction fails
func (dm *DirectoryManager) ExtractArchive(ctx context.Context, sessionID, archivePath, destPath string) (*DirectoryResponse, error) {
	dm.logger.Debugf("Extracting archive in session %s: %s to %s", sessionID, archivePath, destPath)

	// Get the session to retrieve the container ID
	session, err := dm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Extract the archive
	if err := dm.langOps.ExtractArchive(ctx, session.ContainerID, archivePath, destPath); err != nil {
		return nil, fmt.Errorf("failed to extract archive: %w", err)
	}

	dm.logger.Debugf("Extracted archive in session %s: %s to %s", sessionID, archivePath, destPath)
	return &DirectoryResponse{
		Success: true,
		Path:    destPath,
	}, nil
}

// DirectoryResponse represents the response to a directory operation request.
// It contains the results of the directory operation.
type DirectoryResponse struct {
	Success    bool              `json:"success"`     // Whether the operation was successful
	Path       string            `json:"path"`        // Path of the directory that was operated on
	Permission string            `json:"permission,omitempty"` // Directory permissions (for create operations)
	Error      string            `json:"error,omitempty"` // Error message if the operation failed
	Metadata   map[string]string `json:"metadata,omitempty"` // Additional metadata about the operation
}

// normalizePath normalizes a file path to a consistent format.
// It cleans the path and ensures it starts with a forward slash.
//
// Parameters:
//   - path: The path to normalize
//
// Returns:
//   - string: The normalized path
func (dm *DirectoryManager) normalizePath(path string) string {
	// Clean the path to remove any redundant elements
	path = filepath.Clean(path)
	
	// Ensure the path starts with a forward slash
	// This is required for absolute paths in the container
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	
	return path
}

// validatePath validates a file path for security and correctness.
// It checks for empty paths, path traversal attempts, and ensures the path is absolute.
//
// Parameters:
//   - path: The path to validate
//
// Returns:
//   - error: Error if the path is invalid
func (dm *DirectoryManager) validatePath(path string) error {
	// Check for empty path
	if path == "" {
		return fmt.Errorf("path cannot be empty")
	}
	
	// Check for path traversal attempts
	// This prevents directory traversal attacks
	if strings.Contains(path, "..") {
		return fmt.Errorf("path traversal not allowed: %s", path)
	}
	
	// Check for absolute path requirement
	// All paths in the container must be absolute
	if !strings.HasPrefix(path, "/") {
		return fmt.Errorf("path must be absolute: %s", path)
	}
	
	return nil
}

// isSubpath checks if a path is a subpath of another path.
// This is useful for validating that a path is within a specific directory.
//
// Parameters:
//   - path: The path to check
//   - base: The base path to check against
//
// Returns:
//   - bool: True if path is a subpath of base, false otherwise
func (dm *DirectoryManager) isSubpath(path, base string) bool {
	// Get the relative path from base to path
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return false
	}
	
	// Check if the relative path doesn't start with ".." and is not absolute
	// This ensures that the path is a subpath of the base
	return !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)
}