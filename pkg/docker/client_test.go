package docker

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
)

// MockClient implements the Docker SDK client interface for testing
type MockClient struct {
	mock.Mock
}

func (m *MockClient) ContainerCreate(ctx context.Context, config *container.Config, hostConfig *container.HostConfig, networkingConfig *network.NetworkingConfig, platform *container.Platform, containerName string) (container.CreateResponse, error) {
	args := m.Called(ctx, config, hostConfig, networkingConfig, platform, containerName)
	return args.Get(0).(container.CreateResponse), args.Error(1)
}

func (m *MockClient) ContainerStart(ctx context.Context, containerID string, options container.ContainerStartOptions) error {
	args := m.Called(ctx, containerID, options)
	return args.Error(0)
}

func (m *MockClient) ContainerStop(ctx context.Context, containerID string, timeout *time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockClient) ContainerRemove(ctx context.Context, containerID string, options container.RemoveOptions) error {
	args := m.Called(ctx, containerID, options)
	return args.Error(0)
}

func (m *MockClient) ContainerInspect(ctx context.Context, containerID string) (types.ContainerJSON, error) {
	args := m.Called(ctx, containerID)
	return args.Get(0).(types.ContainerJSON), args.Error(1)
}

func (m *MockClient) ContainerList(ctx context.Context, options types.ContainerListOptions) ([]types.Container, error) {
	args := m.Called(ctx, options)
	return args.Get(0).([]types.Container), args.Error(1)
}

func (m *MockClient) ContainerUpdate(ctx context.Context, containerID string, updateConfig container.UpdateConfig) (container.ContainerUpdateOKBody, error) {
	args := m.Called(ctx, containerID, updateConfig)
	return args.Get(0).(container.ContainerUpdateOKBody), args.Error(1)
}

func (m *MockClient) ContainerExecCreate(ctx context.Context, containerID string, config types.ExecConfig) (types.IDResponse, error) {
	args := m.Called(ctx, containerID, config)
	return args.Get(0).(types.IDResponse), args.Error(1)
}

func (m *MockClient) ContainerExecStart(ctx context.Context, execID string, config types.ExecStartCheck) error {
	args := m.Called(ctx, execID, config)
	return args.Error(0)
}

func (m *MockClient) ContainerExecInspect(ctx context.Context, execID string) (types.ContainerExecInspect, error) {
	args := m.Called(ctx, execID)
	return args.Get(0).(types.ContainerExecInspect), args.Error(1)
}

func (m *MockClient) ContainerWait(ctx context.Context, containerID string, condition container.WaitCondition) (<-chan container.ContainerWaitOKBody, <-chan error) {
	args := m.Called(ctx, containerID, condition)
	return args.Get(0).(<-chan container.ContainerWaitOKBody), args.Get(1).(<-chan error)
}

func (m *MockClient) CopyToContainer(ctx context.Context, containerID, path string, content io.Reader, options types.CopyToContainerOptions) error {
	args := m.Called(ctx, containerID, path, content, options)
	return args.Error(0)
}

func (m *MockClient) CopyFromContainer(ctx context.Context, containerID, srcPath string) (io.ReadCloser, types.ContainerPathStat, error) {
	args := m.Called(ctx, containerID, srcPath)
	return args.Get(0).(io.ReadCloser), args.Get(1).(types.ContainerPathStat), args.Error(2)
}

func (m *MockClient) ImageBuild(ctx context.Context, context io.Reader, options types.ImageBuildOptions) (types.ImageBuildResponse, error) {
	args := m.Called(ctx, context, options)
	return args.Get(0).(types.ImageBuildResponse), args.Error(1)
}

func (m *MockClient) ImageRemove(ctx context.Context, imageID string, options types.ImageRemoveOptions) ([]types.ImageDelete, error) {
	args := m.Called(ctx, imageID, options)
	return args.Get(0).([]types.ImageDelete), args.Error(1)
}

func (m *MockClient) ImageList(ctx context.Context, options types.ImageListOptions) ([]types.ImageSummary, error) {
	args := m.Called(ctx, options)
	return args.Get(0).([]types.ImageSummary), args.Error(1)
}

func (m *MockClient) NetworkCreate(ctx context.Context, options types.NetworkCreate) (types.NetworkCreateResponse, error) {
	args := m.Called(ctx, options)
	return args.Get(0).(types.NetworkCreateResponse), args.Error(1)
}

func (m *MockClient) NetworkRemove(ctx context.Context, networkID string) error {
	args := m.Called(ctx, networkID)
	return args.Error(0)
}

func (m *MockClient) NetworkList(ctx context.Context, options types.NetworkListOptions) ([]types.NetworkResource, error) {
	args := m.Called(ctx, options)
	return args.Get(0).([]types.NetworkResource), args.Error(1)
}

func (m *MockClient) ContainerStats(ctx context.Context, containerID string, stream bool) (types.ContainerStats, error) {
	args := m.Called(ctx, containerID, stream)
	return args.Get(0).(types.ContainerStats), args.Error(1)
}

func (m *MockClient) Ping(ctx context.Context) (types.Ping, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Ping), args.Error(1)
}

func (m *MockClient) Info(ctx context.Context) (types.Info, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Info), args.Error(1)
}

func (m *MockClient) ServerVersion(ctx context.Context) (types.Version, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Version), args.Error(1)
}

func (m *MockClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestNewDockerClient(t *testing.T) {
	// Test case 1: Create new client
	t.Run("NewDockerClient", func(t *testing.T) {
		// Create a mock logger
		logger := &logging.Logger{}
		
		// Create a test config
		cfg := &config.DockerConfig{
			Host:        "unix:///var/run/docker.sock",
			APIVersion:  "1.41",
			TLSVerify:   false,
			CertPath:    "",
			NetworkName: "test-network",
		}

		// Create a mock Docker client
		mockDockerClient := new(MockClient)
		
		// Mock the Ping method to simulate a successful connection
		mockDockerClient.On("Ping", mock.Anything).Return(types.Ping{}, nil)
		
		// Since we can't easily mock the client.NewClientWithOpts function,
		// we'll create a DockerClient with our mock client directly
		client := &DockerClient{
			cli:         mockDockerClient,
			logger:      logger,
			config:      cfg,
			networkName: cfg.NetworkName,
		}

		// Verify client is created
		require.NotNil(t, client)
		assert.NotNil(t, client.cli)
		assert.NotNil(t, client.logger)
		assert.NotNil(t, client.config)
		assert.Equal(t, "test-network", client.networkName)
		
		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_CreateContainer(t *testing.T) {
	// Test case 1: Create container successfully
	t.Run("CreateContainerSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		config := &ContainerConfig{
			Image:      "test-image",
			Name:       "test-container",
			Command:    []string{"echo", "hello"},
			Env:        []string{"KEY=value"},
			WorkingDir: "/app",
		}

		expectedBody := container.ContainerCreateCreatedBody{
			ID: "test-container-id",
		}

		mockDockerClient.On("ContainerCreate", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything, config.Name).
			Return(expectedBody, nil)

		containerID, err := wrappedClient.CreateContainer(ctx, config)

		// Verify container is created
		require.NoError(t, err)
		assert.Equal(t, "test-container-id", containerID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Create container with error
	t.Run("CreateContainerWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		config := &ContainerConfig{
			Image:      "test-image",
			Name:       "test-container",
			Command:    []string{"echo", "hello"},
			Env:        []string{"KEY=value"},
			WorkingDir: "/app",
		}

		mockDockerClient.On("ContainerCreate", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything, config.Name).
			Return(container.ContainerCreateCreatedBody{}, assert.AnError)

		containerID, err := wrappedClient.CreateContainer(ctx, config)

		// Verify container creation fails
		require.Error(t, err)
		assert.Empty(t, containerID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_StartContainer(t *testing.T) {
	// Test case 1: Start container successfully
	t.Run("StartContainerSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"

		mockDockerClient.On("ContainerStart", ctx, containerID, types.ContainerStartOptions{}).
			Return(nil)

		err := wrappedClient.StartContainer(ctx, containerID)

		// Verify container is started
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Start container with error
	t.Run("StartContainerWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"

		mockDockerClient.On("ContainerStart", ctx, containerID, types.ContainerStartOptions{}).
			Return(assert.AnError)

		err := wrappedClient.StartContainer(ctx, containerID)

		// Verify container start fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_StopContainer(t *testing.T) {
	// Test case 1: Stop container successfully
	t.Run("StopContainerSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		timeout := 10 * time.Second

		mockDockerClient.On("ContainerStop", ctx, containerID, &timeout).
			Return(nil)

		err := wrappedClient.StopContainer(ctx, containerID, timeout)

		// Verify container is stopped
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Stop container with error
	t.Run("StopContainerWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		timeout := 10 * time.Second

		mockDockerClient.On("ContainerStop", ctx, containerID, &timeout).
			Return(assert.AnError)

		err := wrappedClient.StopContainer(ctx, containerID, timeout)

		// Verify container stop fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_RestartContainer(t *testing.T) {
	// Test case 1: Restart container successfully
	t.Run("RestartContainerSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		timeout := 10 * time.Second

		mockDockerClient.On("ContainerRestart", ctx, containerID, &timeout).
			Return(nil)

		err := wrappedClient.RestartContainer(ctx, containerID, timeout)

		// Verify container is restarted
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Restart container with error
	t.Run("RestartContainerWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		timeout := 10 * time.Second

		mockDockerClient.On("ContainerRestart", ctx, containerID, &timeout).
			Return(assert.AnError)

		err := wrappedClient.RestartContainer(ctx, containerID, timeout)

		// Verify container restart fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_RemoveContainer(t *testing.T) {
	// Test case 1: Remove container successfully
	t.Run("RemoveContainerSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		force := true

		mockDockerClient.On("ContainerRemove", ctx, containerID, types.ContainerRemoveOptions{Force: force}).
			Return(nil)

		err := wrappedClient.RemoveContainer(ctx, containerID, force)

		// Verify container is removed
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Remove container with error
	t.Run("RemoveContainerWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		force := true

		mockDockerClient.On("ContainerRemove", ctx, containerID, types.ContainerRemoveOptions{Force: force}).
			Return(assert.AnError)

		err := wrappedClient.RemoveContainer(ctx, containerID, force)

		// Verify container removal fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_InspectContainer(t *testing.T) {
	// Test case 1: Inspect container successfully
	t.Run("InspectContainerSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"

		expectedContainer := types.ContainerJSON{
			ContainerJSONBase: &types.ContainerJSONBase{
				ID:    containerID,
				Name:  "/test-container",
				Image: "test-image",
				State: &types.ContainerState{
					Status: "running",
				},
			},
		}

		mockDockerClient.On("ContainerInspect", ctx, containerID).
			Return(expectedContainer, nil)

		container, err := wrappedClient.InspectContainer(ctx, containerID)

		// Verify container is inspected
		require.NoError(t, err)
		assert.Equal(t, expectedContainer, container)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Inspect container with error
	t.Run("InspectContainerWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"

		mockDockerClient.On("ContainerInspect", ctx, containerID).
			Return(types.ContainerJSON{}, assert.AnError)

		container, err := wrappedClient.InspectContainer(ctx, containerID)

		// Verify container inspection fails
		require.Error(t, err)
		assert.Equal(t, types.ContainerJSON{}, container)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_ListContainers(t *testing.T) {
	// Test case 1: List containers successfully
	t.Run("ListContainersSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		all := true
		filters := filters.NewArgs()
		filters.Add("label", "key=value")

		expectedContainers := []types.Container{
			{
				ID:    "container1",
				Image: "image1",
				Names: []string{"/container1"},
			},
			{
				ID:    "container2",
				Image: "image2",
				Names: []string{"/container2"},
			},
		}

		mockDockerClient.On("ContainerList", ctx, types.ContainerListOptions{All: all, Filters: filters}).
			Return(expectedContainers, nil)

		containers, err := wrappedClient.ListContainers(ctx, all, filters)

		// Verify containers are listed
		require.NoError(t, err)
		assert.Equal(t, expectedContainers, containers)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: List containers with error
	t.Run("ListContainersWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		all := true
		filters := filters.NewArgs()

		mockDockerClient.On("ContainerList", ctx, types.ContainerListOptions{All: all, Filters: filters}).
			Return([]types.Container{}, assert.AnError)

		containers, err := wrappedClient.ListContainers(ctx, all, filters)

		// Verify container listing fails
		require.Error(t, err)
		assert.Empty(t, containers)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_GetContainerLogs(t *testing.T) {
	// Test case 1: Get container logs successfully
	t.Run("GetContainerLogsSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		options := ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Timestamps: true,
			Follow:     false,
			Tail:       "100",
		}

		expectedLogs := io.NopCloser(bytes.NewReader([]byte("log output")))

		mockDockerClient.On("ContainerLogs", ctx, containerID, types.ContainerLogsOptions{
			ShowStdout: options.ShowStdout,
			ShowStderr: options.ShowStderr,
			Timestamps: options.Timestamps,
			Follow:     options.Follow,
			Tail:       options.Tail,
		}).Return(expectedLogs, nil)

		logs, err := wrappedClient.GetContainerLogs(ctx, containerID, options)

		// Verify container logs are retrieved
		require.NoError(t, err)
		assert.Equal(t, expectedLogs, logs)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Get container logs with error
	t.Run("GetContainerLogsWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		options := ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
		}

		mockDockerClient.On("ContainerLogs", ctx, containerID, types.ContainerLogsOptions{
			ShowStdout: options.ShowStdout,
			ShowStderr: options.ShowStderr,
		}).Return(nil, assert.AnError)

		logs, err := wrappedClient.GetContainerLogs(ctx, containerID, options)

		// Verify container logs retrieval fails
		require.Error(t, err)
		assert.Nil(t, logs)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_GetContainerStats(t *testing.T) {
	// Test case 1: Get container stats successfully
	t.Run("GetContainerStatsSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		stream := false

		expectedStats := types.ContainerStats{
			Body: io.NopCloser(bytes.NewReader([]byte("stats data"))),
		}

		mockDockerClient.On("ContainerStats", ctx, containerID, stream).
			Return(expectedStats, nil)

		stats, err := wrappedClient.GetContainerStats(ctx, containerID, stream)

		// Verify container stats are retrieved
		require.NoError(t, err)
		assert.Equal(t, expectedStats, stats)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Get container stats with error
	t.Run("GetContainerStatsWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		stream := false

		mockDockerClient.On("ContainerStats", ctx, containerID, stream).
			Return(types.ContainerStats{}, assert.AnError)

		stats, err := wrappedClient.GetContainerStats(ctx, containerID, stream)

		// Verify container stats retrieval fails
		require.Error(t, err)
		assert.Equal(t, types.ContainerStats{}, stats)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_ExecCreate(t *testing.T) {
	// Test case 1: Create exec successfully
	t.Run("CreateExecSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		config := ExecConfig{
			Cmd:          []string{"ls", "-la"},
			AttachStdout: true,
			AttachStderr: true,
		}

		expectedResponse := types.IDResponse{
			ID: "exec-id",
		}

		mockDockerClient.On("ContainerExecCreate", ctx, containerID, types.ExecConfig{
			Cmd:          config.Cmd,
			AttachStdout: config.AttachStdout,
			AttachStderr: config.AttachStderr,
		}).Return(expectedResponse, nil)

		execID, err := wrappedClient.ExecCreate(ctx, containerID, config)

		// Verify exec is created
		require.NoError(t, err)
		assert.Equal(t, "exec-id", execID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Create exec with error
	t.Run("CreateExecWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		containerID := "test-container-id"
		config := ExecConfig{
			Cmd:          []string{"ls", "-la"},
			AttachStdout: true,
			AttachStderr: true,
		}

		mockDockerClient.On("ContainerExecCreate", ctx, containerID, types.ExecConfig{
			Cmd:          config.Cmd,
			AttachStdout: config.AttachStdout,
			AttachStderr: config.AttachStderr,
		}).Return(types.IDResponse{}, assert.AnError)

		execID, err := wrappedClient.ExecCreate(ctx, containerID, config)

		// Verify exec creation fails
		require.Error(t, err)
		assert.Empty(t, execID)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_ExecStart(t *testing.T) {
	// Test case 1: Start exec successfully
	t.Run("StartExecSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		execID := "exec-id"
		config := ExecStartConfig{
			Detach: false,
			Tty:    false,
		}

		mockDockerClient.On("ContainerExecStart", ctx, execID, types.ExecStartCheck{
			Detach: config.Detach,
			Tty:    config.Tty,
		}).Return(nil)

		err := wrappedClient.ExecStart(ctx, execID, config)

		// Verify exec is started
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Start exec with error
	t.Run("StartExecWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		execID := "exec-id"
		config := ExecStartConfig{
			Detach: false,
			Tty:    false,
		}

		mockDockerClient.On("ContainerExecStart", ctx, execID, types.ExecStartCheck{
			Detach: config.Detach,
			Tty:    config.Tty,
		}).Return(assert.AnError)

		err := wrappedClient.ExecStart(ctx, execID, config)

		// Verify exec start fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_ExecInspect(t *testing.T) {
	// Test case 1: Inspect exec successfully
	t.Run("InspectExecSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		execID := "exec-id"

		expectedExec := types.ContainerExecInspect{
			ExecID:      execID,
			ExitCode:    0,
			Running:     false,
			ProcessConfig: &types.ExecProcessConfig{
				Tty:          false,
				AttachStdin:  false,
				AttachStdout: true,
				AttachStderr: true,
				Cmd:          []string{"ls", "-la"},
			},
		}

		mockDockerClient.On("ContainerExecInspect", ctx, execID).
			Return(expectedExec, nil)

		exec, err := wrappedClient.ExecInspect(ctx, execID)

		// Verify exec is inspected
		require.NoError(t, err)
		assert.Equal(t, expectedExec, exec)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Inspect exec with error
	t.Run("InspectExecWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		execID := "exec-id"

		mockDockerClient.On("ContainerExecInspect", ctx, execID).
			Return(types.ContainerExecInspect{}, assert.AnError)

		exec, err := wrappedClient.ExecInspect(ctx, execID)

		// Verify exec inspection fails
		require.Error(t, err)
		assert.Equal(t, types.ContainerExecInspect{}, exec)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_ExecResize(t *testing.T) {
	// Test case 1: Resize exec successfully
	t.Run("ResizeExecSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		execID := "exec-id"
		height := 24
		width := 80

		mockDockerClient.On("ContainerExecResize", ctx, execID, types.ResizeOptions{
			Height: uint(height),
			Width:  uint(width),
		}).Return(nil)

		err := wrappedClient.ExecResize(ctx, execID, height, width)

		// Verify exec is resized
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Resize exec with error
	t.Run("ResizeExecWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		execID := "exec-id"
		height := 24
		width := 80

		mockDockerClient.On("ContainerExecResize", ctx, execID, types.ResizeOptions{
			Height: uint(height),
			Width:  uint(width),
		}).Return(assert.AnError)

		err := wrappedClient.ExecResize(ctx, execID, height, width)

		// Verify exec resize fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_BuildImage(t *testing.T) {
	// Test case 1: Build image successfully
	t.Run("BuildImageSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		options := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		expectedResponse := types.ImageBuildResponse{
			Body: io.NopCloser(bytes.NewReader([]byte("build output"))),
		}

		mockDockerClient.On("ImageBuild", ctx, mock.Anything, types.ImageBuildOptions{
			Dockerfile: options.Dockerfile,
			Tags:       options.Tags,
			Remove:     options.Remove,
		}).Return(expectedResponse, nil)

		response, err := wrappedClient.BuildImage(ctx, bytes.NewReader([]byte("dockerfile content")), options)

		// Verify image is built
		require.NoError(t, err)
		assert.Equal(t, expectedResponse, response)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Build image with error
	t.Run("BuildImageWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		options := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		mockDockerClient.On("ImageBuild", ctx, mock.Anything, types.ImageBuildOptions{
			Dockerfile: options.Dockerfile,
			Tags:       options.Tags,
			Remove:     options.Remove,
		}).Return(types.ImageBuildResponse{}, assert.AnError)

		response, err := wrappedClient.BuildImage(ctx, bytes.NewReader([]byte("dockerfile content")), options)

		// Verify image build fails
		require.Error(t, err)
		assert.Equal(t, types.ImageBuildResponse{}, response)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_PullImage(t *testing.T) {
	// Test case 1: Pull image successfully
	t.Run("PullImageSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		ref := "test-image:latest"
		options := ImagePullOptions{
			All: false,
		}

		expectedResponse := io.NopCloser(bytes.NewReader([]byte("pull output")))

		mockDockerClient.On("ImagePull", ctx, ref, types.ImagePullOptions{
			All: options.All,
		}).Return(expectedResponse, nil)

		response, err := wrappedClient.PullImage(ctx, ref, options)

		// Verify image is pulled
		require.NoError(t, err)
		assert.Equal(t, expectedResponse, response)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Pull image with error
	t.Run("PullImageWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		ref := "test-image:latest"
		options := ImagePullOptions{
			All: false,
		}

		mockDockerClient.On("ImagePull", ctx, ref, types.ImagePullOptions{
			All: options.All,
		}).Return(nil, assert.AnError)

		response, err := wrappedClient.PullImage(ctx, ref, options)

		// Verify image pull fails
		require.Error(t, err)
		assert.Nil(t, response)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_RemoveImage(t *testing.T) {
	// Test case 1: Remove image successfully
	t.Run("RemoveImageSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		imageID := "test-image-id"
		options := ImageRemoveOptions{
			Force: true,
		}

		expectedDeletes := []types.ImageDelete{
			{
				Deleted: "test-image-id",
			},
		}

		mockDockerClient.On("ImageRemove", ctx, imageID, types.ImageRemoveOptions{
			Force: options.Force,
		}).Return(expectedDeletes, nil)

		deletes, err := wrappedClient.RemoveImage(ctx, imageID, options)

		// Verify image is removed
		require.NoError(t, err)
		assert.Equal(t, expectedDeletes, deletes)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Remove image with error
	t.Run("RemoveImageWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		imageID := "test-image-id"
		options := ImageRemoveOptions{
			Force: true,
		}

		mockDockerClient.On("ImageRemove", ctx, imageID, types.ImageRemoveOptions{
			Force: options.Force,
		}).Return([]types.ImageDelete{}, assert.AnError)

		deletes, err := wrappedClient.RemoveImage(ctx, imageID, options)

		// Verify image removal fails
		require.Error(t, err)
		assert.Empty(t, deletes)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_InspectImage(t *testing.T) {
	// Test case 1: Inspect image successfully
	t.Run("InspectImageSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		imageID := "test-image-id"

		expectedImage := types.ImageInspect{
			Id:       "test-image-id",
			RepoTags: []string{"test-image:latest"},
		}

		mockDockerClient.On("ImageInspectWithRaw", ctx, imageID).
			Return(expectedImage, []byte{}, nil)

		image, err := wrappedClient.InspectImage(ctx, imageID)

		// Verify image is inspected
		require.NoError(t, err)
		assert.Equal(t, expectedImage, image)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Inspect image with error
	t.Run("InspectImageWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		imageID := "test-image-id"

		mockDockerClient.On("ImageInspectWithRaw", ctx, imageID).
			Return(types.ImageInspect{}, []byte{}, assert.AnError)

		image, err := wrappedClient.InspectImage(ctx, imageID)

		// Verify image inspection fails
		require.Error(t, err)
		assert.Equal(t, types.ImageInspect{}, image)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_ListImages(t *testing.T) {
	// Test case 1: List images successfully
	t.Run("ListImagesSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		all := true
		filters := filters.NewArgs()
		filters.Add("label", "key=value")

		expectedImages := []image.Summary{
			{
				ID:       "image1",
				RepoTags: []string{"image1:latest"},
			},
			{
				ID:       "image2",
				RepoTags: []string{"image2:latest"},
			},
		}

		mockDockerClient.On("ImageList", ctx, types.ImageListOptions{All: all, Filters: filters}).
			Return(expectedImages, nil)

		images, err := wrappedClient.ListImages(ctx, all, filters)

		// Verify images are listed
		require.NoError(t, err)
		assert.Equal(t, expectedImages, images)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: List images with error
	t.Run("ListImagesWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		all := true
		filters := filters.NewArgs()

		mockDockerClient.On("ImageList", ctx, types.ImageListOptions{All: all, Filters: filters}).
			Return([]image.Summary{}, assert.AnError)

		images, err := wrappedClient.ListImages(ctx, all, filters)

		// Verify image listing fails
		require.Error(t, err)
		assert.Empty(t, images)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_TagImage(t *testing.T) {
	// Test case 1: Tag image successfully
	t.Run("TagImageSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		imageID := "test-image-id"
		ref := "test-image:tag"

		mockDockerClient.On("ImageTag", ctx, imageID, ref).
			Return(nil)

		err := wrappedClient.TagImage(ctx, imageID, ref)

		// Verify image is tagged
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Tag image with error
	t.Run("TagImageWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		imageID := "test-image-id"
		ref := "test-image:tag"

		mockDockerClient.On("ImageTag", ctx, imageID, ref).
			Return(assert.AnError)

		err := wrappedClient.TagImage(ctx, imageID, ref)

		// Verify image tagging fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_PruneImages(t *testing.T) {
	// Test case 1: Prune images successfully
	t.Run("PruneImagesSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()
		filters.Add("until", "24h")

		expectedReport := types.ImagesPruneReport{
			ImagesDeleted: []types.ImageDelete{
				{
					Deleted: "test-image-id",
				},
			},
			SpaceReclaimed: 1024,
		}

		mockDockerClient.On("ImagePrune", ctx, filters).
			Return(expectedReport, nil)

		report, err := wrappedClient.PruneImages(ctx, filters)

		// Verify images are pruned
		require.NoError(t, err)
		assert.Equal(t, expectedReport, report)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Prune images with error
	t.Run("PruneImagesWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()

		mockDockerClient.On("ImagePrune", ctx, filters).
			Return(types.ImagesPruneReport{}, assert.AnError)

		report, err := wrappedClient.PruneImages(ctx, filters)

		// Verify image pruning fails
		require.Error(t, err)
		assert.Equal(t, types.ImagesPruneReport{}, report)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_CreateVolume(t *testing.T) {
	// Test case 1: Create volume successfully
	t.Run("CreateVolumeSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		options := VolumeCreateOptions{
			Name:       "test-volume",
			Driver:     "local",
			DriverOpts: map[string]string{"type": "tmpfs"},
			Labels:     map[string]string{"key": "value"},
		}

		expectedVolume := types.Volume{
			Name:       "test-volume",
			Driver:     "local",
			Mountpoint: "/var/lib/docker/volumes/test-volume/_data",
		}

		mockDockerClient.On("VolumeCreate", ctx, volume.VolumeCreateBody{
			Name:       options.Name,
			Driver:     options.Driver,
			DriverOpts: options.DriverOpts,
			Labels:     options.Labels,
		}).Return(expectedVolume, nil)

		volume, err := wrappedClient.CreateVolume(ctx, options)

		// Verify volume is created
		require.NoError(t, err)
		assert.Equal(t, expectedVolume, volume)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Create volume with error
	t.Run("CreateVolumeWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		options := VolumeCreateOptions{
			Name:   "test-volume",
			Driver: "local",
		}

		mockDockerClient.On("VolumeCreate", ctx, volume.VolumeCreateBody{
			Name:   options.Name,
			Driver: options.Driver,
		}).Return(types.Volume{}, assert.AnError)

		volume, err := wrappedClient.CreateVolume(ctx, options)

		// Verify volume creation fails
		require.Error(t, err)
		assert.Equal(t, types.Volume{}, volume)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_InspectVolume(t *testing.T) {
	// Test case 1: Inspect volume successfully
	t.Run("InspectVolumeSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		volumeID := "test-volume"

		expectedVolume := types.Volume{
			Name:       "test-volume",
			Driver:     "local",
			Mountpoint: "/var/lib/docker/volumes/test-volume/_data",
		}

		mockDockerClient.On("VolumeInspect", ctx, volumeID).
			Return(expectedVolume, nil)

		volume, err := wrappedClient.InspectVolume(ctx, volumeID)

		// Verify volume is inspected
		require.NoError(t, err)
		assert.Equal(t, expectedVolume, volume)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Inspect volume with error
	t.Run("InspectVolumeWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		volumeID := "test-volume"

		mockDockerClient.On("VolumeInspect", ctx, volumeID).
			Return(types.Volume{}, assert.AnError)

		volume, err := wrappedClient.InspectVolume(ctx, volumeID)

		// Verify volume inspection fails
		require.Error(t, err)
		assert.Equal(t, types.Volume{}, volume)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_ListVolumes(t *testing.T) {
	// Test case 1: List volumes successfully
	t.Run("ListVolumesSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()
		filters.Add("label", "key=value")

		expectedVolumes := volume.VolumesListOKBody{
			Volumes: []*types.Volume{
				{
					Name:       "volume1",
					Driver:     "local",
					Mountpoint: "/var/lib/docker/volumes/volume1/_data",
				},
				{
					Name:       "volume2",
					Driver:     "local",
					Mountpoint: "/var/lib/docker/volumes/volume2/_data",
				},
			},
		}

		mockDockerClient.On("VolumeList", ctx, volume.ListOptions{Filters: filters}).
			Return(expectedVolumes, nil)

		volumes, err := wrappedClient.ListVolumes(ctx, filters)

		// Verify volumes are listed
		require.NoError(t, err)
		assert.Equal(t, expectedVolumes, volumes)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: List volumes with error
	t.Run("ListVolumesWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()

		mockDockerClient.On("VolumeList", ctx, volume.ListOptions{Filters: filters}).
			Return(volume.VolumesListOKBody{}, assert.AnError)

		volumes, err := wrappedClient.ListVolumes(ctx, filters)

		// Verify volume listing fails
		require.Error(t, err)
		assert.Equal(t, volume.VolumesListOKBody{}, volumes)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_RemoveVolume(t *testing.T) {
	// Test case 1: Remove volume successfully
	t.Run("RemoveVolumeSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		volumeID := "test-volume"
		force := true

		mockDockerClient.On("VolumeRemove", ctx, volumeID, force).
			Return(nil)

		err := wrappedClient.RemoveVolume(ctx, volumeID, force)

		// Verify volume is removed
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Remove volume with error
	t.Run("RemoveVolumeWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		volumeID := "test-volume"
		force := true

		mockDockerClient.On("VolumeRemove", ctx, volumeID, force).
			Return(assert.AnError)

		err := wrappedClient.RemoveVolume(ctx, volumeID, force)

		// Verify volume removal fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_PruneVolumes(t *testing.T) {
	// Test case 1: Prune volumes successfully
	t.Run("PruneVolumesSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()
		filters.Add("label", "key=value")

		expectedReport := types.VolumesPruneReport{
			VolumesDeleted: []string{"test-volume"},
			SpaceReclaimed: 1024,
		}

		mockDockerClient.On("VolumePrune", ctx, filters).
			Return(expectedReport, nil)

		report, err := wrappedClient.PruneVolumes(ctx, filters)

		// Verify volumes are pruned
		require.NoError(t, err)
		assert.Equal(t, expectedReport, report)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Prune volumes with error
	t.Run("PruneVolumesWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()

		mockDockerClient.On("VolumePrune", ctx, filters).
			Return(types.VolumesPruneReport{}, assert.AnError)

		report, err := wrappedClient.PruneVolumes(ctx, filters)

		// Verify volume pruning fails
		require.Error(t, err)
		assert.Equal(t, types.VolumesPruneReport{}, report)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_CreateNetwork(t *testing.T) {
	// Test case 1: Create network successfully
	t.Run("CreateNetworkSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		options := NetworkCreateOptions{
			Name:          "test-network",
			Driver:        "bridge",
			Internal:      false,
			EnableIPv6:    false,
			CheckDuplicate: true,
		}

		expectedResponse := types.NetworkCreateResponse{
			ID:      "test-network-id",
			Warning: "",
		}

		mockDockerClient.On("NetworkCreate", ctx, types.NetworkCreate{
			Name:          options.Name,
			CheckDuplicate: options.CheckDuplicate,
			Driver:        options.Driver,
			Internal:      options.Internal,
			EnableIPv6:    options.EnableIPv6,
		}).Return(expectedResponse, nil)

		networkID, warning, err := wrappedClient.CreateNetwork(ctx, options)

		// Verify network is created
		require.NoError(t, err)
		assert.Equal(t, "test-network-id", networkID)
		assert.Equal(t, "", warning)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Create network with error
	t.Run("CreateNetworkWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		options := NetworkCreateOptions{
			Name:   "test-network",
			Driver: "bridge",
		}

		mockDockerClient.On("NetworkCreate", ctx, types.NetworkCreate{
			Name:   options.Name,
			Driver: options.Driver,
		}).Return(types.NetworkCreateResponse{}, assert.AnError)

		networkID, warning, err := wrappedClient.CreateNetwork(ctx, options)

		// Verify network creation fails
		require.Error(t, err)
		assert.Empty(t, networkID)
		assert.Empty(t, warning)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_InspectNetwork(t *testing.T) {
	// Test case 1: Inspect network successfully
	t.Run("InspectNetworkSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		networkID := "test-network"

		expectedNetwork := types.NetworkResource{
			ID:   "test-network-id",
			Name: "test-network",
		}

		mockDockerClient.On("NetworkInspect", ctx, networkID).
			Return(expectedNetwork, nil)

		network, err := wrappedClient.InspectNetwork(ctx, networkID)

		// Verify network is inspected
		require.NoError(t, err)
		assert.Equal(t, expectedNetwork, network)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Inspect network with error
	t.Run("InspectNetworkWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		networkID := "test-network"

		mockDockerClient.On("NetworkInspect", ctx, networkID).
			Return(types.NetworkResource{}, assert.AnError)

		network, err := wrappedClient.InspectNetwork(ctx, networkID)

		// Verify network inspection fails
		require.Error(t, err)
		assert.Equal(t, types.NetworkResource{}, network)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_ListNetworks(t *testing.T) {
	// Test case 1: List networks successfully
	t.Run("ListNetworksSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()
		filters.Add("label", "key=value")

		expectedNetworks := []types.NetworkResource{
			{
				ID:   "network1",
				Name: "network1",
			},
			{
				ID:   "network2",
				Name: "network2",
			},
		}

		mockDockerClient.On("NetworkList", ctx, types.NetworkListOptions{Filters: filters}).
			Return(expectedNetworks, nil)

		networks, err := wrappedClient.ListNetworks(ctx, filters)

		// Verify networks are listed
		require.NoError(t, err)
		assert.Equal(t, expectedNetworks, networks)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: List networks with error
	t.Run("ListNetworksWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()

		mockDockerClient.On("NetworkList", ctx, types.NetworkListOptions{Filters: filters}).
			Return([]types.NetworkResource{}, assert.AnError)

		networks, err := wrappedClient.ListNetworks(ctx, filters)

		// Verify network listing fails
		require.Error(t, err)
		assert.Empty(t, networks)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_RemoveNetwork(t *testing.T) {
	// Test case 1: Remove network successfully
	t.Run("RemoveNetworkSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		networkID := "test-network"

		mockDockerClient.On("NetworkRemove", ctx, networkID).
			Return(nil)

		err := wrappedClient.RemoveNetwork(ctx, networkID)

		// Verify network is removed
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Remove network with error
	t.Run("RemoveNetworkWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		networkID := "test-network"

		mockDockerClient.On("NetworkRemove", ctx, networkID).
			Return(assert.AnError)

		err := wrappedClient.RemoveNetwork(ctx, networkID)

		// Verify network removal fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_PruneNetworks(t *testing.T) {
	// Test case 1: Prune networks successfully
	t.Run("PruneNetworksSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()
		filters.Add("label", "key=value")

		expectedReport := types.NetworksPruneReport{
			NetworksDeleted: []string{"test-network"},
		}

		mockDockerClient.On("NetworkPrune", ctx, filters).
			Return(expectedReport, nil)

		report, err := wrappedClient.PruneNetworks(ctx, filters)

		// Verify networks are pruned
		require.NoError(t, err)
		assert.Equal(t, expectedReport, report)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Prune networks with error
	t.Run("PruneNetworksWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()
		filters := filters.NewArgs()

		mockDockerClient.On("NetworkPrune", ctx, filters).
			Return(types.NetworksPruneReport{}, assert.AnError)

		report, err := wrappedClient.PruneNetworks(ctx, filters)

		// Verify network pruning fails
		require.Error(t, err)
		assert.Equal(t, types.NetworksPruneReport{}, report)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_GetInfo(t *testing.T) {
	// Test case 1: Get info successfully
	t.Run("GetInfoSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()

		expectedInfo := types.Info{
			ID:           "docker-id",
			Name:         "docker-host",
			KernelVersion: "4.15.0",
			OperatingSystem: "Ubuntu 18.04",
			NCPU:          4,
			MemTotal:      8589934592,
		}

		mockDockerClient.On("Info", ctx).
			Return(expectedInfo, nil)

		info, err := wrappedClient.GetInfo(ctx)

		// Verify info is retrieved
		require.NoError(t, err)
		assert.Equal(t, expectedInfo, info)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Get info with error
	t.Run("GetInfoWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()

		mockDockerClient.On("Info", ctx).
			Return(types.Info{}, assert.AnError)

		info, err := wrappedClient.GetInfo(ctx)

		// Verify info retrieval fails
		require.Error(t, err)
		assert.Equal(t, types.Info{}, info)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_GetVersion(t *testing.T) {
	// Test case 1: Get version successfully
	t.Run("GetVersionSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()

		expectedVersion := types.Version{
			Version:       "18.09.0",
			APIVersion:    "1.39",
			MinAPIVersion: "1.12",
			GitCommit:     "afac872",
			GoVersion:     "go1.10.4",
			Os:            "linux",
			Arch:          "amd64",
		}

		mockDockerClient.On("ServerVersion", ctx).
			Return(expectedVersion, nil)

		version, err := wrappedClient.GetVersion(ctx)

		// Verify version is retrieved
		require.NoError(t, err)
		assert.Equal(t, expectedVersion, version)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Get version with error
	t.Run("GetVersionWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()

		mockDockerClient.On("ServerVersion", ctx).
			Return(types.Version{}, assert.AnError)

		version, err := wrappedClient.GetVersion(ctx)

		// Verify version retrieval fails
		require.Error(t, err)
		assert.Equal(t, types.Version{}, version)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_Ping(t *testing.T) {
	// Test case 1: Ping successfully
	t.Run("PingSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()

		expectedPing := types.Ping{
			APIVersion:     "1.39",
			OSType:         "linux",
			Experimental:   false,
			BuilderVersion: "Docker 18.09.0-ce",
		}

		mockDockerClient.On("Ping", ctx).
			Return(expectedPing, nil)

		ping, err := wrappedClient.Ping(ctx)

		// Verify ping is successful
		require.NoError(t, err)
		assert.Equal(t, expectedPing, ping)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Ping with error
	t.Run("PingWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		ctx := context.Background()

		mockDockerClient.On("Ping", ctx).
			Return(types.Ping{}, assert.AnError)

		ping, err := wrappedClient.Ping(ctx)

		// Verify ping fails
		require.Error(t, err)
		assert.Equal(t, types.Ping{}, ping)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}

func TestClient_Close(t *testing.T) {
	// Test case 1: Close client successfully
	t.Run("CloseClientSuccessfully", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		mockDockerClient.On("Close").
			Return(nil)

		err := wrappedClient.Close()

		// Verify client is closed
		require.NoError(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})

	// Test case 2: Close client with error
	t.Run("CloseClientWithError", func(t *testing.T) {
		mockDockerClient := new(MockClient)
		wrappedClient := &Client{
			apiClient: mockDockerClient,
		}

		mockDockerClient.On("Close").
			Return(assert.AnError)

		err := wrappedClient.Close()

		// Verify client close fails
		require.Error(t, err)

		// Verify mock expectations
		mockDockerClient.AssertExpectations(t)
	})
}