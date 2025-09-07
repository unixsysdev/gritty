package executor

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewScriptExecutor(t *testing.T) {
	// Test case 1: Create new script executor
	t.Run("NewScriptExecutor", func(t *testing.T) {
		executor := NewScriptExecutor()

		// Verify executor is created
		require.NotNil(t, executor)
		assert.NotNil(t, executor.logger)
	})
}

func TestScriptExecutor_ExecuteScript(t *testing.T) {
	// Test case 1: Execute script successfully
	t.Run("ExecuteScriptSuccessfully", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho 'Hello, World!'"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScript(ctx, containerID, script, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Execute script with empty container ID
	t.Run("ExecuteScriptWithEmptyContainerID", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := ""
		script := "#!/bin/bash\necho 'Hello, World!'"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute script with empty script
	t.Run("ExecuteScriptWithEmptyScript", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute script with zero timeout
	t.Run("ExecuteScriptWithZeroTimeout", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho 'Hello, World!'"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute script that fails
	t.Run("ExecuteScriptThatFails", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\nexit 1" // Script that exits with code 1
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 6: Execute script that times out
	t.Run("ExecuteScriptThatTimesOut", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\nsleep 10" // Script that sleeps for 10 seconds
		timeout := 1 * time.Second      // Timeout after 1 second

		output, exitCode, err := executor.ExecuteScript(ctx, containerID, script, timeout)

		// Verify script execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})
}

func TestScriptExecutor_ExecuteScriptWithEnv(t *testing.T) {
	// Test case 1: Execute script with environment variables successfully
	t.Run("ExecuteScriptWithEnvSuccessfully", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho $TEST_VAR"
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithEnv(ctx, containerID, script, env, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Execute script with environment variables and empty container ID
	t.Run("ExecuteScriptWithEnvWithEmptyContainerID", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := ""
		script := "#!/bin/bash\necho $TEST_VAR"
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithEnv(ctx, containerID, script, env, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute script with environment variables and empty script
	t.Run("ExecuteScriptWithEnvWithEmptyScript", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithEnv(ctx, containerID, script, env, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute script with environment variables and zero timeout
	t.Run("ExecuteScriptWithEnvWithZeroTimeout", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho $TEST_VAR"
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithEnv(ctx, containerID, script, env, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute script with environment variables that fails
	t.Run("ExecuteScriptWithEnvThatFails", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho $TEST_VAR && exit 1" // Script that exits with code 1
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithEnv(ctx, containerID, script, env, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 6: Execute script with environment variables that times out
	t.Run("ExecuteScriptWithEnvThatTimesOut", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho $TEST_VAR && sleep 10" // Script that sleeps for 10 seconds
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 1 * time.Second                          // Timeout after 1 second

		output, exitCode, err := executor.ExecuteScriptWithEnv(ctx, containerID, script, env, timeout)

		// Verify script execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})
}

func TestScriptExecutor_ExecuteScriptWithWorkingDir(t *testing.T) {
	// Test case 1: Execute script with working directory successfully
	t.Run("ExecuteScriptWithWorkingDirSuccessfully", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\npwd"
		workingDir := "/tmp"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithWorkingDir(ctx, containerID, script, workingDir, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "/tmp")
	})

	// Test case 2: Execute script with working directory and empty container ID
	t.Run("ExecuteScriptWithWorkingDirWithEmptyContainerID", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := ""
		script := "#!/bin/bash\npwd"
		workingDir := "/tmp"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithWorkingDir(ctx, containerID, script, workingDir, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute script with working directory and empty script
	t.Run("ExecuteScriptWithWorkingDirWithEmptyScript", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		workingDir := "/tmp"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithWorkingDir(ctx, containerID, script, workingDir, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute script with working directory and zero timeout
	t.Run("ExecuteScriptWithWorkingDirWithZeroTimeout", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\npwd"
		workingDir := "/tmp"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithWorkingDir(ctx, containerID, script, workingDir, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute script with working directory that fails
	t.Run("ExecuteScriptWithWorkingDirThatFails", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\npwd && exit 1" // Script that exits with code 1
		workingDir := "/tmp"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithWorkingDir(ctx, containerID, script, workingDir, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "/tmp")
	})

	// Test case 6: Execute script with working directory that times out
	t.Run("ExecuteScriptWithWorkingDirThatTimesOut", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\npwd && sleep 10" // Script that sleeps for 10 seconds
		workingDir := "/tmp"
		timeout := 1 * time.Second            // Timeout after 1 second

		output, exitCode, err := executor.ExecuteScriptWithWorkingDir(ctx, containerID, script, workingDir, timeout)

		// Verify script execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})
}

func TestScriptExecutor_ExecuteScriptWithUser(t *testing.T) {
	// Test case 1: Execute script with user successfully
	t.Run("ExecuteScriptWithUserSuccessfully", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\nwhoami"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithUser(ctx, containerID, script, user, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "root")
	})

	// Test case 2: Execute script with user and empty container ID
	t.Run("ExecuteScriptWithUserWithEmptyContainerID", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := ""
		script := "#!/bin/bash\nwhoami"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithUser(ctx, containerID, script, user, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute script with user and empty script
	t.Run("ExecuteScriptWithUserWithEmptyScript", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithUser(ctx, containerID, script, user, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute script with user and zero timeout
	t.Run("ExecuteScriptWithUserWithZeroTimeout", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\nwhoami"
		user := "root"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithUser(ctx, containerID, script, user, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute script with user that fails
	t.Run("ExecuteScriptWithUserThatFails", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\nwhoami && exit 1" // Script that exits with code 1
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithUser(ctx, containerID, script, user, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "root")
	})

	// Test case 6: Execute script with user that times out
	t.Run("ExecuteScriptWithUserThatTimesOut", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\nwhoami && sleep 10" // Script that sleeps for 10 seconds
		user := "root"
		timeout := 1 * time.Second                 // Timeout after 1 second

		output, exitCode, err := executor.ExecuteScriptWithUser(ctx, containerID, script, user, timeout)

		// Verify script execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})
}

func TestScriptExecutor_ExecuteScriptWithAllOptions(t *testing.T) {
	// Test case 1: Execute script with all options successfully
	t.Run("ExecuteScriptWithAllOptionsSuccessfully", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho $TEST_VAR && pwd && whoami"
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithAllOptions(ctx, containerID, script, env, workingDir, user, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
		assert.Contains(t, output, "/tmp")
		assert.Contains(t, output, "root")
	})

	// Test case 2: Execute script with all options and empty container ID
	t.Run("ExecuteScriptWithAllOptionsWithEmptyContainerID", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := ""
		script := "#!/bin/bash\necho $TEST_VAR && pwd && whoami"
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithAllOptions(ctx, containerID, script, env, workingDir, user, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute script with all options and empty script
	t.Run("ExecuteScriptWithAllOptionsWithEmptyScript", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithAllOptions(ctx, containerID, script, env, workingDir, user, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute script with all options and zero timeout
	t.Run("ExecuteScriptWithAllOptionsWithZeroTimeout", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho $TEST_VAR && pwd && whoami"
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithAllOptions(ctx, containerID, script, env, workingDir, user, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute script with all options that fails
	t.Run("ExecuteScriptWithAllOptionsThatFails", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho $TEST_VAR && pwd && whoami && exit 1" // Script that exits with code 1
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteScriptWithAllOptions(ctx, containerID, script, env, workingDir, user, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "Hello, World!")
		assert.Contains(t, output, "/tmp")
		assert.Contains(t, output, "root")
	})

	// Test case 6: Execute script with all options that times out
	t.Run("ExecuteScriptWithAllOptionsThatTimesOut", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "#!/bin/bash\necho $TEST_VAR && pwd && whoami && sleep 10" // Script that sleeps for 10 seconds
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 1 * time.Second // Timeout after 1 second

		output, exitCode, err := executor.ExecuteScriptWithAllOptions(ctx, containerID, script, env, workingDir, user, timeout)

		// Verify script execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})
}

func TestScriptExecutor_ExecutePythonScript(t *testing.T) {
	// Test case 1: Execute Python script successfully
	t.Run("ExecutePythonScriptSuccessfully", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "print('Hello, World!')"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecutePythonScript(ctx, containerID, script, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Execute Python script with empty container ID
	t.Run("ExecutePythonScriptWithEmptyContainerID", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := ""
		script := "print('Hello, World!')"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecutePythonScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute Python script with empty script
	t.Run("ExecutePythonScriptWithEmptyScript", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecutePythonScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute Python script with zero timeout
	t.Run("ExecutePythonScriptWithZeroTimeout", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "print('Hello, World!')"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecutePythonScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute Python script that fails
	t.Run("ExecutePythonScriptThatFails", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "import sys\nsys.exit(1)" // Script that exits with code 1
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecutePythonScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 6: Execute Python script that times out
	t.Run("ExecutePythonScriptThatTimesOut", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "import time\ntime.sleep(10)" // Script that sleeps for 10 seconds
		timeout := 1 * time.Second             // Timeout after 1 second

		output, exitCode, err := executor.ExecutePythonScript(ctx, containerID, script, timeout)

		// Verify script execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})
}

func TestScriptExecutor_ExecuteJavaScriptScript(t *testing.T) {
	// Test case 1: Execute JavaScript script successfully
	t.Run("ExecuteJavaScriptScriptSuccessfully", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "console.log('Hello, World!');"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteJavaScriptScript(ctx, containerID, script, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Execute JavaScript script with empty container ID
	t.Run("ExecuteJavaScriptScriptWithEmptyContainerID", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := ""
		script := "console.log('Hello, World!');"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteJavaScriptScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute JavaScript script with empty script
	t.Run("ExecuteJavaScriptScriptWithEmptyScript", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteJavaScriptScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute JavaScript script with zero timeout
	t.Run("ExecuteJavaScriptScriptWithZeroTimeout", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "console.log('Hello, World!');"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteJavaScriptScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute JavaScript script that fails
	t.Run("ExecuteJavaScriptScriptThatFails", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "process.exit(1);" // Script that exits with code 1
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteJavaScriptScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 6: Execute JavaScript script that times out
	t.Run("ExecuteJavaScriptScriptThatTimesOut", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script = "const setTimeout = require('timers/promises').setTimeout;\nawait setTimeout(10000);" // Script that sleeps for 10 seconds
		timeout := 1 * time.Second                                                                        // Timeout after 1 second

		output, exitCode, err := executor.ExecuteJavaScriptScript(ctx, containerID, script, timeout)

		// Verify script execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})
}

func TestScriptExecutor_ExecuteGoScript(t *testing.T) {
	// Test case 1: Execute Go script successfully
	t.Run("ExecuteGoScriptSuccessfully", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteGoScript(ctx, containerID, script, timeout)

		// Verify script is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Execute Go script with empty container ID
	t.Run("ExecuteGoScriptWithEmptyContainerID", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := ""
		script := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteGoScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute Go script with empty script
	t.Run("ExecuteGoScriptWithEmptyScript", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := ""
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteGoScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "script cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute Go script with zero timeout
	t.Run("ExecuteGoScriptWithZeroTimeout", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteGoScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute Go script that fails to compile
	t.Run("ExecuteGoScriptThatFailsToCompile", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, World!\" // Missing closing parenthesis\n}"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteGoScript(ctx, containerID, script, timeout)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "syntax error")
	})

	// Test case 6: Execute Go script that times out
	t.Run("ExecuteGoScriptThatTimesOut", func(t *testing.T) {
		executor := NewScriptExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		script = "package main\n\nimport (\n\t\"fmt\"\n\t\"time\"\n)\n\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n\ttime.Sleep(10 * time.Second)\n}" // Script that sleeps for 10 seconds
		timeout := 1 * time.Second                                                                                                       // Timeout after 1 second

		output, exitCode, err := executor.ExecuteGoScript(ctx, containerID, script, timeout)

		// Verify script execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "script timed out")
	})
}