package docker

import (
	"context"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/filters"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockClientForImages implements the Client interface for testing
type MockClientForImages struct {
	mock.Mock
}

func (m *MockClientForImages) CreateContainer(ctx context.Context, config *ContainerConfig) (string, error) {
	args := m.Called(ctx, config)
	return args.String(0), args.Error(1)
}

func (m *MockClientForImages) StartContainer(ctx context.Context, containerID string) error {
	args := m.Called(ctx, containerID)
	return args.Error(0)
}

func (m *MockClientForImages) StopContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockClientForImages) RestartContainer(ctx context.Context, containerID string, timeout time.Duration) error {
	args := m.Called(ctx, containerID, timeout)
	return args.Error(0)
}

func (m *MockClientForImages) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	args := m.Called(ctx, containerID, force)
	return args.Error(0)
}

func (m *MockClientForImages) InspectContainer(ctx context.Context, containerID string) (types.ContainerJSON, error) {
	args := m.Called(ctx, containerID)
	return args.Get(0).(types.ContainerJSON), args.Error(1)
}

func (m *MockClientForImages) ListContainers(ctx context.Context, all bool, filters filters.Args) ([]types.Container, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]types.Container), args.Error(1)
}

func (m *MockClientForImages) GetContainerLogs(ctx context.Context, containerID string, options ContainerLogsOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, containerID, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockClientForImages) GetContainerStats(ctx context.Context, containerID string, stream bool) (types.ContainerStats, error) {
	args := m.Called(ctx, containerID, stream)
	return args.Get(0).(types.ContainerStats), args.Error(1)
}

func (m *MockClientForImages) ExecCreate(ctx context.Context, containerID string, config ExecConfig) (string, error) {
	args := m.Called(ctx, containerID, config)
	return args.String(0), args.Error(1)
}

func (m *MockClientForImages) ExecStart(ctx context.Context, execID string, config ExecStartConfig) error {
	args := m.Called(ctx, execID, config)
	return args.Error(0)
}

func (m *MockClientForImages) ExecInspect(ctx context.Context, execID string) (types.ContainerExecInspect, error) {
	args := m.Called(ctx, execID)
	return args.Get(0).(types.ContainerExecInspect), args.Error(1)
}

func (m *MockClientForImages) ExecResize(ctx context.Context, execID string, height, width int) error {
	args := m.Called(ctx, execID, height, width)
	return args.Error(0)
}

func (m *MockClientForImages) BuildImage(ctx context.Context, dockerfile io.Reader, options ImageBuildOptions) (types.ImageBuildResponse, error) {
	args := m.Called(ctx, dockerfile, options)
	return args.Get(0).(types.ImageBuildResponse), args.Error(1)
}

func (m *MockClientForImages) PullImage(ctx context.Context, ref string, options ImagePullOptions) (io.ReadCloser, error) {
	args := m.Called(ctx, ref, options)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

func (m *MockClientForImages) RemoveImage(ctx context.Context, imageID string, options ImageRemoveOptions) ([]types.ImageDelete, error) {
	args := m.Called(ctx, imageID, options)
	return args.Get(0).([]types.ImageDelete), args.Error(1)
}

func (m *MockClientForImages) InspectImage(ctx context.Context, imageID string) (types.ImageInspect, error) {
	args := m.Called(ctx, imageID)
	return args.Get(0).(types.ImageInspect), args.Error(1)
}

func (m *MockClientForImages) ListImages(ctx context.Context, all bool, filters filters.Args) ([]image.Summary, error) {
	args := m.Called(ctx, all, filters)
	return args.Get(0).([]image.Summary), args.Error(1)
}

func (m *MockClientForImages) TagImage(ctx context.Context, imageID, ref string) error {
	args := m.Called(ctx, imageID, ref)
	return args.Error(0)
}

func (m *MockClientForImages) PruneImages(ctx context.Context, filters filters.Args) (types.ImagesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.ImagesPruneReport), args.Error(1)
}

func (m *MockClientForImages) CreateVolume(ctx context.Context, options VolumeCreateOptions) (types.Volume, error) {
	args := m.Called(ctx, options)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockClientForImages) InspectVolume(ctx context.Context, volumeID string) (types.Volume, error) {
	args := m.Called(ctx, volumeID)
	return args.Get(0).(types.Volume), args.Error(1)
}

func (m *MockClientForImages) ListVolumes(ctx context.Context, filters filters.Args) (volume.VolumesListOKBody, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(volume.VolumesListOKBody), args.Error(1)
}

func (m *MockClientForImages) RemoveVolume(ctx context.Context, volumeID string, force bool) error {
	args := m.Called(ctx, volumeID, force)
	return args.Error(0)
}

func (m *MockClientForImages) PruneVolumes(ctx context.Context, filters filters.Args) (types.VolumesPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.VolumesPruneReport), args.Error(1)
}

func (m *MockClientForImages) CreateNetwork(ctx context.Context, options NetworkCreateOptions) (string, string, error) {
	args := m.Called(ctx, options)
	return args.String(0), args.String(1), args.Error(2)
}

func (m *MockClientForImages) InspectNetwork(ctx context.Context, networkID string) (types.NetworkResource, error) {
	args := m.Called(ctx, networkID)
	return args.Get(0).(types.NetworkResource), args.Error(1)
}

func (m *MockClientForImages) ListNetworks(ctx context.Context, filters filters.Args) ([]types.NetworkResource, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).([]types.NetworkResource), args.Error(1)
}

func (m *MockClientForImages) RemoveNetwork(ctx context.Context, networkID string) error {
	args := m.Called(ctx, networkID)
	return args.Error(0)
}

func (m *MockClientForImages) PruneNetworks(ctx context.Context, filters filters.Args) (types.NetworksPruneReport, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).(types.NetworksPruneReport), args.Error(1)
}

func (m *MockClientForImages) GetInfo(ctx context.Context) (types.Info, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Info), args.Error(1)
}

func (m *MockClientForImages) GetVersion(ctx context.Context) (types.Version, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Version), args.Error(1)
}

func (m *MockClientForImages) Ping(ctx context.Context) (types.Ping, error) {
	args := m.Called(ctx)
	return args.Get(0).(types.Ping), args.Error(1)
}

func (m *MockClientForImages) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestNewImageManager(t *testing.T) {
	// Test case 1: Create new image manager
	t.Run("NewImageManager", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := NewImageManager(mockClient)

		// Verify manager is created
		require.NotNil(t, manager)
		assert.Equal(t, mockClient, manager.client)
		assert.NotNil(t, manager.images)
		assert.NotNil(t, manager.buildQueue)
		assert.NotNil(t, manager.buildWorkers)
		assert.NotNil(t, manager.metrics)
		assert.NotNil(t, manager.logger)
	})
}

func TestImageManager_BuildImage(t *testing.T) {
	// Test case 1: Build image successfully
	t.Run("BuildImageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		dockerfile := bytes.NewReader([]byte("FROM ubuntu:latest\nRUN apt-get update"))
		options := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		expectedResponse := types.ImageBuildResponse{
			Body: io.NopCloser(bytes.NewReader([]byte("build output"))),
		}

		mockClient.On("BuildImage", ctx, dockerfile, options).
			Return(expectedResponse, nil)

		response, err := manager.BuildImage(ctx, dockerfile, options)

		// Verify image is built
		require.NoError(t, err)
		assert.Equal(t, expectedResponse, response)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Build image with error
	t.Run("BuildImageWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		dockerfile := bytes.NewReader([]byte("FROM ubuntu:latest\nRUN apt-get update"))
		options := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		mockClient.On("BuildImage", ctx, dockerfile, options).
			Return(types.ImageBuildResponse{}, assert.AnError)

		response, err := manager.BuildImage(ctx, dockerfile, options)

		// Verify image build fails
		require.Error(t, err)
		assert.Equal(t, types.ImageBuildResponse{}, response)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_PullImage(t *testing.T) {
	// Test case 1: Pull image successfully
	t.Run("PullImageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		ref := "test-image:latest"
		options := ImagePullOptions{
			All: false,
		}

		expectedResponse := io.NopCloser(bytes.NewReader([]byte("pull output")))

		mockClient.On("PullImage", ctx, ref, options).
			Return(expectedResponse, nil)

		response, err := manager.PullImage(ctx, ref, options)

		// Verify image is pulled
		require.NoError(t, err)
		assert.Equal(t, expectedResponse, response)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Pull image with error
	t.Run("PullImageWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		ref := "test-image:latest"
		options := ImagePullOptions{
			All: false,
		}

		mockClient.On("PullImage", ctx, ref, options).
			Return(nil, assert.AnError)

		response, err := manager.PullImage(ctx, ref, options)

		// Verify image pull fails
		require.Error(t, err)
		assert.Nil(t, response)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_RemoveImage(t *testing.T) {
	// Test case 1: Remove image successfully
	t.Run("RemoveImageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"test-image-id": {
					ID:       "test-image-id",
					RepoTags: []string{"test-image:latest"},
					Size:     1024,
					RefCount: 0,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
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

		mockClient.On("RemoveImage", ctx, imageID, options).
			Return(expectedDeletes, nil)

		deletes, err := manager.RemoveImage(ctx, imageID, options)

		// Verify image is removed
		require.NoError(t, err)
		assert.Equal(t, expectedDeletes, deletes)

		// Verify image is no longer tracked
		assert.NotContains(t, manager.images, imageID)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Remove image with error
	t.Run("RemoveImageWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"test-image-id": {
					ID:       "test-image-id",
					RepoTags: []string{"test-image:latest"},
					Size:     1024,
					RefCount: 0,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		imageID := "test-image-id"
		options := ImageRemoveOptions{
			Force: true,
		}

		mockClient.On("RemoveImage", ctx, imageID, options).
			Return([]types.ImageDelete{}, assert.AnError)

		deletes, err := manager.RemoveImage(ctx, imageID, options)

		// Verify image removal fails
		require.Error(t, err)
		assert.Empty(t, deletes)

		// Verify image is still tracked
		assert.Contains(t, manager.images, imageID)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Remove non-existent image
	t.Run("RemoveNonExistentImage", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		imageID := "non-existent-image-id"
		options := ImageRemoveOptions{
			Force: true,
		}

		deletes, err := manager.RemoveImage(ctx, imageID, options)

		// Verify image removal fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("image not found: %s", imageID), err)
		assert.Empty(t, deletes)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_InspectImage(t *testing.T) {
	// Test case 1: Inspect image successfully
	t.Run("InspectImageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		imageID := "test-image-id"

		expectedImage := types.ImageInspect{
			Id:       "test-image-id",
			RepoTags: []string{"test-image:latest"},
		}

		mockClient.On("InspectImage", ctx, imageID).
			Return(expectedImage, nil)

		image, err := manager.InspectImage(ctx, imageID)

		// Verify image is inspected
		require.NoError(t, err)
		assert.Equal(t, expectedImage, image)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Inspect image with error
	t.Run("InspectImageWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		imageID := "test-image-id"

		mockClient.On("InspectImage", ctx, imageID).
			Return(types.ImageInspect{}, assert.AnError)

		image, err := manager.InspectImage(ctx, imageID)

		// Verify image inspection fails
		require.Error(t, err)
		assert.Equal(t, types.ImageInspect{}, image)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_ListImages(t *testing.T) {
	// Test case 1: List images successfully
	t.Run("ListImagesSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		all := true
		filters := filters.NewArgs()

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

		mockClient.On("ListImages", ctx, all, filters).
			Return(expectedImages, nil)

		images, err := manager.ListImages(ctx, all, filters)

		// Verify images are listed
		require.NoError(t, err)
		assert.Equal(t, expectedImages, images)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: List images with error
	t.Run("ListImagesWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		all := true
		filters := filters.NewArgs()

		mockClient.On("ListImages", ctx, all, filters).
			Return([]image.Summary{}, assert.AnError)

		images, err := manager.ListImages(ctx, all, filters)

		// Verify image listing fails
		require.Error(t, err)
		assert.Empty(t, images)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_TagImage(t *testing.T) {
	// Test case 1: Tag image successfully
	t.Run("TagImageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		imageID := "test-image-id"
		ref := "test-image:tag"

		mockClient.On("TagImage", ctx, imageID, ref).
			Return(nil)

		err := manager.TagImage(ctx, imageID, ref)

		// Verify image is tagged
		require.NoError(t, err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Tag image with error
	t.Run("TagImageWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		imageID := "test-image-id"
		ref := "test-image:tag"

		mockClient.On("TagImage", ctx, imageID, ref).
			Return(assert.AnError)

		err := manager.TagImage(ctx, imageID, ref)

		// Verify image tagging fails
		require.Error(t, err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_PruneImages(t *testing.T) {
	// Test case 1: Prune images successfully
	t.Run("PruneImagesSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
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

		mockClient.On("PruneImages", ctx, filters).
			Return(expectedReport, nil)

		report, err := manager.PruneImages(ctx, filters)

		// Verify images are pruned
		require.NoError(t, err)
		assert.Equal(t, expectedReport, report)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Prune images with error
	t.Run("PruneImagesWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()
		filters := filters.NewArgs()

		mockClient.On("PruneImages", ctx, filters).
			Return(types.ImagesPruneReport{}, assert.AnError)

		report, err := manager.PruneImages(ctx, filters)

		// Verify image pruning fails
		require.Error(t, err)
		assert.Equal(t, types.ImagesPruneReport{}, report)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_GetImage(t *testing.T) {
	// Test case 1: Get image successfully
	t.Run("GetImageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"test-image-id": {
					ID:       "test-image-id",
					RepoTags: []string{"test-image:latest"},
					Size:     1024,
					RefCount: 1,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "test-image-id"

		image, err := manager.GetImage(imageID)

		// Verify image is retrieved
		require.NoError(t, err)
		require.NotNil(t, image)
		assert.Equal(t, "test-image-id", image.ID)
		assert.Equal(t, []string{"test-image:latest"}, image.RepoTags)
		assert.Equal(t, int64(1024), image.Size)
		assert.Equal(t, 1, image.RefCount)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get non-existent image
	t.Run("GetNonExistentImage", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "non-existent-image-id"

		image, err := manager.GetImage(imageID)

		// Verify image retrieval fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("image not found: %s", imageID), err)
		assert.Nil(t, image)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_AddImage(t *testing.T) {
	// Test case 1: Add image successfully
	t.Run("AddImageSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		image := &Image{
			ID:       "test-image-id",
			RepoTags: []string{"test-image:latest"},
			Size:     1024,
			RefCount: 1,
		}

		manager.AddImage(image)

		// Verify image is added
		assert.Contains(t, manager.images, "test-image-id")
		assert.Equal(t, image, manager.images["test-image-id"])

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_RemoveImageFromCache(t *testing.T) {
	// Test case 1: Remove image from cache successfully
	t.Run("RemoveImageFromCacheSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"test-image-id": {
					ID:       "test-image-id",
					RepoTags: []string{"test-image:latest"},
					Size:     1024,
					RefCount: 1,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "test-image-id"

		manager.RemoveImageFromCache(imageID)

		// Verify image is removed from cache
		assert.NotContains(t, manager.images, imageID)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Remove non-existent image from cache
	t.Run("RemoveNonExistentImageFromCache", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "non-existent-image-id"

		manager.RemoveImageFromCache(imageID)

		// Verify cache is unchanged
		assert.Empty(t, manager.images)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_GetImageRefCount(t *testing.T) {
	// Test case 1: Get image reference count successfully
	t.Run("GetImageRefCountSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"test-image-id": {
					ID:       "test-image-id",
					RepoTags: []string{"test-image:latest"},
					Size:     1024,
					RefCount: 5,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "test-image-id"

		refCount := manager.GetImageRefCount(imageID)

		// Verify reference count is retrieved
		assert.Equal(t, 5, refCount)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get reference count for non-existent image
	t.Run("GetRefCountForNonExistentImage", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "non-existent-image-id"

		refCount := manager.GetImageRefCount(imageID)

		// Verify reference count is 0
		assert.Equal(t, 0, refCount)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_IncrementImageRefCount(t *testing.T) {
	// Test case 1: Increment image reference count successfully
	t.Run("IncrementImageRefCountSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"test-image-id": {
					ID:       "test-image-id",
					RepoTags: []string{"test-image:latest"},
					Size:     1024,
					RefCount: 5,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "test-image-id"

		manager.IncrementImageRefCount(imageID)

		// Verify reference count is incremented
		assert.Equal(t, 6, manager.images[imageID].RefCount)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Increment reference count for non-existent image
	t.Run("IncrementRefCountForNonExistentImage", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "non-existent-image-id"

		manager.IncrementImageRefCount(imageID)

		// Verify cache is unchanged
		assert.Empty(t, manager.images)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_DecrementImageRefCount(t *testing.T) {
	// Test case 1: Decrement image reference count successfully
	t.Run("DecrementImageRefCountSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"test-image-id": {
					ID:       "test-image-id",
					RepoTags: []string{"test-image:latest"},
					Size:     1024,
					RefCount: 5,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "test-image-id"

		manager.DecrementImageRefCount(imageID)

		// Verify reference count is decremented
		assert.Equal(t, 4, manager.images[imageID].RefCount)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Decrement reference count for non-existent image
	t.Run("DecrementRefCountForNonExistentImage", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		imageID := "non-existent-image-id"

		manager.DecrementImageRefCount(imageID)

		// Verify cache is unchanged
		assert.Empty(t, manager.images)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_QueueBuild(t *testing.T) {
	// Test case 1: Queue build successfully
	t.Run("QueueBuildSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		dockerfile := bytes.NewReader([]byte("FROM ubuntu:latest\nRUN apt-get update"))
		options := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		jobID, err := manager.QueueBuild(dockerfile, options)

		// Verify build is queued
		require.NoError(t, err)
		assert.NotEmpty(t, jobID)

		// Verify job is in the queue
		assert.Len(t, manager.buildQueue, 1)

		job := <-manager.buildQueue
		assert.Equal(t, jobID, job.ID)
		assert.Equal(t, dockerfile, job.Dockerfile)
		assert.Equal(t, options, job.Options)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Queue build with full queue
	t.Run("QueueBuildWithFullQueue", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 1), // Queue with capacity of 1
		}

		// Fill the queue
		dockerfile1 := bytes.NewReader([]byte("FROM ubuntu:latest\nRUN apt-get update"))
		options1 := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		jobID1, err := manager.QueueBuild(dockerfile1, options1)
		require.NoError(t, err)
		assert.NotEmpty(t, jobID1)

		// Try to queue another build
		dockerfile2 := bytes.NewReader([]byte("FROM alpine:latest\nRUN apk update"))
		options2 := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image2:latest"},
			Remove:     true,
		}

		jobID2, err := manager.QueueBuild(dockerfile2, options2)

		// Verify build queuing fails
		require.Error(t, err)
		assert.Equal(t, "build queue is full", err.Error())
		assert.Empty(t, jobID2)

		// Verify only one job is in the queue
		assert.Len(t, manager.buildQueue, 1)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_GetBuildStatus(t *testing.T) {
	// Test case 1: Get build status successfully
	t.Run("GetBuildStatusSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
			buildJobs:  make(map[string]*BuildJob),
		}

		jobID := "test-job-id"
		job := &BuildJob{
			ID:        jobID,
			Status:    BuildStatusRunning,
			StartTime: time.Now(),
		}

		manager.buildJobs[jobID] = job

		status := manager.GetBuildStatus(jobID)

		// Verify build status is retrieved
		assert.Equal(t, BuildStatusRunning, status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Get status for non-existent build
	t.Run("GetStatusForNonExistentBuild", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
			buildJobs:  make(map[string]*BuildJob),
		}

		jobID := "non-existent-job-id"

		status := manager.GetBuildStatus(jobID)

		// Verify build status is unknown
		assert.Equal(t, BuildStatusUnknown, status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_CancelBuild(t *testing.T) {
	// Test case 1: Cancel build successfully
	t.Run("CancelBuildSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
			buildJobs:  make(map[string]*BuildJob),
		}

		jobID := "test-job-id"
		job := &BuildJob{
			ID:        jobID,
			Status:    BuildStatusRunning,
			StartTime: time.Now(),
		}

		manager.buildJobs[jobID] = job

		err := manager.CancelBuild(jobID)

		// Verify build is cancelled
		require.NoError(t, err)
		assert.Equal(t, BuildStatusCancelled, manager.buildJobs[jobID].Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Cancel non-existent build
	t.Run("CancelNonExistentBuild", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
			buildJobs:  make(map[string]*BuildJob),
		}

		jobID := "non-existent-job-id"

		err := manager.CancelBuild(jobID)

		// Verify build cancellation fails
		require.Error(t, err)
		assert.Equal(t, fmt.Errorf("build job not found: %s", jobID), err)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_startBuildWorkers(t *testing.T) {
	// Test case 1: Start build workers
	t.Run("StartBuildWorkers", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:      mockClient,
			images:      make(map[string]*Image),
			buildQueue:  make(chan *BuildJob, 10),
			buildJobs:   make(map[string]*BuildJob),
			buildCancel: make(map[string]context.CancelFunc),
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// Start build workers
		manager.startBuildWorkers(ctx, 2)

		// Wait for workers to start
		time.Sleep(100 * time.Millisecond)

		// Cancel context to stop workers
		cancel()

		// Wait for workers to stop
		time.Sleep(100 * time.Millisecond)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_processBuildJob(t *testing.T) {
	// Test case 1: Process build job successfully
	t.Run("ProcessBuildJobSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:      mockClient,
			images:      make(map[string]*Image),
			buildQueue:  make(chan *BuildJob, 10),
			buildJobs:   make(map[string]*BuildJob),
			buildCancel: make(map[string]context.CancelFunc),
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		dockerfile := bytes.NewReader([]byte("FROM ubuntu:latest\nRUN apt-get update"))
		options := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		job := &BuildJob{
			ID:        "test-job-id",
			Dockerfile: dockerfile,
			Options:   options,
			Status:    BuildStatusPending,
			StartTime: time.Now(),
		}

		expectedResponse := types.ImageBuildResponse{
			Body: io.NopCloser(bytes.NewReader([]byte("build output"))),
		}

		mockClient.On("BuildImage", ctx, dockerfile, options).
			Return(expectedResponse, nil)

		// Process build job
		manager.processBuildJob(ctx, job)

		// Verify job status is completed
		assert.Equal(t, BuildStatusCompleted, job.Status)
		assert.NotNil(t, job.EndTime)
		assert.True(t, job.EndTime.After(job.StartTime))

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Process build job with error
	t.Run("ProcessBuildJobWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:      mockClient,
			images:      make(map[string]*Image),
			buildQueue:  make(chan *BuildJob, 10),
			buildJobs:   make(map[string]*BuildJob),
			buildCancel: make(map[string]context.CancelFunc),
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		dockerfile := bytes.NewReader([]byte("FROM ubuntu:latest\nRUN apt-get update"))
		options := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		job := &BuildJob{
			ID:        "test-job-id",
			Dockerfile: dockerfile,
			Options:   options,
			Status:    BuildStatusPending,
			StartTime: time.Now(),
		}

		mockClient.On("BuildImage", ctx, dockerfile, options).
			Return(types.ImageBuildResponse{}, assert.AnError)

		// Process build job
		manager.processBuildJob(ctx, job)

		// Verify job status is failed
		assert.Equal(t, BuildStatusFailed, job.Status)
		assert.NotNil(t, job.EndTime)
		assert.True(t, job.EndTime.After(job.StartTime))
		assert.Equal(t, assert.AnError.Error(), job.Error)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Process cancelled build job
	t.Run("ProcessCancelledBuildJob", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:      mockClient,
			images:      make(map[string]*Image),
			buildQueue:  make(chan *BuildJob, 10),
			buildJobs:   make(map[string]*BuildJob),
			buildCancel: make(map[string]context.CancelFunc),
		}

		ctx, cancel := context.WithCancel(context.Background())

		dockerfile := bytes.NewReader([]byte("FROM ubuntu:latest\nRUN apt-get update"))
		options := ImageBuildOptions{
			Dockerfile: "Dockerfile",
			Tags:       []string{"test-image:latest"},
			Remove:     true,
		}

		job := &BuildJob{
			ID:        "test-job-id",
			Dockerfile: dockerfile,
			Options:   options,
			Status:    BuildStatusCancelled,
			StartTime: time.Now(),
		}

		// Cancel context
		cancel()

		// Process build job
		manager.processBuildJob(ctx, job)

		// Verify job status remains cancelled
		assert.Equal(t, BuildStatusCancelled, job.Status)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestImageManager_cleanup(t *testing.T) {
	// Test case 1: Cleanup images successfully
	t.Run("CleanupImagesSuccessfully", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"image1": {
					ID:       "image1",
					RepoTags: []string{"image1:latest"},
					Size:     1024,
					RefCount: 0,
				},
				"image2": {
					ID:       "image2",
					RepoTags: []string{"image2:latest"},
					Size:     2048,
					RefCount: 1, // This should not be removed
				},
				"image3": {
					ID:       "image3",
					RepoTags: []string{"image3:latest"},
					Size:     4096,
					RefCount: 0,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()

		// Expect calls to remove images with ref count 0
		mockClient.On("RemoveImage", ctx, "image1", ImageRemoveOptions{Force: false}).
			Return([]types.ImageDelete{{Deleted: "image1"}}, nil)
		mockClient.On("RemoveImage", ctx, "image3", ImageRemoveOptions{Force: false}).
			Return([]types.ImageDelete{{Deleted: "image3"}}, nil)

		err := manager.Cleanup(ctx)

		// Verify cleanup is successful
		require.NoError(t, err)

		// Verify images with ref count 0 are no longer tracked
		assert.NotContains(t, manager.images, "image1")
		assert.Contains(t, manager.images, "image2")
		assert.NotContains(t, manager.images, "image3")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 2: Cleanup images with error
	t.Run("CleanupImagesWithError", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images: map[string]*Image{
				"image1": {
					ID:       "image1",
					RepoTags: []string{"image1:latest"},
					Size:     1024,
					RefCount: 0,
				},
				"image2": {
					ID:       "image2",
					RepoTags: []string{"image2:latest"},
					Size:     2048,
					RefCount: 0,
				},
			},
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()

		// Expect calls to remove images, with one failing
		mockClient.On("RemoveImage", ctx, "image1", ImageRemoveOptions{Force: false}).
			Return([]types.ImageDelete{{Deleted: "image1"}}, nil)
		mockClient.On("RemoveImage", ctx, "image2", ImageRemoveOptions{Force: false}).
			Return([]types.ImageDelete{}, assert.AnError)

		err := manager.Cleanup(ctx)

		// Verify cleanup fails
		require.Error(t, err)

		// Verify some images may still be tracked
		assert.NotContains(t, manager.images, "image1")
		assert.Contains(t, manager.images, "image2")

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})

	// Test case 3: Cleanup with no images
	t.Run("CleanupWithNoImages", func(t *testing.T) {
		mockClient := new(MockClientForImages)
		manager := &ImageManager{
			client:     mockClient,
			images:     make(map[string]*Image),
			buildQueue: make(chan *BuildJob, 10),
		}

		ctx := context.Background()

		err := manager.Cleanup(ctx)

		// Verify cleanup is successful
		require.NoError(t, err)

		// Verify images are still not tracked
		assert.Empty(t, manager.images)

		// Verify mock expectations
		mockClient.AssertExpectations(t)
	})
}

func TestBuildJobString(t *testing.T) {
	// Test case 1: Get string representation of build job
	t.Run("GetStringRepresentationOfBuildJob", func(t *testing.T) {
		job := &BuildJob{
			ID:        "test-job-id",
			Status:    BuildStatusRunning,
			StartTime: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			EndTime:   time.Date(2023, 1, 1, 12, 5, 0, 0, time.UTC),
		}

		str := job.String()

		// Verify string representation
		assert.Contains(t, str, "test-job-id")
		assert.Contains(t, str, "running")
		assert.Contains(t, str, "2023-01-01 12:00:00")
		assert.Contains(t, str, "2023-01-01 12:05:00")
	})
}

func TestImageString(t *testing.T) {
	// Test case 1: Get string representation of image
	t.Run("GetStringRepresentationOfImage", func(t *testing.T) {
		image := &Image{
			ID:       "test-image-id",
			RepoTags: []string{"test-image:latest", "test-image:v1.0"},
			Size:     1024,
			RefCount: 5,
		}

		str := image.String()

		// Verify string representation
		assert.Equal(t, "test-image-id (test-image:latest, test-image:v1.0): 1024 bytes, ref count: 5", str)
	})
}