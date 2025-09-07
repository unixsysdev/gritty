package mcp

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewErrorManager(t *testing.T) {
	// Test case 1: Create new error manager
	t.Run("NewErrorManager", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		// Verify error manager is created
		require.NotNil(t, errorManager)
	})
}

func TestAppError_Error(t *testing.T) {
	// Test case 1: Get error string with details
	t.Run("GetErrorStringWithDetails", func(t *testing.T) {
		context := &ErrorContext{
			Operation: "test operation",
			Component: "test component",
		}
		appErr := &AppError{
			Type:    ErrorTypeInternal,
			Code:    ErrCodeInternalError,
			Message: "Test error",
			Details: "Error details",
			Context: context,
		}

		errStr := appErr.Error()

		// Verify error string
		assert.Equal(t, "Test error: Error details (internal)", errStr)
	})

	// Test case 2: Get error string without details
	t.Run("GetErrorStringWithoutDetails", func(t *testing.T) {
		appErr := &AppError{
			Type:    ErrorTypeInternal,
			Code:    ErrCodeInternalError,
			Message: "Test error",
		}

		errStr := appErr.Error()

		// Verify error string
		assert.Equal(t, "Test error (internal)", errStr)
	})
}

func TestAppError_Unwrap(t *testing.T) {
	// Test case 1: Unwrap error with cause
	t.Run("UnwrapErrorWithCause", func(t *testing.T) {
		originalErr := errors.New("original error")
		appErr := &AppError{
			Type:    ErrorTypeInternal,
			Code:    ErrCodeInternalError,
			Message: "Test error",
			Cause:   originalErr,
		}

		unwrappedErr := appErr.Unwrap()

		// Verify unwrapped error
		assert.Equal(t, originalErr, unwrappedErr)
	})

	// Test case 2: Unwrap error without cause
	t.Run("UnwrapErrorWithoutCause", func(t *testing.T) {
		appErr := &AppError{
			Type:    ErrorTypeInternal,
			Code:    ErrCodeInternalError,
			Message: "Test error",
		}

		unwrappedErr := appErr.Unwrap()

		// Verify unwrapped error is nil
		assert.Nil(t, unwrappedErr)
	})
}

func TestAppError_Is(t *testing.T) {
	// Test case 1: Check if error matches target error
	t.Run("CheckIfErrorMatchesTargetError", func(t *testing.T) {
		appErr1 := &AppError{
			Type:    ErrorTypeInternal,
			Code:    ErrCodeInternalError,
			Message: "Test error",
		}

		appErr2 := &AppError{
			Type:    ErrorTypeInternal,
			Code:    ErrCodeInternalError,
			Message: "Another test error",
		}

		appErr3 := &AppError{
			Type:    ErrorTypeValidation,
			Code:    ErrCodeInvalidParams,
			Message: "Validation error",
		}

		// Check with same type and code
		assert.True(t, appErr1.Is(appErr2))

		// Check with different type and code
		assert.False(t, appErr1.Is(appErr3))
	})
}

func TestErrorManager_NewValidationError(t *testing.T) {
	// Test case 1: Create validation error
	t.Run("CreateValidationError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "validation",
			Component: "test",
		}

		err := errorManager.NewValidationError("Invalid input", "Field X is required", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeValidation, err.Type)
		assert.Equal(t, ErrCodeInvalidParams, err.Code)
		assert.Equal(t, "Invalid input", err.Message)
		assert.Equal(t, "Field X is required", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityLow, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewAuthenticationError(t *testing.T) {
	// Test case 1: Create authentication error
	t.Run("CreateAuthenticationError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "authentication",
			Component: "auth",
		}

		err := errorManager.NewAuthenticationError("Invalid credentials", "Token expired", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeAuthentication, err.Type)
		assert.Equal(t, ErrCodeAuthError, err.Code)
		assert.Equal(t, "Invalid credentials", err.Message)
		assert.Equal(t, "Token expired", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityMedium, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewAuthorizationError(t *testing.T) {
	// Test case 1: Create authorization error
	t.Run("CreateAuthorizationError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "authorization",
			Component: "auth",
		}

		err := errorManager.NewAuthorizationError("Access denied", "Insufficient permissions", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeAuthorization, err.Type)
		assert.Equal(t, ErrCodeAuthError, err.Code)
		assert.Equal(t, "Access denied", err.Message)
		assert.Equal(t, "Insufficient permissions", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityMedium, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewNotFoundError(t *testing.T) {
	// Test case 1: Create not found error
	t.Run("CreateNotFoundError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "find",
			Component: "resource",
		}

		err := errorManager.NewNotFoundError("session", "session123", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeNotFound, err.Type)
		assert.Equal(t, ErrCodeMethodNotFound, err.Code)
		assert.Equal(t, "session not found", err.Message)
		assert.Equal(t, "session with ID 'session123' does not exist", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityLow, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewInternalError(t *testing.T) {
	// Test case 1: Create internal error
	t.Run("CreateInternalError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		originalErr := errors.New("database connection failed")
		context := &ErrorContext{
			Operation: "database",
			Component: "storage",
		}

		err := errorManager.NewInternalError("Database operation failed", originalErr, context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeInternal, err.Type)
		assert.Equal(t, ErrCodeInternalError, err.Code)
		assert.Equal(t, "Database operation failed", err.Message)
		assert.Equal(t, originalErr, err.Cause)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityHigh, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
		assert.Equal(t, "database connection failed", err.Details)
	})
}

func TestErrorManager_NewTimeoutError(t *testing.T) {
	// Test case 1: Create timeout error
	t.Run("CreateTimeoutError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "execute",
			Component: "command",
		}

		err := errorManager.NewTimeoutError("script execution", 30000, context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeTimeout, err.Type)
		assert.Equal(t, ErrCodeTimeoutError, err.Code)
		assert.Equal(t, "script execution timed out", err.Message)
		assert.Equal(t, "Operation exceeded timeout of 30000 milliseconds", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityMedium, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewResourceError(t *testing.T) {
	// Test case 1: Create resource error
	t.Run("CreateResourceError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "allocate",
			Component: "memory",
		}

		err := errorManager.NewResourceError("memory", "allocation", "Out of memory", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeResource, err.Type)
		assert.Equal(t, ErrCodeResourceError, err.Code)
		assert.Equal(t, "Resource error: allocation", err.Message)
		assert.Equal(t, "Out of memory", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityMedium, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewContainerError(t *testing.T) {
	// Test case 1: Create container error
	t.Run("CreateContainerError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "create",
			Component: "container",
		}

		err := errorManager.NewContainerError("start", "container123", "Failed to start container", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeContainer, err.Type)
		assert.Equal(t, ErrCodeContainerError, err.Code)
		assert.Equal(t, "Container error: start", err.Message)
		assert.Equal(t, "Container container123: Failed to start container", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityHigh, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewSessionError(t *testing.T) {
	// Test case 1: Create session error
	t.Run("CreateSessionError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "create",
			Component: "session",
		}

		err := errorManager.NewSessionError("create", "session123", "Session already exists", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeSession, err.Type)
		assert.Equal(t, ErrCodeSessionError, err.Code)
		assert.Equal(t, "Session error: create", err.Message)
		assert.Equal(t, "Session session123: Session already exists", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityMedium, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewExecutionError(t *testing.T) {
	// Test case 1: Create execution error
	t.Run("CreateExecutionError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "execute",
			Component: "command",
		}

		err := errorManager.NewExecutionError("ls -la", 1, "Command not found", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeExecution, err.Type)
		assert.Equal(t, ErrCodeServerError, err.Code)
		assert.Equal(t, "Command execution failed", err.Message)
		assert.Equal(t, "Command 'ls -la' exited with code 1: Command not found", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityMedium, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_NewFileError(t *testing.T) {
	// Test case 1: Create file error
	t.Run("CreateFileError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "read",
			Component: "file",
		}

		err := errorManager.NewFileError("read", "/tmp/file.txt", "File not found", context)

		// Verify error
		require.NotNil(t, err)
		assert.Equal(t, ErrorTypeFile, err.Type)
		assert.Equal(t, ErrCodeServerError, err.Code)
		assert.Equal(t, "File operation error: read", err.Message)
		assert.Equal(t, "File '/tmp/file.txt': File not found", err.Details)
		assert.Equal(t, context, err.Context)
		assert.Equal(t, SeverityLow, err.Severity)
		assert.NotEmpty(t, err.StackTrace)
	})
}

func TestErrorManager_WrapError(t *testing.T) {
	// Test case 1: Wrap AppError
	t.Run("WrapAppError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "database",
			Component: "storage",
		}
		originalErr := errorManager.NewInternalError("Database error", errors.New("connection failed"), context)

		wrappedErr := errorManager.WrapError(originalErr, "query execution", context)

		// Verify wrapped error
		require.NotNil(t, wrappedErr)
		assert.Equal(t, ErrorTypeInternal, wrappedErr.Type)
		assert.Equal(t, ErrCodeInternalError, wrappedErr.Code)
		assert.Equal(t, "query execution: Database error", wrappedErr.Message)
		assert.Equal(t, "connection failed", wrappedErr.Details)
		assert.Equal(t, context, wrappedErr.Context)
		assert.Equal(t, SeverityHigh, wrappedErr.Severity)
		assert.NotEmpty(t, wrappedErr.StackTrace)
	})

	// Test case 2: Wrap standard error
	t.Run("WrapStandardError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "file",
			Component: "storage",
		}
		originalErr := errors.New("file not found")

		wrappedErr := errorManager.WrapError(originalErr, "file read", context)

		// Verify wrapped error
		require.NotNil(t, wrappedErr)
		assert.Equal(t, ErrorTypeInternal, wrappedErr.Type)
		assert.Equal(t, ErrCodeInternalError, wrappedErr.Code)
		assert.Equal(t, "file read failed", wrappedErr.Message)
		assert.Equal(t, originalErr, wrappedErr.Cause)
		assert.Equal(t, context, wrappedErr.Context)
		assert.Equal(t, SeverityHigh, wrappedErr.Severity)
		assert.NotEmpty(t, wrappedErr.StackTrace)
	})
}

func TestErrorManager_ToMCPError(t *testing.T) {
	// Test case 1: Convert AppError to MCPError with details
	t.Run("ConvertAppErrorToMCPErrorWithDetails", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "database",
			Component: "storage",
		}
		appErr := errorManager.NewInternalError("Database error", errors.New("connection failed"), context)

		mcpErr := errorManager.ToMCPError(appErr)

		// Verify MCP error
		require.NotNil(t, mcpErr)
		assert.Equal(t, ErrCodeInternalError, mcpErr.Code)
		assert.Equal(t, "Database error", mcpErr.Message)
		require.NotNil(t, mcpErr.Data)
		data := mcpErr.Data.(map[string]interface{})
		assert.Equal(t, ErrorTypeInternal, data["type"])
		assert.Equal(t, "connection failed", data["details"])
		assert.Equal(t, SeverityHigh, data["severity"])
		assert.Equal(t, context, data["context"])
	})

	// Test case 2: Convert AppError to MCPError without details
	t.Run("ConvertAppErrorToMCPErrorWithoutDetails", func(t *testing.T) {
		errorManager := NewErrorManager(false, false)
		appErr := &AppError{
			Type:    ErrorTypeInternal,
			Code:    ErrCodeInternalError,
			Message: "Database error",
		}

		mcpErr := errorManager.ToMCPError(appErr)

		// Verify MCP error
		require.NotNil(t, mcpErr)
		assert.Equal(t, ErrCodeInternalError, mcpErr.Code)
		assert.Equal(t, "Database error", mcpErr.Message)
		assert.Nil(t, mcpErr.Data)
	})
}

func TestErrorManager_ToMCPErrorResponse(t *testing.T) {
	// Test case 1: Convert AppError to MCPErrorResponse
	t.Run("ConvertAppErrorToMCPErrorResponse", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "database",
			Component: "storage",
		}
		appErr := errorManager.NewInternalError("Database error", errors.New("connection failed"), context)
		requestID := "12345"

		response := errorManager.ToMCPErrorResponse(requestID, appErr)

		// Verify MCP error response
		require.NotNil(t, response)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, requestID, response.ID)
		assert.Nil(t, response.Result)
		require.NotNil(t, response.Error)
		assert.Equal(t, ErrCodeInternalError, response.Error.Code)
		assert.Equal(t, "Database error", response.Error.Message)
		require.NotNil(t, response.Error.Data)
		data := response.Error.Data.(map[string]interface{})
		assert.Equal(t, ErrorTypeInternal, data["type"])
		assert.Equal(t, "connection failed", data["details"])
		assert.Equal(t, SeverityHigh, data["severity"])
		assert.Equal(t, context, data["context"])
	})
}

func TestErrorManager_IsRetryableError(t *testing.T) {
	// Test case 1: Check retryable errors
	t.Run("CheckRetryableErrors", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		// Test timeout error
		timeoutErr := errorManager.NewTimeoutError("operation", 1000, nil)
		assert.True(t, errorManager.IsRetryableError(timeoutErr))

		// Test resource error
		resourceErr := errorManager.NewResourceError("memory", "allocation", "Out of memory", nil)
		assert.True(t, errorManager.IsRetryableError(resourceErr))

		// Test internal error
		internalErr := errorManager.NewInternalError("Database error", errors.New("connection failed"), nil)
		assert.True(t, errorManager.IsRetryableError(internalErr))
	})

	// Test case 2: Check non-retryable errors
	t.Run("CheckNonRetryableErrors", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		// Test validation error
		validationErr := errorManager.NewValidationError("Invalid input", "Field X is required", nil)
		assert.False(t, errorManager.IsRetryableError(validationErr))

		// Test authentication error
		authErr := errorManager.NewAuthenticationError("Invalid credentials", "Token expired", nil)
		assert.False(t, errorManager.IsRetryableError(authErr))

		// Test not found error
		notFoundErr := errorManager.NewNotFoundError("session", "session123", nil)
		assert.False(t, errorManager.IsRetryableError(notFoundErr))
	})

	// Test case 3: Check standard error
	t.Run("CheckStandardError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		standardErr := errors.New("standard error")

		assert.False(t, errorManager.IsRetryableError(standardErr))
	})
}

func TestErrorManager_GetErrorSeverity(t *testing.T) {
	// Test case 1: Get severity from AppError
	t.Run("GetSeverityFromAppError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		// Test low severity
		lowErr := errorManager.NewValidationError("Invalid input", "Field X is required", nil)
		assert.Equal(t, SeverityLow, errorManager.GetErrorSeverity(lowErr))

		// Test medium severity
		mediumErr := errorManager.NewAuthenticationError("Invalid credentials", "Token expired", nil)
		assert.Equal(t, SeverityMedium, errorManager.GetErrorSeverity(mediumErr))

		// Test high severity
		highErr := errorManager.NewInternalError("Database error", errors.New("connection failed"), nil)
		assert.Equal(t, SeverityHigh, errorManager.GetErrorSeverity(highErr))
	})

	// Test case 2: Get severity from standard error
	t.Run("GetSeverityFromStandardError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		standardErr := errors.New("standard error")

		assert.Equal(t, SeverityMedium, errorManager.GetErrorSeverity(standardErr))
	})
}

func TestErrorManager_SanitizeError(t *testing.T) {
	// Test case 1: Sanitize AppError with sensitive information
	t.Run("SanitizeAppErrorWithSensitiveInformation", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "authentication",
			Component: "auth",
			Metadata: map[string]interface{}{
				"username": "testuser",
				"password": "secret123",
				"token":    "bearer-token",
			},
		}
		appErr := errorManager.NewAuthenticationError("Invalid credentials", "Password 'secret123' is incorrect", context)

		sanitizedErr := errorManager.SanitizeError(appErr)

		// Verify sanitized error
		require.NotNil(t, sanitizedErr)
		assert.Equal(t, ErrorTypeAuthentication, sanitizedErr.Type)
		assert.Equal(t, ErrCodeAuthError, sanitizedErr.Code)
		assert.Equal(t, "Invalid credentials", sanitizedErr.Message)
		assert.Equal(t, SeverityMedium, sanitizedErr.Severity)
		// Details should be empty because it contains sensitive information
		assert.Empty(t, sanitizedErr.Details)
		// Context should be sanitized
		require.NotNil(t, sanitizedErr.Context)
		assert.Equal(t, "authentication", sanitizedErr.Context.Operation)
		assert.Equal(t, "auth", sanitizedErr.Context.Component)
		assert.Contains(t, sanitizedErr.Context.Metadata, "username")
		assert.NotContains(t, sanitizedErr.Context.Metadata, "password")
		assert.NotContains(t, sanitizedErr.Context.Metadata, "token")
	})

	// Test case 2: Sanitize AppError without sensitive information
	t.Run("SanitizeAppErrorWithoutSensitiveInformation", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation: "validation",
			Component: "input",
			Metadata: map[string]interface{}{
				"field": "username",
				"value": "testuser",
			},
		}
		appErr := errorManager.NewValidationError("Invalid input", "Field X is required", context)

		sanitizedErr := errorManager.SanitizeError(appErr)

		// Verify sanitized error
		require.NotNil(t, sanitizedErr)
		assert.Equal(t, ErrorTypeValidation, sanitizedErr.Type)
		assert.Equal(t, ErrCodeInvalidParams, sanitizedErr.Code)
		assert.Equal(t, "Invalid input", sanitizedErr.Message)
		assert.Equal(t, SeverityLow, sanitizedErr.Severity)
		// Details should be preserved because it doesn't contain sensitive information
		assert.Equal(t, "Field X is required", sanitizedErr.Details)
		// Context should be preserved
		require.NotNil(t, sanitizedErr.Context)
		assert.Equal(t, "validation", sanitizedErr.Context.Operation)
		assert.Equal(t, "input", sanitizedErr.Context.Component)
		assert.Equal(t, "username", sanitizedErr.Context.Metadata["field"])
		assert.Equal(t, "testuser", sanitizedErr.Context.Metadata["value"])
	})

	// Test case 3: Sanitize standard error
	t.Run("SanitizeStandardError", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		standardErr := errors.New("standard error")

		sanitizedErr := errorManager.SanitizeError(standardErr)

		// Verify sanitized error
		require.NotNil(t, sanitizedErr)
		assert.Equal(t, ErrorTypeInternal, sanitizedErr.Type)
		assert.Equal(t, ErrCodeInternalError, sanitizedErr.Code)
		assert.Equal(t, "Internal server error", sanitizedErr.Message)
		assert.Equal(t, SeverityHigh, sanitizedErr.Severity)
		assert.Empty(t, sanitizedErr.Details)
		assert.Nil(t, sanitizedErr.Context)
	})
}

func TestErrorManager_isSensitiveError(t *testing.T) {
	// Test case 1: Check sensitive error details
	t.Run("CheckSensitiveErrorDetails", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		// Test with password keyword
		passwordErr := &AppError{Details: "Password 'secret123' is incorrect"}
		assert.True(t, errorManager.isSensitiveError(passwordErr))

		// Test with token keyword
		tokenErr := &AppError{Details: "Token expired: bearer-token-123"}
		assert.True(t, errorManager.isSensitiveError(tokenErr))

		// Test with auth keyword
		authErr := &AppError{Details: "Authentication failed: invalid credentials"}
		assert.True(t, errorManager.isSensitiveError(authErr))

		// Test with key keyword
		keyErr := &AppError{Details: "API key not found"}
		assert.True(t, errorManager.isSensitiveError(keyErr))

		// Test with secret keyword
		secretErr := &AppError{Details: "Secret key is required"}
		assert.True(t, errorManager.isSensitiveError(secretErr))

		// Test with credential keyword
		credentialErr := &AppError{Details: "Invalid credentials provided"}
		assert.True(t, errorManager.isSensitiveError(credentialErr))
	})

	// Test case 2: Check non-sensitive error details
	t.Run("CheckNonSensitiveErrorDetails", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		// Test with non-sensitive details
		nonSensitiveErr := &AppError{Details: "File not found: test.txt"}
		assert.False(t, errorManager.isSensitiveError(nonSensitiveErr))

		// Test with empty details
		emptyErr := &AppError{Details: ""}
		assert.False(t, errorManager.isSensitiveError(emptyErr))

		// Test with nil details
		nilErr := &AppError{}
		assert.False(t, errorManager.isSensitiveError(nilErr))
	})
}

func TestErrorManager_sanitizeContext(t *testing.T) {
	// Test case 1: Sanitize context with sensitive information
	t.Run("SanitizeContextWithSensitiveInformation", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation:   "authentication",
			Component:   "auth",
			UserID:      "user123",
			SessionID:   "session123",
			ContainerID: "container123",
			Metadata: map[string]interface{}{
				"username":    "testuser",
				"password":    "secret123",
				"token":       "bearer-token",
				"session":     "session-data",
				"authorization": "auth-data",
				"cookie":      "cookie-data",
				"normal_field": "normal-value",
			},
		}

		sanitizedContext := errorManager.sanitizeContext(context)

		// Verify sanitized context
		require.NotNil(t, sanitizedContext)
		assert.Equal(t, "authentication", sanitizedContext.Operation)
		assert.Equal(t, "auth", sanitizedContext.Component)
		assert.Equal(t, "user123", sanitizedContext.UserID)
		assert.Equal(t, "session123", sanitizedContext.SessionID)
		assert.Equal(t, "container123", sanitizedContext.ContainerID)
		require.NotNil(t, sanitizedContext.Metadata)
		// Non-sensitive fields should be preserved
		assert.Equal(t, "testuser", sanitizedContext.Metadata["username"])
		assert.Equal(t, "normal-value", sanitizedContext.Metadata["normal_field"])
		// Sensitive fields should be filtered out
		assert.NotContains(t, sanitizedContext.Metadata, "password")
		assert.NotContains(t, sanitizedContext.Metadata, "token")
		assert.NotContains(t, sanitizedContext.Metadata, "session")
		assert.NotContains(t, sanitizedContext.Metadata, "authorization")
		assert.NotContains(t, sanitizedContext.Metadata, "cookie")
	})

	// Test case 2: Sanitize nil context
	t.Run("SanitizeNilContext", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		sanitizedContext := errorManager.sanitizeContext(nil)

		// Verify sanitized context is nil
		assert.Nil(t, sanitizedContext)
	})

	// Test case 3: Sanitize context with nil metadata
	t.Run("SanitizeContextWithNilMetadata", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)
		context := &ErrorContext{
			Operation:   "test",
			Component:   "test",
			Metadata:    nil,
		}

		sanitizedContext := errorManager.sanitizeContext(context)

		// Verify sanitized context
		require.NotNil(t, sanitizedContext)
		assert.Equal(t, "test", sanitizedContext.Operation)
		assert.Equal(t, "test", sanitizedContext.Component)
		require.NotNil(t, sanitizedContext.Metadata)
		assert.Empty(t, sanitizedContext.Metadata)
	})
}

func TestErrorManager_isSensitiveKey(t *testing.T) {
	// Test case 1: Check sensitive keys
	t.Run("CheckSensitiveKeys", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		// Test with password keyword
		assert.True(t, errorManager.isSensitiveKey("password"))
		assert.True(t, errorManager.isSensitiveKey("user_password"))
		assert.True(t, errorManager.isSensitiveKey("Password123"))

		// Test with secret keyword
		assert.True(t, errorManager.isSensitiveKey("secret"))
		assert.True(t, errorManager.isSensitiveKey("api_secret"))
		assert.True(t, errorManager.isSensitiveKey("SecretKey"))

		// Test with token keyword
		assert.True(t, errorManager.isSensitiveKey("token"))
		assert.True(t, errorManager.isSensitiveKey("access_token"))
		assert.True(t, errorManager.isSensitiveKey("TokenValue"))

		// Test with key keyword
		assert.True(t, errorManager.isSensitiveKey("key"))
		assert.True(t, errorManager.isSensitiveKey("api_key"))
		assert.True(t, errorManager.isSensitiveKey("KeyValue"))

		// Test with auth keyword
		assert.True(t, errorManager.isSensitiveKey("auth"))
		assert.True(t, errorManager.isSensitiveKey("authorization"))
		assert.True(t, errorManager.isSensitiveKey("AuthHeader"))

		// Test with credential keyword
		assert.True(t, errorManager.isSensitiveKey("credential"))
		assert.True(t, errorManager.isSensitiveKey("credentials"))
		assert.True(t, errorManager.isSensitiveKey("CredentialData"))

		// Test with session keyword
		assert.True(t, errorManager.isSensitiveKey("session"))
		assert.True(t, errorManager.isSensitiveKey("session_id"))
		assert.True(t, errorManager.isSensitiveKey("SessionData"))

		// Test with user keyword
		assert.True(t, errorManager.isSensitiveKey("user"))
		assert.True(t, errorManager.isSensitiveKey("user_id"))
		assert.True(t, errorManager.isSensitiveKey("UserData"))

		// Test with cookie keyword
		assert.True(t, errorManager.isSensitiveKey("cookie"))
		assert.True(t, errorManager.isSensitiveKey("session_cookie"))
		assert.True(t, errorManager.isSensitiveKey("CookieData"))
	})

	// Test case 2: Check non-sensitive keys
	t.Run("CheckNonSensitiveKeys", func(t *testing.T) {
		errorManager := NewErrorManager(true, true)

		// Test with non-sensitive keys
		assert.False(t, errorManager.isSensitiveKey("username"))
		assert.False(t, errorManager.isSensitiveKey("filename"))
		assert.False(t, errorManager.isSensitiveKey("directory"))
		assert.False(t, errorManager.isSensitiveKey("operation"))
		assert.False(t, errorManager.isSensitiveKey("method"))
		assert.False(t, errorManager.isSensitiveKey("status"))
		assert.False(t, errorManager.isSensitiveKey("message"))
		assert.False(t, errorManager.isSensitiveKey("timestamp"))
	})
}
