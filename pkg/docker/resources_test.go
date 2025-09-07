package docker

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/filters"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
)

// MockClientForResources implements the Client interface for testing
type MockClientForResources struct {
	mock.Mock
}

func (m *MockClientForResources) CreateContainer(ctx context.Context, config *ContainerConfig) (string, error) {
	args := m.Called(ctx, config)
	return args.String(0), args.Error(1)
}

func (m *MockClientForResources) StartContainer(ctx context.Context, containerID string) error {
	args := m.Called(ctx, containerID)
	return args.Error(0)
}

func (m *MockClientForResources) StopContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockClientForResources) RestartContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockClientForResources) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	args := m.Called(ctx, containerID, force)
	return args.Error(0)
}

func (m *MockClientForResources) InspectContainer(ctx context.Context, containerID string) (types.ContainerJSON, error) {
	args := m.Called(ctx, containerID)
	return args.Get(0).(types.ContainerJSON), args.Error(1)
}

func (m *MockClientForResources) ListContainers(ctx context.Context, all bool, filters filters.Args) ([]types.Container, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]types.Container), args.Error(1)
}

func (m *MockClientForResources) GetContainerLogs(ctx context.Context, containerID string, options ContainerLogsOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, containerID, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockClientForResources) GetContainerStats(ctx context.Context, containerID string, stream bool) (types.ContainerStats, error) {
	args := m.Called(ctx, containerID, stream)
	return args.Get(0).(types.ContainerStats), args.Error(1)
}

func (m *MockClientForResources) ExecCreate(ctx context.Context, containerID string, config ExecConfig) (string, error) {
	args := m.Called(ctx, containerID, config)
	return args.String(0), args.Error(1)
}

func (m *MockClientForResources) ExecStart(ctx context.Context, execID string, config ExecStartConfig) error {
	args := m.Called(ctx, execID, config)
	return args.Error(0)
}

func (m *MockClientForResources) ExecInspect(ctx context.Context, execID string) (types.ContainerExecInspect, error) {
	args := m.Called(ctx, execID)
	return args.Get(0).(types.ContainerExecInspect), args.Error(1)
}

func (m *MockClientForResources) ExecResize(ctx context.Context, execID string, height, width int) error {
	args := m.Called(ctx, execID, height, width)
	return args.Error(0)
}

func (m *MockClientForResources) BuildImage(ctx context.Context, dockerfile io.Reader, options ImageBuildOptions) (types.ImageBuildResponse, error) {
	args := m.Called(ctx, dockerfile, options)
	return args.Get(0).(types.ImageBuildResponse), args.Error(1)
}

func (m *MockClientForResources) PullImage(ctx context.Context, ref string, options ImagePullOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, ref, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockClientForResources) RemoveImage(ctx context.Context, imageID string, options ImageRemoveOptions) ([]types.ImageDelete, error) {
	args := m.Called(ctx, imageID, options)
	return args.Get(0).([]types.ImageDelete), args.Error(1)
}

func (m *MockClientForResources) InspectImage(ctx context.Context, imageID string) (types.ImageInspect, error) {
	args := m.Called(ctx, imageID)
	return args.Get(0).(types.ImageInspect), args.Error(1)
}

func (m *MockClientForResources) ListImages(ctx context.Context, all bool, filters filters.Args) ([]image.Summary, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]image.Summary), args.Error(1)
}

func (m *MockClientForResources) TagImage(ctx context.Context, imageID, ref string) error {
	args := m.Called(ctx, imageID, ref)
	return args.Error(0)
}

func (m *MockClientForResources) PruneImages(ctx context.Context, filters filters.Args) (types.ImagesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.ImagesPruneReport), args.Error(1)
}

func (m *MockClientForResources) CreateVolume(ctx context.Context, options VolumeCreateOptions) (types.Volume, error) {
	args := m.Called(ctx, options)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockClientForResources) InspectVolume(ctx context.Context, volumeID string) (types.Volume, error) {
	args := m.Called(ctx, volumeID)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockClientForResources) ListVolumes(ctx context.Context, filters filters.Args) (volume.VolumesListOKBody, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(volume.VolumesListOKBody), args.Error(1)
}

func (m *MockClientForResources) RemoveVolume(ctx context.Context, volumeID string, force bool) error {
	args := m.Called(ctx, volumeID, force)
	return args.Error(0)
}

func (m *MockClientForResources) PruneVolumes(ctx context.Context, filters filters.Args) (types.VolumesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.VolumesPruneReport), args.Error(1)
}

func (m *MockClientForResources) CreateNetwork(ctx context.Context, options NetworkCreateOptions) (string, string, error) {
	args := m.Called(ctx, options)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockClientForResources) InspectNetwork(ctx context.Context, networkID string) (types.NetworkResource, error) {
	args := m.Called(ctx, networkID)
	return args.Get(0).(types.NetworkResource), args.Error(1)
}

func (m *MockClientForResources) ListNetworks(ctx context.Context, filters filters.Args) ([]types.NetworkResource, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).([]types.NetworkResource), args.Error(1)
}

func (m *MockClientForResources) RemoveNetwork(ctx context.Context, networkID string) error {
	args := m.Called(ctx, networkID)
	return args.Error(0)
}

func (m *MockClientForResources) PruneNetworks(ctx context.Context, filters filters.Args) (types.NetworksPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.NetworksPruneReport), args.Error(1)
}

func (m *MockClientForResources) GetInfo(ctx context.Context) (types.Info, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Info), args.Error(1)
}

func (m *MockClientForResources) GetVersion(ctx context.Context) (types.Version, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Version), args.Error(1)
}

func (m *MockClientForResources) Ping(ctx context.Context) (types.Ping, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Ping), args.Error(1)
}

func (m *MockClientForResources) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestNewResourceManager(t *testing.T) {
	// Test case 1: Create new resource manager
	t.Run("NewResourceManager", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := NewResourceManager(mockClient)

		// Verify manager is created
		require.NotNil(t, manager)
		assert.Equal(t, mockClient, manager.client)
		assert.NotNil(t, manager.containers)
		assert.NotNil(t, manager.mutex)
		assert.NotNil(t, manager.metrics)
		assert.NotNil(t, manager.logger)
	})
}

func TestResourceManager_GetContainerResourceUsage(t *testing.T) {
	// Test case 1: Get container resource usage successfully
	t.Run("GetContainerResourceUsageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx := context.Background()
		containerID := "test-container-id"

		expectedStats := types.ContainerStats{
			Body: io.NopCloser(bytes.NewReader([]byte(`{"cpu_stats": {"cpu_usage": {"total_usage": 1000000}, "system_cpu_usage": 2000000}, "memory_stats": {"usage": 1048576}}`))),
		}

		mockClient.On("GetContainerStats", ctx, containerID, false).
			Return(expectedStats, nil)

		usage, err := manager.GetContainerResourceUsage(ctx, containerID)

		// Verify resource usage is retrieved
		require.NoError(t, err)
		assert.NotNil(t, usage)
		assert.Equal(t, containerID, usage.ContainerID)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get container resource usage with error
	t.Run("GetContainerResourceUsageWithError", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx := context.Background()
		containerID := "test-container-id"

		mockClient.On("GetContainerStats", ctx, containerID, false).
			Return(types.ContainerStats{}, assert.AnError)

		usage, err := manager.GetContainerResourceUsage(ctx, containerID)

		// Verify resource usage retrieval fails
		require.Error(t, err)
		assert.Nil(t, usage)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_GetAllResourceUsage(t *testing.T) {
	// Test case 1: Get all resource usage successfully
	t.Run("GetAllResourceUsageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client: mockClient,
			containers: map[string]*ContainerResource{
				"container1": {
					ContainerID: "container1",
					CPUUsage:    10.5,
					MemoryUsage: 1048576,
				},
				"container2": {
					ContainerID: "container2",
					CPUUsage:    20.3,
					MemoryUsage: 2097152,
				},
			},
			mutex: &sync.RWMutex{},
		}

		ctx := context.Background()

		usage := manager.GetAllResourceUsage(ctx)

		// Verify all resource usage is retrieved
		require.NotNil(t, usage)
		assert.Len(t, usage, 2)
		assert.Equal(t, "container1", usage["container1"].ContainerID)
		assert.Equal(t, 10.5, usage["container1"].CPUUsage)
		assert.Equal(t, "container2", usage["container2"].ContainerID)
		assert.Equal(t, 20.3, usage["container2"].CPUUsage)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get all resource usage with empty containers
	t.Run("GetAllResourceUsageWithEmptyContainers", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx := context.Background()

		usage := manager.GetAllResourceUsage(ctx)

		// Verify empty resource usage is retrieved
		require.NotNil(t, usage)
		assert.Empty(t, usage)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_StartMonitoring(t *testing.T) {
	// Test case 1: Start monitoring successfully
	t.Run("StartMonitoringSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		err := manager.StartMonitoring(ctx, 100*time.Millisecond)

		// Verify monitoring is started
		require.NoError(t, err)

		// Wait for monitoring to start
		time.Sleep(200 * time.Millisecond)

		// Cancel context to stop monitoring
		cancel()

		// Wait for monitoring to stop
		time.Sleep(100 * time.Millisecond)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Start monitoring with existing monitoring
	t.Run("StartMonitoringWithExistingMonitoring", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// Start monitoring first time
		err1 := manager.StartMonitoring(ctx, 100*time.Millisecond)
		require.NoError(t, err1)

		// Wait for monitoring to start
		time.Sleep(100 * time.Millisecond)

		// Try to start monitoring again
		err2 := manager.StartMonitoring(ctx, 100*time.Millisecond)

		// Verify second start fails
		require.Error(t, err2)
		assert.Equal(t, "resource monitoring is already running", err2.Error())

		// Cancel context to stop monitoring
		cancel()

		// Wait for monitoring to stop
		time.Sleep(100 * time.Millisecond)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_StopMonitoring(t *testing.T) {
	// Test case 1: Stop monitoring successfully
	t.Run("StopMonitoringSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx, cancel := context.WithCancel(context.Background())

		// Start monitoring
		err := manager.StartMonitoring(ctx, 100*time.Millisecond)
		require.NoError(t, err)

		// Wait for monitoring to start
		time.Sleep(100 * time.Millisecond)

		// Stop monitoring
		err = manager.StopMonitoring()

		// Verify monitoring is stopped
		require.NoError(t, err)

		// Cancel context
		cancel()

		// Wait for monitoring to stop
		time.Sleep(100 * time.Millisecond)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Stop monitoring with no monitoring running
	t.Run("StopMonitoringWithNoMonitoringRunning", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		err := manager.StopMonitoring()

		// Verify stop fails
		require.Error(t, err)
		assert.Equal(t, "resource monitoring is not running", err.Error())

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_RegisterContainer(t *testing.T) {
	// Test case 1: Register container successfully
	t.Run("RegisterContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"
		resources := &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 2048,
		}

		err := manager.RegisterContainer(containerID, resources)

		// Verify container is registered
		require.NoError(t, err)
		assert.Contains(t, manager.containers, containerID)
		assert.Equal(t, resources, manager.containers[containerID])

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Register already registered container
	t.Run("RegisterAlreadyRegisteredContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"
		resources1 := &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 2048,
		}

		resources2 := &ContainerResource{
			ContainerID: containerID,
			CPULimit:    4.0,
			MemoryLimit: 4096,
		}

		// Register container first time
		err1 := manager.RegisterContainer(containerID, resources1)
		require.NoError(t, err1)

		// Try to register container again
		err2 := manager.RegisterContainer(containerID, resources2)

		// Verify second registration fails
		require.Error(t, err2)
		assert.Equal(t, fmt.Errorf("container already registered: %s", containerID), err2)

		// Verify original resources are preserved
		assert.Equal(t, resources1, manager.containers[containerID])

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_UnregisterContainer(t *testing.T) {
	// Test case 1: Unregister container successfully
	t.Run("UnregisterContainerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: map[string]*ContainerResource{
				"test-container-id": {
					ContainerID: "test-container-id",
					CPULimit:    2.0,
					MemoryLimit: 2048,
				},
			},
			mutex: &sync.RWMutex{},
		}

		containerID := "test-container-id"

		err := manager.UnregisterContainer(containerID)

		// Verify container is unregistered
		require.NoError(t, err)
		assert.NotContains(t, manager.containers, containerID)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Unregister non-existent container
	t.Run("UnregisterNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "non-existent-container-id"

		err := manager.UnregisterContainer(containerID)

		// Verify container unregistration fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not registered: %s", containerID), err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_UpdateContainerResourceUsage(t *testing.T) {
	// Test case 1: Update container resource usage successfully
	t.Run("UpdateContainerResourceUsageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx := context.Background()
		containerID := "test-container-id"

		expectedStats := types.ContainerStats{
			Body: io.NopCloser(bytes.NewReader([]byte(`{"cpu_stats": {"cpu_usage": {"total_usage": 1000000}, "system_cpu_usage": 2000000}, "memory_stats": {"usage": 1048576}}`))),
		}

		mockClient.On("GetContainerStats", ctx, containerID, false).
			Return(expectedStats, nil)

		// Register container first
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 2048,
		})

		err := manager.UpdateContainerResourceUsage(ctx, containerID)

		// Verify resource usage is updated
		require.NoError(t, err)
		assert.Contains(t, manager.containers, containerID)
		assert.NotNil(t, manager.containers[containerID].LastUpdated)
		assert.NotZero(t, manager.containers[containerID].CPUUsage)
		assert.NotZero(t, manager.containers[containerID].MemoryUsage)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Update resource usage for non-existent container
	t.Run("UpdateResourceUsageForNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx := context.Background()
		containerID := "non-existent-container-id"

		err := manager.UpdateContainerResourceUsage(ctx, containerID)

		// Verify resource usage update fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("container not registered: %s", containerID), err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_UpdateAllResourceUsage(t *testing.T) {
	// Test case 1: Update all resource usage successfully
	t.Run("UpdateAllResourceUsageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx := context.Background()
		containerID1 := "container1"
		containerID2 := "container2"

		expectedStats1 := types.ContainerStats{
			Body: io.NopCloser(bytes.NewReader([]byte(`{"cpu_stats": {"cpu_usage": {"total_usage": 1000000}, "system_cpu_usage": 2000000}, "memory_stats": {"usage": 1048576}}`))),
		}

		expectedStats2 := types.ContainerStats{
			Body: io.NopCloser(bytes.NewReader([]byte(`{"cpu_stats": {"cpu_usage": {"total_usage": 2000000}, "system_cpu_usage": 4000000}, "memory_stats": {"usage": 2097152}}`))),
		}

		mockClient.On("GetContainerStats", ctx, containerID1, false).
			Return(expectedStats1, nil)
		mockClient.On("GetContainerStats", ctx, containerID2, false).
			Return(expectedStats2, nil)

		// Register containers
		manager.RegisterContainer(containerID1, &ContainerResource{
			ContainerID: containerID1,
			CPULimit:    2.0,
			MemoryLimit: 2048,
		})
		manager.RegisterContainer(containerID2, &ContainerResource{
			ContainerID: containerID2,
			CPULimit:    4.0,
			MemoryLimit: 4096,
		})

		err := manager.UpdateAllResourceUsage(ctx)

		// Verify all resource usage is updated
		require.NoError(t, err)
		assert.Contains(t, manager.containers, containerID1)
		assert.NotNil(t, manager.containers[containerID1].LastUpdated)
		assert.Contains(t, manager.containers, containerID2)
		assert.NotNil(t, manager.containers[containerID2].LastUpdated)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Update all resource usage with empty containers
	t.Run("UpdateAllResourceUsageWithEmptyContainers", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx := context.Background()

		err := manager.UpdateAllResourceUsage(ctx)

		// Verify update is successful even with no containers
		require.NoError(t, err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_IsContainerOverLimit(t *testing.T) {
	// Test case 1: Container is over CPU limit
	t.Run("ContainerIsOverCPULimit", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"

		// Register container with low CPU limit
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    1.0,
			MemoryLimit: 2048,
			CPUUsage:    1.5, // Usage over limit
		})

		isOverLimit := manager.IsContainerOverLimit(containerID)

		// Verify container is over limit
		assert.True(t, isOverLimit)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Container is over memory limit
	t.Run("ContainerIsOverMemoryLimit", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"

		// Register container with low memory limit
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 1024,
			MemoryUsage: 2048, // Usage over limit
		})

		isOverLimit := manager.IsContainerOverLimit(containerID)

		// Verify container is over limit
		assert.True(t, isOverLimit)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Container is not over limit
	t.Run("ContainerIsNotOverLimit", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"

		// Register container with reasonable limits
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 2048,
			CPUUsage:    1.0,
			MemoryUsage: 1024,
		})

		isOverLimit := manager.IsContainerOverLimit(containerID)

		// Verify container is not over limit
		assert.False(t, isOverLimit)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 4: Check non-existent container
	t.Run("CheckNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "non-existent-container-id"

		isOverLimit := manager.IsContainerOverLimit(containerID)

		// Verify check fails
		assert.False(t, isOverLimit)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_GetContainerCPUUsage(t *testing.T) {
	// Test case 1: Get container CPU usage successfully
	t.Run("GetContainerCPUUsageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"
		expectedCPUUsage := 1.5

		// Register container with CPU usage
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 2048,
			CPUUsage:    expectedCPUUsage,
		})

		cpuUsage := manager.GetContainerCPUUsage(containerID)

		// Verify CPU usage is retrieved
		assert.Equal(t, expectedCPUUsage, cpuUsage)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get CPU usage for non-existent container
	t.Run("GetCPUUsageForNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "non-existent-container-id"

		cpuUsage := manager.GetContainerCPUUsage(containerID)

		// Verify CPU usage is 0
		assert.Equal(t, 0.0, cpuUsage)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_GetContainerMemoryUsage(t *testing.T) {
	// Test case 1: Get container memory usage successfully
	t.Run("GetContainerMemoryUsageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"
		expectedMemoryUsage := int64(1048576)

		// Register container with memory usage
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 2048,
			MemoryUsage: expectedMemoryUsage,
		})

		memoryUsage := manager.GetContainerMemoryUsage(containerID)

		// Verify memory usage is retrieved
		assert.Equal(t, expectedMemoryUsage, memoryUsage)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get memory usage for non-existent container
	t.Run("GetMemoryUsageForNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "non-existent-container-id"

		memoryUsage := manager.GetContainerMemoryUsage(containerID)

		// Verify memory usage is 0
		assert.Equal(t, int64(0), memoryUsage)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_GetContainerCPULimit(t *testing.T) {
	// Test case 1: Get container CPU limit successfully
	t.Run("GetContainerCPULimitSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"
		expectedCPULimit := 2.0

		// Register container with CPU limit
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    expectedCPULimit,
			MemoryLimit: 2048,
		})

		cpuLimit := manager.GetContainerCPULimit(containerID)

		// Verify CPU limit is retrieved
		assert.Equal(t, expectedCPULimit, cpuLimit)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get CPU limit for non-existent container
	t.Run("GetCPULimitForNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "non-existent-container-id"

		cpuLimit := manager.GetContainerCPULimit(containerID)

		// Verify CPU limit is 0
		assert.Equal(t, 0.0, cpuLimit)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_GetContainerMemoryLimit(t *testing.T) {
	// Test case 1: Get container memory limit successfully
	t.Run("GetContainerMemoryLimitSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"
		expectedMemoryLimit := int64(2048)

		// Register container with memory limit
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: expectedMemoryLimit,
		})

		memoryLimit := manager.GetContainerMemoryLimit(containerID)

		// Verify memory limit is retrieved
		assert.Equal(t, expectedMemoryLimit, memoryLimit)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get memory limit for non-existent container
	t.Run("GetMemoryLimitForNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "non-existent-container-id"

		memoryLimit := manager.GetContainerMemoryLimit(containerID)

		// Verify memory limit is 0
		assert.Equal(t, int64(0), memoryLimit)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_GetContainerLastUpdated(t *testing.T) {
	// Test case 1: Get container last updated time successfully
	t.Run("GetContainerLastUpdatedSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "test-container-id"
		expectedLastUpdated := time.Now()

		// Register container with last updated time
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 2048,
			LastUpdated: expectedLastUpdated,
		})

		lastUpdated := manager.GetContainerLastUpdated(containerID)

		// Verify last updated time is retrieved
		assert.Equal(t, expectedLastUpdated, lastUpdated)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get last updated time for non-existent container
	t.Run("GetLastUpdatedForNonExistentContainer", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		containerID := "non-existent-container-id"

		lastUpdated := manager.GetContainerLastUpdated(containerID)

		// Verify last updated time is zero time
		assert.Equal(t, time.Time{}, lastUpdated)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_GetMetricsHandler(t *testing.T) {
	// Test case 1: Get metrics handler successfully
	t.Run("GetMetricsHandlerSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		handler := manager.GetMetricsHandler()

		// Verify metrics handler is retrieved
		require.NotNil(t, handler)
		assert.IsType(t, http.HandlerFunc(nil), handler)

		// Test the handler
		req := httptest.NewRequest("GET", "/metrics", nil)
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, req)

		// Verify response
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "# HELP")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestResourceManager_monitor(t *testing.T) {
	// Test case 1: Monitor containers successfully
	t.Run("MonitorContainersSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForResources)
		manager := &ResourceManager{
			client:     mockClient,
			containers: make(map[string]*ContainerResource),
			mutex:      &sync.RWMutex{},
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		containerID := "test-container-id"
		expectedStats := types.ContainerStats{
			Body: io.NopCloser(bytes.NewReader([]byte(`{"cpu_stats": {"cpu_usage": {"total_usage": 1000000}, "system_cpu_usage": 2000000}, "memory_stats": {"usage": 1048576}}`))),
		}

		mockClient.On("GetContainerStats", ctx, containerID, false).
			Return(expectedStats, nil)

		// Register container
		manager.RegisterContainer(containerID, &ContainerResource{
			ContainerID: containerID,
			CPULimit:    2.0,
			MemoryLimit: 2048,
		})

		// Start monitoring
		go manager.monitor(ctx, 100*time.Millisecond)

		// Wait for monitoring to run
		time.Sleep(200 * time.Millisecond)

		// Cancel context to stop monitoring
		cancel()

		// Wait for monitoring to stop
		time.Sleep(100 * time.Millisecond)

		// Verify resource usage is updated
		assert.Contains(t, manager.containers, containerID)
		assert.NotNil(t, manager.containers[containerID].LastUpdated)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestContainerResourceString(t *testing.T) {
	// Test case 1: Get string representation of container resource
	t.Run("GetStringRepresentationOfContainerResource", func(t *testing.T) {
		resource := &ContainerResource{
			ContainerID:  "test-container-id",
			CPUUsage:     1.5,
			CPULimit:     2.0,
			MemoryUsage:  1048576,
			MemoryLimit:  2097152,
			LastUpdated:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		}

		str := resource.String()

		// Verify string representation
		assert.Contains(t, str, "test-container-id")
		assert.Contains(t, str, "1.500000/2.000000")
		assert.Contains(t, str, "1048576/2097152")
		assert.Contains(t, str, "2023-01-01 12:00:00")
	})
}