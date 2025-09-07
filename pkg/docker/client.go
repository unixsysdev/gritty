// Package docker provides a comprehensive wrapper around the Docker SDK for container management.
// This package implements the core Docker operations needed for the MCP sandbox environment,
// including container lifecycle management, image building, resource monitoring, and file operations.
// It serves as the foundation for all container-related functionality in the sandbox.
package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/archive"
	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
)

// DockerClient wraps the Docker SDK client with additional functionality and logging.
// This struct provides a higher-level interface to Docker operations with proper error handling,
// logging, and configuration management. It serves as the primary interface for all Docker
// operations in the MCP sandbox environment.
//
// TODO: Implement connection pooling and retry logic for Docker operations
type DockerClient struct {
	cli         *client.Client    // Underlying Docker SDK client
	logger      *logging.Logger   // Logger for Docker operations
	config      *config.DockerConfig // Docker configuration
	networkName string            // Default network name for containers
}

// NewDockerClient creates a new Docker client wrapper with the given configuration.
// This function initializes the Docker SDK client with proper configuration including
// host connection, TLS settings if enabled, and API version negotiation. It also
// tests the connection to ensure the Docker daemon is accessible before returning
// the client instance.
//
// Parameters:
//   - cfg: Docker configuration containing host, TLS settings, and network configuration
//   - logger: Logger instance for recording Docker operations and errors
//
// Returns:
//   - *DockerClient: Initialized Docker client wrapper
//   - error: Error if client creation or connection test fails
//
// TODO: Implement connection pooling and retry logic for Docker operations
func NewDockerClient(cfg *config.DockerConfig, logger *logging.Logger) (*DockerClient, error) {
	// Create Docker client options with host and API version negotiation
	// TODO: Add custom timeout configuration for client operations
	opts := []client.Opt{
		client.WithHost(cfg.Host),
		client.WithAPIVersionNegotiation(),
	}

	// Configure TLS if enabled in configuration
	// TODO: Add validation for TLS certificate files
	if cfg.TLSVerify && cfg.CertPath != "" {
		opts = append(opts,
			client.WithTLSClientConfig(
				filepath.Join(cfg.CertPath, "cert.pem"),
				filepath.Join(cfg.CertPath, "key.pem"),
				filepath.Join(cfg.CertPath, "ca.pem"),
			),
		)
	}

	// Create Docker client with configured options
	// TODO: Add custom HTTP client configuration
	cli, err := client.NewClientWithOpts(opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	// Test connection to Docker daemon with timeout
	// TODO: Make timeout configurable
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = cli.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Docker daemon: %w", err)
	}

	logger.Info("Successfully connected to Docker daemon")

	// Return initialized Docker client wrapper
	return &DockerClient{
		cli:         cli,
		logger:      logger,
		config:      cfg,
		networkName: cfg.NetworkName,
	}, nil
}

// Close closes the Docker client connection and releases resources.
// This method should be called when the Docker client is no longer needed
// to properly clean up resources and connections. It's important for
// preventing resource leaks in long-running applications.
//
// Returns:
//   - error: Error if closing the client connection fails
func (dc *DockerClient) Close() error {
	if dc.cli != nil {
		dc.logger.Debug("Closing Docker client connection")
		return dc.cli.Close()
	}
	return nil
}

// Ping checks if the Docker daemon is running and returns version information.
// This method is useful for health checking and verifying connectivity to
// the Docker daemon. It returns detailed information about the Docker daemon
// including API version, OS, and kernel version.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//
// Returns:
//   - types.Ping: Docker daemon information including API version and OS details
//   - error: Error if pinging the Docker daemon fails
func (dc *DockerClient) Ping(ctx context.Context) (types.Ping, error) {
	dc.logger.Debug("Pinging Docker daemon")
	return dc.cli.Ping(ctx)
}

// Info returns system-wide information about the Docker daemon.
// This method provides detailed information about the Docker system including
// the number of containers, images, storage driver, memory limits, and
// other system-wide configuration details.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//
// Returns:
//   - types.Info: System-wide Docker daemon information
//   - error: Error if retrieving daemon information fails
func (dc *DockerClient) Info(ctx context.Context) (types.Info, error) {
	dc.logger.Debug("Getting Docker daemon info")
	return dc.cli.Info(ctx)
}

// Version returns the Docker daemon version information.
// This method retrieves detailed version information about the Docker daemon
// including API version, Git commit, Go version, OS/Arch, and build time.
// This information is useful for compatibility checking and debugging.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//
// Returns:
//   - types.Version: Docker daemon version information
//   - error: Error if retrieving version information fails
func (dc *DockerClient) Version(ctx context.Context) (types.Version, error) {
	dc.logger.Debug("Getting Docker daemon version")
	return dc.cli.ServerVersion(ctx)
}

// ListContainers lists all containers with optional filtering.
// This method retrieves a list of containers based on the provided options.
// It can list all containers (including stopped ones) or only running containers.
// The returned containers include information about their state, image, names,
// and other metadata.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - all: If true, includes stopped containers; if false, only running containers
//
// Returns:
//   - []types.Container: List of containers with their metadata
//   - error: Error if listing containers fails
func (dc *DockerClient) ListContainers(ctx context.Context, all bool) ([]types.Container, error) {
	dc.logger.Debugf("Listing containers (all: %v)", all)

	// Configure container listing options
	// TODO: Add support for additional filters and limit parameters
	options := types.ContainerListOptions{
		All: all,
	}

	// Retrieve container list from Docker daemon
	containers, err := dc.cli.ContainerList(ctx, options)
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	dc.logger.Debugf("Found %d containers", len(containers))
	return containers, nil
}

// GetContainer retrieves detailed information about a specific container.
// This method returns detailed information about a container including its
// configuration, state, network settings, and other metadata. This is useful
// for checking if a container exists and retrieving its current status.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to retrieve information for
//
// Returns:
//   - types.ContainerJSON: Detailed container information
//   - error: Error if retrieving container information fails
func (dc *DockerClient) GetContainer(ctx context.Context, containerID string) (types.ContainerJSON, error) {
	dc.logger.Debugf("Getting container information for: %s", containerID)

	// Retrieve container information from Docker daemon
	// TODO: Add support for retrieving specific container information subsets
	container, err := dc.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return types.ContainerJSON{}, fmt.Errorf("failed to inspect container %s: %w", containerID, err)
	}

	dc.logger.Debugf("Retrieved container information for: %s", containerID)
	return container, nil
}

// CreateContainer creates a new container with the specified configuration.
// This method creates a Docker container with the provided image, environment,
// resource limits, and other configuration options. It handles the conversion
// of our ContainerConfig structure to the Docker SDK's container configuration.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - config: Container configuration including image, environment, resources, etc.
//
// Returns:
//   - *container.CreateResponse: Response containing the created container ID and warnings
//   - error: Error if container creation fails
func (dc *DockerClient) CreateContainer(ctx context.Context, config *ContainerConfig) (*container.CreateResponse, error) {
	dc.logger.Debugf("Creating container with image: %s", config.Image)

	// Create container configuration with image, environment, and working directory
	// TODO: Add support for health checks, labels, and other container options
	containerConfig := &container.Config{
		Image:      config.Image,
		Env:        dc.formatEnvironment(config.Environment),
		Tty:        false,
		OpenStdin:  false,
		StdinOnce:  false,
		WorkingDir: config.WorkingDir,
	}

	// Create host configuration with resource limits and mounts
	// TODO: Add support for device mappings, port bindings, and other host options
	hostConfig := &container.HostConfig{
		Resources: container.Resources{
			Memory:   config.Resources.MemoryMB * 1024 * 1024, // Convert MB to bytes
			CPUShares: config.Resources.CPUShares,
			PidsLimit: &config.Resources.PidsLimit,
		},
		RestartPolicy: container.RestartPolicy{
			Name: "no",
		},
		Mounts: config.Mounts,
	}

	// Create networking configuration for container
	// TODO: Add support for multiple networks and custom network settings
	networkingConfig := &network.NetworkingConfig{}
	if config.NetworkName != "" {
		networkingConfig.EndpointsConfig = map[string]*network.EndpointSettings{
			config.NetworkName: {},
		}
	}

	// Create container with Docker daemon
	response, err := dc.cli.ContainerCreate(
		ctx,
		containerConfig,
		hostConfig,
		networkingConfig,
		nil,
		config.Name,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	dc.logger.Infof("Created container with ID: %s", response.ID)
	return &response, nil
}

// StartContainer starts a container with the specified ID.
// This method starts a previously created or stopped container. Starting a container
// begins execution of the processes defined in the container's image. The container
// must exist and be in a state that allows starting (not already running or paused).
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to start
//
// Returns:
//   - error: Error if starting the container fails
func (dc *DockerClient) StartContainer(ctx context.Context, containerID string) error {
	dc.logger.Debugf("Starting container: %s", containerID)

	// Start the container with default options
	// TODO: Add support for custom start options and detach keys
	err := dc.cli.ContainerStart(ctx, containerID, container.ContainerStartOptions{})
	if err != nil {
		return fmt.Errorf("failed to start container %s: %w", containerID, err)
	}

	dc.logger.Infof("Started container: %s", containerID)
	return nil
}

// StopContainer stops a container with the specified ID and optional timeout.
// This method stops a running container by sending a SIGTERM signal, followed by
// a SIGKILL signal if the container doesn't stop within the specified timeout.
// If timeout is nil, the Docker daemon's default timeout is used.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to stop
//   - timeout: Maximum time to wait for container to stop gracefully (nil for default)
//
// Returns:
//   - error: Error if stopping the container fails
func (dc *DockerClient) StopContainer(ctx context.Context, containerID string, timeout *time.Duration) error {
	dc.logger.Debugf("Stopping container: %s", containerID)

	// Stop the container with specified timeout
	// TODO: Add support for custom stop signals and force options
	if timeout != nil {
		err := dc.cli.ContainerStop(ctx, containerID, container.StopOptions{Timeout: timeout})
		if err != nil {
			return fmt.Errorf("failed to stop container %s: %w", containerID, err)
		}
	} else {
		err := dc.cli.ContainerStop(ctx, containerID, container.StopOptions{})
		if err != nil {
			return fmt.Errorf("failed to stop container %s: %w", containerID, err)
		}
	}
	if err != nil {
		return fmt.Errorf("failed to stop container %s: %w", containerID, err)
	}

	dc.logger.Infof("Stopped container: %s", containerID)
	return nil
}

// RemoveContainer removes a container with the specified ID and optional force flag.
// This method removes a container from the Docker daemon. If the container is running,
// it must be stopped first unless the force flag is set to true. The force flag
// allows removing a running container without stopping it first.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to remove
//   - force: If true, removes running containers without stopping them first
//
// Returns:
//   - error: Error if removing the container fails
func (dc *DockerClient) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	dc.logger.Debugf("Removing container: %s (force: %v)", containerID, force)

	// Configure container removal options
	// TODO: Add support for removing volumes and linked containers
	options := container.RemoveOptions{
		Force: force,
	}

	// Remove the container from Docker daemon
	err := dc.cli.ContainerRemove(ctx, containerID, options)
	if err != nil {
		return fmt.Errorf("failed to remove container %s: %w", containerID, err)
	}

	dc.logger.Infof("Removed container: %s", containerID)
	return nil
}

// UpdateContainer updates a container's configuration with the specified update configuration.
// This method updates a running container's configuration including resource limits,
// restart policy, and other settings. The updates take effect immediately and
// can be used to adjust resource constraints without restarting the container.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to update
//   - updateConfig: Container update configuration with new settings
//
// Returns:
//   - error: Error if updating the container fails
func (dc *DockerClient) UpdateContainer(ctx context.Context, containerID string, updateConfig container.UpdateConfig) error {
	dc.logger.Debugf("Updating container: %s", containerID)

	// Update the container with the specified configuration
	// TODO: Add support for validation of update configuration
	_, err := dc.cli.ContainerUpdate(ctx, containerID, updateConfig)
	if err != nil {
		return fmt.Errorf("failed to update container %s: %w", containerID, err)
	}

	dc.logger.Infof("Updated container: %s", containerID)
	return nil
}

// ExecCreate creates an exec instance in a container for command execution.
// This method creates a new exec instance that can be used to run commands
// inside a running container. The exec instance captures stdout and stderr
// by default and can be configured with environment variables and working directory.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to create the exec instance in
//   - config: Exec configuration including command, environment, and working directory
//
// Returns:
//   - types.IDResponse: Response containing the exec instance ID
//   - error: Error if creating the exec instance fails
func (dc *DockerClient) ExecCreate(ctx context.Context, containerID string, config *ExecConfig) (types.IDResponse, error) {
	dc.logger.Debugf("Creating exec in container %s: %v", containerID, config.Cmd)

	// Configure exec instance with command and settings
	// TODO: Add support for custom user, privileged mode, and security options
	execConfig := types.ExecConfig{
		Cmd:          config.Cmd,
		AttachStdout: true,
		AttachStderr: true,
		Detach:       false,
		Tty:          false,
		Env:          dc.formatEnvironment(config.Env),
		WorkingDir:    config.WorkingDir,
	}

	// Create exec instance in Docker daemon
	response, err := dc.cli.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return types.IDResponse{}, fmt.Errorf("failed to create exec in container %s: %w", containerID, err)
	}

	dc.logger.Debugf("Created exec instance: %s", response.ID)
	return response, nil
}

// ExecStart starts an exec instance for command execution.
// This method starts a previously created exec instance to execute the command
// within the container. The execution can be configured to run in detached mode
// or with a pseudo-terminal (TTY) for interactive sessions.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - execID: ID of the exec instance to start
//   - config: Exec start configuration including detach and TTY settings
//
// Returns:
//   - error: Error if starting the exec instance fails
func (dc *DockerClient) ExecStart(ctx context.Context, execID string, config *ExecStartConfig) error {
	dc.logger.Debugf("Starting exec instance: %s", execID)

	// Configure exec start options
	// TODO: Add support for console size and custom stdin handling
	execStartConfig := types.ExecStartCheck{
		Detach: config.Detach,
		Tty:    config.Tty,
	}

	// Start the exec instance in Docker daemon
	err := dc.cli.ContainerExecStart(ctx, execID, execStartConfig)
	if err != nil {
		return fmt.Errorf("failed to start exec instance %s: %w", execID, err)
	}

	dc.logger.Infof("Started exec instance: %s", execID)
	return nil
}

// ExecInspect returns information about an exec instance including its status.
// This method retrieves detailed information about an exec instance including
// its running state, exit code, process ID, and other metadata. This is useful
// for checking the status of a running or completed command execution.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - execID: ID of the exec instance to inspect
//
// Returns:
//   - types.ContainerExecInspect: Exec instance inspection data
//   - error: Error if inspecting the exec instance fails
func (dc *DockerClient) ExecInspect(ctx context.Context, execID string) (types.ContainerExecInspect, error) {
	dc.logger.Debugf("Inspecting exec instance: %s", execID)

	// Inspect the exec instance from Docker daemon
	inspect, err := dc.cli.ContainerExecInspect(ctx, execID)
	if err != nil {
		return types.ContainerExecInspect{}, fmt.Errorf("failed to inspect exec instance %s: %w", execID, err)
	}

	return inspect, nil
}

// CopyToContainer copies files or directories from a reader to a container.
// This method copies content from an io.Reader to the specified path inside a container.
// The content can be a single file or a tar archive containing multiple files and directories.
// This is useful for transferring source code, configuration files, or other assets
// into a running container.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to copy files to
//   - destPath: Destination path inside the container
//   - content: Reader containing the file(s) to copy (can be a tar archive)
//
// Returns:
//   - error: Error if copying files to the container fails
func (dc *DockerClient) CopyToContainer(ctx context.Context, containerID, destPath string, content io.Reader) error {
	dc.logger.Debugf("Copying content to container %s at path %s", containerID, destPath)

	// Copy content to container with default options
	// TODO: Add support for permission preservation and overwrite options
	err := dc.cli.CopyToContainer(ctx, containerID, destPath, content, types.CopyToContainerOptions{})
	if err != nil {
		return fmt.Errorf("failed to copy to container %s: %w", containerID, err)
	}

	dc.logger.Infof("Copied content to container %s at path %s", containerID, destPath)
	return nil
}

// CopyFromContainer copies files or directories from a container to a reader.
// This method copies files or directories from a container path to a tar archive
// reader. The returned content can be read as a tar stream containing the requested
// files and directories. This is useful for extracting output files, logs, or
// other assets from a running container.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to copy files from
//   - srcPath: Source path inside the container to copy
//
// Returns:
//   - io.ReadCloser: Reader containing the copied files as a tar archive
//   - types.ContainerPathStat: Statistics about the copied path
//   - error: Error if copying files from the container fails
func (dc *DockerClient) CopyFromContainer(ctx context.Context, containerID, srcPath string) (io.ReadCloser, types.ContainerPathStat, error) {
	dc.logger.Debugf("Copying content from container %s at path %s", containerID, srcPath)

	// Copy content from container to tar stream
	// TODO: Add support for recursive copying and path validation
	content, stat, err := dc.cli.CopyFromContainer(ctx, containerID, srcPath)
	if err != nil {
		return nil, types.ContainerPathStat{}, fmt.Errorf("failed to copy from container %s: %w", containerID, err)
	}

	dc.logger.Infof("Copied content from container %s at path %s", containerID, srcPath)
	return content, stat, nil
}

// BuildImage builds a Docker image from a Dockerfile in the specified context directory.
// This method builds a Docker image using the provided Dockerfile and context directory.
// The build process creates a tar archive of the context directory, sends it to the
// Docker daemon, and streams the build output to stdout. The resulting image can be
// tagged with multiple tags for easier reference.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - contextDir: Directory containing the Dockerfile and build context
//   - dockerfile: Name of the Dockerfile (relative to contextDir)
//   - tags: List of tags to apply to the built image
//
// Returns:
//   - error: Error if building the image fails
func (dc *DockerClient) BuildImage(ctx context.Context, contextDir string, dockerfile string, tags []string) error {
	dc.logger.Debugf("Building image from context %s with dockerfile %s", contextDir, dockerfile)

	// Create a tar archive of the build context for transmission to Docker daemon
	// TODO: Add support for .dockerignore files and build context exclusion
	archive, err := archive.TarWithOptions(contextDir, &archive.TarOptions{})
	if err != nil {
		return fmt.Errorf("failed to create build context archive: %w", err)
	}
	defer archive.Close()

	// Configure image build options
	// TODO: Add support for build args, labels, and other build options
	options := types.ImageBuildOptions{
		Dockerfile: dockerfile,
		Tags:       tags,
		Remove:     true,
	}

	// Build image with Docker daemon
	response, err := dc.cli.ImageBuild(ctx, archive, options)
	if err != nil {
		return fmt.Errorf("failed to build image: %w", err)
	}
	defer response.Body.Close()

	// Read and log the build output to stdout
	// TODO: Add support for capturing build output to a buffer or file
	_, err = io.Copy(os.Stdout, response.Body)
	if err != nil {
		return fmt.Errorf("failed to read build output: %w", err)
	}

	dc.logger.Infof("Successfully built image with tags: %v", tags)
	return nil
}

// RemoveImage removes an image with the specified ID and optional force flag.
// This method removes a Docker image from the daemon. If the force flag is set to true,
// it will remove the image even if it's being used by containers. This operation is
// irreversible and will free up disk space used by the image.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - imageID: ID or name of the image to remove
//   - force: If true, removes the image even if it's in use by containers
//
// Returns:
//   - error: Error if removing the image fails
func (dc *DockerClient) RemoveImage(ctx context.Context, imageID string, force bool) error {
	dc.logger.Debugf("Removing image: %s (force: %v)", imageID, force)

	// Configure image removal options
	// TODO: Add support for pruning untagged parent images and removing with children
	options := types.ImageRemoveOptions{
		Force: force,
	}

	// Remove the image from Docker daemon
	_, err := dc.cli.ImageRemove(ctx, imageID, options)
	if err != nil {
		return fmt.Errorf("failed to remove image %s: %w", imageID, err)
	}

	dc.logger.Infof("Removed image: %s", imageID)
	return nil
}

// ListImages lists all images available in the Docker daemon.
// This method retrieves a list of all images stored in the Docker daemon,
// including intermediate layers and dangling images. Each image summary
// includes information about the image ID, repository, tags, size, and creation date.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//
// Returns:
//   - []types.ImageSummary: List of image summaries with their metadata
//   - error: Error if listing images fails
func (dc *DockerClient) ListImages(ctx context.Context) ([]types.ImageSummary, error) {
	dc.logger.Debug("Listing images")

	// Configure image listing options
	// TODO: Add support for filters and other listing options
	options := types.ImageListOptions{}
	images, err := dc.cli.ImageList(ctx, options)
	if err != nil {
		return nil, fmt.Errorf("failed to list images: %w", err)
	}

	dc.logger.Debugf("Found %d images", len(images))
	return images, nil
}

// CreateNetwork creates a new Docker network with the specified name.
// This method creates a new Docker network using the bridge driver by default.
// The network can be used by containers to communicate with each other. The
// CheckDuplicate option ensures that a network with the same name doesn't already exist.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - name: Name of the network to create
//
// Returns:
//   - error: Error if creating the network fails
func (dc *DockerClient) CreateNetwork(ctx context.Context, name string) error {
	dc.logger.Debugf("Creating network: %s", name)

	// Configure network creation options with bridge driver
	// TODO: Add support for custom drivers, IPAM configuration, and network options
	options := types.NetworkCreate{
		CheckDuplicate: true,
		Driver:         "bridge",
		IPAM: &network.IPAM{
			Config: []network.IPAMConfig{},
		},
	}

	// Create the network in Docker daemon
	_, err := dc.cli.NetworkCreate(ctx, name, options)
	if err != nil {
		return fmt.Errorf("failed to create network %s: %w", name, err)
	}

	dc.logger.Infof("Created network: %s", name)
	return nil
}

// RemoveNetwork removes a network with the specified ID.
// This method removes a Docker network from the daemon. The network must not be
// in use by any containers for the removal to succeed. This operation is
// irreversible and will remove all network configuration.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - networkID: ID or name of the network to remove
//
// Returns:
//   - error: Error if removing the network fails
func (dc *DockerClient) RemoveNetwork(ctx context.Context, networkID string) error {
	dc.logger.Debugf("Removing network: %s", networkID)

	// Remove the network from Docker daemon
	// TODO: Add support for force removal and handling of connected containers
	err := dc.cli.NetworkRemove(ctx, networkID)
	if err != nil {
		return fmt.Errorf("failed to remove network %s: %w", networkID, err)
	}

	dc.logger.Infof("Removed network: %s", networkID)
	return nil
}

// ListNetworks lists all networks available in the Docker daemon.
// This method retrieves a list of all networks managed by the Docker daemon,
// including the default networks and any user-created networks. Each network
// resource includes information about the network ID, name, driver, and configuration.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//
// Returns:
//   - []types.NetworkResource: List of network resources with their metadata
//   - error: Error if listing networks fails
func (dc *DockerClient) ListNetworks(ctx context.Context) ([]types.NetworkResource, error) {
	dc.logger.Debug("Listing networks")

	// Configure network listing options
	// TODO: Add support for filters and other listing options
	options := types.NetworkListOptions{}
	networks, err := dc.cli.NetworkList(ctx, options)
	if err != nil {
		return nil, fmt.Errorf("failed to list networks: %w", err)
	}

	dc.logger.Debugf("Found %d networks", len(networks))
	return networks, nil
}

// GetContainerStats returns container resource usage statistics in JSON format.
// This method retrieves detailed resource usage statistics for a running container,
// including CPU usage, memory usage, network I/O, block I/O, and PIDs usage.
// The statistics are returned in a structured JSON format that can be used for
// monitoring and analysis.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to get statistics for
//   - stream: If true, returns a stream of stats; if false, returns a single stats object
//
// Returns:
//   - types.StatsJSON: Container resource usage statistics in JSON format
//   - error: Error if getting container statistics fails
func (dc *DockerClient) GetContainerStats(ctx context.Context, containerID string, stream bool) (types.StatsJSON, error) {
	dc.logger.Debugf("Getting stats for container: %s", containerID)

	// Get container stats stream from Docker daemon
	// TODO: Add support for streaming stats and custom stat collection intervals
	stats, err := dc.cli.ContainerStats(ctx, containerID, stream)
	if err != nil {
		return types.StatsJSON{}, fmt.Errorf("failed to get stats for container %s: %w", containerID, err)
	}
	defer stats.Body.Close()

	// Decode stats stream to JSON structure
	var statsJSON types.StatsJSON
	err = json.NewDecoder(stats.Body).Decode(&statsJSON)
	if err != nil {
		return types.StatsJSON{}, fmt.Errorf("failed to decode stats for container %s: %w", containerID, err)
	}

	return statsJSON, nil
}

// WaitContainer waits for a container to exit and returns the exit status.
// This method blocks until the specified container stops running and then returns
// the exit code of the container's main process. This is useful for determining
// whether a container completed successfully or with an error.
//
// Parameters:
//   - ctx: Context for the operation, allowing for cancellation
//   - containerID: ID of the container to wait for
//
// Returns:
//   - int64: Exit status code of the container (0 for success, non-zero for errors)
//   - error: Error if waiting for the container fails
func (dc *DockerClient) WaitContainer(ctx context.Context, containerID string) (int64, error) {
	dc.logger.Debugf("Waiting for container: %s", containerID)

	// Wait for container to stop running
	// TODO: Add support for custom wait conditions and timeout handling
	statusCh, errCh := dc.cli.ContainerWait(ctx, containerID, container.WaitConditionNotRunning)

	select {
	case err := <-errCh:
		return -1, fmt.Errorf("error waiting for container %s: %w", containerID, err)
	case status := <-statusCh:
		dc.logger.Infof("Container %s exited with status: %d", containerID, status.StatusCode)
		return status.StatusCode, nil
	}
}

// Helper functions

// formatEnvironment converts environment map to slice of strings in Docker format.
// This helper function converts a map of environment variables to a slice of strings
// in the format "KEY=VALUE" as required by the Docker SDK. This is used when
// creating containers and exec instances to pass environment variables.
//
// Parameters:
//   - env: Map of environment variable names to values
//
// Returns:
//   - []string: Slice of environment variables in "KEY=VALUE" format
func (dc *DockerClient) formatEnvironment(env map[string]string) []string {
	if env == nil {
		return nil
	}

	// Convert map to slice of "KEY=VALUE" strings
	// TODO: Add support for environment variable validation and sanitization
	result := make([]string, 0, len(env))
	for key, value := range env {
		result = append(result, fmt.Sprintf("%s=%s", key, value))
	}

	return result
}

// ContainerConfig represents configuration for creating a container.
// This struct defines all the parameters needed to create a Docker container,
// including the image to use, environment variables, working directory, mounts,
// network configuration, and resource limits. It provides a convenient way
// to pass container configuration parameters throughout the application.
//
// TODO: Add support for health checks, labels, and other container options
type ContainerConfig struct {
	Name        string            `json:"name"`        // Container name for identification
	Image       string            `json:"image"`       // Docker image to use for the container
	Environment map[string]string `json:"environment"` // Environment variables to set in the container
	WorkingDir  string            `json:"workingDir"`  // Working directory inside the container
	Mounts      []mount.Mount     `json:"mounts"`      // Volume mounts for the container
	NetworkName string            `json:"networkName"` // Network to connect the container to
	Resources   ResourceLimits    `json:"resources"`   // Resource limits for the container
}

// ResourceLimits represents resource limits for a container.
// This struct defines the resource constraints that can be applied to a container
// to limit its resource usage. These limits help prevent containers from consuming
// excessive system resources and affecting other processes on the host.
//
// TODO: Add support for additional resource limits like memory swap, CPU quota, and block I/O
type ResourceLimits struct {
	MemoryMB  int64 `json:"memoryMB"`  // Memory limit in megabytes
	CPUShares int64 `json:"cpuShares"` // CPU shares (relative weight vs. other containers)
	PidsLimit int64 `json:"pidsLimit"` // Maximum number of processes allowed in the container
}

// ExecConfig represents configuration for creating an exec instance.
// This struct defines the parameters needed to create an exec instance for running
// commands inside a running container. It includes the command to execute,
// environment variables, and the working directory for command execution.
//
// TODO: Add support for user specification, privileged mode, and security options
type ExecConfig struct {
	Cmd       []string          `json:"cmd"`        // Command and arguments to execute
	Env       map[string]string `json:"env"`        // Environment variables for the command
	WorkingDir string           `json:"workingDir"` // Working directory for command execution
}

// ExecStartConfig represents configuration for starting an exec instance.
// This struct defines the parameters needed to start a previously created exec
// instance. It controls how the command execution behaves, including whether
// it runs in detached mode and whether it uses a pseudo-terminal.
//
// TODO: Add support for console size configuration and stdin handling
type ExecStartConfig struct {
	Detach bool `json:"detach"` // Run in detached mode (don't wait for completion)
	Tty    bool `json:"tty"`    // Allocate a pseudo-terminal for the command
}