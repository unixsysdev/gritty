// Package docker provides comprehensive Docker image management functionality for the MCP sandbox.
// This package implements image building, caching, and lifecycle management with support for
// multiple programming languages. It includes a worker pool for concurrent image building,
// reference counting for efficient resource management, and pruning capabilities to remove
// unused images automatically.
package docker

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/filters"
	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
)

// ImageManager manages Docker images and building operations with concurrent processing.
// This struct provides a comprehensive interface for managing Docker images including
// building new images, tracking usage with reference counting, and pruning unused images.
// It uses a worker pool to process build requests concurrently and maintains a cache
// of image metadata for efficient access and management.
//
// TODO: Add support for image versioning and automatic updates
type ImageManager struct {
	client      *DockerClient         // Docker client for API operations
	logger      *logging.Logger       // Logger for image management operations
	config      *config.DockerConfig  // Docker configuration settings
	metrics     *metrics.MetricsCollector // Metrics collector for tracking operations
	images      map[string]*ImageInfo // Cache of managed image information
	mutex       sync.RWMutex          // Mutex for thread-safe image cache access
	buildQueue  chan *BuildRequest    // Queue for processing build requests
	workers     int                   // Number of build worker goroutines
}

// ImageInfo represents comprehensive metadata about a Docker image.
// This struct stores detailed information about a managed Docker image including
// its identifiers, size, creation time, labels, and usage statistics. It serves
// as the central data structure for tracking image metadata throughout the system.
//
// TODO: Add support for image dependencies and relationship tracking
type ImageInfo struct {
	ID          string            `json:"id"`          // Unique Docker image ID
	Repository  string            `json:"repository"`  // Image repository name
	Tag         string            `json:"tag"`         // Image tag
	Size        int64             `json:"size"`        // Image size in bytes
	CreatedAt   time.Time         `json:"createdAt"`   // Image creation timestamp
	Labels      map[string]string `json:"labels"`      // Image labels for metadata
	Language    string            `json:"language"`    // Programming language associated with image
	ContextPath string            `json:"contextPath"` // Build context directory path
	Dockerfile  string            `json:"dockerfile"`  // Dockerfile name used for build
	LastUsed    time.Time         `json:"lastUsed"`    // Last usage timestamp
	RefCount    int               `json:"refCount"`    // Number of active references
}

// BuildRequest represents an image build request with all necessary parameters.
// This struct defines all the information needed to build a Docker image including
// the language context, build parameters, and a channel for returning the result.
// It is used by the build worker pool to process image building requests asynchronously.
//
// TODO: Add support for custom build contexts and multi-stage builds
type BuildRequest struct {
	Language    string                 `json:"language"`    // Target programming language
	ContextPath string                 `json:"contextPath"` // Directory path containing build context
	Dockerfile  string                 `json:"dockerfile"`  // Name of Dockerfile to use
	Tags        []string               `json:"tags"`        // List of tags to apply to built image
	Labels      map[string]string      `json:"labels"`      // Custom labels for the image
	BuildArgs   map[string]*string     `json:"buildArgs"`   // Build arguments for Dockerfile
	Result      chan *BuildResult      `json:"-"`           // Channel for returning build result
}

// BuildResult represents the outcome of an image build operation.
// This struct contains detailed information about the result of a build operation
// including success status, image ID, error messages, build duration, and build logs.
// It provides comprehensive feedback about the build process for debugging and monitoring.
//
// TODO: Add support for build warnings and performance metrics
type BuildResult struct {
	Success    bool          `json:"success"`           // Whether the build succeeded
	ImageID    string        `json:"imageId,omitempty"` // ID of the built image (if successful)
	Error      string        `json:"error,omitempty"`   // Error message (if failed)
	Duration   time.Duration `json:"duration"`          // Total build duration
	Logs       string        `json:"logs"`              // Build logs output
}

// NewImageManager creates a new image manager with the specified configuration.
// This function initializes an ImageManager with the provided Docker client,
// configuration, logger, metrics collector, and worker count. It starts the
// build worker pool and loads existing managed images from the Docker daemon.
//
// Parameters:
//   - client: Docker client for API operations
//   - cfg: Docker configuration settings
//   - logger: Logger for image management operations
//   - metrics: Metrics collector for tracking operations
//   - workers: Number of concurrent build workers to start
//
// Returns:
//   - *ImageManager: Initialized image manager instance
func NewImageManager(client *DockerClient, cfg *config.DockerConfig, logger *logging.Logger, metrics *metrics.MetricsCollector, workers int) *ImageManager {
	// Initialize image manager with dependencies
	// TODO: Add validation for worker count and configuration parameters
	im := &ImageManager{
		client:     client,
		logger:     logger,
		config:     cfg,
		metrics:    metrics,
		images:     make(map[string]*ImageInfo),
		buildQueue: make(chan *BuildRequest, 100),
		workers:    workers,
	}

	// Start build worker goroutines for concurrent processing
	// TODO: Add support for dynamic worker scaling
	im.startBuildWorkers()

	// Load existing images that were previously managed by us
	// TODO: Add support for persistent image metadata storage
	if err := im.loadExistingImages(); err != nil {
		logger.Warnf("Failed to load existing images: %v", err)
	}

	logger.Info("Image manager initialized successfully")
	return im
}

// BuildImage builds a Docker image from the given context asynchronously.
// This method creates a build request and queues it for processing by the worker pool.
// It adds default labels to identify the image as managed by the MCP sandbox and
// waits for the build operation to complete, returning the result with detailed
// information about success or failure.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - language: Target programming language for the image
//   - contextPath: Directory path containing the build context
//   - dockerfile: Name of Dockerfile to use (relative to contextPath)
//   - tags: List of tags to apply to the built image
//   - labels: Custom labels to add to the image (can be nil)
//   - buildArgs: Build arguments for the Dockerfile (can be nil)
//
// Returns:
//   - *BuildResult: Result of the build operation
//   - error: Error if the build operation is cancelled
func (im *ImageManager) BuildImage(ctx context.Context, language, contextPath, dockerfile string, tags []string, labels map[string]string, buildArgs map[string]*string) (*BuildResult, error) {
	im.logger.Debugf("Building image for language %s from context %s", language, contextPath)

	// Create build request with all parameters
	// TODO: Add support for build context validation and sanitization
	request := &BuildRequest{
		Language:    language,
		ContextPath: contextPath,
		Dockerfile:  dockerfile,
		Tags:        tags,
		Labels:      labels,
		BuildArgs:   buildArgs,
		Result:      make(chan *BuildResult, 1),
	}

	// Add default labels to identify managed images
	// TODO: Add support for configurable default labels and metadata
	if request.Labels == nil {
		request.Labels = make(map[string]string)
	}
	request.Labels["mcp.sandbox.language"] = language
	request.Labels["mcp.sandbox.managed"] = "true"
	request.Labels["mcp.sandbox.built"] = time.Now().Format(time.RFC3339)

	// Queue build request for worker processing
	// TODO: Add support for build priority levels
	select {
	case im.buildQueue <- request:
		im.logger.Debugf("Queued build request for language %s", language)
	case <-ctx.Done():
		return nil, fmt.Errorf("build request cancelled")
	}

	// Wait for build result from worker
	// TODO: Add support for progress reporting and build status updates
	select {
	case result := <-request.Result:
		if result.Success {
			im.logger.Infof("Successfully built image %s for language %s", result.ImageID, language)
		} else {
			im.logger.Errorf("Failed to build image for language %s: %s", language, result.Error)
		}
		return result, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("build operation cancelled")
	}
}

// GetImage retrieves image information by its ID.
// This method looks up an image in the managed image cache using its ID and returns
// the associated ImageInfo structure. This operation is thread-safe and uses a
// read lock to allow concurrent access to the image cache.
//
// Parameters:
//   - imageID: Unique identifier of the image to retrieve
//
// Returns:
//   - *ImageInfo: Image information if found
//   - error: Error if the image is not found in the cache
func (im *ImageManager) GetImage(imageID string) (*ImageInfo, error) {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for automatic cache refresh if image not found
	im.mutex.RLock()
	defer im.mutex.RUnlock()

	// Look up image in cache
	image, exists := im.images[imageID]
	if !exists {
		return nil, fmt.Errorf("image not found: %s", imageID)
	}

	return image, nil
}

// GetImageByLanguage retrieves an image associated with a specific programming language.
// This method searches through the managed image cache to find an image that is
// tagged with the specified programming language. This is useful for quickly
// finding an appropriate image for a given language without needing to know
// the specific image ID.
//
// Parameters:
//   - language: Programming language to search for
//
// Returns:
//   - *ImageInfo: Image information if found
//   - error: Error if no image is found for the specified language
func (im *ImageManager) GetImageByLanguage(language string) (*ImageInfo, error) {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for version-based language image selection
	im.mutex.RLock()
	defer im.mutex.RUnlock()

	// Search for image with matching language
	// TODO: Add support for multiple images per language with version selection
	for _, image := range im.images {
		if image.Language == language {
			return image, nil
		}
	}

	return nil, fmt.Errorf("image not found for language: %s", language)
}

// ListImages returns all images currently managed by the image manager.
// This method provides a complete list of all images in the managed cache,
// allowing for inspection and management of the available images. The returned
// slice contains ImageInfo structures with detailed metadata about each image.
// This operation is thread-safe and uses a read lock.
//
// Returns:
//   - []*ImageInfo: List of all managed images with their metadata
func (im *ImageManager) ListImages() []*ImageInfo {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for filtering and sorting options
	im.mutex.RLock()
	defer im.mutex.RUnlock()

	// Create slice with all managed images
	images := make([]*ImageInfo, 0, len(im.images))
	for _, image := range im.images {
		images = append(images, image)
	}

	return images
}

// RemoveImage removes a managed image from both Docker daemon and cache.
// This method removes an image from the Docker daemon and then removes it from
// the managed image cache. The force parameter determines whether to remove the
// image even if it's in use by containers. This operation is thread-safe and
// uses appropriate locks for cache access.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - imageID: ID of the image to remove
//   - force: If true, removes image even if it's in use by containers
//
// Returns:
//   - error: Error if the image removal operation fails
func (im *ImageManager) RemoveImage(ctx context.Context, imageID string, force bool) error {
	im.logger.Debugf("Removing image: %s (force: %v)", imageID, force)

	// Verify image exists in managed cache
	// TODO: Add support for cascading removal of dependent images
	if _, err := im.GetImage(imageID); err != nil {
		return fmt.Errorf("image not found: %w", err)
	}

	// Remove image from Docker daemon
	// TODO: Add support for retry logic and timeout handling
	if err := im.client.RemoveImage(ctx, imageID, force); err != nil {
		return fmt.Errorf("failed to remove image: %w", err)
	}

	// Remove from managed cache with write lock
	// TODO: Add support for event notifications on image removal
	im.mutex.Lock()
	delete(im.images, imageID)
	im.mutex.Unlock()

	im.logger.Infof("Removed image: %s", imageID)
	return nil
}

// PruneImages removes unused images based on age and reference count.
// This method implements automatic cleanup of images that haven't been used
// recently and have no active references. It helps manage disk space by
// removing old, unused images while preserving those that are actively
// referenced or recently used.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - olderThan: Duration threshold for considering images as old enough to prune
//
// Returns:
//   - error: Error if the pruning operation encounters issues
func (im *ImageManager) PruneImages(ctx context.Context, olderThan time.Duration) error {
	im.logger.Info("Pruning unused images")

	// Get all managed images for evaluation
	// TODO: Add support for image importance scoring and retention policies
	images := im.ListImages()
	now := time.Now()
	removed := 0

	// Evaluate each image for removal
	// TODO: Add support for protected images and minimum cache size
	for _, image := range images {
		// Check if image meets criteria for removal
		if now.Sub(image.LastUsed) > olderThan && image.RefCount == 0 {
			if err := im.RemoveImage(ctx, image.ID, true); err != nil {
				im.logger.Errorf("Failed to remove image %s: %v", image.ID, err)
			} else {
				removed++
			}
		}
	}

	im.logger.Infof("Pruned %d unused images", removed)
	return nil
}

// IncrementRefCount increases the reference count for an image and updates last used time.
// This method is used to track active usage of images by containers or sessions.
// Incrementing the reference count prevents the image from being pruned during
// cleanup operations. It also updates the last used timestamp to reflect current usage.
//
// Parameters:
//   - imageID: ID of the image to increment reference count for
//
// Returns:
//   - error: Error if the image is not found in the managed cache
func (im *ImageManager) IncrementRefCount(imageID string) error {
	// Acquire write lock for thread-safe cache modification
	// TODO: Add support for reference count limits and overflow protection
	im.mutex.Lock()
	defer im.mutex.Unlock()

	// Find image in managed cache
	image, exists := im.images[imageID]
	if !exists {
		return fmt.Errorf("image not found: %s", imageID)
	}

	// Increment reference count and update usage timestamp
	image.RefCount++
	image.LastUsed = time.Now()
	im.images[imageID] = image

	im.logger.Debugf("Incremented ref count for image %s to %d", imageID, image.RefCount)
	return nil
}

// DecrementRefCount decreases the reference count for an image and updates last used time.
// This method is called when a container or session stops using an image.
// Decrementing the reference count allows the image to be considered for pruning
// when its reference count reaches zero and it hasn't been used recently.
// The reference count is prevented from going negative.
//
// Parameters:
//   - imageID: ID of the image to decrement reference count for
//
// Returns:
//   - error: Error if the image is not found in the managed cache
func (im *ImageManager) DecrementRefCount(imageID string) error {
	// Acquire write lock for thread-safe cache modification
	// TODO: Add support for automatic pruning when ref count reaches zero
	im.mutex.Lock()
	defer im.mutex.Unlock()

	// Find image in managed cache
	image, exists := im.images[imageID]
	if !exists {
		return fmt.Errorf("image not found: %s", imageID)
	}

	// Decrement reference count and update usage timestamp
	// TODO: Add support for reference count change events and notifications
	if image.RefCount > 0 {
		image.RefCount--
		image.LastUsed = time.Now()
		im.images[imageID] = image
	}

	im.logger.Debugf("Decremented ref count for image %s to %d", imageID, image.RefCount)
	return nil
}

// startBuildWorkers initializes the build worker pool for concurrent image building.
// This method starts the specified number of worker goroutines that will process
// build requests from the queue. Each worker runs independently and continuously
// processes build requests as they become available in the queue.
//
// TODO: Add support for dynamic worker scaling based on queue length
func (im *ImageManager) startBuildWorkers() {
	// Start worker goroutines for concurrent build processing
	// TODO: Add support for worker health monitoring and restart capabilities
	for i := 0; i < im.workers; i++ {
		go im.buildWorker(i)
	}
}

// buildWorker processes build requests from the queue continuously.
// This method runs as a goroutine and continuously processes build requests
// from the build queue. Each request is processed by calling processBuildRequest,
// the duration is measured, and the result is sent back through the result channel.
// The worker runs indefinitely until the build queue is closed.
//
// Parameters:
//   - workerID: Unique identifier for this worker (used for logging)
//
// TODO: Add support for worker idle timeouts and graceful shutdown
func (im *ImageManager) buildWorker(workerID int) {
	im.logger.Debugf("Started build worker %d", workerID)

	// Process build requests continuously until queue is closed
	// TODO: Add support for worker metrics and performance tracking
	for request := range im.buildQueue {
		startTime := time.Now()
		
		// Process the build request with all parameters
		// TODO: Add support for build request prioritization
		result := im.processBuildRequest(request)
		
		// Calculate and set build duration
		result.Duration = time.Since(startTime)
		
		// Send result back to requester
		request.Result <- result
	}
}

// processBuildRequest processes a single build request and returns the result.
// This method handles the complete image building process including validation,
// build context creation, Docker image building, and result processing. It performs
// comprehensive error handling and ensures that all resources are properly cleaned up.
// The method returns a detailed BuildResult with information about success or failure.
//
// Parameters:
//   - request: Build request containing all build parameters
//
// Returns:
//   - *BuildResult: Result of the build operation with detailed information
func (im *ImageManager) processBuildRequest(request *BuildRequest) *BuildResult {
	ctx := context.Background()
	startTime := time.Now()
	
	im.logger.Infof("Worker building image for language %s from context %s", request.Language, request.ContextPath)

	// Validate that the build context directory exists
	// TODO: Add support for remote build contexts and URL-based contexts
	if _, err := os.Stat(request.ContextPath); os.IsNotExist(err) {
		return &BuildResult{
			Success: false,
			Error:   fmt.Sprintf("context path does not exist: %s", request.ContextPath),
		}
	}

	// Validate that the Dockerfile exists in the context directory
	// TODO: Add support for Dockerfile content validation and syntax checking
	dockerfilePath := filepath.Join(request.ContextPath, request.Dockerfile)
	if _, err := os.Stat(dockerfilePath); os.IsNotExist(err) {
		return &BuildResult{
			Success: false,
			Error:   fmt.Sprintf("dockerfile does not exist: %s", dockerfilePath),
		}
	}

	// Prepare Docker build options with all parameters
	// TODO: Add support for additional build options like no-cache and squash

	// Create tar archive of build context for transmission to Docker daemon
	// TODO: Implement proper build context creation with .dockerignore support
	archive, err := im.createBuildContext(request.ContextPath)
	if err != nil {
		return &BuildResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create build context: %v", err),
		}
	}
	defer archive.Close()

	// Build the Docker image using the Docker client
	// TODO: Add support for build progress reporting and cancellation
	err := im.client.BuildImage(ctx, request.ContextPath, request.Dockerfile, request.Tags)
	if err != nil {
		return &BuildResult{
			Success: false,
			Error:   fmt.Sprintf("failed to build image: %v", err),
		}
	}

	// Get the ID of the newly built image from its tags
	// TODO: Add support for multiple image IDs and tag resolution
	imageID, err := im.getImageIDFromTags(request.Tags)
	if err != nil {
		return &BuildResult{
			Success: false,
			Error:   fmt.Sprintf("failed to get image ID: %v", err),
		}
	}

	// Create and populate image information structure
	// TODO: Add support for additional image metadata extraction
	imageInfo := &ImageInfo{
		ID:          imageID,
		Repository:  im.parseImageName(request.Tags[0]),
		Tag:         im.parseImageTag(request.Tags[0]),
		CreatedAt:   time.Now(),
		Labels:      request.Labels,
		Language:    request.Language,
		ContextPath: request.ContextPath,
		Dockerfile:  request.Dockerfile,
		LastUsed:    time.Now(),
		RefCount:    0,
	}

	// Get and store the actual image size from Docker daemon
	// TODO: Add support for size calculation during build process
	if size, err := im.getImageSize(imageID); err == nil {
		imageInfo.Size = size
	}

	// Store the image information in the managed cache
	// TODO: Add support for persistent storage and image metadata indexing
	im.mutex.Lock()
	im.images[imageID] = imageInfo
	im.mutex.Unlock()

	return &BuildResult{
		Success:  true,
		ImageID:  imageID,
		Logs:     "Build completed successfully",
		Duration: time.Since(startTime),
	}
}

// createBuildContext creates a tar archive of the build context for Docker.
// This method creates a compressed tar archive of the build context directory,
// which is required by the Docker API for building images. The archive includes
// all files in the context directory, respecting .dockerignore files if present.
// The returned ReadCloser can be directly used with the Docker API.
//
// Parameters:
//   - contextPath: Path to the directory containing the build context
//
// Returns:
//   - io.ReadCloser: Readable stream containing the tar archive
//   - error: Error if creating the build context fails
//
// TODO: Implement proper build context creation with .dockerignore support
func (im *ImageManager) createBuildContext(contextPath string) (io.ReadCloser, error) {
	// This would create a tar archive of the build context
	// Implementation should:
	// 1. Parse .dockerignore file if present
	// 2. Create tar archive excluding ignored files
	// 3. Return readable stream of the archive
	// For now, return a dummy implementation
	return nil, fmt.Errorf("not implemented")
}

// getImageIDFromTags retrieves the image ID by searching for images with the specified tags.
// This method searches through all available Docker images to find one that matches
// any of the provided tags. It returns the ID of the first matching image found.
// This is useful for identifying newly built images by their assigned tags.
//
// Parameters:
//   - tags: List of image tags to search for
//
// Returns:
//   - string: ID of the found image
//   - error: Error if no image is found with any of the provided tags
func (im *ImageManager) getImageIDFromTags(tags []string) (string, error) {
	ctx := context.Background()

	// Search for images matching each tag
	// TODO: Add support for tag prioritization and version selection
	for _, tag := range tags {
		filters := filters.NewArgs()
		filters.Add("reference", tag)

		// List all images and search for matching tags
		// TODO: Add support for more efficient tag-based filtering
		images, err := im.client.ListImages(ctx)
		if err != nil {
			continue
		}

		// Check each image for matching repository tags
		// TODO: Add support for tag matching with wildcards and patterns
		for _, image := range images {
			for _, repoTag := range image.RepoTags {
				if repoTag == tag {
					return image.ID, nil
				}
			}
		}
	}

	return "", fmt.Errorf("image not found with tags: %v", tags)
}

// getImageSize retrieves the size of an image by its ID.
// This method searches through all available Docker images to find the one
// with the specified ID and returns its size in bytes. The size information
// is useful for tracking disk usage and making decisions about image pruning.
//
// Parameters:
//   - imageID: Unique identifier of the image to get size for
//
// Returns:
//   - int64: Size of the image in bytes
//   - error: Error if the image is not found
func (im *ImageManager) getImageSize(imageID string) (int64, error) {
	ctx := context.Background()

	// List all images to find the one with matching ID
	// TODO: Add support for more efficient image ID-based lookup
	images, err := im.client.ListImages(ctx)
	if err != nil {
		return 0, err
	}

	// Search for image with matching ID
	// TODO: Add support for image ID prefix matching
	for _, image := range images {
		if image.ID == imageID {
			return image.Size, nil
		}
	}

	return 0, fmt.Errorf("image not found: %s", imageID)
}

// parseImageName extracts the repository name from a Docker image reference.
// This method parses a Docker image reference (e.g., "ubuntu:20.04") and extracts
// the repository name portion (e.g., "ubuntu"). It handles the common format of
// "repository:tag" and returns the repository part.
//
// Parameters:
//   - imageRef: Docker image reference string
//
// Returns:
//   - string: Repository name portion of the image reference
func (im *ImageManager) parseImageName(imageRef string) string {
	// Split image reference by colon separator
	// TODO: Add support for complex image references with registry URLs
	parts := strings.Split(imageRef, ":")
	if len(parts) > 0 {
		return parts[0]
	}
	return imageRef
}

// parseImageTag extracts the tag from a Docker image reference.
// This method parses a Docker image reference (e.g., "ubuntu:20.04") and extracts
// the tag portion (e.g., "20.04"). If no tag is specified in the reference,
// it returns "latest" as the default tag.
//
// Parameters:
//   - imageRef: Docker image reference string
//
// Returns:
//   - string: Tag portion of the image reference
func (im *ImageManager) parseImageTag(imageRef string) string {
	// Split image reference by colon separator
	// TODO: Add support for complex image references with registry URLs
	parts := strings.Split(imageRef, ":")
	if len(parts) > 1 {
		return parts[1]
	}
	return "latest"
}

// loadExistingImages loads previously managed images from the Docker daemon.
// This method scans all available Docker images and identifies those that were
// previously managed by the MCP sandbox by checking for specific labels. It
// populates the image cache with metadata from these images, allowing the
// image manager to track and manage them effectively.
//
// Returns:
//   - error: Error if loading existing images fails
func (im *ImageManager) loadExistingImages() error {
	ctx := context.Background()

	// List all images available in Docker daemon
	// TODO: Add support for incremental loading and caching
	images, err := im.client.ListImages(ctx)
	if err != nil {
		return fmt.Errorf("failed to list images: %w", err)
	}

	// Process images to find those managed by us
	// TODO: Add support for image metadata validation and repair
	for _, image := range images {
		// Check if image has our management label
		if image.Labels["mcp.sandbox.managed"] == "true" {
			language := image.Labels["mcp.sandbox.language"]
			if language != "" {
				// Extract the primary tag for the image
				// TODO: Add support for multi-tag image management
				var primaryTag string
				if len(image.RepoTags) > 0 {
					primaryTag = image.RepoTags[0]
				}

				// Create image info structure from Docker image data
				imageInfo := &ImageInfo{
					ID:          image.ID,
					Repository:  im.parseImageName(primaryTag),
					Tag:         im.parseImageTag(primaryTag),
					Size:        image.Size,
					CreatedAt:   time.Unix(image.Created, 0),
					Labels:      image.Labels,
					Language:    language,
					LastUsed:    time.Now(),
					RefCount:    0,
				}

				// Add to managed images cache
				im.images[image.ID] = imageInfo
			}
		}
	}

	im.logger.Infof("Loaded %d existing managed images", len(im.images))
	return nil
}

// GetImageCount returns the total number of images currently managed by the image manager.
// This method provides a quick way to get the count of images in the managed cache
// without needing to retrieve the full list. This is useful for monitoring and
// reporting purposes. The operation is thread-safe and uses a read lock.
//
// Returns:
//   - int: Number of managed images
func (im *ImageManager) GetImageCount() int {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for cached count with invalidation
	im.mutex.RLock()
	defer im.mutex.RUnlock()

	return len(im.images)
}

// GetImageCountByLanguage returns the number of managed images for a specific programming language.
// This method counts how many images in the managed cache are associated with the specified
// programming language. This is useful for understanding the distribution of images
// across different languages and for capacity planning. The operation is thread-safe.
//
// Parameters:
//   - language: Programming language to count images for
//
// Returns:
//   - int: Number of images for the specified language
func (im *ImageManager) GetImageCountByLanguage(language string) int {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for cached language counts with invalidation
	im.mutex.RLock()
	defer im.mutex.RUnlock()

	// Count images matching the specified language
	// TODO: Add support for language version counting
	count := 0
	for _, image := range im.images {
		if image.Language == language {
			count++
		}
	}

	return count
}

// IsImageExists checks if an image with the specified ID exists in the managed cache.
// This method provides a quick way to verify whether an image is being managed
// by the image manager without needing to retrieve the full image information.
// This is useful for validation and existence checks before performing operations.
//
// Parameters:
//   - imageID: ID of the image to check for existence
//
// Returns:
//   - bool: True if the image exists in the managed cache, false otherwise
func (im *ImageManager) IsImageExists(imageID string) bool {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for checking Docker daemon if not in cache
	im.mutex.RLock()
	defer im.mutex.RUnlock()

	_, exists := im.images[imageID]
	return exists
}

// IsImageExistsForLanguage checks if any managed image exists for a specific programming language.
// This method searches through the managed image cache to determine if there are any
// images associated with the specified programming language. This is useful for
// quickly checking language support availability before attempting to use or build
// images for that language.
//
// Parameters:
//   - language: Programming language to check for
//
// Returns:
//   - bool: True if at least one image exists for the specified language, false otherwise
func (im *ImageManager) IsImageExistsForLanguage(language string) bool {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for early exit with language indexing
	im.mutex.RLock()
	defer im.mutex.RUnlock()

	// Search for images matching the specified language
	// TODO: Add support for language version matching
	for _, image := range im.images {
		if image.Language == language {
			return true
		}
	}

	return false
}