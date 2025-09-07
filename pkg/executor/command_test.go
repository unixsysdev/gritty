package executor

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCommandExecutor(t *testing.T) {
	// Test case 1: Create new command executor
	t.Run("NewCommandExecutor", func(t *testing.T) {
		executor := NewCommandExecutor()

		// Verify executor is created
		require.NotNil(t, executor)
		assert.NotNil(t, executor.logger)
	})
}

func TestCommandExecutor_ExecuteCommand(t *testing.T) {
	// Test case 1: Execute command successfully
	t.Run("ExecuteCommandSuccessfully", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"echo", "Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommand(ctx, containerID, command, timeout)

		// Verify command is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Execute command with empty container ID
	t.Run("ExecuteCommandWithEmptyContainerID", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := ""
		command := []string{"echo", "Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommand(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute command with empty command
	t.Run("ExecuteCommandWithEmptyCommand", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommand(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "command cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute command with zero timeout
	t.Run("ExecuteCommandWithZeroTimeout", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"echo", "Hello, World!"}
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteCommand(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute command that fails
	t.Run("ExecuteCommandThatFails", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"exit", "1"} // Command that exits with code 1
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommand(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 6: Execute command that times out
	t.Run("ExecuteCommandThatTimesOut", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sleep", "10"} // Command that sleeps for 10 seconds
		timeout := 1 * time.Second         // Timeout after 1 second

		output, exitCode, err := executor.ExecuteCommand(ctx, containerID, command, timeout)

		// Verify command execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "command timed out")
	})
}

func TestCommandExecutor_ExecuteCommandWithStdin(t *testing.T) {
	// Test case 1: Execute command with stdin successfully
	t.Run("ExecuteCommandWithStdinSuccessfully", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"cat"}
		stdin := "Hello, World!"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithStdin(ctx, containerID, command, stdin, timeout)

		// Verify command is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Execute command with stdin and empty container ID
	t.Run("ExecuteCommandWithStdinWithEmptyContainerID", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := ""
		command := []string{"cat"}
		stdin := "Hello, World!"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithStdin(ctx, containerID, command, stdin, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute command with stdin and empty command
	t.Run("ExecuteCommandWithStdinWithEmptyCommand", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{}
		stdin := "Hello, World!"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithStdin(ctx, containerID, command, stdin, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "command cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute command with stdin and zero timeout
	t.Run("ExecuteCommandWithStdinWithZeroTimeout", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"cat"}
		stdin := "Hello, World!"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithStdin(ctx, containerID, command, stdin, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute command with stdin that fails
	t.Run("ExecuteCommandWithStdinThatFails", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "cat > /dev/null && exit 1"} // Command that reads stdin and exits with code 1
		stdin := "Hello, World!"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithStdin(ctx, containerID, command, stdin, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 6: Execute command with stdin that times out
	t.Run("ExecuteCommandWithStdinThatTimesOut", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "cat && sleep 10"} // Command that reads stdin and sleeps for 10 seconds
		stdin := "Hello, World!"
		timeout := 1 * time.Second                        // Timeout after 1 second

		output, exitCode, err := executor.ExecuteCommandWithStdin(ctx, containerID, command, stdin, timeout)

		// Verify command execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "command timed out")
	})
}

func TestCommandExecutor_ExecuteCommandWithEnv(t *testing.T) {
	// Test case 1: Execute command with environment variables successfully
	t.Run("ExecuteCommandWithEnvSuccessfully", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "echo $TEST_VAR"}
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithEnv(ctx, containerID, command, env, timeout)

		// Verify command is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 2: Execute command with environment variables and empty container ID
	t.Run("ExecuteCommandWithEnvWithEmptyContainerID", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := ""
		command := []string{"sh", "-c", "echo $TEST_VAR"}
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithEnv(ctx, containerID, command, env, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute command with environment variables and empty command
	t.Run("ExecuteCommandWithEnvWithEmptyCommand", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{}
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithEnv(ctx, containerID, command, env, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "command cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute command with environment variables and zero timeout
	t.Run("ExecuteCommandWithEnvWithZeroTimeout", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "echo $TEST_VAR"}
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithEnv(ctx, containerID, command, env, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute command with environment variables that fails
	t.Run("ExecuteCommandWithEnvThatFails", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "echo $TEST_VAR && exit 1"} // Command that exits with code 1
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithEnv(ctx, containerID, command, env, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "Hello, World!")
	})

	// Test case 6: Execute command with environment variables that times out
	t.Run("ExecuteCommandWithEnvThatTimesOut", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "echo $TEST_VAR && sleep 10"} // Command that sleeps for 10 seconds
		env := []string{"TEST_VAR=Hello, World!"}
		timeout := 1 * time.Second                                   // Timeout after 1 second

		output, exitCode, err := executor.ExecuteCommandWithEnv(ctx, containerID, command, env, timeout)

		// Verify command execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "command timed out")
	})
}

func TestCommandExecutor_ExecuteCommandWithWorkingDir(t *testing.T) {
	// Test case 1: Execute command with working directory successfully
	t.Run("ExecuteCommandWithWorkingDirSuccessfully", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"pwd"}
		workingDir := "/tmp"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithWorkingDir(ctx, containerID, command, workingDir, timeout)

		// Verify command is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "/tmp")
	})

	// Test case 2: Execute command with working directory and empty container ID
	t.Run("ExecuteCommandWithWorkingDirWithEmptyContainerID", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := ""
		command := []string{"pwd"}
		workingDir := "/tmp"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithWorkingDir(ctx, containerID, command, workingDir, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute command with working directory and empty command
	t.Run("ExecuteCommandWithWorkingDirWithEmptyCommand", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{}
		workingDir := "/tmp"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithWorkingDir(ctx, containerID, command, workingDir, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "command cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute command with working directory and zero timeout
	t.Run("ExecuteCommandWithWorkingDirWithZeroTimeout", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"pwd"}
		workingDir := "/tmp"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithWorkingDir(ctx, containerID, command, workingDir, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute command with working directory that fails
	t.Run("ExecuteCommandWithWorkingDirThatFails", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "pwd && exit 1"} // Command that exits with code 1
		workingDir := "/tmp"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithWorkingDir(ctx, containerID, command, workingDir, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "/tmp")
	})

	// Test case 6: Execute command with working directory that times out
	t.Run("ExecuteCommandWithWorkingDirThatTimesOut", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "pwd && sleep 10"} // Command that sleeps for 10 seconds
		workingDir := "/tmp"
		timeout := 1 * time.Second                         // Timeout after 1 second

		output, exitCode, err := executor.ExecuteCommandWithWorkingDir(ctx, containerID, command, workingDir, timeout)

		// Verify command execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "command timed out")
	})
}

func TestCommandExecutor_ExecuteCommandWithUser(t *testing.T) {
	// Test case 1: Execute command with user successfully
	t.Run("ExecuteCommandWithUserSuccessfully", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"whoami"}
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithUser(ctx, containerID, command, user, timeout)

		// Verify command is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "root")
	})

	// Test case 2: Execute command with user and empty container ID
	t.Run("ExecuteCommandWithUserWithEmptyContainerID", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := ""
		command := []string{"whoami"}
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithUser(ctx, containerID, command, user, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute command with user and empty command
	t.Run("ExecuteCommandWithUserWithEmptyCommand", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{}
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithUser(ctx, containerID, command, user, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "command cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute command with user and zero timeout
	t.Run("ExecuteCommandWithUserWithZeroTimeout", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"whoami"}
		user := "root"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithUser(ctx, containerID, command, user, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute command with user that fails
	t.Run("ExecuteCommandWithUserThatFails", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "whoami && exit 1"} // Command that exits with code 1
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithUser(ctx, containerID, command, user, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "root")
	})

	// Test case 6: Execute command with user that times out
	t.Run("ExecuteCommandWithUserThatTimesOut", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "whoami && sleep 10"} // Command that sleeps for 10 seconds
		user := "root"
		timeout := 1 * time.Second                             // Timeout after 1 second

		output, exitCode, err := executor.ExecuteCommandWithUser(ctx, containerID, command, user, timeout)

		// Verify command execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "command timed out")
	})
}

func TestCommandExecutor_ExecuteCommandWithAllOptions(t *testing.T) {
	// Test case 1: Execute command with all options successfully
	t.Run("ExecuteCommandWithAllOptionsSuccessfully", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "echo $TEST_VAR && pwd && whoami"}
		stdin := ""
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithAllOptions(ctx, containerID, command, stdin, env, workingDir, user, timeout)

		// Verify command is executed
		require.NoError(t, err)
		assert.Equal(t, 0, exitCode)
		assert.Contains(t, output, "Hello, World!")
		assert.Contains(t, output, "/tmp")
		assert.Contains(t, output, "root")
	})

	// Test case 2: Execute command with all options and empty container ID
	t.Run("ExecuteCommandWithAllOptionsWithEmptyContainerID", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := ""
		command := []string{"sh", "-c", "echo $TEST_VAR && pwd && whoami"}
		stdin := ""
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithAllOptions(ctx, containerID, command, stdin, env, workingDir, user, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 3: Execute command with all options and empty command
	t.Run("ExecuteCommandWithAllOptionsWithEmptyCommand", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{}
		stdin := ""
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithAllOptions(ctx, containerID, command, stdin, env, workingDir, user, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "command cannot be empty", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 4: Execute command with all options and zero timeout
	t.Run("ExecuteCommandWithAllOptionsWithZeroTimeout", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "echo $TEST_VAR && pwd && whoami"}
		stdin := ""
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 0 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithAllOptions(ctx, containerID, command, stdin, env, workingDir, user, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
	})

	// Test case 5: Execute command with all options that fails
	t.Run("ExecuteCommandWithAllOptionsThatFails", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "echo $TEST_VAR && pwd && whoami && exit 1"} // Command that exits with code 1
		stdin := ""
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 10 * time.Second

		output, exitCode, err := executor.ExecuteCommandWithAllOptions(ctx, containerID, command, stdin, env, workingDir, user, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, 1, exitCode)
		assert.Contains(t, output, "Hello, World!")
		assert.Contains(t, output, "/tmp")
		assert.Contains(t, output, "root")
	})

	// Test case 6: Execute command with all options that times out
	t.Run("ExecuteCommandWithAllOptionsThatTimesOut", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"sh", "-c", "echo $TEST_VAR && pwd && whoami && sleep 10"} // Command that sleeps for 10 seconds
		stdin := ""
		env := []string{"TEST_VAR=Hello, World!"}
		workingDir := "/tmp"
		user := "root"
		timeout := 1 * time.Second // Timeout after 1 second

		output, exitCode, err := executor.ExecuteCommandWithAllOptions(ctx, containerID, command, stdin, env, workingDir, user, timeout)

		// Verify command execution times out
		require.Error(t, err)
		assert.Equal(t, -1, exitCode)
		assert.Empty(t, output)
		assert.Contains(t, err.Error(), "command timed out")
	})
}

func TestCommandExecutor_ExecuteCommandInteractive(t *testing.T) {
	// Test case 1: Execute command interactively successfully
	t.Run("ExecuteCommandInteractiveSuccessfully", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"bash"}
		timeout := 10 * time.Second

		stdin, stdout, stderr, err := executor.ExecuteCommandInteractive(ctx, containerID, command, timeout)

		// Verify command is executed
		require.NoError(t, err)
		require.NotNil(t, stdin)
		require.NotNil(t, stdout)
		require.NotNil(t, stderr)

		// Write to stdin
		_, err = stdin.Write([]byte("echo 'Hello, World!'\n"))
		require.NoError(t, err)

		// Read from stdout
		output := make([]byte, 1024)
		n, err := stdout.Read(output)
		require.NoError(t, err)
		assert.Greater(t, n, 0)
		assert.Contains(t, string(output), "Hello, World!")

		// Close stdin to end the command
		err = stdin.Close()
		require.NoError(t, err)
	})

	// Test case 2: Execute command interactively with empty container ID
	t.Run("ExecuteCommandInteractiveWithEmptyContainerID", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := ""
		command := []string{"bash"}
		timeout := 10 * time.Second

		stdin, stdout, stderr, err := executor.ExecuteCommandInteractive(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Nil(t, stdin)
		assert.Nil(t, stdout)
		assert.Nil(t, stderr)
	})

	// Test case 3: Execute command interactively with empty command
	t.Run("ExecuteCommandInteractiveWithEmptyCommand", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{}
		timeout := 10 * time.Second

		stdin, stdout, stderr, err := executor.ExecuteCommandInteractive(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "command cannot be empty", err.Error())
		assert.Nil(t, stdin)
		assert.Nil(t, stdout)
		assert.Nil(t, stderr)
	})

	// Test case 4: Execute command interactively with zero timeout
	t.Run("ExecuteCommandInteractiveWithZeroTimeout", func(t *testing.T) {
		executor := NewCommandExecutor()

		ctx := context.Background()
		containerID := "test-container-id"
		command := []string{"bash"}
		timeout := 0 * time.Second

		stdin, stdout, stderr, err := executor.ExecuteCommandInteractive(ctx, containerID, command, timeout)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Nil(t, stdin)
		assert.Nil(t, stdout)
		assert.Nil(t, stderr)
	})
}