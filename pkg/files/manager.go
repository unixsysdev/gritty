// Package files provides functionality for managing file operations between host and containers.
// It handles file reading, writing, transferring, and directory operations in the sandbox environment.
package files

import (
	"context"
	"fmt"
	"io"
	"os"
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

// FileManager manages file operations between the host system and Docker containers.
// It provides functionality for reading, writing, transferring files, and managing directories.
type FileManager struct {
	config        *config.SandboxConfig      // Configuration for sandbox behavior
	logger        *logging.Logger            // Logger for file operations
	metrics       *metrics.MetricsCollector  // Metrics collector for file operation statistics
	sessionMgr    *sessions.SessionManager   // Manager for sandbox sessions
	langOps       *languages.LanguageOperations // Operations for language-specific file operations
	stateMgr      *sessions.StateManager     // Manager for session state
	fileTransfers map[string]*FileTransfer   // Map of transfer ID to file transfer information
	mutex         sync.RWMutex              // Mutex for thread-safe access to file transfers
}

// FileTransfer represents an ongoing file transfer between host and container.
// It tracks the transfer details, state, and progress.
type FileTransfer struct {
	ID           string              // Unique identifier for the transfer
	SessionID    string              // ID of the session the transfer is for
	ContainerID  string              // ID of the container involved in the transfer
	SourcePath   string              // Source path of the file being transferred
	DestPath     string              // Destination path of the file being transferred
	Direction    TransferDirection   // Direction of the transfer (host to container or vice versa)
	State        TransferState       // Current state of the transfer
	Progress     int64               // Progress of the transfer in bytes
	Size         int64               // Total size of the file being transferred
	StartTime    time.Time           // Timestamp when the transfer started
	EndTime      time.Time           // Timestamp when the transfer ended
	Error        string              // Error message if the transfer failed
	Metadata     map[string]string   // Additional metadata about the transfer
	Mutex        sync.RWMutex        // Mutex for thread-safe access to transfer fields
}

// TransferDirection represents the direction of a file transfer.
type TransferDirection string

const (
	// TransferDirectionHostToContainer indicates transfer from host to container
	TransferDirectionHostToContainer TransferDirection = "host-to-container"
	// TransferDirectionContainerToHost indicates transfer from container to host
	TransferDirectionContainerToHost TransferDirection = "container-to-host"
)

// TransferState represents the current state of a file transfer.
type TransferState string

const (
	// TransferStateCreated indicates the transfer has been created but not started
	TransferStateCreated    TransferState = "created"
	// TransferStateInProgress indicates the transfer is currently in progress
	TransferStateInProgress TransferState = "in-progress"
	// TransferStateCompleted indicates the transfer has completed successfully
	TransferStateCompleted  TransferState = "completed"
	// TransferStateFailed indicates the transfer has failed
	TransferStateFailed     TransferState = "failed"
	// TransferStateCancelled indicates the transfer was cancelled
	TransferStateCancelled  TransferState = "cancelled"
)

// FileRequest represents a request for a file operation.
// It contains all the information needed to perform file operations.
type FileRequest struct {
	SessionID   string            `json:"sessionId"`   // ID of the session for the operation
	Path        string            `json:"path"`        // Path of the file to operate on
	Content     string            `json:"content,omitempty"` // Content to write to the file (for write operations)
	Permissions string            `json:"permissions,omitempty"` // File permissions (for write and create operations)
	Metadata    map[string]string `json:"metadata,omitempty"` // Additional metadata for the operation
}

// FileResponse represents the response to a file operation request.
// It contains the results of the file operation.
type FileResponse struct {
	Success    bool              `json:"success"`     // Whether the operation was successful
	Path       string            `json:"path"`        // Path of the file that was operated on
	Size       int64             `json:"size,omitempty"` // Size of the file in bytes
	Content    string            `json:"content,omitempty"` // Content of the file (for read operations)
	Permission string            `json:"permission,omitempty"` // File permissions
	Metadata   map[string]string `json:"metadata,omitempty"` // Additional metadata about the file
	Error      string            `json:"error,omitempty"` // Error message if the operation failed
}

// FileTransferRequest represents a request for a file transfer.
// It contains all the information needed to initiate a file transfer.
type FileTransferRequest struct {
	SessionID   string            `json:"sessionId"`   // ID of the session for the transfer
	SourcePath  string            `json:"sourcePath"`  // Source path of the file to transfer
	DestPath    string            `json:"destPath"`    // Destination path of the file to transfer
	Direction   TransferDirection `json:"direction"`   // Direction of the transfer
	Metadata    map[string]string `json:"metadata"`    // Additional metadata for the transfer
}

// FileTransferResponse represents the response to a file transfer request.
// It contains the details of the initiated file transfer.
type FileTransferResponse struct {
	TransferID  string                `json:"transferId"`   // ID of the transfer
	SessionID   string                `json:"sessionId"`    // ID of the session the transfer is for
	SourcePath  string                `json:"sourcePath"`   // Source path of the file being transferred
	DestPath    string                `json:"destPath"`     // Destination path of the file being transferred
	Direction   TransferDirection     `json:"direction"`    // Direction of the transfer
	State       TransferState         `json:"state"`        // Current state of the transfer
	Progress    int64                 `json:"progress"`     // Progress of the transfer in bytes
	Size        int64                 `json:"size,omitempty"` // Total size of the file being transferred
	Duration    int64                 `json:"duration,omitempty"` // Duration of the transfer in milliseconds
	Error       string                `json:"error,omitempty"` // Error message if the transfer failed
	Metadata    map[string]string     `json:"metadata,omitempty"` // Additional metadata about the transfer
}

// NewFileManager creates a new file manager with the provided dependencies.
// It initializes the file transfer store and sets up the manager for file operations.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for file operations
//   - metrics: Metrics collector for file operation statistics
//   - sessionMgr: Manager for sandbox sessions
//   - langOps: Operations for language-specific file operations
//   - stateMgr: Manager for session state
//
// Returns:
//   - *FileManager: A new file manager instance
func NewFileManager(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	langOps *languages.LanguageOperations,
	stateMgr *sessions.StateManager,
) *FileManager {
	// Create a new file manager instance
	fm := &FileManager{
		config:        cfg,
		logger:        logger,
		metrics:       metrics,
		sessionMgr:    sessionMgr,
		langOps:       langOps,
		stateMgr:      stateMgr,
		fileTransfers: make(map[string]*FileTransfer),
	}

	logger.Info("File manager initialized successfully")
	return fm
}

// ReadFile reads a file from a container and returns its content.
// It creates a temporary file on the host, copies the file from the container,
// reads the content, and then cleans up the temporary file.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to read the file from
//   - path: Path of the file to read
//
// Returns:
//   - *FileResponse: The response containing the file content and metadata
//   - error: Error if the file read fails
func (fm *FileManager) ReadFile(ctx context.Context, sessionID, path string) (*FileResponse, error) {
	fm.logger.Debugf("Reading file from session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := fm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Create a temporary file on the host to store the file content
	tempFile, err := os.CreateTemp("", "sandbox-file-")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	tempFile.Close()

	// Copy the file from the container to the temporary file on the host
	if err := fm.langOps.CopyFileFromContainer(ctx, session.ContainerID, path, tempPath); err != nil {
		os.Remove(tempPath)
		return nil, fmt.Errorf("failed to copy file from container: %w", err)
	}
	defer os.Remove(tempPath)

	// Read the content of the temporary file
	content, err := os.ReadFile(tempPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Get information about the file
	fileInfo, err := os.Stat(tempPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	// Get the file permissions in octal format
	permissions := fmt.Sprintf("%04o", fileInfo.Mode().Perm())

	// Record metrics for the file read operation
	fm.metrics.RecordFileRead(session.Language, fileInfo.Size())

	fm.logger.Debugf("Read file from session %s: %s (%d bytes)", sessionID, path, fileInfo.Size())
	return &FileResponse{
		Success:    true,
		Path:       path,
		Size:       fileInfo.Size(),
		Content:    string(content),
		Permission: permissions,
	}, nil
}

// WriteFile writes content to a file in a container.
// It creates a temporary file on the host with the content and permissions,
// copies the file to the container, and then cleans up the temporary file.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to write the file to
//   - path: Path of the file to write
//   - content: Content to write to the file
//   - permissions: File permissions to set (in octal format)
//
// Returns:
//   - *FileResponse: The response containing the file metadata
//   - error: Error if the file write fails
func (fm *FileManager) WriteFile(ctx context.Context, sessionID, path, content, permissions string) (*FileResponse, error) {
	fm.logger.Debugf("Writing file to session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := fm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Create a temporary file on the host to write the content
	tempFile, err := os.CreateTemp("", "sandbox-file-")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary file: %w", err)
	}
	tempPath := tempFile.Name()

	// Write the content to the temporary file
	if _, err := tempFile.WriteString(content); err != nil {
		tempFile.Close()
		os.Remove(tempPath)
		return nil, fmt.Errorf("failed to write to temporary file: %w", err)
	}
	tempFile.Close()

	// Set file permissions if provided
	if permissions != "" {
		// Parse the permission string to a file mode
		var perm os.FileMode
		if _, err := fmt.Sscanf(permissions, "%o", &perm); err == nil {
			if err := os.Chmod(tempPath, perm); err != nil {
				os.Remove(tempPath)
				return nil, fmt.Errorf("failed to set file permissions: %w", err)
			}
		}
	}

	// Get information about the temporary file
	fileInfo, err := os.Stat(tempPath)
	if err != nil {
		os.Remove(tempPath)
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	// Copy the temporary file to the container
	if err := fm.langOps.CopyFile(ctx, session.ContainerID, tempPath, path); err != nil {
		os.Remove(tempPath)
		return nil, fmt.Errorf("failed to copy file to container: %w", err)
	}
	defer os.Remove(tempPath)

	// Update the session state with the new file information
	fm.stateMgr.AddSessionFile(
		sessionID,
		path,
		fileInfo.Size(),
		time.Now(),
		fm.calculateChecksum(content),
		permissions,
		fm.isExecutable(content),
	)

	// Record metrics for the file write operation
	fm.metrics.RecordFileWrite(session.Language, fileInfo.Size())

	fm.logger.Debugf("Wrote file to session %s: %s (%d bytes)", sessionID, path, fileInfo.Size())
	return &FileResponse{
		Success:    true,
		Path:       path,
		Size:       fileInfo.Size(),
		Permission: permissions,
	}, nil
}

// DeleteFile deletes a file from a container.
// It executes an rm command in the container to delete the file and updates the session state.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to delete the file from
//   - path: Path of the file to delete
//
// Returns:
//   - *FileResponse: The response indicating success or failure
//   - error: Error if the file deletion fails
func (fm *FileManager) DeleteFile(ctx context.Context, sessionID, path string) (*FileResponse, error) {
	fm.logger.Debugf("Deleting file from session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := fm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Execute an rm command in the container to delete the file
	rmCmd := []string{"rm", "-f", path}
	result, err := fm.langOps.ExecuteCommand(ctx, session.ContainerID, "rm", rmCmd, nil, nil, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to delete file: %w", err)
	}

	if result.ExitCode != 0 {
		return nil, fmt.Errorf("failed to delete file: exit code %d", result.ExitCode)
	}

	// Update the session state to remove the file
	fm.stateMgr.DeleteSessionFile(sessionID, path)

	// Record metrics for the file delete operation
	fm.metrics.RecordFileDelete(session.Language)

	fm.logger.Debugf("Deleted file from session %s: %s", sessionID, path)
	return &FileResponse{
		Success: true,
		Path:    path,
	}, nil
}

// ListFiles lists the files in a directory in a container.
// It delegates to the language operations to perform the actual file listing.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to list files in
//   - path: Path of the directory to list
//
// Returns:
//   - []string: List of file names in the directory
//   - error: Error if the file listing fails
func (fm *FileManager) ListFiles(ctx context.Context, sessionID, path string) ([]string, error) {
	fm.logger.Debugf("Listing files in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := fm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// List the files in the specified directory
	files, err := fm.langOps.ListFiles(ctx, session.ContainerID, path)
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	fm.logger.Debugf("Listed %d files in session %s: %s", len(files), sessionID, path)
	return files, nil
}

// CreateDirectory creates a directory in a container.
// It executes a mkdir command in the container to create the directory with optional permissions.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to create the directory in
//   - path: Path of the directory to create
//   - permissions: Directory permissions to set (in octal format)
//
// Returns:
//   - *FileResponse: The response indicating success or failure
//   - error: Error if the directory creation fails
func (fm *FileManager) CreateDirectory(ctx context.Context, sessionID, path string, permissions string) (*FileResponse, error) {
	fm.logger.Debugf("Creating directory in session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := fm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Execute a mkdir command in the container to create the directory
	mkdirCmd := []string{"mkdir", "-p", path}
	if permissions != "" {
		// If permissions are provided, include them in the command
		mkdirCmd = []string{"mkdir", "-p", "-m", permissions, path}
	}

	result, err := fm.langOps.ExecuteCommand(ctx, session.ContainerID, "mkdir", mkdirCmd, nil, nil, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	if result.ExitCode != 0 {
		return nil, fmt.Errorf("failed to create directory: exit code %d", result.ExitCode)
	}

	fm.logger.Debugf("Created directory in session %s: %s", sessionID, path)
	return &FileResponse{
		Success:    true,
		Path:       path,
		Permission: permissions,
	}, nil
}

// DeleteDirectory deletes a directory from a container.
// It executes an rm command in the container to delete the directory and its contents.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to delete the directory from
//   - path: Path of the directory to delete
//
// Returns:
//   - *FileResponse: The response indicating success or failure
//   - error: Error if the directory deletion fails
func (fm *FileManager) DeleteDirectory(ctx context.Context, sessionID, path string) (*FileResponse, error) {
	fm.logger.Debugf("Deleting directory from session %s: %s", sessionID, path)

	// Get the session to retrieve the container ID
	session, err := fm.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Execute an rm command in the container to delete the directory and its contents
	rmCmd := []string{"rm", "-rf", path}
	result, err := fm.langOps.ExecuteCommand(ctx, session.ContainerID, "rm", rmCmd, nil, nil, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("failed to delete directory: %w", err)
	}

	if result.ExitCode != 0 {
		return nil, fmt.Errorf("failed to delete directory: exit code %d", result.ExitCode)
	}

	fm.logger.Debugf("Deleted directory from session %s: %s", sessionID, path)
	return &FileResponse{
		Success: true,
		Path:    path,
	}, nil
}

// TransferFile initiates a file transfer between the host and a container.
// It creates a file transfer record and starts a goroutine to perform the transfer.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The file transfer request
//
// Returns:
//   - *FileTransferResponse: The response containing the transfer details
//   - error: Error if the transfer initiation fails
func (fm *FileManager) TransferFile(ctx context.Context, request *FileTransferRequest) (*FileTransferResponse, error) {
	fm.logger.Debugf("Transferring file from %s to %s for session %s", request.SourcePath, request.DestPath, request.SessionID)

	// Get the session to retrieve the container ID
	session, err := fm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Generate a unique ID for the transfer
	transferID := fm.generateTransferID()

	// Create a file transfer record
	transfer := &FileTransfer{
		ID:          transferID,
		SessionID:   request.SessionID,
		ContainerID: session.ContainerID,
		SourcePath:  request.SourcePath,
		DestPath:    request.DestPath,
		Direction:   request.Direction,
		State:       TransferStateCreated,
		StartTime:   time.Now(),
		Metadata:    make(map[string]string),
	}

	// Copy metadata from the request to the transfer
	if request.Metadata != nil {
		for k, v := range request.Metadata {
			transfer.Metadata[k] = v
		}
	}

	// Store the transfer in the file transfers map
	fm.mutex.Lock()
	fm.fileTransfers[transferID] = transfer
	fm.mutex.Unlock()

	// Start a goroutine to perform the file transfer
	// This allows the transfer to run asynchronously while the function returns immediately
	go fm.performFileTransfer(ctx, transferID)

	// Record metrics for the transfer initiation
	switch request.Direction {
	case TransferDirectionHostToContainer:
		fm.metrics.RecordFileTransferHostToContainer()
	case TransferDirectionContainerToHost:
		fm.metrics.RecordFileTransferContainerToHost()
	}

	fm.logger.Debugf("Started file transfer: %s for session %s", transferID, request.SessionID)
	return &FileTransferResponse{
		TransferID: transferID,
		SessionID:  request.SessionID,
		SourcePath: request.SourcePath,
		DestPath:   request.DestPath,
		Direction:  request.Direction,
		State:      TransferStateCreated,
	}, nil
}

// GetFileTransfer retrieves a file transfer by its ID.
// This returns the transfer information if it exists.
//
// Parameters:
//   - transferID: ID of the transfer to retrieve
//
// Returns:
//   - *FileTransfer: The file transfer information if found
//   - error: Error if the transfer is not found
func (fm *FileManager) GetFileTransfer(transferID string) (*FileTransfer, error) {
	// Acquire a read lock to ensure thread-safe access to the file transfers map
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	// Retrieve the transfer from the map
	transfer, exists := fm.fileTransfers[transferID]
	if !exists {
		return nil, fmt.Errorf("file transfer not found: %s", transferID)
	}

	return transfer, nil
}

// GetFileTransfersBySession retrieves all file transfers associated with a specific session.
// This returns a map of transfer ID to transfer information for the session.
//
// Parameters:
//   - sessionID: ID of the session to get transfers for
//
// Returns:
//   - map[string]*FileTransfer: Map of transfer ID to transfer information
func (fm *FileManager) GetFileTransfersBySession(sessionID string) map[string]*FileTransfer {
	// Acquire a read lock to ensure thread-safe access to the file transfers map
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	// Create a new map to store the transfers for the session
	transfers := make(map[string]*FileTransfer)
	for id, transfer := range fm.fileTransfers {
		if transfer.SessionID == sessionID {
			transfers[id] = transfer
		}
	}

	return transfers
}

// CancelFileTransfer cancels an active file transfer by updating its state.
// This stops the transfer if it's still in progress.
//
// Parameters:
//   - transferID: ID of the transfer to cancel
//
// Returns:
//   - error: Error if the cancellation fails
func (fm *FileManager) CancelFileTransfer(transferID string) error {
	fm.logger.Debugf("Cancelling file transfer: %s", transferID)

	// Get the transfer to cancel
	transfer, err := fm.GetFileTransfer(transferID)
	if err != nil {
		return fmt.Errorf("failed to get file transfer: %w", err)
	}

	// Check if the transfer is already in a terminal state
	if transfer.State == TransferStateCompleted || transfer.State == TransferStateFailed || transfer.State == TransferStateCancelled {
		return fmt.Errorf("file transfer is already completed: %s", transfer.State)
	}

	// Update the transfer state to indicate it was cancelled
	transfer.Mutex.Lock()
	transfer.State = TransferStateCancelled
	transfer.EndTime = time.Now()
	transfer.Mutex.Unlock()

	fm.logger.Infof("Cancelled file transfer: %s", transferID)
	return nil
}

// CleanupFileTransfers removes completed, failed, or cancelled file transfers that are older than a specified duration.
// This prevents memory leaks by cleaning up transfer data that is no longer needed.
func (fm *FileManager) CleanupFileTransfers() {
	fm.logger.Debugf("Cleaning up file transfers")

	// Acquire a write lock to ensure thread-safe access to the file transfers map
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	// Get the current time for comparison
	now := time.Now()
	cleaned := 0

	// Iterate through all transfers and remove those that are completed, failed, or cancelled and older than 1 hour
	for id, transfer := range fm.fileTransfers {
		// Acquire a read lock to access the transfer state and end time
		transfer.Mutex.RLock()
		state := transfer.State
		endTime := transfer.EndTime
		transfer.Mutex.RUnlock()

		// Check if the transfer is in a terminal state and older than 1 hour
		if (state == TransferStateCompleted || state == TransferStateFailed || state == TransferStateCancelled) &&
			!endTime.IsZero() && now.Sub(endTime) > time.Hour {
			delete(fm.fileTransfers, id)
			cleaned++
		}
	}

	// Log the number of cleaned transfers if any were found
	if cleaned > 0 {
		fm.logger.Infof("Cleaned up %d file transfers", cleaned)
	}
}

// performFileTransfer is the internal method that performs the actual file transfer.
// It handles both host-to-container and container-to-host transfers.
//
// Parameters:
//   - ctx: Context for the operation
//   - transferID: ID of the transfer to perform
func (fm *FileManager) performFileTransfer(ctx context.Context, transferID string) {
	// Get the transfer to perform
	transfer, err := fm.GetFileTransfer(transferID)
	if err != nil {
		fm.logger.Errorf("Failed to get file transfer: %v", err)
		return
	}

	// Update the transfer state to indicate it's in progress
	transfer.Mutex.Lock()
	transfer.State = TransferStateInProgress
	transfer.Mutex.Unlock()

	// Perform the transfer based on the direction
	var err error
	var size int64

	switch transfer.Direction {
	case TransferDirectionHostToContainer:
		// Transfer from host to container
		err = fm.langOps.CopyFile(ctx, transfer.ContainerID, transfer.SourcePath, transfer.DestPath)
		if err == nil {
			// Get the file size if the transfer succeeded
			if fileInfo, err := os.Stat(transfer.SourcePath); err == nil {
				size = fileInfo.Size()
			}
		}
	case TransferDirectionContainerToHost:
		// Transfer from container to host
		err = fm.langOps.CopyFileFromContainer(ctx, transfer.ContainerID, transfer.SourcePath, transfer.DestPath)
		if err == nil {
			// Get the file size if the transfer succeeded
			if fileInfo, err := os.Stat(transfer.DestPath); err == nil {
				size = fileInfo.Size()
			}
		}
	default:
		// Handle invalid transfer direction
		err = fmt.Errorf("invalid transfer direction: %s", transfer.Direction)
	}

	// Update the transfer state based on the result
	transfer.Mutex.Lock()
	if err != nil {
		transfer.State = TransferStateFailed
		transfer.Error = err.Error()
	} else {
		transfer.State = TransferStateCompleted
		transfer.Size = size
	}
	transfer.EndTime = time.Now()
	transfer.Mutex.Unlock()

	// Record metrics for the transfer
	if err != nil {
		fm.metrics.RecordFileTransferFailed()
	} else {
		switch transfer.Direction {
		case TransferDirectionHostToContainer:
			fm.metrics.RecordFileTransferHostToContainerCompleted(size)
		case TransferDirectionContainerToHost:
			fm.metrics.RecordFileTransferContainerToHostCompleted(size)
		}
	}

	if err != nil {
		fm.logger.Errorf("File transfer failed: %s, error: %v", transferID, err)
	} else {
		fm.logger.Debugf("File transfer completed: %s, size: %d bytes", transferID, size)
	}
}

// generateTransferID generates a unique identifier for a file transfer.
// It uses the current Unix timestamp in nanoseconds to ensure uniqueness.
//
// Returns:
//   - string: A unique transfer ID
func (fm *FileManager) generateTransferID() string {
	// TODO: Implement a more sophisticated ID generation mechanism
	// This should include a UUID or a more robust method to ensure uniqueness
	return fmt.Sprintf("transfer-%d", time.Now().UnixNano())
}

// calculateChecksum calculates a simple checksum for file content.
// This is a basic implementation that uses the content length as a checksum.
// In a production environment, a proper hash function like SHA-256 should be used.
//
// Parameters:
//   - content: The content to calculate the checksum for
//
// Returns:
//   - string: The calculated checksum
func (fm *FileManager) calculateChecksum(content string) string {
	// TODO: Implement a more sophisticated checksum mechanism
	// This should use a proper hash function like SHA-256 or MD5 for better integrity checking
	// Simple checksum implementation using content length
	// In a real implementation, you would use a proper hash function like SHA-256
	return fmt.Sprintf("%x", len(content))
}

// isExecutable checks if file content appears to be executable.
// This is a simple implementation that looks for common executable patterns.
// In a production environment, more sophisticated detection should be used.
//
// Parameters:
//   - content: The content to check
//
// Returns:
//   - bool: True if the content appears to be executable, false otherwise
func (fm *FileManager) isExecutable(content string) bool {
	// TODO: Implement a more sophisticated executable detection mechanism
	// This should check file permissions, magic numbers, and more detailed content analysis
	// Simple check for executable content based on common patterns
	// In a real implementation, you would use more sophisticated detection
	return strings.Contains(content, "#!") || strings.Contains(content, "main") || strings.Contains(content, "def ")
}

// GetFileTransferCount returns the total number of file transfers currently tracked.
// This includes transfers in all states (created, in-progress, completed, failed, cancelled).
//
// Returns:
//   - int: The total number of file transfers
func (fm *FileManager) GetFileTransferCount() int {
	// Acquire a read lock to ensure thread-safe access to the file transfers map
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	return len(fm.fileTransfers)
}

// GetFileTransferCountByState returns the number of file transfers in a specific state.
// This allows monitoring the distribution of transfers across different states.
//
// Parameters:
//   - state: The transfer state to count
//
// Returns:
//   - int: The number of transfers in the specified state
func (fm *FileManager) GetFileTransferCountByState(state TransferState) int {
	// Acquire a read lock to ensure thread-safe access to the file transfers map
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	count := 0
	for _, transfer := range fm.fileTransfers {
		// Acquire a read lock to access the transfer state
		transfer.Mutex.RLock()
		if transfer.State == state {
			count++
		}
		transfer.Mutex.RUnlock()
	}

	return count
}

// GetFileTransferCountByDirection returns the number of file transfers of a specific direction.
// This allows tracking the usage frequency of different transfer directions.
//
// Parameters:
//   - direction: The transfer direction to count
//
// Returns:
//   - int: The number of transfers of the specified direction
func (fm *FileManager) GetFileTransferCountByDirection(direction TransferDirection) int {
	// Acquire a read lock to ensure thread-safe access to the file transfers map
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	count := 0
	for _, transfer := range fm.fileTransfers {
		// Acquire a read lock to access the transfer direction
		transfer.Mutex.RLock()
		if transfer.Direction == direction {
			count++
		}
		transfer.Mutex.RUnlock()
	}

	return count
}

// GetFileTransferCountBySession returns the number of file transfers associated with a specific session.
// This allows tracking the activity level of individual sessions.
//
// Parameters:
//   - sessionID: ID of the session to count transfers for
//
// Returns:
//   - int: The number of transfers for the specified session
func (fm *FileManager) GetFileTransferCountBySession(sessionID string) int {
	// Acquire a read lock to ensure thread-safe access to the file transfers map
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	count := 0
	for _, transfer := range fm.fileTransfers {
		if transfer.SessionID == sessionID {
			count++
		}
	}

	return count
}

// GetFileTransferStats returns comprehensive statistics about all file transfers.
// This includes total counts, counts by state, counts by direction, and transfer sizes.
//
// Returns:
//   - map[string]interface{}: A map containing file transfer statistics
func (fm *FileManager) GetFileTransferStats() map[string]interface{} {
	// Create a map to store the statistics
	stats := make(map[string]interface{})

	// Get the total number of transfers
	stats["total"] = fm.GetFileTransferCount()

	// Get the number of transfers in each state
	statsByState := make(map[string]int)
	for _, state := range []TransferState{TransferStateCreated, TransferStateInProgress, TransferStateCompleted, TransferStateFailed, TransferStateCancelled} {
		statsByState[string(state)] = fm.GetFileTransferCountByState(state)
	}
	stats["byState"] = statsByState

	// Get the number of transfers in each direction
	statsByDirection := make(map[string]int)
	for _, direction := range []TransferDirection{TransferDirectionHostToContainer, TransferDirectionContainerToHost} {
		statsByDirection[string(direction)] = fm.GetFileTransferCountByDirection(direction)
	}
	stats["byDirection"] = statsByDirection

	// Calculate the total bytes transferred and the average transfer size
	totalBytes := int64(0)
	completedCount := 0

	fm.mutex.RLock()
	for _, transfer := range fm.fileTransfers {
		// Acquire a read lock to access the transfer state and size
		transfer.Mutex.RLock()
		if transfer.State == TransferStateCompleted {
			totalBytes += transfer.Size
			completedCount++
		}
		transfer.Mutex.RUnlock()
	}
	fm.mutex.RUnlock()

	stats["totalBytes"] = totalBytes
	if completedCount > 0 {
		stats["averageBytes"] = totalBytes / int64(completedCount)
	} else {
		stats["averageBytes"] = int64(0)
	}

	return stats
}

// StartCleanupRoutine starts a background goroutine that periodically cleans up completed file transfers.
// This runs automatically to prevent resource leaks from old transfer data.
//
// Parameters:
//   - interval: The interval at which to run the cleanup
func (fm *FileManager) StartCleanupRoutine(interval time.Duration) {
	// Create a ticker that triggers cleanup at the specified interval
	ticker := time.NewTicker(interval)

	// Start a goroutine to handle cleanup when the ticker fires
	go func() {
		for range ticker.C {
			fm.CleanupFileTransfers()
		}
	}()
}