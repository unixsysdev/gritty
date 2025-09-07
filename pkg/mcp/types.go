// Package mcp defines the data types and structures for the Model Context Protocol (MCP) implementation.
// This package provides the core data structures used throughout the MCP Docker Sandbox Server,
// including request/response types, error definitions, and helper functions for creating protocol messages.
// The MCP protocol is based on JSON-RPC 2.0 and provides a standardized way to interact with
// sandboxed environments for code execution and file operations.
package mcp

import (
	"time" // Import for time-related operations and timestamps
)

// ProtocolVersion represents the current MCP protocol version.
// This constant is used to ensure compatibility between clients and servers.
// TODO: Update this version when making protocol changes.
const ProtocolVersion = "1.0.0"

// MCPRequest represents an incoming MCP request from a client.
// It follows the JSON-RPC 2.0 specification with additional fields for
// metadata and timestamps. This structure is the foundation of all
// client-server communication in the MCP protocol.
type MCPRequest struct {
	// JSONRPC 2.0 fields
	JSONRPC string      `json:"jsonrpc"` // Version of JSON-RPC protocol (must be "2.0")
	ID      interface{} `json:"id"`       // Request identifier for matching responses
	Method  string      `json:"method"`   // Name of the method to be invoked

	// Request-specific parameters
	Params interface{} `json:"params,omitempty"` // Parameters for the method (optional)

	// Metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"` // Additional request metadata

	// Timestamp
	Timestamp time.Time `json:"timestamp"` // When the request was created
}

// MCPResponse represents an MCP response sent to a client.
// It follows the JSON-RPC 2.0 specification with either a Result or Error field,
// but never both. The ID field matches the corresponding request for correlation.
type MCPResponse struct {
	// JSON-RPC 2.0 fields
	JSONRPC string      `json:"jsonrpc"` // Version of JSON-RPC protocol (must be "2.0")
	ID      interface{} `json:"id"`       // Request identifier from the original request

	// Either Result or Error must be present, but not both
	Result interface{} `json:"result,omitempty"` // Result of the method invocation (if successful)
	Error  *MCPError    `json:"error,omitempty"`  // Error information (if unsuccessful)

	// Metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"` // Additional response metadata

	// Timestamp
	Timestamp time.Time `json:"timestamp"` // When the response was created
}

// MCPError represents an MCP protocol error following JSON-RPC 2.0 conventions.
// It provides structured error information with a numeric code, descriptive message,
// and optional data field for additional error context.
type MCPError struct {
	Code    int         `json:"code"`    // Numeric error code
	Message string      `json:"message"` // Human-readable error description
	Data    interface{} `json:"data,omitempty"` // Additional error data (optional)
}

// Error codes define standard error types following JSON-RPC 2.0 conventions,
// with custom extensions for MCP-specific error scenarios. These codes provide
// a standardized way to categorize and handle different types of errors.
const (
	ErrCodeParseError     = -32700 // Invalid JSON was received by the server
	ErrCodeInvalidRequest = -32600 // The JSON sent is not a valid Request object
	ErrCodeMethodNotFound = -32601 // The method does not exist / is not available
	ErrCodeInvalidParams  = -32602 // Invalid method parameter(s)
	ErrCodeInternalError  = -32603 // Internal JSON-RPC error
	ErrCodeServerError    = -32000 // Server error
	ErrCodeAuthError      = -32001 // Authentication error
	ErrCodeSessionError   = -32002 // Session error
	ErrCodeContainerError = -32003 // Container error
	ErrCodeTimeoutError   = -32004 // Timeout error
	ErrCodeResourceError  = -32005 // Resource error
)

// Error messages provide human-readable descriptions for each error code.
// These messages are used when creating error responses to provide context
// about what went wrong to the client.
var (
	ErrMsgParseError     = "Parse error"
	ErrMsgInvalidRequest = "Invalid Request"
	ErrMsgMethodNotFound = "Method not found"
	ErrMsgInvalidParams  = "Invalid params"
	ErrMsgInternalError  = "Internal error"
	ErrMsgServerError    = "Server error"
	ErrMsgAuthError      = "Authentication error"
	ErrMsgSessionError   = "Session error"
	ErrMsgContainerError = "Container error"
	ErrMsgTimeoutError   = "Timeout error"
	ErrMsgResourceError  = "Resource error"
)

// Session management types provide structures for creating, managing, and
// querying sandbox sessions. Sessions represent isolated container environments
// where code can be executed and files can be manipulated.

// CreateSessionRequest represents a request to create a new sandbox session.
// It specifies the programming language environment and optional configuration
// parameters for the isolated container.
type CreateSessionRequest struct {
	Language string                 `json:"language"` // Programming language for the session
	Config   map[string]interface{} `json:"config,omitempty"`   // Additional configuration parameters
	Env      map[string]string      `json:"env,omitempty"`      // Environment variables to set in the container
}

// CreateSessionResponse represents the response to a create session request.
// It contains the session identifier and metadata about the newly created session.
type CreateSessionResponse struct {
	SessionID   string    `json:"sessionId"`   // Unique identifier for the session
	Language    string    `json:"language"`    // Programming language of the session
	ContainerID string    `json:"containerId"` // Docker container ID for the session
	CreatedAt   time.Time `json:"createdAt"`   // When the session was created
	ExpiresAt   time.Time `json:"expiresAt"`   // When the session will expire
}

// GetSessionRequest represents a request to get information about an existing session.
// It requires the session identifier to retrieve the session details.
type GetSessionRequest struct {
	SessionID string `json:"sessionId"` // Unique identifier for the session
}

// GetSessionResponse represents the response to a get session request.
// It contains detailed information about the requested session, including
// its current status and metadata.
type GetSessionResponse struct {
	SessionID   string        `json:"sessionId"`   // Unique identifier for the session
	Language    string        `json:"language"`    // Programming language of the session
	ContainerID string        `json:"containerId"` // Docker container ID for the session
	Status      SessionStatus `json:"status"`      // Current status of the session
	CreatedAt   time.Time     `json:"createdAt"`   // When the session was created
	LastUsed    time.Time     `json:"lastUsed"`    // When the session was last used
	ExpiresAt   time.Time     `json:"expiresAt"`   // When the session will expire
}

// ListSessionsRequest represents a request to list sessions.
// It supports filtering sessions based on various criteria.
type ListSessionsRequest struct {
	Filter SessionFilter `json:"filter,omitempty"` // Filter criteria for sessions
}

// ListSessionsResponse represents the response to a list sessions request.
// It contains a list of sessions matching the filter criteria and a total count.
type ListSessionsResponse struct {
	Sessions []SessionInfo `json:"sessions"` // List of session information
	Total    int           `json:"total"`    // Total number of sessions matching the filter
}

// SessionFilter represents a filter for listing sessions.
// It allows filtering sessions by language, status, creation time, and pagination.
type SessionFilter struct {
	Language   string        `json:"language,omitempty"`    // Filter by programming language
	Status     SessionStatus `json:"status,omitempty"`      // Filter by session status
	CreatedAfter time.Time   `json:"createdAfter,omitempty"` // Filter by creation time (after)
	CreatedBefore time.Time  `json:"createdBefore,omitempty"` // Filter by creation time (before)
	Limit      int           `json:"limit,omitempty"`       // Maximum number of sessions to return
	Offset     int           `json:"offset,omitempty"`      // Number of sessions to skip (for pagination)
}

// SessionInfo represents basic session information returned by list operations.
// It contains a subset of session details suitable for listing.
type SessionInfo struct {
	SessionID string        `json:"sessionId"` // Unique identifier for the session
	Language  string        `json:"language"`  // Programming language of the session
	Status    SessionStatus `json:"status"`    // Current status of the session
	CreatedAt time.Time     `json:"createdAt"` // When the session was created
	LastUsed  time.Time     `json:"lastUsed"`  // When the session was last used
}

// DestroySessionRequest represents a request to destroy a session.
// It requires the session identifier to terminate and clean up the session.
type DestroySessionRequest struct {
	SessionID string `json:"sessionId"` // Unique identifier for the session
}

// DestroySessionResponse represents the response to a destroy session request.
// It indicates whether the session was successfully destroyed.
type DestroySessionResponse struct {
	Success bool `json:"success"` // Whether the session was successfully destroyed
}

// Command execution types provide structures for executing commands and scripts
// within sandbox sessions. These operations allow clients to run code in the
// isolated container environments.

// ExecuteCommandRequest represents a request to execute a command in a session.
// It specifies the command to run along with execution parameters.
type ExecuteCommandRequest struct {
	SessionID string            `json:"sessionId"`   // Unique identifier for the session
	Command   []string          `json:"command"`     // Command and arguments to execute
	Env       map[string]string `json:"env,omitempty"` // Environment variables for the command
	Timeout   int64             `json:"timeout,omitempty"` // Timeout in seconds
	WorkingDir string           `json:"workingDir,omitempty"` // Working directory for command execution
}

// ExecuteCommandResponse represents the response to an execute command request.
// It contains the execution results including output, exit code, and duration.
type ExecuteCommandResponse struct {
	ExitCode   int    `json:"exitCode"`    // Exit code of the command
	Stdout     string `json:"stdout"`      // Standard output from the command
	Stderr     string `json:"stderr"`      // Standard error from the command
	Duration   int64  `json:"durationMs"`  // Duration of command execution in milliseconds
	TimedOut   bool   `json:"timedOut"`    // Whether the command timed out
	Error      string `json:"error,omitempty"` // Error message if command execution failed
}

// ExecuteScriptRequest represents a request to execute a script in a session.
// It allows executing multi-line scripts with optional interpreter specification.
type ExecuteScriptRequest struct {
	SessionID   string            `json:"sessionId"`      // Unique identifier for the session
	Script      string            `json:"script"`         // Script content to execute
	Env         map[string]string `json:"env,omitempty"`   // Environment variables for the script
	Timeout     int64             `json:"timeout,omitempty"` // Timeout in seconds
	WorkingDir  string            `json:"workingDir,omitempty"` // Working directory for script execution
	Interpreter string            `json:"interpreter,omitempty"` // Optional interpreter to use
}

// ExecuteScriptResponse represents the response to an execute script request.
// It contains the execution results similar to command execution.
type ExecuteScriptResponse struct {
	ExitCode   int    `json:"exitCode"`    // Exit code of the script
	Stdout     string `json:"stdout"`      // Standard output from the script
	Stderr     string `json:"stderr"`      // Standard error from the script
	Duration   int64  `json:"durationMs"`  // Duration of script execution in milliseconds
	TimedOut   bool   `json:"timedOut"`    // Whether the script timed out
	Error      string `json:"error,omitempty"` // Error message if script execution failed
}

// File operation types provide structures for file and directory operations
// within sandbox sessions. These operations allow clients to transfer files,
// list directories, and manipulate the filesystem in the isolated containers.

// CopyFilesRequest represents a request to copy files between host and container.
// It supports both upload and transfer directions with optional recursive copying.
type CopyFilesRequest struct {
	SessionID string `json:"sessionId"` // Unique identifier for the session
	Direction string `json:"direction"` // "upload" or "download"
	Source    string `json:"source"`    // Source path for file copy
	Dest      string `json:"dest"`      // Destination path for file copy
	Recursive bool   `json:"recursive,omitempty"` // Whether to copy directories recursively
}

// CopyFilesResponse represents the response to a copy files request.
// It indicates success and provides information about the copied files.
type CopyFilesResponse struct {
	Success bool   `json:"success"`           // Whether the file copy was successful
	Files   []File `json:"files,omitempty"`   // List of copied files
	Error   string `json:"error,omitempty"`   // Error message if copy failed
}

// ListFilesRequest represents a request to list files in a directory.
// It supports recursive listing of directory contents.
type ListFilesRequest struct {
	SessionID string `json:"sessionId"`       // Unique identifier for the session
	Path      string `json:"path"`            // Path to the directory to list
	Recursive bool   `json:"recursive,omitempty"` // Whether to list files recursively
}

// ListFilesResponse represents the response to a list files request.
// It contains a list of files and directories at the specified path.
type ListFilesResponse struct {
	Files []File `json:"files"`           // List of files and directories
	Error string `json:"error,omitempty"` // Error message if listing failed
}

// File represents file information returned by list operations.
// It contains metadata about files and directories in the sandbox.
type File struct {
	Path      string    `json:"path"`      // Full path to the file
	Name      string    `json:"name"`      // Name of the file
	Size      int64     `json:"size"`      // Size of the file in bytes
	Mode      string    `json:"mode"`      // File permissions as a string
	ModTime   time.Time `json:"modTime"`   // Last modification time
	IsDir     bool      `json:"isDir"`     // Whether the file is a directory
	IsSymlink bool      `json:"isSymlink"` // Whether the file is a symbolic link
}

// Language management types provide structures for querying supported languages
// and their configurations. These operations allow clients to discover what
// programming languages are available in the sandbox environment.

// ListLanguagesRequest represents a request to list supported languages.
// It doesn't require any parameters.
type ListLanguagesRequest struct{}

// ListLanguagesResponse represents the response to a list languages request.
// It contains information about all supported programming languages.
type ListLanguagesResponse struct {
	Languages []LanguageInfo `json:"languages"` // List of supported languages
}

// LanguageInfo represents basic information about a supported language.
// It provides metadata about each language including name, description,
// and file extensions associated with the language.
type LanguageInfo struct {
	Name        string   `json:"name"`        // Internal name of the language
	DisplayName string   `json:"displayName"` // Human-readable name of the language
	Description string   `json:"description"` // Description of the language
	Extensions  []string `json:"extensions"`  // File extensions associated with the language
	Version     string   `json:"version,omitempty"` // Version of the language support (optional)
}

// GetLanguageConfigRequest represents a request to get language configuration.
// It requires the language name to retrieve its specific configuration.
type GetLanguageConfigRequest struct {
	Language string `json:"language"` // Name of the language to get config for
}

// GetLanguageConfigResponse represents the response to a get language config request.
// It contains the configuration parameters for the specified language.
type GetLanguageConfigResponse struct {
	Language string                 `json:"language"` // Name of the language
	Config   map[string]interface{} `json:"config"`   // Configuration parameters for the language
}

// SessionStatus represents the current state of a session.
// It is used to track the lifecycle of sandbox sessions from creation to termination.
type SessionStatus string

// Session status constants define the possible states of a session.
// These states help track the lifecycle of sandbox environments.
const (
	SessionStatusCreating   SessionStatus = "creating"   // Session is being created
	SessionStatusActive     SessionStatus = "active"     // Session is ready for use
	SessionStatusInactive   SessionStatus = "inactive"   // Session is temporarily inactive
	SessionStatusTerminated SessionStatus = "terminated" // Session has been terminated
	SessionStatusError      SessionStatus = "error"      // Session is in an error state
)

// Helper functions provide convenient ways to create MCP requests and responses.
// These functions encapsulate the boilerplate of creating properly formatted
// protocol messages with correct timestamps and structure.

// NewMCPRequest creates a new MCP request with the specified parameters.
// It automatically sets the JSON-RPC version and timestamp.
func NewMCPRequest(id interface{}, method string, params interface{}) *MCPRequest {
	// TODO: Add validation for method name
	// TODO: Add support for request metadata
	return &MCPRequest{
		JSONRPC:   "2.0", // Set standard JSON-RPC version
		ID:        id,    // Set request identifier
		Method:    method, // Set method name
		Params:    params, // Set method parameters
		Timestamp: time.Now(), // Set current timestamp
	}
}

// NewMCPResponse creates a new MCP response with the specified parameters.
// It automatically sets the JSON-RPC version and timestamp.
func NewMCPResponse(id interface{}, result interface{}) *MCPResponse {
	// TODO: Add support for response metadata
	// TODO: Add validation for result type
	return &MCPResponse{
		JSONRPC:   "2.0", // Set standard JSON-RPC version
		ID:        id,    // Set request identifier from original request
		Result:    result, // Set result data
		Timestamp: time.Now(), // Set current timestamp
	}
}

// NewMCPErrorResponse creates a new MCP error response with the specified parameters.
// It automatically sets the JSON-RPC version and timestamp.
func NewMCPErrorResponse(id interface{}, code int, message string, data interface{}) *MCPResponse {
	// TODO: Add validation for error code
	// TODO: Add support for error metadata
	return &MCPResponse{
		JSONRPC:   "2.0", // Set standard JSON-RPC version
		ID:        id,    // Set request identifier from original request
		Error: &MCPError{
			Code:    code,    // Set error code
			Message: message, // Set error message
			Data:    data,    // Set optional error data
		},
		Timestamp: time.Now(), // Set current timestamp
	}
}

// NewParseErrorResponse creates a new parse error response.
// This is a convenience function for common JSON parsing errors.
func NewParseErrorResponse(id interface{}) *MCPResponse {
	// TODO: Add support for detailed parse error information
	return NewMCPErrorResponse(id, ErrCodeParseError, ErrMsgParseError, nil)
}

// NewInvalidRequestResponse creates a new invalid request response.
// This is a convenience function for malformed request errors.
func NewInvalidRequestResponse(id interface{}) *MCPResponse {
	// TODO: Add support for detailed validation error information
	return NewMCPErrorResponse(id, ErrCodeInvalidRequest, ErrMsgInvalidRequest, nil)
}

// NewMethodNotFoundResponse creates a new method not found response.
// This is a convenience function for unknown method errors.
func NewMethodNotFoundResponse(id interface{}, method string) *MCPResponse {
	// TODO: Add support for method suggestions
	return NewMCPErrorResponse(id, ErrCodeMethodNotFound, ErrMsgMethodNotFound, method)
}

// NewInvalidParamsResponse creates a new invalid params response.
// This is a convenience function for parameter validation errors.
func NewInvalidParamsResponse(id interface{}, data interface{}) *MCPResponse {
	// TODO: Add support for detailed parameter validation information
	return NewMCPErrorResponse(id, ErrCodeInvalidParams, ErrMsgInvalidParams, data)
}

// NewInternalErrorResponse creates a new internal error response.
// This is a convenience function for server-side errors.
func NewInternalErrorResponse(id interface{}, err error) *MCPResponse {
	// TODO: Add error logging
	// TODO: Add support for error tracking
	return NewMCPErrorResponse(id, ErrCodeInternalError, ErrMsgInternalError, err.Error())
}

// NewServerErrorResponse creates a new server error response.
// This is a convenience function for application-level errors.
func NewServerErrorResponse(id interface{}, message string) *MCPResponse {
	// TODO: Add error logging
	// TODO: Add support for error categorization
	return NewMCPErrorResponse(id, ErrCodeServerError, ErrMsgServerError, message)
}

// NewAuthErrorResponse creates a new authentication error response.
// This is a convenience function for authentication failures.
func NewAuthErrorResponse(id interface{}, message string) *MCPResponse {
	// TODO: Add support for authentication failure details
	// TODO: Add support for authentication method information
	return NewMCPErrorResponse(id, ErrCodeAuthError, ErrMsgAuthError, message)
}

// NewSessionErrorResponse creates a new session error response.
// This is a convenience function for session management errors.
func NewSessionErrorResponse(id interface{}, message string) *MCPResponse {
	// TODO: Add support for session error categorization
	// TODO: Add support for session recovery suggestions
	return NewMCPErrorResponse(id, ErrCodeSessionError, ErrMsgSessionError, message)
}

// NewContainerErrorResponse creates a new container error response.
// This is a convenience function for Docker container errors.
func NewContainerErrorResponse(id interface{}, message string) *MCPResponse {
	// TODO: Add support for container error categorization
	// TODO: Add support for container state information
	return NewMCPErrorResponse(id, ErrCodeContainerError, ErrMsgContainerError, message)
}

// NewTimeoutErrorResponse creates a new timeout error response.
// This is a convenience function for operation timeout errors.
func NewTimeoutErrorResponse(id interface{}, message string) *MCPResponse {
	// TODO: Add support for timeout duration information
	// TODO: Add support for timeout retry suggestions
	return NewMCPErrorResponse(id, ErrCodeTimeoutError, ErrMsgTimeoutError, message)
}

// NewResourceErrorResponse creates a new resource error response.
// This is a convenience function for resource-related errors.
func NewResourceErrorResponse(id interface{}, message string) *MCPResponse {
	// TODO: Add support for resource error categorization
	// TODO: Add support for resource usage information
	return NewMCPErrorResponse(id, ErrCodeResourceError, ErrMsgResourceError, message)
}