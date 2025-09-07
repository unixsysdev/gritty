package mcp

import (
	"fmt"
	"runtime/debug"
	"strings"
)

// ErrorType represents the type of error
type ErrorType string

const (
	ErrorTypeValidation    ErrorType = "validation"
	ErrorTypeAuthentication ErrorType = "authentication"
	ErrorTypeAuthorization  ErrorType = "authorization"
	ErrorTypeNotFound      ErrorType = "not_found"
	ErrorTypeInternal      ErrorType = "internal"
	ErrorTypeTimeout       ErrorType = "timeout"
	ErrorTypeResource      ErrorType = "resource"
	ErrorTypeContainer     ErrorType = "container"
	ErrorTypeSession       ErrorType = "session"
	ErrorTypeExecution     ErrorType = "execution"
	ErrorTypeFile          ErrorType = "file"
)

// ErrorSeverity represents the severity of an error
type ErrorSeverity string

const (
	SeverityLow      ErrorSeverity = "low"
	SeverityMedium   ErrorSeverity = "medium"
	SeverityHigh     ErrorSeverity = "high"
	SeverityCritical ErrorSeverity = "critical"
)

// ErrorContext provides additional context about an error
type ErrorContext struct {
	Operation   string            `json:"operation"`
	Component   string            `json:"component"`
	UserID      string            `json:"userId,omitempty"`
	SessionID   string            `json:"sessionId,omitempty"`
	ContainerID string            `json:"containerId,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// AppError represents a custom application error
type AppError struct {
	Type        ErrorType    `json:"type"`
	Code        int          `json:"code"`
	Message     string       `json:"message"`
	Details     string       `json:"details,omitempty"`
	Context     *ErrorContext `json:"context,omitempty"`
	Severity    ErrorSeverity `json:"severity"`
	StackTrace  string       `json:"stackTrace,omitempty"`
	Cause       error        `json:"cause,omitempty"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Message, e.Details, e.Type)
	}
	return fmt.Sprintf("%s (%s)", e.Message, e.Type)
}

// Unwrap returns the underlying cause of the error
func (e *AppError) Unwrap() error {
	return e.Cause
}

// Is checks if the error matches a target error
func (e *AppError) Is(target error) bool {
	if other, ok := target.(*AppError); ok {
		return e.Type == other.Type && e.Code == other.Code
	}
	return false
}

// ErrorManager manages error handling and error responses
type ErrorManager struct {
	includeStackTrace bool
	includeDetails    bool
}

// NewErrorManager creates a new error manager
func NewErrorManager(includeStackTrace, includeDetails bool) *ErrorManager {
	return &ErrorManager{
		includeStackTrace: includeStackTrace,
		includeDetails:    includeDetails,
	}
}

// NewValidationError creates a validation error
func (em *ErrorManager) NewValidationError(message string, details string, context *ErrorContext) *AppError {
	err := &AppError{
		Type:     ErrorTypeValidation,
		Code:     ErrCodeInvalidParams,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityLow,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewAuthenticationError creates an authentication error
func (em *ErrorManager) NewAuthenticationError(message string, details string, context *ErrorContext) *AppError {
	err := &AppError{
		Type:     ErrorTypeAuthentication,
		Code:     ErrCodeAuthError,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityMedium,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewAuthorizationError creates an authorization error
func (em *ErrorManager) NewAuthorizationError(message string, details string, context *ErrorContext) *AppError {
	err := &AppError{
		Type:     ErrorTypeAuthorization,
		Code:     ErrCodeAuthError,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityMedium,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewNotFoundError creates a not found error
func (em *ErrorManager) NewNotFoundError(resourceType string, resourceID string, context *ErrorContext) *AppError {
	message := fmt.Sprintf("%s not found", resourceType)
	details := fmt.Sprintf("%s with ID '%s' does not exist", resourceType, resourceID)

	err := &AppError{
		Type:     ErrorTypeNotFound,
		Code:     ErrCodeMethodNotFound,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityLow,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewInternalError creates an internal error
func (em *ErrorManager) NewInternalError(message string, cause error, context *ErrorContext) *AppError {
	err := &AppError{
		Type:     ErrorTypeInternal,
		Code:     ErrCodeInternalError,
		Message:  message,
		Cause:    cause,
		Context:  context,
		Severity: SeverityHigh,
	}

	if em.includeDetails && cause != nil {
		err.Details = cause.Error()
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewTimeoutError creates a timeout error
func (em *ErrorManager) NewTimeoutError(operation string, timeout int64, context *ErrorContext) *AppError {
	message := fmt.Sprintf("%s timed out", operation)
	details := fmt.Sprintf("Operation exceeded timeout of %d milliseconds", timeout)

	err := &AppError{
		Type:     ErrorTypeTimeout,
		Code:     ErrCodeTimeoutError,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityMedium,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewResourceError creates a resource error
func (em *ErrorManager) NewResourceError(resourceType string, operation string, details string, context *ErrorContext) *AppError {
	message := fmt.Sprintf("Resource error: %s", operation)

	err := &AppError{
		Type:     ErrorTypeResource,
		Code:     ErrCodeResourceError,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityMedium,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewContainerError creates a container error
func (em *ErrorManager) NewContainerError(operation string, containerID string, details string, context *ErrorContext) *AppError {
	message := fmt.Sprintf("Container error: %s", operation)
	if containerID != "" {
		details = fmt.Sprintf("Container %s: %s", containerID, details)
	}

	err := &AppError{
		Type:     ErrorTypeContainer,
		Code:     ErrCodeContainerError,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityHigh,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewSessionError creates a session error
func (em *ErrorManager) NewSessionError(operation string, sessionID string, details string, context *ErrorContext) *AppError {
	message := fmt.Sprintf("Session error: %s", operation)
	if sessionID != "" {
		details = fmt.Sprintf("Session %s: %s", sessionID, details)
	}

	err := &AppError{
		Type:     ErrorTypeSession,
		Code:     ErrCodeSessionError,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityMedium,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewExecutionError creates an execution error
func (em *ErrorManager) NewExecutionError(command string, exitCode int, details string, context *ErrorContext) *AppError {
	message := fmt.Sprintf("Command execution failed")
	details = fmt.Sprintf("Command '%s' exited with code %d: %s", command, exitCode, details)

	err := &AppError{
		Type:     ErrorTypeExecution,
		Code:     ErrCodeServerError,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityMedium,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// NewFileError creates a file operation error
func (em *ErrorManager) NewFileError(operation string, filePath string, details string, context *ErrorContext) *AppError {
	message := fmt.Sprintf("File operation error: %s", operation)
	if filePath != "" {
		details = fmt.Sprintf("File '%s': %s", filePath, details)
	}

	err := &AppError{
		Type:     ErrorTypeFile,
		Code:     ErrCodeServerError,
		Message:  message,
		Details:  details,
		Context:  context,
		Severity: SeverityLow,
	}

	if em.includeStackTrace {
		err.StackTrace = string(debug.Stack())
	}

	return err
}

// WrapError wraps an existing error with additional context
func (em *ErrorManager) WrapError(err error, operation string, context *ErrorContext) *AppError {
	var appErr *AppError
	if _, ok := err.(*AppError); ok {
		appErr = err.(*AppError)
		wrappedErr := &AppError{
			Type:       appErr.Type,
			Code:       appErr.Code,
			Message:    fmt.Sprintf("%s: %s", operation, appErr.Message),
			Details:    appErr.Details,
			Context:    context,
			Severity:   appErr.Severity,
			StackTrace: appErr.StackTrace,
			Cause:      appErr.Cause,
		}
		return wrappedErr
	} else {
		appErr = em.NewInternalError(fmt.Sprintf("%s failed", operation), err, context)
	}

	return appErr
}

// ToMCPError converts an AppError to an MCPError
func (em *ErrorManager) ToMCPError(err *AppError) *MCPError {
	mcpError := &MCPError{
		Code:    err.Code,
		Message: err.Message,
	}

	if em.includeDetails && err.Details != "" {
		data := map[string]interface{}{
			"type":     err.Type,
			"details":  err.Details,
			"severity": err.Severity,
		}

		if err.Context != nil {
			data["context"] = err.Context
		}
		mcpError.Data = data
	}

	return mcpError
}

// ToMCPErrorResponse converts an AppError to an MCPErrorResponse
func (em *ErrorManager) ToMCPErrorResponse(id interface{}, err *AppError) *MCPResponse {
	return NewMCPErrorResponse(id, err.Code, err.Message, em.ToMCPError(err).Data)
}

// IsRetryableError checks if an error is retryable
func (em *ErrorManager) IsRetryableError(err error) bool {
	var appErr *AppError
	if _, ok := err.(*AppError); ok {
		appErr = err.(*AppError)
		switch appErr.Type {
		case ErrorTypeTimeout, ErrorTypeResource, ErrorTypeInternal:
			return true
		default:
			return false
		}
	}
	return false
}

// GetErrorSeverity returns the severity of an error
func (em *ErrorManager) GetErrorSeverity(err error) ErrorSeverity {
	var appErr *AppError
	if _, ok := err.(*AppError); ok {
		appErr = err.(*AppError)
		return appErr.Severity
	}
	return SeverityMedium
}

// SanitizeError returns a sanitized version of the error for external consumption
func (em *ErrorManager) SanitizeError(err error) *AppError {
	var appErr *AppError
	if _, ok := err.(*AppError); ok {
		appErr = err.(*AppError)
		// Create a copy without sensitive information
		sanitized := &AppError{
			Type:     appErr.Type,
			Code:     appErr.Code,
			Message:  appErr.Message,
			Severity: appErr.Severity,
		}

		// Only include details if enabled and not sensitive
		if em.includeDetails && !em.isSensitiveError(appErr) {
			sanitized.Details = appErr.Details
		}

		// Include context without sensitive information
		if appErr.Context != nil {
			sanitized.Context = em.sanitizeContext(appErr.Context)
		}

		return sanitized
	}

	// For non-AppError, create a generic internal error
	return &AppError{
		Type:     ErrorTypeInternal,
		Code:     ErrCodeInternalError,
		Message:  "Internal server error",
		Severity: SeverityHigh,
	}
}

// isSensitiveError checks if an error contains sensitive information
func (em *ErrorManager) isSensitiveError(err *AppError) bool {
	if err.Details == "" {
		return false
	}

	sensitiveKeywords := []string{
		"password", "secret", "token", "key", "auth", "credential",
	}

	detailsLower := strings.ToLower(err.Details)
	for _, keyword := range sensitiveKeywords {
		if strings.Contains(detailsLower, keyword) {
			return true
		}
	}

	return false
}

// sanitizeContext removes sensitive information from error context
func (em *ErrorManager) sanitizeContext(context *ErrorContext) *ErrorContext {
	if context == nil {
		return nil
	}

	sanitized := &ErrorContext{
		Operation:   context.Operation,
		Component:   context.Component,
		SessionID:   context.SessionID,
		ContainerID: context.ContainerID,
		Metadata:    make(map[string]interface{}),
	}

	// Copy metadata, filtering out sensitive keys
	if context.Metadata != nil {
		for key, value := range context.Metadata {
			if !em.isSensitiveKey(key) {
				sanitized.Metadata[key] = value
			}
		}
	}

	return sanitized
}

// isSensitiveKey checks if a key contains sensitive information
func (em *ErrorManager) isSensitiveKey(key string) bool {
	sensitiveKeys := []string{
		"password", "secret", "token", "key", "auth", "credential",
		"authorization", "cookie", "session", "user",
	}

	keyLower := strings.ToLower(key)
	for _, sensitiveKey := range sensitiveKeys {
		if strings.Contains(keyLower, sensitiveKey) {
			return true
		}
	}

	return false
}