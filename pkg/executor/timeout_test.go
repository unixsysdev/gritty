package executor

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTimeoutHandler(t *testing.T) {
	// Test case 1: Create new timeout handler
	t.Run("NewTimeoutHandler", func(t *testing.T) {
		handler := NewTimeoutHandler()

		// Verify handler is created
		require.NotNil(t, handler)
		assert.NotNil(t, logger)
	})
}

func TestTimeoutHandler_WithTimeout(t *testing.T) {
	// Test case 1: With timeout successfully
	t.Run("WithTimeoutSuccessfully", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 10 * time.Second

		timeoutCtx, cancel := handler.WithTimeout(ctx, timeout)

		// Verify timeout context is created
		require.NotNil(t, timeoutCtx)
		require.NotNil(t, cancel)

		// Verify timeout is set
		deadline, ok := timeoutCtx.Deadline()
		assert.True(t, ok)
		assert.WithinDuration(t, time.Now().Add(timeout), deadline, 1*time.Second)

		// Cancel context to clean up
		cancel()
	})

	// Test case 2: With timeout and zero timeout
	t.Run("WithTimeoutWithZeroTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 0 * time.Second

		timeoutCtx, cancel := handler.WithTimeout(ctx, timeout)

		// Verify timeout context is created
		require.NotNil(t, timeoutCtx)
		require.NotNil(t, cancel)

		// Verify timeout is not set
		_, ok := timeoutCtx.Deadline()
		assert.False(t, ok)

		// Cancel context to clean up
		cancel()
	})

	// Test case 3: With timeout and negative timeout
	t.Run("WithTimeoutWithNegativeTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := -1 * time.Second

		timeoutCtx, cancel := handler.WithTimeout(ctx, timeout)

		// Verify timeout context is created
		require.NotNil(t, timeoutCtx)
		require.NotNil(t, cancel)

		// Verify timeout is not set
		_, ok := timeoutCtx.Deadline()
		assert.False(t, ok)

		// Cancel context to clean up
		cancel()
	})

	// Test case 4: With timeout and existing timeout
	t.Run("WithTimeoutWithExistingTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx, existingCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer existingCancel()

		timeout := 10 * time.Second

		timeoutCtx, cancel := handler.WithTimeout(ctx, timeout)

		// Verify timeout context is created
		require.NotNil(t, timeoutCtx)
		require.NotNil(t, cancel)

		// Verify timeout is set to the shorter of the two
		deadline, ok := timeoutCtx.Deadline()
		assert.True(t, ok)
		assert.WithinDuration(t, time.Now().Add(5*time.Second), deadline, 1*time.Second)

		// Cancel context to clean up
		cancel()
	})
}

func TestTimeoutHandler_RunWithTimeout(t *testing.T) {
	// Test case 1: Run with timeout successfully
	t.Run("RunWithTimeoutSuccessfully", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 10 * time.Second

		result, err := handler.RunWithTimeout(ctx, timeout, func() (interface{}, error) {
			return "Hello, World!", nil
		})

		// Verify function is executed
		require.NoError(t, err)
		assert.Equal(t, "Hello, World!", result)
	})

	// Test case 2: Run with timeout and function returns error
	t.Run("RunWithTimeoutAndFunctionReturnsError", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 10 * time.Second

		result, err := handler.RunWithTimeout(ctx, timeout, func() (interface{}, error) {
			return nil, assert.AnError
		})

		// Verify function is executed with error
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Nil(t, result)
	})

	// Test case 3: Run with timeout and function times out
	t.Run("RunWithTimeoutAndFunctionTimesOut", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 1 * time.Second // Timeout after 1 second

		result, err := handler.RunWithTimeout(ctx, timeout, func() (interface{}, error) {
			time.Sleep(2 * time.Second) // Sleep for 2 seconds
			return "Hello, World!", nil
		})

		// Verify function times out
		require.Error(t, err)
		assert.Equal(t, "operation timed out", err.Error())
		assert.Nil(t, result)
	})

	// Test case 4: Run with timeout and zero timeout
	t.Run("RunWithTimeoutWithZeroTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 0 * time.Second

		result, err := handler.RunWithTimeout(ctx, timeout, func() (interface{}, error) {
			return "Hello, World!", nil
		})

		// Verify function is executed immediately
		require.NoError(t, err)
		assert.Equal(t, "Hello, World!", result)
	})

	// Test case 5: Run with timeout and negative timeout
	t.Run("RunWithTimeoutWithNegativeTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := -1 * time.Second

		result, err := handler.RunWithTimeout(ctx, timeout, func() (interface{}, error) {
			return "Hello, World!", nil
		})

		// Verify function is executed immediately
		require.NoError(t, err)
		assert.Equal(t, "Hello, World!", result)
	})

	// Test case 6: Run with timeout and context already cancelled
	t.Run("RunWithTimeoutWithContextAlreadyCancelled", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel context immediately

		timeout := 10 * time.Second

		result, err := handler.RunWithTimeout(ctx, timeout, func() (interface{}, error) {
			return "Hello, World!", nil
		})

		// Verify function is not executed due to cancelled context
		require.Error(t, err)
		assert.Equal(t, "context canceled", err.Error())
		assert.Nil(t, result)
	})
}

func TestTimeoutHandler_RunCommandWithTimeout(t *testing.T) {
	// Test case 1: Run command with timeout successfully
	t.Run("RunCommandWithTimeoutSuccessfully", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"echo", "Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := handler.RunCommandWithTimeout(ctx, containerID, command, timeout)

		// Verify command is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Run command with timeout and empty container ID
	t.Run("RunCommandWithTimeoutWithEmptyContainerID", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := ""
		command := []string{"echo", "Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := handler.RunCommandWithTimeout(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Run command with timeout and empty command
	t.Run("RunCommandWithTimeoutWithEmptyCommand", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{}
		timeout := 10 * time.Second

		output, exitCode, err := handler.RunCommandWithTimeout(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "command cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Run command with timeout and command times out
	t.Run("RunCommandWithTimeoutAndCommandTimesOut", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sleep", "10"} // Command that sleeps for 10 seconds
		timeout := 1 * time.Second       // Timeout after 1 second

		output, exitCode, err := handler.RunCommandWithTimeout(ctx, containerID, command, timeout)

		// Verify command times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "command timed out")
	})

	// Test case 5: Run command with timeout and zero timeout
	t.Run("RunCommandWithTimeoutWithZeroTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"echo", "Hello, World!"}
		timeout := 0 * time.Second

		output, exitCode, err := handler.RunCommandWithTimeout(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})
}

func TestTimeoutHandler_RunScriptWithTimeout(t *testing.T) {
	// Test case 1: Run script with timeout successfully
	t.Run("RunScriptWithTimeoutSuccessfully", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho 'Hello, World!'"
		timeout := 10 * time.Second

		output, exitCode, err := handler.RunScriptWithTimeout(ctx, containerID, script, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Run script with timeout and empty container ID
	t.Run("RunScriptWithTimeoutWithEmptyContainerID", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := ""
		script := "#!/bin/bash\necho 'Hello, World!'"
		timeout := 10 * time.Second

		output, exitCode, err := handler.RunScriptWithTimeout(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Run script with timeout and empty script
	t.Run("RunScriptWithTimeoutWithEmptyScript", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		timeout := 10 * time.Second

		output, exitCode, err := handler.RunScriptWithTimeout(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Run script with timeout and script times out
	t.Run("RunScriptWithTimeoutAndScriptTimesOut", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\nsleep 10" // Script that sleeps for 10 seconds
		timeout := 1 * time.Second      // Timeout after 1 second

		output, exitCode, err := handler.RunScriptWithTimeout(ctx, containerID, script, timeout)

		// Verify script times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})

	// Test case 5: Run script with timeout and zero timeout
	t.Run("RunScriptWithTimeoutWithZeroTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho 'Hello, World!'"
		timeout := 0 * time.Second

		output, exitCode, err := handler.RunScriptWithTimeout(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})
}

func TestTimeoutHandler_WaitWithTimeout(t *testing.T) {
	// Test case 1: Wait with timeout successfully
	t.Run("WaitWithTimeoutSuccessfully", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 10 * time.Second

		// Create a channel that will close after a short delay
		done := make(chan struct{})
		go func() {
			time.Sleep(100 * time.Millisecond)
			close(done)
		}()

		err := handler.WaitWithTimeout(ctx, done, timeout)

		// Verify wait completes successfully
		require.NoError(t, err)
	})

	// Test case 2: Wait with timeout and wait times out
	t.Run("WaitWithTimeoutAndWaitTimesOut", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 100 * time.Millisecond // Timeout after 100 milliseconds

		// Create a channel that will never close
		done := make(chan struct{})

		err := handler.WaitWithTimeout(ctx, done, timeout)

		// Verify wait times out
		require.Error(t, err)
		assert.Equal(t, "wait timed out", err.Error())
	})

	// Test case 3: Wait with timeout and zero timeout
	t.Run("WaitWithTimeoutWithZeroTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 0 * time.Second

		// Create a channel that will close after a short delay
		done := make(chan struct{})
		go func() {
			time.Sleep(100 * time.Millisecond)
			close(done)
		}()

		err := handler.WaitWithTimeout(ctx, done, timeout)

		// Verify wait completes immediately
		require.NoError(t, err)
	})

	// Test case 4: Wait with timeout and negative timeout
	t.Run("WaitWithTimeoutWithNegativeTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := -1 * time.Second

		// Create a channel that will close after a short delay
		done := make(chan struct{})
		go func() {
			time.Sleep(100 * time.Millisecond)
			close(done)
		}()

		err := handler.WaitWithTimeout(ctx, done, timeout)

		// Verify wait completes immediately
		require.NoError(t, err)
	})

	// Test case 5: Wait with timeout and context already cancelled
	t.Run("WaitWithTimeoutWithContextAlreadyCancelled", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel context immediately

		timeout := 10 * time.Second

		// Create a channel that will close after a short delay
		done := make(chan struct{})
		go func() {
			time.Sleep(100 * time.Millisecond)
			close(done)
		}()

		err := handler.WaitWithTimeout(ctx, done, timeout)

		// Verify wait fails due to cancelled context
		require.Error(t, err)
		assert.Equal(t, "context canceled", err.Error())
	})
}

func TestTimeoutHandler_RunConcurrentlyWithTimeout(t *testing.T) {
	// Test case 1: Run concurrently with timeout successfully
	t.Run("RunConcurrentlyWithTimeoutSuccessfully", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 10 * time.Second

		// Create functions to run concurrently
		funcs := []func() (interface{}, error){
			func() (interface{}, error) {
				time.Sleep(100 * time.Millisecond)
				return "Result 1", nil
			},
			func() (interface{}, error) {
				time.Sleep(200 * time.Millisecond)
				return "Result 2", nil
			},
			func() (interface{}, error) {
				time.Sleep(300 * time.Millisecond)
				return "Result 3", nil
			},
		}

		results, err := handler.RunConcurrentlyWithTimeout(ctx, timeout, funcs)

		// Verify functions are executed
		require.NoError(t, err)
		require.Len(t, results, 3)
		assert.Contains(t, results, "Result 1")
		assert.Contains(t, results, "Result 2")
		assert.Contains(t, results, "Result 3")
	})

	// Test case 2: Run concurrently with timeout and one function returns error
	t.Run("RunConcurrentlyWithTimeoutAndOneFunctionReturnsError", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 10 * time.Second

		// Create functions to run concurrently, one of which returns an error
		funcs := []func() (interface{}, error){
			func() (interface{}, error) {
				time.Sleep(100 * time.Millisecond)
				return "Result 1", nil
			},
			func() (interface{}, error) {
				time.Sleep(200 * time.Millisecond)
				return nil, assert.AnError
			},
			func() (interface{}, error) {
				time.Sleep(300 * time.Millisecond)
				return "Result 3", nil
			},
		}

		results, err := handler.RunConcurrentlyWithTimeout(ctx, timeout, funcs)

		// Verify functions are executed with error
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Len(t, results, 2)
		assert.Contains(t, results, "Result 1")
		assert.Contains(t, results, "Result 3")
	})

	// Test case 3: Run concurrently with timeout and one function times out
	t.Run("RunConcurrentlyWithTimeoutAndOneFunctionTimesOut", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 500 * time.Millisecond // Timeout after 500 milliseconds

		// Create functions to run concurrently, one of which will time out
		funcs := []func() (interface{}, error){
			func() (interface{}, error) {
				time.Sleep(100 * time.Millisecond)
				return "Result 1", nil
			},
			func() (interface{}, error) {
				time.Sleep(1 * time.Second) // This will time out
				return "Result 2", nil
			},
			func() (interface{}, error) {
				time.Sleep(300 * time.Millisecond)
				return "Result 3", nil
			},
		}

		results, err := handler.RunConcurrentlyWithTimeout(ctx, timeout, funcs)

		// Verify functions are executed with timeout error
		require.Error(t, err)
		assert.Equal(t, "one or more operations timed out", err.Error())
		assert.Len(t, results, 2)
		assert.Contains(t, results, "Result 1")
		assert.Contains(t, results, "Result 3")
	})

	// Test case 4: Run concurrently with timeout and empty functions
	t.Run("RunConcurrentlyWithTimeoutWithEmptyFunctions", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 10 * time.Second

		funcs := []func() (interface{}, error){}

		results, err := handler.RunConcurrentlyWithTimeout(ctx, timeout, funcs)

		// Verify no functions are executed
		require.NoError(t, err)
		assert.Empty(t, results)
	})

	// Test case 5: Run concurrently with timeout and zero timeout
	t.Run("RunConcurrentlyWithTimeoutWithZeroTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		ctx := context.Background()
		timeout := 0 * time.Second

		// Create functions to run concurrently
		funcs := []func() (interface{}, error){
			func() (interface{}, error) {
				return "Result 1", nil
			},
			func() (interface{}, error) {
				return "Result 2", nil
			},
		}

		results, err := handler.RunConcurrentlyWithTimeout(ctx, timeout, funcs)

		// Verify functions are executed immediately
		require.NoError(t, err)
		require.Len(t, results, 2)
		assert.Contains(t, results, "Result 1")
		assert.Contains(t, results, "Result 2")
	})
}

func TestTimeoutHandler_CancelAfterTimeout(t *testing.T) {
	// Test case 1: Cancel after timeout successfully
	t.Run("CancelAfterTimeoutSuccessfully", func(t *testing.T) {
		handler := NewTimeoutHandler()

		timeout := 100 * time.Millisecond // Timeout after 100 milliseconds

		// Create a context that will be cancelled after timeout
		ctx, cancel := handler.CancelAfterTimeout(timeout)

		// Verify context is created
		require.NotNil(t, ctx)
		require.NotNil(t, cancel)

		// Wait for context to be cancelled
		select {
		case <-ctx.Done():
			// Context was cancelled as expected
			assert.Equal(t, "context canceled", ctx.Err().Error())
		case <-time.After(1 * time.Second):
			// Context was not cancelled within expected time
			t.Fatal("context was not cancelled within expected time")
		}
	})

	// Test case 2: Cancel after timeout and zero timeout
	t.Run("CancelAfterTimeoutWithZeroTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		timeout := 0 * time.Second

		// Create a context that will be cancelled after timeout
		ctx, cancel := handler.CancelAfterTimeout(timeout)

		// Verify context is created
		require.NotNil(t, ctx)
		require.NotNil(t, cancel)

		// Context should be cancelled immediately
		select {
		case <-ctx.Done():
			// Context was cancelled as expected
			assert.Equal(t, "context canceled", ctx.Err().Error())
		case <-time.After(100 * time.Millisecond):
			// Context was not cancelled within expected time
			t.Fatal("context was not cancelled within expected time")
		}
	})

	// Test case 3: Cancel after timeout and negative timeout
	t.Run("CancelAfterTimeoutWithNegativeTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		timeout := -1 * time.Second

		// Create a context that will be cancelled after timeout
		ctx, cancel := handler.CancelAfterTimeout(timeout)

		// Verify context is created
		require.NotNil(t, ctx)
		require.NotNil(t, cancel)

		// Context should be cancelled immediately
		select {
		case <-ctx.Done():
			// Context was cancelled as expected
			assert.Equal(t, "context canceled", ctx.Err().Error())
		case <-time.After(100 * time.Millisecond):
			// Context was not cancelled within expected time
			t.Fatal("context was not cancelled within expected time")
		}
	})
}

func TestTimeoutHandler_CreateTimeoutError(t *testing.T) {
	// Test case 1: Create timeout error successfully
	t.Run("CreateTimeoutErrorSuccessfully", func(t *testing.T) {
		handler := NewTimeoutHandler()

		operation := "test operation"
		timeout := 10 * time.Second

		err := handler.CreateTimeoutError(operation, timeout)

		// Verify timeout error is created
		require.Error(t, err)
		assert.Equal(t, "test operation timed out after 10s", err.Error())
	})

	// Test case 2: Create timeout error with empty operation
	t.Run("CreateTimeoutErrorWithEmptyOperation", func(t *testing.T) {
		handler := NewTimeoutHandler()

		operation := ""
		timeout := 10 * time.Second

		err := handler.CreateTimeoutError(operation, timeout)

		// Verify timeout error is created
		require.Error(t, err)
		assert.Equal(t, "operation timed out after 10s", err.Error())
	})

	// Test case 3: Create timeout error with zero timeout
	t.Run("CreateTimeoutErrorWithZeroTimeout", func(t *testing.T) {
		handler := NewTimeoutHandler()

		operation := "test operation"
		timeout := 0 * time.Second

		err := handler.CreateTimeoutError(operation, timeout)

		// Verify timeout error is created
		require.Error(t, err)
		assert.Equal(t, "test operation timed out after 0s", err.Error())
	})
}