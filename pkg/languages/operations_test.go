package languages

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockDockerClient implements the DockerClient interface for testing
type MockDockerClient struct {
	mock.Mock
}

func (m *MockDockerClient) CreateContainer(ctx context.Context, config *ContainerConfig) (string, error) {
	args := m.Called(ctx, config)
	return args.String(0), args.Error(1)
}

func (m *MockDockerClient) StartContainer(ctx context.Context, containerID string) error {
	args := m.Called(ctx, containerID)
	return args.Error(0)
}

func (m *MockDockerClient) StopContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockDockerClient) RestartContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockDockerClient) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	args := m.Called(ctx, containerID, force)
	return args.Error(0)
}

func (m *MockDockerClient) InspectContainer(ctx context.Context, containerID string) (types.ContainerJSON, error) {
	args := m.Called(ctx, containerID)
	return args.Get(0).(types.ContainerJSON), args.Error(1)
}

func (m *MockDockerClient) ListContainers(ctx context.Context, all bool, filters filters.Args) ([]types.Container, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]types.Container), args.Error(1)
}

func (m *MockDockerClient) GetContainerLogs(ctx context.Context, containerID string, options ContainerLogsOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, containerID, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockDockerClient) GetContainerStats(ctx context.Context, containerID string, stream bool) (types.ContainerStats, error) {
	args := m.Called(ctx, containerID, stream)
	return args.Get(0).(types.ContainerStats), args.Error(1)
}

func (m *MockDockerClient) ExecCreate(ctx context.Context, containerID string, config ExecConfig) (string, error) {
	args := m.Called(ctx, containerID, config)
	return args.String(0), args.Error(1)
}

func (m *MockDockerClient) ExecStart(ctx context.Context, execID string, config ExecStartConfig) error {
	args := m.Called(ctx, execID, config)
	return args.Error(0)
}

func (m *MockDockerClient) ExecInspect(ctx context.Context, execID string) (types.ContainerExecInspect, error) {
	args := m.Called(ctx, execID)
	return args.Get(0).(types.ContainerExecInspect), args.Error(1)
}

func (m *MockDockerClient) ExecResize(ctx context.Context, execID string, height, width int) error {
	args := m.Called(ctx, execID, height, width)
	return args.Error(0)
}

func (m *MockDockerClient) BuildImage(ctx context.Context, dockerfile io.Reader, options ImageBuildOptions) (types.ImageBuildResponse, error) {
	args := m.Called(ctx, dockerfile, options)
	return args.Get(0).(types.ImageBuildResponse), args.Error(1)
}

func (m *MockDockerClient) PullImage(ctx context.Context, ref string, options ImagePullOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, ref, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockDockerClient) RemoveImage(ctx context.Context, imageID string, options ImageRemoveOptions) ([]types.ImageDelete, error) {
	args := m.Called(ctx, imageID, options)
	return args.Get(0).([]types.ImageDelete), args.Error(1)
}

func (m *MockDockerClient) InspectImage(ctx context.Context, imageID string) (types.ImageInspect, error) {
	args := m.Called(ctx, imageID)
	return args.Get(0).(types.ImageInspect), args.Error(1)
}

func (m *MockDockerClient) ListImages(ctx context.Context, all bool, filters filters.Args) ([]image.Summary, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]image.Summary), args.Error(1)
}

func (m *MockDockerClient) TagImage(ctx context.Context, imageID, ref string) error {
	args := m.Called(ctx, imageID, ref)
	return args.Error(0)
}

func (m *MockDockerClient) PruneImages(ctx context.Context, filters filters.Args) (types.ImagesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.ImagesPruneReport), args.Error(1)
}

func (m *MockDockerClient) CreateVolume(ctx context.Context, options VolumeCreateOptions) (types.Volume, error) {
	args := m.Called(ctx, options)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockDockerClient) InspectVolume(ctx context.Context, volumeID string) (types.Volume, error) {
	args := m.Called(ctx, volumeID)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockDockerClient) ListVolumes(ctx context.Context, filters filters.Args) (volume.VolumesListOKBody, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(volume.VolumesListOKBody), args.Error(1)
}

func (m *MockDockerClient) RemoveVolume(ctx context.Context, volumeID string, force bool) error {
	args := m.Called(ctx, volumeID, force)
	return args.Error(0)
}

func (m *MockDockerClient) PruneVolumes(ctx context.Context, filters filters.Args) (types.VolumesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.VolumesPruneReport), args.Error(1)
}

func (m *MockDockerClient) CreateNetwork(ctx context.Context, options NetworkCreateOptions) (string, string, error) {
	args := m.Called(ctx, options)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockDockerClient) InspectNetwork(ctx context.Context, networkID string) (types.NetworkResource, error) {
	args := m.Called(ctx, networkID)
	return args.Get(0).(types.NetworkResource), args.Error(1)
}

func (m *MockDockerClient) ListNetworks(ctx context.Context, filters filters.Args) ([]types.NetworkResource, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).([]types.NetworkResource), args.Error(1)
}

func (m *MockDockerClient) RemoveNetwork(ctx context.Context, networkID string) error {
	args := m.Called(ctx, networkID)
	return args.Error(0)
}

func (m *MockDockerClient) PruneNetworks(ctx context.Context, filters filters.Args) (types.NetworksPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.NetworksPruneReport), args.Error(1)
}

func (m *MockDockerClient) GetInfo(ctx context.Context) (types.Info, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Info), args.Error(1)
}

func (m *MockDockerClient) GetVersion(ctx context.Context) (types.Version, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Version), args.Error(1)
}

func (m *MockDockerClient) Ping(ctx context.Context) (types.Ping, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Ping), args.Error(1)
}

func (m *MockDockerClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestNewLanguageOperations(t *testing.T) {
	// Test case 1: Create new language operations
	t.Run("NewLanguageOperations", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"compile": "gcc -o main main.c",
				"run":     "./main",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		// Verify operations is created
		require.NotNil(t, operations)
		assert.Equal(t, mockClient, operations.dockerClient)
		assert.Equal(t, config, operations.config)
		assert.NotNil(t, operations.logger)
	})
}

func TestLanguageOperations_Compile(t *testing.T) {
	// Test case 1: Compile successfully
	t.Run("CompileSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"compile": "gcc -o main main.c",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "int main() { return 0; }"
		options := map[string]interface{}{
			"output": "main",
		}

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation
		execID := "test-exec-id"
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID, nil)

		// Mock exec start
		mockClient.On("ExecStart", ctx, execID, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil)

		// Mock exec inspect
		mockClient.On("ExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil)

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		result, err := operations.Compile(ctx, code, options)

		// Verify compilation is successful
		require.NoError(t, err)
		assert.NotEmpty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Compile with no compile command
	t.Run("CompileWithNoCompileCommand", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"run": "./main",
				// No compile command
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "int main() { return 0; }"
		options := map[string]interface{}{}

		result, err := operations.Compile(ctx, code, options)

		// Verify compilation fails
		require.Error(t, err)
		assert.Equal(t, "compile command not supported for language: test-language", err.Error())
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Compile with container creation error
	t.Run("CompileWithContainerCreationError", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"compile": "gcc -o main main.c",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "int main() { return 0; }"
		options := map[string]interface{}{}

		// Mock container creation with error
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", assert.AnError)

		result, err := operations.Compile(ctx, code, options)

		// Verify compilation fails
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_Run(t *testing.T) {
	// Test case 1: Run successfully
	t.Run("RunSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"run": "./main",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "int main() { return 0; }"
		options := map[string]interface{}{
			"args": []string{"arg1", "arg2"},
		}

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation
		execID := "test-exec-id"
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID, nil)

		// Mock exec start
		mockClient.On("ExecStart", ctx, execID, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil)

		// Mock exec inspect
		mockClient.On("ExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil)

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		result, err := operations.Run(ctx, code, options)

		// Verify execution is successful
		require.NoError(t, err)
		assert.NotEmpty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Run with no run command
	t.Run("RunWithNoRunCommand", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"compile": "gcc -o main main.c",
				// No run command
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "int main() { return 0; }"
		options := map[string]interface{}{}

		result, err := operations.Run(ctx, code, options)

		// Verify execution fails
		require.Error(t, err)
		assert.Equal(t, "run command not supported for language: test-language", err.Error())
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Run with container creation error
	t.Run("RunWithContainerCreationError", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"run": "./main",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "int main() { return 0; }"
		options := map[string]interface{}{}

		// Mock container creation with error
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", assert.AnError)

		result, err := operations.Run(ctx, code, options)

		// Verify execution fails
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_Test(t *testing.T) {
	// Test case 1: Test successfully
	t.Run("TestSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"test": "pytest",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def test_example(): assert 1 + 1 == 2"
		options := map[string]interface{}{
			"verbose": true,
		}

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation
		execID := "test-exec-id"
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID, nil)

		// Mock exec start
		mockClient.On("ExecStart", ctx, execID, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil)

		// Mock exec inspect
		mockClient.On("ExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil)

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		result, err := operations.Test(ctx, code, options)

		// Verify testing is successful
		require.NoError(t, err)
		assert.NotEmpty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Test with no test command
	t.Run("TestWithNoTestCommand", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"run": "./main",
				// No test command
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def test_example(): assert 1 + 1 == 2"
		options := map[string]interface{}{}

		result, err := operations.Test(ctx, code, options)

		// Verify testing fails
		require.Error(t, err)
		assert.Equal(t, "test command not supported for language: test-language", err.Error())
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Test with container creation error
	t.Run("TestWithContainerCreationError", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"test": "pytest",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def test_example(): assert 1 + 1 == 2"
		options := map[string]interface{}{}

		// Mock container creation with error
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", assert.AnError)

		result, err := operations.Test(ctx, code, options)

		// Verify testing fails
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_Format(t *testing.T) {
	// Test case 1: Format successfully
	t.Run("FormatSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"format": "black",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def  example ( ) : return  1"
		options := map[string]interface{}{
			"line-length": 88,
		}

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation
		execID := "test-exec-id"
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID, nil)

		// Mock exec start
		mockClient.On("ExecStart", ctx, execID, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil)

		// Mock exec inspect
		mockClient.On("ExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil)

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		result, err := operations.Format(ctx, code, options)

		// Verify formatting is successful
		require.NoError(t, err)
		assert.NotEmpty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Format with no format command
	t.Run("FormatWithNoFormatCommand", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"run": "./main",
				// No format command
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def  example ( ) : return  1"
		options := map[string]interface{}{}

		result, err := operations.Format(ctx, code, options)

		// Verify formatting fails
		require.Error(t, err)
		assert.Equal(t, "format command not supported for language: test-language", err.Error())
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Format with container creation error
	t.Run("FormatWithContainerCreationError", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"format": "black",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def  example ( ) : return  1"
		options := map[string]interface{}{}

		// Mock container creation with error
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", assert.AnError)

		result, err := operations.Format(ctx, code, options)

		// Verify formatting fails
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_Lint(t *testing.T) {
	// Test case 1: Lint successfully
	t.Run("LintSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"lint": "pylint",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def example(): return"
		options := map[string]interface{}{
			"strict": true,
		}

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation
		execID := "test-exec-id"
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID, nil)

		// Mock exec start
		mockClient.On("ExecStart", ctx, execID, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil)

		// Mock exec inspect
		mockClient.On("ExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil)

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		result, err := operations.Lint(ctx, code, options)

		// Verify linting is successful
		require.NoError(t, err)
		assert.NotEmpty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Lint with no lint command
	t.Run("LintWithNoLintCommand", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"run": "./main",
				// No lint command
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def example(): return"
		options := map[string]interface{}{}

		result, err := operations.Lint(ctx, code, options)

		// Verify linting fails
		require.Error(t, err)
		assert.Equal(t, "lint command not supported for language: test-language", err.Error())
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Lint with container creation error
	t.Run("LintWithContainerCreationError", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Commands: map[string]string{
				"lint": "pylint",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		code := "def example(): return"
		options := map[string]interface{}{}

		// Mock container creation with error
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", assert.AnError)

		result, err := operations.Lint(ctx, code, options)

		// Verify linting fails
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_ExecuteCommand(t *testing.T) {
	// Test case 1: Execute command successfully
	t.Run("ExecuteCommandSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		command := "echo 'Hello, World!'"
		args := []string{}
		envVars := map[string]string{
			"PATH": "/usr/local/bin:/usr/bin:/bin",
		}

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation
		execID := "test-exec-id"
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID, nil)

		// Mock exec start
		mockClient.On("ExecStart", ctx, execID, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil)

		// Mock exec inspect
		mockClient.On("ExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil)

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		result, err := operations.ExecuteCommand(ctx, command, args, envVars)

		// Verify command execution is successful
		require.NoError(t, err)
		assert.NotEmpty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Execute command with container creation error
	t.Run("ExecuteCommandWithContainerCreationError", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		command := "echo 'Hello, World!'"
		args := []string{}
		envVars := map[string]string{}

		// Mock container creation with error
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", assert.AnError)

		result, err := operations.ExecuteCommand(ctx, command, args, envVars)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Execute command with non-zero exit code
	t.Run("ExecuteCommandWithNonZeroExitCode", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		command := "exit 1"
		args := []string{}
		envVars := map[string]string{}

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation
		execID := "test-exec-id"
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID, nil)

		// Mock exec start
		mockClient.On("ExecStart", ctx, execID, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil)

		// Mock exec inspect with non-zero exit code
		mockClient.On("ExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{
				ExitCode: 1,
			}, nil)

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		result, err := operations.ExecuteCommand(ctx, command, args, envVars)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("command exited with non-zero code: 1"), err)
		assert.NotEmpty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_ExecuteScript(t *testing.T) {
	// Test case 1: Execute script successfully
	t.Run("ExecuteScriptSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		script := "#!/bin/bash\necho 'Hello, World!'"
		envVars := map[string]string{
			"PATH": "/usr/local/bin:/usr/bin:/bin",
		}

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation
		execID := "test-exec-id"
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID, nil)

		// Mock exec start
		mockClient.On("ExecStart", ctx, execID, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil)

		// Mock exec inspect
		mockClient.On("ExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil)

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		result, err := operations.ExecuteScript(ctx, script, envVars)

		// Verify script execution is successful
		require.NoError(t, err)
		assert.NotEmpty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Execute script with container creation error
	t.Run("ExecuteScriptWithContainerCreationError", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()
		script := "#!/bin/bash\necho 'Hello, World!'"
		envVars := map[string]string{}

		// Mock container creation with error
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", assert.AnError)

		result, err := operations.ExecuteScript(ctx, script, envVars)

		// Verify script execution fails
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)
		assert.Empty(t, result)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_InstallDependencies(t *testing.T) {
	// Test case 1: Install dependencies successfully
	t.Run("InstallDependenciesSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dependencies: []Dependency{
				{
					Name:    "numpy",
					Version: "1.21.0",
					Type:    "pip",
				},
				{
					Name:    "requests",
					Version: "2.26.0",
					Type:    "pip",
				},
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()

		// Mock container creation
		containerID := "test-container-id"
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return(containerID, nil)

		// Mock container start
		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		// Mock exec creation for each dependency
		execID1 := "test-exec-id-1"
		execID2 := "test-exec-id-2"

		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID1, nil).Once()
		mockClient.On("ExecCreate", ctx, containerID, mock.AnythingOfType("docker.ExecConfig")).
			Return(execID2, nil).Once()

		// Mock exec start for each dependency
		mockClient.On("ExecStart", ctx, execID1, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil).Once()
		mockClient.On("ExecStart", ctx, execID2, mock.AnythingOfType("docker.ExecStartConfig")).
			Return(nil).Once()

		// Mock exec inspect for each dependency
		mockClient.On("ExecInspect", ctx, execID1).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil).Once()
		mockClient.On("ExecInspect", ctx, execID2).
			Return(types.ContainerExecInspect{
				ExitCode: 0,
			}, nil).Once()

		// Mock container removal
		mockClient.On("RemoveContainer", ctx, containerID, true).
			Return(nil)

		err := operations.InstallDependencies(ctx)

		// Verify dependency installation is successful
		require.NoError(t, err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Install dependencies with no dependencies
	t.Run("InstallDependenciesWithNoDependencies", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dependencies: []Dependency{}, // No dependencies
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()

		err := operations.InstallDependencies(ctx)

		// Verify dependency installation is successful (no dependencies to install)
		require.NoError(t, err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Install dependencies with container creation error
	t.Run("InstallDependenciesWithContainerCreationError", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dependencies: []Dependency{
				{
					Name:    "numpy",
					Version: "1.21.0",
					Type:    "pip",
				},
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		ctx := context.Background()

		// Mock container creation with error
		mockClient.On("CreateContainer", ctx, mock.AnythingOfType("*docker.ContainerConfig")).
			Return("", assert.AnError)

		err := operations.InstallDependencies(ctx)

		// Verify dependency installation fails
		require.Error(t, err)
		assert.Equal(t, assert.AnError, err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_createContainerConfig(t *testing.T) {
	// Test case 1: Create container config successfully
	t.Run("CreateContainerConfigSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			EnvVars: map[string]string{
				"ENV1": "value1",
				"ENV2": "value2",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		code := "int main() { return 0; }"
		envVars := map[string]string{
			"ENV3": "value3",
		}

		containerConfig := operations.createContainerConfig(code, envVars)

		// Verify container config is created
		require.NotNil(t, containerConfig)
		assert.Equal(t, config.Name, containerConfig.Image)
		assert.Equal(t, []string{code}, containerConfig.Cmd)

		// Verify environment variables are merged
		assert.Contains(t, containerConfig.Env, "ENV1=value1")
		assert.Contains(t, containerConfig.Env, "ENV2=value2")
		assert.Contains(t, containerConfig.Env, "ENV3=value3")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Create container config with no additional env vars
	t.Run("CreateContainerConfigWithNoAdditionalEnvVars", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			EnvVars: map[string]string{
				"ENV1": "value1",
				"ENV2": "value2",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		code := "int main() { return 0; }"
		envVars := map[string]string{} // No additional env vars

		containerConfig := operations.createContainerConfig(code, envVars)

		// Verify container config is created
		require.NotNil(t, containerConfig)
		assert.Equal(t, config.Name, containerConfig.Image)
		assert.Equal(t, []string{code}, containerConfig.Cmd)

		// Verify environment variables are from config only
		assert.Contains(t, containerConfig.Env, "ENV1=value1")
		assert.Contains(t, containerConfig.Env, "ENV2=value2")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Create container config with no config env vars
	t.Run("CreateContainerConfigWithNoConfigEnvVars", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			EnvVars:    map[string]string{}, // No config env vars
		}

		operations := NewLanguageOperations(mockClient, config)

		code := "int main() { return 0; }"
		envVars := map[string]string{
			"ENV3": "value3",
		}

		containerConfig := operations.createContainerConfig(code, envVars)

		// Verify container config is created
		require.NotNil(t, containerConfig)
		assert.Equal(t, config.Name, containerConfig.Image)
		assert.Equal(t, []string{code}, containerConfig.Cmd)

		// Verify environment variables are from additional env vars only
		assert.Contains(t, containerConfig.Env, "ENV3=value3")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_createExecConfig(t *testing.T) {
	// Test case 1: Create exec config successfully
	t.Run("CreateExecConfigSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		command := "gcc -o main main.c"
		args := []string{"-Wall", "-Wextra"}
		envVars := map[string]string{
			"CC": "gcc",
		}

		execConfig := operations.createExecConfig(command, args, envVars)

		// Verify exec config is created
		require.NotNil(t, execConfig)
		assert.Equal(t, []string{command}, execConfig.Cmd)
		assert.Contains(t, execConfig.Env, "CC=gcc")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Create exec config with no args
	t.Run("CreateExecConfigWithNoArgs", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		command := "gcc -o main main.c"
		args := []string{} // No args
		envVars := map[string]string{
			"CC": "gcc",
		}

		execConfig := operations.createExecConfig(command, args, envVars)

		// Verify exec config is created
		require.NotNil(t, execConfig)
		assert.Equal(t, []string{command}, execConfig.Cmd)
		assert.Contains(t, execConfig.Env, "CC=gcc")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Create exec config with no env vars
	t.Run("CreateExecConfigWithNoEnvVars", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		command := "gcc -o main main.c"
		args := []string{"-Wall", "-Wextra"}
		envVars := map[string]string{} // No env vars

		execConfig := operations.createExecConfig(command, args, envVars)

		// Verify exec config is created
		require.NotNil(t, execConfig)
		assert.Equal(t, []string{command}, execConfig.Cmd)
		assert.Empty(t, execConfig.Env)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_mergeEnvVars(t *testing.T) {
	// Test case 1: Merge env vars successfully
	t.Run("MergeEnvVarsSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			EnvVars: map[string]string{
				"ENV1": "value1",
				"ENV2": "value2",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		additionalEnvVars := map[string]string{
			"ENV2": "new-value2", // Override existing value
			"ENV3": "value3",     // New value
		}

		mergedEnvVars := operations.mergeEnvVars(additionalEnvVars)

		// Verify env vars are merged
		require.Len(t, mergedEnvVars, 3)
		assert.Equal(t, "value1", mergedEnvVars["ENV1"])
		assert.Equal(t, "new-value2", mergedEnvVars["ENV2"]) // Overridden
		assert.Equal(t, "value3", mergedEnvVars["ENV3"])

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Merge env vars with no config env vars
	t.Run("MergeEnvVarsWithNoConfigEnvVars", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			EnvVars:    map[string]string{}, // No config env vars
		}

		operations := NewLanguageOperations(mockClient, config)

		additionalEnvVars := map[string]string{
			"ENV1": "value1",
			"ENV2": "value2",
		}

		mergedEnvVars := operations.mergeEnvVars(additionalEnvVars)

		// Verify env vars are merged
		require.Len(t, mergedEnvVars, 2)
		assert.Equal(t, "value1", mergedEnvVars["ENV1"])
		assert.Equal(t, "value2", mergedEnvVars["ENV2"])

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Merge env vars with no additional env vars
	t.Run("MergeEnvVarsWithNoAdditionalEnvVars", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			EnvVars: map[string]string{
				"ENV1": "value1",
				"ENV2": "value2",
			},
		}

		operations := NewLanguageOperations(mockClient, config)

		additionalEnvVars := map[string]string{} // No additional env vars

		mergedEnvVars := operations.mergeEnvVars(additionalEnvVars)

		// Verify env vars are merged
		require.Len(t, mergedEnvVars, 2)
		assert.Equal(t, "value1", mergedEnvVars["ENV1"])
		assert.Equal(t, "value2", mergedEnvVars["ENV2"])

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestLanguageOperations_envVarsToSlice(t *testing.T) {
	// Test case 1: Convert env vars to slice successfully
	t.Run("EnvVarsToSliceSuccessfully", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		envVars := map[string]string{
			"ENV1": "value1",
			"ENV2": "value2",
		}

		envSlice := operations.envVarsToSlice(envVars)

		// Verify env vars are converted to slice
		require.Len(t, envSlice, 2)
		assert.Contains(t, envSlice, "ENV1=value1")
		assert.Contains(t, envSlice, "ENV2=value2")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Convert empty env vars to slice
	t.Run("EnvVarsToSliceWithEmptyEnvVars", func(t *testing.T) {
		mockClient := new(MockDockerClient)
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		operations := NewLanguageOperations(mockClient, config)

		envVars := map[string]string{} // Empty env vars

		envSlice := operations.envVarsToSlice(envVars)

		// Verify env vars are converted to empty slice
		assert.Empty(t, envSlice)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}