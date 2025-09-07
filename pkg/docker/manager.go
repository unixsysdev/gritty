// Package docker provides comprehensive Docker container management functionality for the MCP sandbox.
// This package implements container lifecycle management, execution control, file operations,
// and resource monitoring. It includes network management for container isolation and
// maintains a cache of container metadata for efficient access and management.
package docker

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/mount"
	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
)

// ContainerManager manages Docker container lifecycle and operations with comprehensive features.
// This struct provides a complete interface for managing Docker containers including
// creating, starting, stopping, and removing containers. It handles network configuration,
// resource monitoring, command execution, and file operations. The manager maintains
// a cache of container information for efficient access and tracking.
//
// TODO: Add support for container health checks and auto-recovery policies
type ContainerManager struct {
	client      *DockerClient         // Docker client for API operations
	logger      *logging.Logger       // Logger for container management operations
	config      *config.DockerConfig  // Docker configuration settings
	metrics     *metrics.MetricsCollector // Metrics collector for tracking operations
	containers  map[string]*Container // Cache of managed container information
	mutex       sync.RWMutex          // Mutex for thread-safe container cache access
	networkID   string                // ID of the managed network for containers
}

// Container represents comprehensive metadata about a managed Docker container.
// This struct stores detailed information about a container including its identifiers,
// status, configuration, and resource limits. It serves as the central data structure
// for tracking container metadata throughout the system and provides a complete
// view of the container's configuration and state.
//
// TODO: Add support for health status and performance metrics
type Container struct {
	ID          string            `json:"id"`          // Unique Docker container ID
	Name        string            `json:"name"`        // Container name for identification
	Image       string            `json:"image"`       // Docker image used by the container
	Status      ContainerStatus   `json:"status"`      // Current status of the container
	CreatedAt   time.Time         `json:"createdAt"`   // Container creation timestamp
	StartedAt   time.Time         `json:"startedAt"`   // Container start timestamp
	Labels      map[string]string `json:"labels"`      // Container labels for metadata
	Environment map[string]string `json:"environment"` // Environment variables in the container
	WorkingDir  string            `json:"workingDir"`  // Working directory inside the container
	Mounts      []mount.Mount     `json:"mounts"`      // Volume mounts for the container
	NetworkName string            `json:"networkName"` // Network the container is connected to
	Resources   ResourceLimits    `json:"resources"`   // Resource limits for the container
}

// ContainerStatus represents the lifecycle status of a Docker container.
// This type defines all possible states that a container can be in during its
// lifecycle. These status values correspond to Docker's native container states
// and are used for tracking and managing container lifecycle operations.
//
// TODO: Add support for custom status states and health check statuses
type ContainerStatus string

const (
	ContainerStatusCreated   ContainerStatus = "created"    // Container has been created but not started
	ContainerStatusRunning   ContainerStatus = "running"    // Container is currently running
	ContainerStatusPaused    ContainerStatus = "paused"     // Container is currently paused
	ContainerStatusRestarting ContainerStatus = "restarting" // Container is in the process of restarting
	ContainerStatusExited    ContainerStatus = "exited"     // Container has stopped running
	ContainerStatusDead      ContainerStatus = "dead"       // Container is in a dead state
	ContainerStatusRemoving  ContainerStatus = "removing"   // Container is being removed
)

// NewContainerManager creates a new container manager with the specified configuration.
// This function initializes a ContainerManager with the provided Docker client,
// configuration, logger, and metrics collector. It ensures that the required
// network exists and loads any existing containers that were previously
// managed by the system.
//
// Parameters:
//   - client: Docker client for API operations
//   - cfg: Docker configuration settings
//   - logger: Logger for container management operations
//   - metrics: Metrics collector for tracking operations
//
// Returns:
//   - *ContainerManager: Initialized container manager instance
//   - error: Error if initialization fails
func NewContainerManager(client *DockerClient, cfg *config.DockerConfig, logger *logging.Logger, metrics *metrics.MetricsCollector) (*ContainerManager, error) {
	// Initialize container manager with dependencies
	// TODO: Add validation for configuration parameters and network settings
	cm := &ContainerManager{
		client:     client,
		logger:     logger,
		config:     cfg,
		metrics:    metrics,
		containers: make(map[string]*Container),
		networkID:  cfg.NetworkName,
	}

	// Ensure that the required network exists for container isolation
	// TODO: Add support for multiple networks and custom network configurations
	if err := cm.ensureNetwork(); err != nil {
		return nil, fmt.Errorf("failed to ensure network exists: %w", err)
	}

	// Load existing containers that were previously managed by us
	// TODO: Add support for persistent container metadata storage
	if err := cm.loadExistingContainers(); err != nil {
		logger.Warnf("Failed to load existing containers: %v", err)
	}

	logger.Info("Container manager initialized successfully")
	return cm, nil
}

// CreateContainer creates a new Docker container with the specified configuration.
// This method creates a new container using the provided configuration parameters,
// adds default labels to identify it as managed by the MCP sandbox, and stores
// the container information in the managed cache. The container is created in
// a "created" state and must be explicitly started to begin execution.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - config: Container configuration including image, environment, resources, etc.
//
// Returns:
//   - *Container: Created container information
//   - error: Error if container creation fails
func (cm *ContainerManager) CreateContainer(ctx context.Context, config *ContainerConfig) (*Container, error) {
	cm.logger.Debugf("Creating container with config: %+v", config)

	// Prepare container configuration with network settings
	// TODO: Add support for custom network configurations and port mappings
	containerConfig := &ContainerConfig{
		Name:        config.Name,
		Image:       config.Image,
		Environment: config.Environment,
		WorkingDir:  config.WorkingDir,
		Mounts:      config.Mounts,
		NetworkName: cm.networkID,
		Resources:   config.Resources,
	}

	// Add default labels to identify managed containers
	// TODO: Add support for configurable default labels and metadata
	if containerConfig.Labels == nil {
		containerConfig.Labels = make(map[string]string)
	}
	containerConfig.Labels["mcp.sandbox.managed"] = "true"
	containerConfig.Labels["mcp.sandbox.created"] = time.Now().Format(time.RFC3339)

	// Create container using Docker client
	// TODO: Add support for retry logic and error recovery
	response, err := cm.client.CreateContainer(ctx, containerConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	// Create container information structure for tracking
	// TODO: Add support for additional container metadata extraction
	container := &Container{
		ID:          response.ID,
		Name:        config.Name,
		Image:       config.Image,
		Status:      ContainerStatusCreated,
		CreatedAt:   time.Now(),
		Labels:      containerConfig.Labels,
		Environment: config.Environment,
		WorkingDir:  config.WorkingDir,
		Mounts:      config.Mounts,
		NetworkName: cm.networkName,
		Resources:   config.Resources,
	}

	// Store container information in managed cache
	// TODO: Add support for persistent storage and container metadata indexing
	cm.mutex.Lock()
	cm.containers[response.ID] = container
	cm.mutex.Unlock()

	// Record metrics for container creation
	// TODO: Add support for detailed metrics tracking and reporting
	cm.metrics.IncrementDockerContainersTotal()

	cm.logger.Infof("Created container: %s", response.ID)
	return container, nil
}

// StartContainer starts a previously created container with the specified ID.
// This method starts a container that was previously created but not yet started.
// It verifies that the container exists in the managed cache, starts it using
// the Docker client, and updates the container status to reflect its running state.
// Starting a container begins execution of the processes defined in its image.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to start
//
// Returns:
//   - error: Error if starting the container fails
func (cm *ContainerManager) StartContainer(ctx context.Context, containerID string) error {
	cm.logger.Debugf("Starting container: %s", containerID)

	// Verify that the container exists in managed cache
	// TODO: Add support for automatic container status refresh
	container, err := cm.GetContainer(containerID)
	if err != nil {
		return fmt.Errorf("container not found: %w", err)
	}

	// Start the container using Docker client
	// TODO: Add support for custom start options and timeout handling
	if err := cm.client.StartContainer(ctx, containerID); err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	}

	// Update container status and start timestamp
	// TODO: Add support for event notifications on container start
	cm.mutex.Lock()
	container.Status = ContainerStatusRunning
	container.StartedAt = time.Now()
	cm.containers[containerID] = container
	cm.mutex.Unlock()

	cm.logger.Infof("Started container: %s", containerID)
	return nil
}

// StopContainer stops a running container with the specified ID and optional timeout.
// This method stops a running container by sending it a SIGTERM signal, followed by
// a SIGKILL signal if it doesn't stop within the specified timeout period. It verifies
// that the container exists in the managed cache and updates its status to reflect
// the stopped state.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to stop
//   - timeout: Maximum time to wait for container to stop gracefully (nil for default)
//
// Returns:
//   - error: Error if stopping the container fails
func (cm *ContainerManager) StopContainer(ctx context.Context, containerID string, timeout *time.Duration) error {
	cm.logger.Debugf("Stopping container: %s", containerID)

	// Verify that the container exists in managed cache
	// TODO: Add support for graceful shutdown with process notification
	container, err := cm.GetContainer(containerID)
	if err != nil {
		return fmt.Errorf("container not found: %w", err)
	}

	// Stop the container using Docker client with specified timeout
	// TODO: Add support for custom stop signals and force options
	if err := cm.client.StopContainer(ctx, containerID, timeout); err != nil {
		return fmt.Errorf("failed to stop container: %w", err)
	}

	// Update container status to reflect stopped state
	// TODO: Add support for event notifications on container stop
	cm.mutex.Lock()
	container.Status = ContainerStatusExited
	cm.containers[containerID] = container
	cm.mutex.Unlock()

	cm.logger.Infof("Stopped container: %s", containerID)
	return nil
}

// RemoveContainer removes a container with the specified ID and optional force flag.
// This method removes a container from the Docker daemon and from the managed cache.
// If the force flag is set to true, it will remove the container even if it's running.
// This operation is irreversible and will remove all container data including
// any changes made to the container's filesystem.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to remove
//   - force: If true, removes running containers without stopping them first
//
// Returns:
//   - error: Error if removing the container fails
func (cm *ContainerManager) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	cm.logger.Debugf("Removing container: %s (force: %v)", containerID, force)

	// Verify that the container exists in managed cache
	// TODO: Add support for cascading removal of dependent containers
	if _, err := cm.GetContainer(containerID); err != nil {
		return fmt.Errorf("container not found: %w", err)
	}

	// Remove container from Docker daemon
	// TODO: Add support for retry logic and timeout handling
	if err := cm.client.RemoveContainer(ctx, containerID, force); err != nil {
		return fmt.Errorf("failed to remove container: %w", err)
	}

	// Remove container from managed cache
	// TODO: Add support for event notifications on container removal
	cm.mutex.Lock()
	delete(cm.containers, containerID)
	cm.mutex.Unlock()

	cm.logger.Infof("Removed container: %s", containerID)
	return nil
}

// GetContainer retrieves container information by its ID.
// This method looks up a container in the managed container cache using its ID and
// returns the associated Container structure. This operation is thread-safe and uses
// a read lock to allow concurrent access to the container cache.
//
// Parameters:
//   - containerID: Unique identifier of the container to retrieve
//
// Returns:
//   - *Container: Container information if found
//   - error: Error if the container is not found in the cache
func (cm *ContainerManager) GetContainer(containerID string) (*Container, error) {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for automatic cache refresh if container not found
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	// Look up container in cache
	container, exists := cm.containers[containerID]
	if !exists {
		return nil, fmt.Errorf("container not found: %s", containerID)
	}

	return container, nil
}

// ListContainers returns all containers currently managed by the container manager.
// This method provides a complete list of all containers in the managed cache,
// allowing for inspection and management of the available containers. The returned
// slice contains Container structures with detailed metadata about each container.
// This operation is thread-safe and uses a read lock.
//
// Returns:
//   - []*Container: List of all managed containers with their metadata
func (cm *ContainerManager) ListContainers() []*Container {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for filtering, sorting, and pagination
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	// Create slice with all managed containers
	containers := make([]*Container, 0, len(cm.containers))
	for _, container := range cm.containers {
		containers = append(containers, container)
	}

	return containers
}

// ExecuteCommand executes a command in a running container and returns the output.
// This method creates an exec instance in the specified container, starts it, waits
// for completion, and returns the command's exit code and output streams. This is
// the primary method for running commands inside containers for the MCP sandbox.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to execute the command in
//   - cmd: Command and arguments to execute
//   - env: Environment variables for the command execution (can be nil)
//   - workingDir: Working directory for command execution (can be empty)
//
// Returns:
//   - string: Standard output from the command
//   - string: Standard error from the command
//   - int: Exit code of the command
//   - error: Error if command execution fails
func (cm *ContainerManager) ExecuteCommand(ctx context.Context, containerID string, cmd []string, env map[string]string, workingDir string) (string, string, int, error) {
	cm.logger.Debugf("Executing command in container %s: %v", containerID, cmd)

	// Verify that the container exists in managed cache
	// TODO: Add support for automatic container start if not running
	if _, err := cm.GetContainer(containerID); err != nil {
		return "", "", -1, fmt.Errorf("container not found: %w", err)
	}

	// Create exec instance configuration with command parameters
	// TODO: Add support for user specification and privileged mode
	execConfig := &ExecConfig{
		Cmd:       cmd,
		Env:       env,
		WorkingDir: workingDir,
	}

	// Create exec instance in Docker daemon
	// TODO: Add support for exec instance timeout and resource limits
	execID, err := cm.client.ExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return "", "", -1, fmt.Errorf("failed to create exec instance: %w", err)
	}

	// Configure exec start options for non-interactive execution
	// TODO: Add support for TTY allocation and interactive sessions
	execStartConfig := &ExecStartConfig{
		Detach: false,
		Tty:    false,
	}

	// Start the exec instance for command execution
	// TODO: Add support for output streaming and progress reporting
	if err := cm.client.ExecStart(ctx, execID.ID, execStartConfig); err != nil {
		return "", "", -1, fmt.Errorf("failed to start exec instance: %w", err)
	}

	// Wait for exec instance to complete and get inspection data
	// TODO: Add support for execution timeout and cancellation
	inspect, err := cm.client.ExecInspect(ctx, execID.ID)
	if err != nil {
		return "", "", -1, fmt.Errorf("failed to inspect exec instance: %w", err)
	}

	// Get command output streams (placeholder implementation)
	// TODO: Implement proper stream handling for stdout and stderr capture
	stdout := ""
	stderr := ""

	// Check command exit code and return appropriate error if non-zero
	// TODO: Add support for detailed error reporting and diagnostics
	if inspect.ExitCode != 0 {
		return stdout, stderr, int(inspect.ExitCode), fmt.Errorf("command exited with code %d", inspect.ExitCode)
	}

	cm.logger.Infof("Command executed successfully in container %s", containerID)
	return stdout, stderr, int(inspect.ExitCode), nil
}

// CopyFilesToContainer copies files or directories from a reader to a container.
// This method copies content from an io.Reader to the specified path inside a container.
// The content can be a single file or a tar archive containing multiple files and directories.
// This is useful for transferring source code, configuration files, or other assets
// into a running container for execution or processing.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to copy files to
//   - destPath: Destination path inside the container
//   - content: Reader containing the file(s) to copy (can be a tar archive)
//
// Returns:
//   - error: Error if copying files to the container fails
func (cm *ContainerManager) CopyFilesToContainer(ctx context.Context, containerID, destPath string, content io.Reader) error {
	cm.logger.Debugf("Copying files to container %s at path %s", containerID, destPath)

	// Verify that the container exists in managed cache
	// TODO: Add support for automatic container start if not running
	if _, err := cm.GetContainer(containerID); err != nil {
		return fmt.Errorf("container not found: %w", err)
	}

	// Copy content to container using Docker client
	// TODO: Add support for permission preservation and overwrite options
	if err := cm.client.CopyToContainer(ctx, containerID, destPath, content); err != nil {
		return fmt.Errorf("failed to copy files to container: %w", err)
	}

	cm.logger.Infof("Copied files to container %s at path %s", containerID, destPath)
	return nil
}

// CopyFilesFromContainer copies files or directories from a container to a reader.
// This method copies files or directories from a container path to a tar archive
// reader. The returned content can be read as a tar stream containing the requested
// files and directories. This is useful for extracting output files, logs, or
// other assets from a running container after processing has completed.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to copy files from
//   - srcPath: Source path inside the container to copy
//
// Returns:
//   - io.ReadCloser: Reader containing the copied files as a tar archive
//   - error: Error if copying files from the container fails
func (cm *ContainerManager) CopyFilesFromContainer(ctx context.Context, containerID, srcPath string) (io.ReadCloser, error) {
	cm.logger.Debugf("Copying files from container %s at path %s", containerID, srcPath)

	// Verify that the container exists in managed cache
	// TODO: Add support for automatic container start if not running
	if _, err := cm.GetContainer(containerID); err != nil {
		return nil, fmt.Errorf("container not found: %w", err)
	}

	// Copy content from container to tar stream
	// TODO: Add support for recursive copying and path validation
	content, _, err := cm.client.CopyFromContainer(ctx, containerID, srcPath)
	if err != nil {
		return nil, fmt.Errorf("failed to copy files from container: %w", err)
	}

	cm.logger.Infof("Copied files from container %s at path %s", containerID, srcPath)
	return content, nil
}

// GetContainerStats returns resource usage statistics for a container in JSON format.
// This method retrieves detailed resource usage statistics for a container,
// including CPU usage, memory usage, network I/O, block I/O, and PIDs usage.
// The statistics are returned in a structured JSON format that can be used for
// monitoring, analysis, and resource management decisions.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to get statistics for
//
// Returns:
//   - types.StatsJSON: Container resource usage statistics in JSON format
//   - error: Error if getting container statistics fails
func (cm *ContainerManager) GetContainerStats(ctx context.Context, containerID string) (types.StatsJSON, error) {
	cm.logger.Debugf("Getting stats for container: %s", containerID)

	// Verify that the container exists in managed cache
	// TODO: Add support for automatic container status refresh
	if _, err := cm.GetContainer(containerID); err != nil {
		return types.StatsJSON{}, fmt.Errorf("container not found: %w", err)
	}

	// Get container statistics from Docker daemon
	// TODO: Add support for streaming stats and custom collection intervals
	stats, err := cm.client.GetContainerStats(ctx, containerID)
	if err != nil {
		return types.StatsJSON{}, fmt.Errorf("failed to get container stats: %w", err)
	}

	cm.logger.Debugf("Retrieved stats for container: %s", containerID)
	return stats, nil
}

// Cleanup removes all containers currently managed by the container manager.
// This method performs a complete cleanup by removing all containers from the
// Docker daemon and clearing the managed cache. The force flag is set to true
// to ensure that even running containers are removed. This is typically used
// during system shutdown or when a complete reset is required.
//
// Parameters:
//   - ctx: Context for operation cancellation
//
// Returns:
//   - error: Error if the cleanup operation encounters issues
func (cm *ContainerManager) Cleanup(ctx context.Context) error {
	cm.logger.Info("Cleaning up all managed containers")

	// Get all managed containers for removal
	// TODO: Add support for selective cleanup based on labels or status
	containers := cm.ListContainers()

	// Remove each container with force flag to ensure cleanup
	// TODO: Add support for graceful shutdown with process notification
	for _, container := range containers {
		if err := cm.RemoveContainer(ctx, container.ID, true); err != nil {
			cm.logger.Errorf("Failed to remove container %s: %v", container.ID, err)
		}
	}

	cm.logger.Info("Cleanup completed")
	return nil
}

// ensureNetwork ensures that the required network exists for container isolation.
// This method checks if the configured network exists in the Docker daemon and
// creates it if it doesn't exist. The network is used to provide isolation
// for sandbox containers and allows them to communicate with each other while
// being separated from other networks on the host system.
//
// Returns:
//   - error: Error if network verification or creation fails
func (cm *ContainerManager) ensureNetwork() error {
	ctx := context.Background()

	// List all existing networks to check for our network
	// TODO: Add support for network configuration validation
	networks, err := cm.client.ListNetworks(ctx)
	if err != nil {
		return fmt.Errorf("failed to list networks: %w", err)
	}

	// Check if our required network already exists
	// TODO: Add support for network configuration verification
	for _, network := range networks {
		if network.Name == cm.networkName {
			cm.networkID = network.ID
			cm.logger.Debugf("Found existing network: %s", cm.networkName)
			return nil
		}
	}

	// Create the network if it doesn't exist
	// TODO: Add support for custom network configuration options
	if err := cm.client.CreateNetwork(ctx, cm.networkName); err != nil {
		return fmt.Errorf("failed to create network: %w", err)
	}

	cm.logger.Infof("Created new network: %s", cm.networkName)
	return nil
}

// loadExistingContainers loads previously managed containers from the Docker daemon.
// This method scans all available Docker containers and identifies those that were
// previously managed by the MCP sandbox by checking for specific labels. It
// populates the container cache with metadata from these containers, allowing the
// container manager to track and manage them effectively.
//
// Returns:
//   - error: Error if loading existing containers fails
func (cm *ContainerManager) loadExistingContainers() error {
	ctx := context.Background()

	// Create filter to find containers with our management label
	// TODO: Add support for additional filtering criteria
	filter := filters.NewArgs()
	filter.Add("label", "mcp.sandbox.managed=true")

	// List all containers including stopped ones
	// TODO: Add support for incremental loading and caching
	containers, err := cm.client.ListContainers(ctx, true)
	if err != nil {
		return fmt.Errorf("failed to list containers: %w", err)
	}

	// Process containers to find those managed by us
	// TODO: Add support for container metadata validation and repair
	for _, container := range containers {
		if container.Labels["mcp.sandbox.managed"] == "true" {
			// Create container info structure from Docker container data
			// TODO: Add support for additional container metadata extraction
			cm.containers[container.ID] = &Container{
				ID:         container.ID,
				Name:       strings.TrimPrefix(container.Names[0], "/"),
				Image:      container.Image,
				Status:     cm.parseContainerStatus(container.Status),
				CreatedAt:  container.Created,
				Labels:     container.Labels,
			}
		}
	}

	cm.logger.Infof("Loaded %d existing managed containers", len(cm.containers))
	return nil
}

// parseContainerStatus converts Docker's status string to our ContainerStatus type.
// This method parses the status string returned by the Docker API and converts it
// to our internal ContainerStatus enumeration. This provides a standardized way
// to handle container status values throughout the application.
//
// Parameters:
//   - status: Status string from Docker API (e.g., "Up 2 hours", "Exited (0)")
//
// Returns:
//   - ContainerStatus: Corresponding internal status type
func (cm *ContainerManager) parseContainerStatus(status string) ContainerStatus {
	switch {
	case strings.Contains(status, "Created"):
		return ContainerStatusCreated
	case strings.Contains(status, "Running"):
		return ContainerStatusRunning
	case strings.Contains(status, "Paused"):
		return ContainerStatusPaused
	case strings.Contains(status, "Restarting"):
		return ContainerStatusRestarting
	case strings.Contains(status, "Exited"):
		return ContainerStatusExited
	case strings.Contains(status, "Dead"):
		return ContainerStatusDead
	case strings.Contains(status, "Removing"):
		return ContainerStatusRemoving
	default:
		return ContainerStatusCreated
	}
}

// UpdateContainerStatus refreshes the status of a container from the Docker daemon.
// This method queries the Docker daemon for the current status of a container and
// updates the cached status in the container manager. This is useful for keeping
// the container cache synchronized with the actual state of containers in the
// Docker daemon, especially when external processes might modify containers.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to update status for
//
// Returns:
//   - error: Error if updating container status fails
func (cm *ContainerManager) UpdateContainerStatus(ctx context.Context, containerID string) error {
	// Acquire write lock for thread-safe cache modification
	// TODO: Add support for automatic status refresh on access
	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	// Find container in managed cache
	container, exists := cm.containers[containerID]
	if !exists {
		return fmt.Errorf("container not found: %s", containerID)
	}

	// Get current container information from Docker daemon
	// TODO: Add support for more efficient container status queries
	dockerContainers, err := cm.client.ListContainers(ctx, false)
	if err != nil {
		return fmt.Errorf("failed to list containers: %w", err)
	}

	// Find our container in the running containers list
	// TODO: Add support for stopped container status queries
	for _, dockerContainer := range dockerContainers {
		if dockerContainer.ID == containerID {
			container.Status = cm.parseContainerStatus(dockerContainer.Status)
			cm.containers[containerID] = container
			return nil
		}
	}

	// Container not found in running containers, assume it's stopped
	// TODO: Add support for explicit container state verification
	container.Status = ContainerStatusExited
	cm.containers[containerID] = container
	return nil
}

// GetActiveContainerCount returns the number of currently running containers.
// This method counts how many containers in the managed cache are in a "running"
// state. This is useful for monitoring system resource usage, capacity planning,
// and understanding the current workload of the sandbox environment.
//
// Returns:
//   - int: Number of running containers
func (cm *ContainerManager) GetActiveContainerCount() int {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for cached active count with invalidation
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	// Count containers with running status
	// TODO: Add support for additional active states like "paused"
	count := 0
	for _, container := range cm.containers {
		if container.Status == ContainerStatusRunning {
			count++
		}
	}

	return count
}

// GetContainerCount returns the total number of containers currently managed by the container manager.
// This method provides a quick way to get the count of containers in the managed cache
// without needing to retrieve the full list. This is useful for monitoring and
// reporting purposes. The operation is thread-safe and uses a read lock.
//
// Returns:
//   - int: Number of managed containers
func (cm *ContainerManager) GetContainerCount() int {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for cached count with invalidation
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	return len(cm.containers)
}

// IsContainerExists checks if a container with the specified ID exists in the managed cache.
// This method provides a quick way to verify whether a container is being managed
// by the container manager without needing to retrieve the full container information.
// This is useful for validation and existence checks before performing operations.
//
// Parameters:
//   - containerID: ID of the container to check for existence
//
// Returns:
//   - bool: True if the container exists in the managed cache, false otherwise
func (cm *ContainerManager) IsContainerExists(containerID string) bool {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for checking Docker daemon if not in cache
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	_, exists := cm.containers[containerID]
	return exists
}

// GetContainerByName retrieves a container by its name.
// This method searches through the managed container cache to find a container
// with the specified name. This is useful for finding containers when only
// the human-readable name is known, rather than the container ID.
//
// Parameters:
//   - name: Name of the container to retrieve
//
// Returns:
//   - *Container: Container information if found
//   - error: Error if no container is found with the specified name
func (cm *ContainerManager) GetContainerByName(name string) (*Container, error) {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for name indexing for faster lookups
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	// Search for container with matching name
	// TODO: Add support for name prefix matching and wildcards
	for _, container := range cm.containers {
		if container.Name == name {
			return container, nil
		}
	}

	return nil, fmt.Errorf("container not found with name: %s", name)
}