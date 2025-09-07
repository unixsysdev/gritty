package docker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockClient implements the Client interface for testing
type MockClientForManager struct {
	mock.Mock
}

func (m *MockClientForManager) CreateContainer(ctx context.Context, config *container.Config) (string, error) {
	args := m.Called(ctx, config)
	return args.String(0), args.Error(1)
}

func (m *MockClientForManager) StartContainer(ctx context.Context, containerID string) error {
	args := m.Called(ctx, containerID)
	return args.Error(0)
}

func (m *MockClientForManager) StopContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockClientForManager) RestartContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockClientForManager) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	args := m.Called(ctx, containerID, force)
	return args.Error(0)
}

func (m *MockClientForManager) InspectContainer(ctx context.Context, containerID string) (types.ContainerJSON, error) {
	args := m.Called(ctx, containerID)
	return args.Get(0).(types.ContainerJSON), args.Error(1)
}

func (m *MockClientForManager) ListContainers(ctx context.Context, all bool, filters filters.Args) ([]types.Container, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]types.Container), args.Error(1)
}

func (m *MockClientForManager) GetContainerLogs(ctx context.Context, containerID string, options types.ContainerLogsOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, containerID, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockClientForManager) GetContainerStats(ctx context.Context, containerID string, stream bool) (types.ContainerStats, error) {
	args := m.Called(ctx, containerID, stream)
	return args.Get(0).(types.ContainerStats), args.Error(1)
}

func (m *MockClientForManager) ExecCreate(ctx context.Context, containerID string, config types.ExecConfig) (string, error) {
	args := m.Called(ctx, containerID, config)
	return args.String(0), args.Error(1)
}

func (m *MockClientForManager) ExecStart(ctx context.Context, execID string, config types.ExecStartCheck) error {
	args := m.Called(ctx, execID, config)
	return args.Error(0)
}

func (m *MockClientForManager) ExecInspect(ctx context.Context, execID string) (types.ContainerExecInspect, error) {
	args := m.Called(ctx, execID)
	return args.Get(0).(types.ContainerExecInspect), args.Error(1)
}

func (m *MockClientForManager) ExecResize(ctx context.Context, execID string, height, width int) error {
	args := m.Called(ctx, execID, height, width)
	return args.Error(0)
}

func (m *MockClientForManager) BuildImage(ctx context.Context, dockerfile io.Reader, options types.ImageBuildOptions) (types.ImageBuildResponse, error) {
	args := m.Called(ctx, dockerfile, options)
	return args.Get(0).(types.ImageBuildResponse), args.Error(1)
}

func (m *MockClientForManager) PullImage(ctx context.Context, ref string, options types.ImagePullOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, ref, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockClientForManager) RemoveImage(ctx context.Context, imageID string, options types.ImageRemoveOptions) ([]types.ImageDelete, error) {
	args := m.Called(ctx, imageID, options)
	return args.Get(0).([]types.ImageDelete), args.Error(1)
}

func (m *MockClientForManager) InspectImage(ctx context.Context, imageID string) (types.ImageInspect, error) {
	args := m.Called(ctx, imageID)
	return args.Get(0).(types.ImageInspect), args.Error(1)
}

func (m *MockClientForManager) ListImages(ctx context.Context, all bool, filters filters.Args) ([]image.Summary, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]image.Summary), args.Error(1)
}

func (m *MockClientForManager) TagImage(ctx context.Context, imageID, ref string) error {
	args := m.Called(ctx, imageID, ref)
	return args.Error(0)
}

func (m *MockClientForManager) PruneImages(ctx context.Context, filters filters.Args) (types.ImagesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.ImagesPruneReport), args.Error(1)
}

func (m *MockClientForManager) CreateVolume(ctx context.Context, options types.VolumeCreateBody) (types.Volume, error) {
	args := m.Called(ctx, options)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockClientForManager) InspectVolume(ctx context.Context, volumeID string) (types.Volume, error) {
	args := m.Called(ctx, volumeID)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockClientForManager) ListVolumes(ctx context.Context, filters filters.Args) (volume.VolumesListOKBody, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(volume.VolumesListOKBody), args.Error(1)
}

func (m *MockClientForManager) RemoveVolume(ctx context.Context, volumeID string, force bool) error {
	args := m.Called(ctx, volumeID, force)
	return args.Error(0)
}

func (m *MockClientForManager) PruneVolumes(ctx context.Context, filters filters.Args) (types.VolumesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.VolumesPruneReport), args.Error(1)
}

func (m *MockClientForManager) CreateNetwork(ctx context.Context, options types.NetworkCreate) (string, string, error) {
	args := m.Called(ctx, options)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockClientForManager) InspectNetwork(ctx context.Context, networkID string) (types.NetworkResource, error) {
	args := m.Called(ctx, networkID)
	return args.Get(0).(types.NetworkResource), args.Error(1)
}

func (m *MockClientForManager) ListNetworks(ctx context.Context, filters filters.Args) ([]types.NetworkResource, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).([]types.NetworkResource), args.Error(1)
}

func (m *MockClientForManager) RemoveNetwork(ctx context.Context, networkID string) error {
	args := m.Called(ctx, networkID)
	return args.Error(0)
}

func (m *MockClientForManager) PruneNetworks(ctx context.Context, filters filters.Args) (types.NetworksPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.NetworksPruneReport), args.Error(1)
}

func (m *MockClientForManager) GetInfo(ctx context.Context) (types.Info, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Info), args.Error(1)
}

func (m *MockClientForManager) GetVersion(ctx context.Context) (types.Version, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Version), args.Error(1)
}

func (m *MockClientForManager) Ping(ctx context.Context) (types.Ping, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Ping), args.Error(1)
}

func (m *MockClientForManager) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestNewContainerManager(t *testing.T) {
	// Test case 1: Create new container manager
	t.Run("NewContainerManager", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := NewContainerManager(mockClient)

		// Verify manager is created
		require.NotNil(t, manager)
		assert.Equal(t, mockClient, manager.client)
		assert.NotNil(t, manager.containers)
		assert.NotNil(t, manager.metrics)
		assert.NotNil(t, manager.logger)
	})
}

func TestContainerManager_CreateContainer(t *testing.T) {
	// Test case 1: Create container successfully
	t.Run("CreateContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		config := &container.Config{
			Image:      "test-image",
			Name:       "test-container",
			Command:    []string{"echo", "hello"},
			Env:        []string{"KEY=value"},
			WorkingDir: "/app",
		}

		expectedContainerID := "test-container-id"

		mockClient.On("CreateContainer", ctx, config).
			Return(expectedContainerID, nil)

		containerID, err := manager.CreateContainer(ctx, config)

		// Verify container is created
		require.NoError(t, err)
		assert.Equal(t, expectedContainerID, containerID)

		// Verify container is tracked
		assert.Contains(t, manager.containers, containerID)
		assert.Equal(t, containerID, manager.containers[containerID].ID)
		assert.Equal(t, config.Name, manager.containers[containerID].Name)
		assert.Equal(t, config.Image, manager.containers[containerID].Image)
		assert.Equal(t, ContainerCreated, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Create container with error
	t.Run("CreateContainerWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		config := &ContainerConfig{
			Image:      "test-image",
			Name:       "test-container",
			Command:    []string{"echo", "hello"},
			Env:        []string{"KEY=value"},
			WorkingDir: "/app",
		}

		mockClient.On("CreateContainer", ctx, config).
			Return("", assert.AnError)

		containerID, err := manager.CreateContainer(ctx, config)

		// Verify container creation fails
		require.Error(t, err)
		assert.Empty(t, containerID)

		// Verify container is not tracked
		assert.Empty(t, manager.containers)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_StartContainer(t *testing.T) {
	// Test case 1: Start container successfully
	t.Run("StartContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerCreated,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"

		mockClient.On("StartContainer", ctx, containerID).
			Return(nil)

		err := manager.StartContainer(ctx, containerID)

		// Verify container is started
		require.NoError(t, err)

		// Verify container status is updated
		assert.Equal(t, ContainerRunning, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Start container with error
	t.Run("StartContainerWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerCreated,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"

		mockClient.On("StartContainer", ctx, containerID).
			Return(assert.AnError)

		err := manager.StartContainer(ctx, containerID)

		// Verify container start fails
		require.Error(t, err)

		// Verify container status is not updated
		assert.Equal(t, ContainerCreated, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Start non-existent container
	t.Run("StartNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"

		err := manager.StartContainer(ctx, containerID)

		// Verify container start fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_StopContainer(t *testing.T) {
	// Test case 1: Stop container successfully
	t.Run("StopContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		timeout := 10 * time.Second

		mockClient.On("StopContainer", ctx, containerID, timeout).
			Return(nil)

		err := manager.StopContainer(ctx, containerID, timeout)

		// Verify container is stopped
		require.NoError(t, err)

		// Verify container status is updated
		assert.Equal(t, ContainerStopped, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Stop container with error
	t.Run("StopContainerWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		timeout := 10 * time.Second

		mockClient.On("StopContainer", ctx, containerID, timeout).
			Return(assert.AnError)

		err := manager.StopContainer(ctx, containerID, timeout)

		// Verify container stop fails
		require.Error(t, err)

		// Verify container status is not updated
		assert.Equal(t, ContainerRunning, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Stop non-existent container
	t.Run("StopNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"
		timeout := 10 * time.Second

		err := manager.StopContainer(ctx, containerID, timeout)

		// Verify container stop fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_RestartContainer(t *testing.T) {
	// Test case 1: Restart container successfully
	t.Run("RestartContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		timeout := 10 * time.Second

		mockClient.On("RestartContainer", ctx, containerID, timeout).
			Return(nil)

		err := manager.RestartContainer(ctx, containerID, timeout)

		// Verify container is restarted
		require.NoError(t, err)

		// Verify container status is updated
		assert.Equal(t, ContainerRunning, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Restart container with error
	t.Run("RestartContainerWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		timeout := 10 * time.Second

		mockClient.On("RestartContainer", ctx, containerID, timeout).
			Return(assert.AnError)

		err := manager.RestartContainer(ctx, containerID, timeout)

		// Verify container restart fails
		require.Error(t, err)

		// Verify container status is not updated
		assert.Equal(t, ContainerRunning, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Restart non-existent container
	t.Run("RestartNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"
		timeout := 10 * time.Second

		err := manager.RestartContainer(ctx, containerID, timeout)

		// Verify container restart fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_RemoveContainer(t *testing.T) {
	// Test case 1: Remove container successfully
	t.Run("RemoveContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerStopped,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		force := true

		mockClient.On("RemoveContainer", ctx, containerID, force).
			Return(nil)

		err := manager.RemoveContainer(ctx, containerID, force)

		// Verify container is removed
		require.NoError(t, err)

		// Verify container is no longer tracked
		assert.NotContains(t, manager.containers, containerID)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Remove container with error
	t.Run("RemoveContainerWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerStopped,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		force := true

		mockClient.On("RemoveContainer", ctx, containerID, force).
			Return(assert.AnError)

		err := manager.RemoveContainer(ctx, containerID, force)

		// Verify container removal fails
		require.Error(t, err)

		// Verify container is still tracked
		assert.Contains(t, manager.containers, containerID)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Remove non-existent container
	t.Run("RemoveNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"
		force := true

		err := manager.RemoveContainer(ctx, containerID, force)

		// Verify container removal fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_InspectContainer(t *testing.T) {
	// Test case 1: Inspect container successfully
	t.Run("InspectContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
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

		mockClient.On("InspectContainer", ctx, containerID).
			Return(expectedContainer, nil)

		container, err := manager.InspectContainer(ctx, containerID)

		// Verify container is inspected
		require.NoError(t, err)
		assert.Equal(t, expectedContainer, container)

		// Verify container status is updated
		assert.Equal(t, ContainerRunning, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Inspect container with error
	t.Run("InspectContainerWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"

		mockClient.On("InspectContainer", ctx, containerID).
			Return(types.ContainerJSON{}, assert.AnError)

		container, err := manager.InspectContainer(ctx, containerID)

		// Verify container inspection fails
		require.Error(t, err)
		assert.Equal(t, types.ContainerJSON{}, container)

		// Verify container status is not updated
		assert.Equal(t, ContainerRunning, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Inspect non-existent container
	t.Run("InspectNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"

		container, err := manager.InspectContainer(ctx, containerID)

		// Verify container inspection fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)
		assert.Equal(t, types.ContainerJSON{}, container)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_ListContainers(t *testing.T) {
	// Test case 1: List containers successfully
	t.Run("ListContainersSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"container1": {
					ID:     "container1",
					Name:   "container1",
					Image:  "image1",
					Status: ContainerRunning,
				},
				"container2": {
					ID:     "container2",
					Name:   "container2",
					Image:  "image2",
					Status: ContainerStopped,
				},
			},
		}

		ctx := context.Background()
		all := true

		expectedContainers := []*Container{
			{
				ID:     "container1",
				Name:   "container1",
				Image:  "image1",
				Status: ContainerRunning,
			},
			{
				ID:     "container2",
				Name:   "container2",
				Image:  "image2",
				Status: ContainerStopped,
			},
		}

		containers, err := manager.ListContainers(ctx, all)

		// Verify containers are listed
		require.NoError(t, err)
		assert.Equal(t, expectedContainers, containers)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: List running containers only
	t.Run("ListRunningContainersOnly", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"container1": {
					ID:     "container1",
					Name:   "container1",
					Image:  "image1",
					Status: ContainerRunning,
				},
				"container2": {
					ID:     "container2",
					Name:   "container2",
					Image:  "image2",
					Status: ContainerStopped,
				},
			},
		}

		ctx := context.Background()
		all := false

		expectedContainers := []*Container{
			{
				ID:     "container1",
				Name:   "container1",
				Image:  "image1",
				Status: ContainerRunning,
			},
		}

		containers, err := manager.ListContainers(ctx, all)

		// Verify containers are listed
		require.NoError(t, err)
		assert.Equal(t, expectedContainers, containers)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: List containers with no containers
	t.Run("ListContainersWithNoContainers", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		all := true

		containers, err := manager.ListContainers(ctx, all)

		// Verify containers are listed
		require.NoError(t, err)
		assert.Empty(t, containers)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_GetContainer(t *testing.T) {
	// Test case 1: Get container successfully
	t.Run("GetContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		containerID := "test-container-id"

		container, err := manager.GetContainer(containerID)

		// Verify container is retrieved
		require.NoError(t, err)
		require.NotNil(t, container)
		assert.Equal(t, "test-container-id", container.ID)
		assert.Equal(t, "test-container", container.Name)
		assert.Equal(t, "test-image", container.Image)
		assert.Equal(t, ContainerRunning, container.Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get non-existent container
	t.Run("GetNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		containerID := "non-existent-container-id"

		container, err := manager.GetContainer(containerID)

		// Verify container retrieval fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)
		assert.Nil(t, container)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_ExecCommand(t *testing.T) {
	// Test case 1: Exec command successfully
	t.Run("ExecCommandSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		config := &types.ExecConfig{
			Cmd:          []string{"ls", "-la"},
			AttachStdout: true,
			AttachStderr: true,
		}

		expectedExecID := "test-exec-id"

		mockClient.On("ExecCreate", ctx, containerID, *config).
			Return(expectedExecID, nil)

		mockClient.On("ExecStart", ctx, expectedExecID, types.ExecStartCheck{
			Detach: false,
			Tty:    false,
		}).Return(nil)

		expectedInspect := types.ContainerExecInspect{
			ExecID:   expectedExecID,
			ExitCode: 0,
			Running:  false,
		}

		mockClient.On("ExecInspect", ctx, expectedExecID).
			Return(expectedInspect, nil)

		execID, exitCode, err := manager.ExecCommand(ctx, containerID, config)

		// Verify command is executed
		require.NoError(t, err)
		assert.Equal(t, expectedExecID, execID)
		assert.Equal(t, 0, exitCode)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Exec command with create error
	t.Run("ExecCommandWithCreateError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		config := &types.ExecConfig{
			Cmd:          []string{"ls", "-la"},
			AttachStdout: true,
			AttachStderr: true,
		}

		mockClient.On("ExecCreate", ctx, containerID, *config).
			Return("", assert.AnError)

		execID, exitCode, err := manager.ExecCommand(ctx, containerID, config)

		// Verify command execution fails
		require.Error(t, err)
		assert.Empty(t, execID)
		assert.Equal(t, -1, exitCode)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Exec command with start error
	t.Run("ExecCommandWithStartError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		config := &types.ExecConfig{
			Cmd:          []string{"ls", "-la"},
			AttachStdout: true,
			AttachStderr: true,
		}

		expectedExecID := "test-exec-id"

		mockClient.On("ExecCreate", ctx, containerID, *config).
			Return(expectedExecID, nil)

		mockClient.On("ExecStart", ctx, expectedExecID, types.ExecStartCheck{
			Detach: false,
			Tty:    false,
		}).Return(assert.AnError)

		execID, exitCode, err := manager.ExecCommand(ctx, containerID, config)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, expectedExecID, execID)
		assert.Equal(t, -1, exitCode)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 4: Exec command with inspect error
	t.Run("ExecCommandWithInspectError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		config := &types.ExecConfig{
			Cmd:          []string{"ls", "-la"},
			AttachStdout: true,
			AttachStderr: true,
		}

		expectedExecID := "test-exec-id"

		mockClient.On("ExecCreate", ctx, containerID, *config).
			Return(expectedExecID, nil)

		mockClient.On("ExecStart", ctx, expectedExecID, types.ExecStartCheck{
			Detach: false,
			Tty:    false,
		}).Return(nil)

		mockClient.On("ExecInspect", ctx, expectedExecID).
			Return(types.ContainerExecInspect{}, assert.AnError)

		execID, exitCode, err := manager.ExecCommand(ctx, containerID, config)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, expectedExecID, execID)
		assert.Equal(t, -1, exitCode)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 5: Exec command in non-existent container
	t.Run("ExecCommandInNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"
		config := &types.ExecConfig{
			Cmd:          []string{"ls", "-la"},
			AttachStdout: true,
			AttachStderr: true,
		}

		execID, exitCode, err := manager.ExecCommand(ctx, containerID, config)

		// Verify command execution fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)
		assert.Empty(t, execID)
		assert.Equal(t, -1, exitCode)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_ResizeExec(t *testing.T) {
	// Test case 1: Resize exec successfully
	t.Run("ResizeExecSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
		}

		ctx := context.Background()
		execID := "test-exec-id"
		height := 24
		width := 80

		mockClient.On("ExecResize", ctx, execID, height, width).
			Return(nil)

		err := manager.ResizeExec(ctx, execID, height, width)

		// Verify exec is resized
		require.NoError(t, err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Resize exec with error
	t.Run("ResizeExecWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
		}

		ctx := context.Background()
		execID := "test-exec-id"
		height := 24
		width := 80

		mockClient.On("ExecResize", ctx, execID, height, width).
			Return(assert.AnError)

		err := manager.ResizeExec(ctx, execID, height, width)

		// Verify exec resize fails
		require.Error(t, err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_GetContainerLogs(t *testing.T) {
	// Test case 1: Get container logs successfully
	t.Run("GetContainerLogsSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		options := types.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Timestamps: true,
			Follow:     false,
			Tail:       "100",
		}

		expectedLogs := io.NopCloser(bytes.NewReader([]byte("log output")))

		mockClient.On("GetContainerLogs", ctx, containerID, options).
			Return(expectedLogs, nil)

		logs, err := manager.GetContainerLogs(ctx, containerID, options)

		// Verify container logs are retrieved
		require.NoError(t, err)
		assert.Equal(t, expectedLogs, logs)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get container logs with error
	t.Run("GetContainerLogsWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		options := types.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
		}

		mockClient.On("GetContainerLogs", ctx, containerID, options).
			Return(nil, assert.AnError)

		logs, err := manager.GetContainerLogs(ctx, containerID, options)

		// Verify container logs retrieval fails
		require.Error(t, err)
		assert.Nil(t, logs)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Get logs from non-existent container
	t.Run("GetLogsFromNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"
		options := types.ContainerLogsOptions{
			ShowStdout: true,
			ShowStderr: true,
		}

		logs, err := manager.GetContainerLogs(ctx, containerID, options)

		// Verify container logs retrieval fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)
		assert.Nil(t, logs)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_GetContainerStats(t *testing.T) {
	// Test case 1: Get container stats successfully
	t.Run("GetContainerStatsSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		stream := false

		expectedStats := types.ContainerStats{
			Body: io.NopCloser(bytes.NewReader([]byte("stats data"))),
		}

		mockClient.On("GetContainerStats", ctx, containerID, stream).
			Return(expectedStats, nil)

		stats, err := manager.GetContainerStats(ctx, containerID, stream)

		// Verify container stats are retrieved
		require.NoError(t, err)
		assert.Equal(t, expectedStats, stats)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get container stats with error
	t.Run("GetContainerStatsWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"
		stream := false

		mockClient.On("GetContainerStats", ctx, containerID, stream).
			Return(types.ContainerStats{}, assert.AnError)

		stats, err := manager.GetContainerStats(ctx, containerID, stream)

		// Verify container stats retrieval fails
		require.Error(t, err)
		assert.Equal(t, types.ContainerStats{}, stats)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Get stats from non-existent container
	t.Run("GetStatsFromNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"
		stream := false

		stats, err := manager.GetContainerStats(ctx, containerID, stream)

		// Verify container stats retrieval fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)
		assert.Equal(t, types.ContainerStats{}, stats)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_Cleanup(t *testing.T) {
	// Test case 1: Cleanup containers successfully
	t.Run("CleanupContainersSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"running-container": {
					ID:     "running-container",
					Name:   "running-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
				"stopped-container": {
					ID:     "stopped-container",
					Name:   "stopped-container",
					Image:  "test-image",
					Status: ContainerStopped,
				},
				"created-container": {
					ID:     "created-container",
					Name:   "created-container",
					Image:  "test-image",
					Status: ContainerCreated,
				},
			},
		}

		ctx := context.Background()

		// Expect calls to stop and remove containers
		mockClient.On("StopContainer", ctx, "running-container", mock.AnythingOfType("time.Duration")).
			Return(nil)
		mockClient.On("RemoveContainer", ctx, "running-container", true).
			Return(nil)
		mockClient.On("RemoveContainer", ctx, "stopped-container", true).
			Return(nil)
		mockClient.On("RemoveContainer", ctx, "created-container", true).
			Return(nil)

		err := manager.Cleanup(ctx)

		// Verify cleanup is successful
		require.NoError(t, err)

		// Verify containers are no longer tracked
		assert.Empty(t, manager.containers)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Cleanup containers with error
	t.Run("CleanupContainersWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"running-container": {
					ID:     "running-container",
					Name:   "running-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
				"stopped-container": {
					ID:     "stopped-container",
					Name:   "stopped-container",
					Image:  "test-image",
					Status: ContainerStopped,
				},
			},
		}

		ctx := context.Background()

		// Expect calls to stop and remove containers, with one failing
		mockClient.On("StopContainer", ctx, "running-container", mock.AnythingOfType("time.Duration")).
			Return(nil)
		mockClient.On("RemoveContainer", ctx, "running-container", true).
			Return(assert.AnError)
		mockClient.On("RemoveContainer", ctx, "stopped-container", true).
			Return(nil)

		err := manager.Cleanup(ctx)

		// Verify cleanup fails
		require.Error(t, err)

		// Verify some containers may still be tracked
		assert.Contains(t, manager.containers, "running-container")
		assert.NotContains(t, manager.containers, "stopped-container")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Cleanup with no containers
	t.Run("CleanupWithNoContainers", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()

		err := manager.Cleanup(ctx)

		// Verify cleanup is successful
		require.NoError(t, err)

		// Verify containers are still not tracked
		assert.Empty(t, manager.containers)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_MonitorResources(t *testing.T) {
	// Test case 1: Monitor resources successfully
	t.Run("MonitorResourcesSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		expectedStats := types.ContainerStats{
			Body: io.NopCloser(bytes.NewReader([]byte("stats data"))),
		}

		mockClient.On("GetContainerStats", ctx, "test-container-id", false).
			Return(expectedStats, nil)

		// Start monitoring in a goroutine
		go manager.MonitorResources(ctx)

		// Wait for monitoring to start
		time.Sleep(100 * time.Millisecond)

		// Cancel context to stop monitoring
		cancel()

		// Wait for monitoring to stop
		time.Sleep(100 * time.Millisecond)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Monitor resources with error
	t.Run("MonitorResourcesWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerRunning,
				},
			},
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		mockClient.On("GetContainerStats", ctx, "test-container-id", false).
			Return(types.ContainerStats{}, assert.AnError)

		// Start monitoring in a goroutine
		go manager.MonitorResources(ctx)

		// Wait for monitoring to start
		time.Sleep(100 * time.Millisecond)

		// Cancel context to stop monitoring
		cancel()

		// Wait for monitoring to stop
		time.Sleep(100 * time.Millisecond)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Monitor resources with no containers
	t.Run("MonitorResourcesWithNoContainers", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// Start monitoring in a goroutine
		go manager.MonitorResources(ctx)

		// Wait for monitoring to start
		time.Sleep(100 * time.Millisecond)

		// Cancel context to stop monitoring
		cancel()

		// Wait for monitoring to stop
		time.Sleep(100 * time.Millisecond)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerManager_updateContainerStatus(t *testing.T) {
	// Test case 1: Update container status successfully
	t.Run("UpdateContainerStatusSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerCreated,
				},
			},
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

		mockClient.On("InspectContainer", ctx, containerID).
			Return(expectedContainer, nil)

		err := manager.updateContainerStatus(ctx, containerID)

		// Verify container status is updated
		require.NoError(t, err)
		assert.Equal(t, ContainerRunning, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Update container status with error
	t.Run("UpdateContainerStatusWithError", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client: mockClient,
			containers: map[string]*Container{
				"test-container-id": {
					ID:     "test-container-id",
					Name:   "test-container",
					Image:  "test-image",
					Status: ContainerCreated,
				},
			},
		}

		ctx := context.Background()
		containerID := "test-container-id"

		mockClient.On("InspectContainer", ctx, containerID).
			Return(types.ContainerJSON{}, assert.AnError)

		err := manager.updateContainerStatus(ctx, containerID)

		// Verify container status update fails
		require.Error(t, err)

		// Verify container status is not updated
		assert.Equal(t, ContainerCreated, manager.containers[containerID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Update non-existent container status
	t.Run("UpdateNonExistentContainerStatus", func(t *testing.T) {
		mockClient := new(MockClientForManager)
		manager := &ContainerManager{
			client:     mockClient,
			containers: make(map[string]*Container),
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"

		err := manager.updateContainerStatus(ctx, containerID)

		// Verify container status update fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not found: %s", containerID), err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainer_convertStatus(t *testing.T) {
	// Test case 1: Convert created status
	t.Run("ConvertCreatedStatus", func(t *testing.T) {
		status := convertStatus("created")
		assert.Equal(t, ContainerCreated, status)
	})

	// Test case 2: Convert running status
	t.Run("ConvertRunningStatus", func(t *testing.T) {
		status := convertStatus("running")
		assert.Equal(t, ContainerRunning, status)
	})

	// Test case 3: Convert paused status
	t.Run("ConvertPausedStatus", func(t *testing.T) {
		status := convertStatus("paused")
		assert.Equal(t, ContainerPaused, status)
	})

	// Test case 4: Convert restarting status
	t.Run("ConvertRestartingStatus", func(t *testing.T) {
		status := convertStatus("restarting")
		assert.Equal(t, ContainerRestarting, status)
	})

	// Test case 5: Convert removing status
	t.Run("ConvertRemovingStatus", func(t *testing.T) {
		status := convertStatus("removing")
		assert.Equal(t, ContainerRemoving, status)
	})

	// Test case 6: Convert exited status
	t.Run("ConvertExitedStatus", func(t *testing.T) {
		status := convertStatus("exited")
		assert.Equal(t, ContainerExited, status)
	})

	// Test case 7: Convert dead status
	t.Run("ConvertDeadStatus", func(t *testing.T) {
		status := convertStatus("dead")
		assert.Equal(t, ContainerDead, status)
	})

	// Test case 8: Convert unknown status
	t.Run("ConvertUnknownStatus", func(t *testing.T) {
		status := convertStatus("unknown")
		assert.Equal(t, ContainerUnknown, status)
	})
}

func TestContainerString(t *testing.T) {
	// Test case 1: Get string representation of container
	t.Run("GetStringRepresentationOfContainer", func(t *testing.T) {
		container := &Container{
			ID:     "test-container-id",
			Name:   "test-container",
			Image:  "test-image",
			Status: ContainerRunning,
		}

		str := container.String()

		// Verify string representation
		assert.Equal(t, "test-container (test-container-id): test-image - running", str)
	})
}