// Package operations provides language-specific container operations for the MCP sandbox.
// This package implements the LanguageOperations struct, which serves as the primary interface
// for interacting with language environments through Docker containers. It provides methods
// for creating containers, executing commands, running scripts, managing files, and
// monitoring container resources. The operations are designed to be language-agnostic
// while leveraging language-specific configurations from the LanguageRegistry.
package languages

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/mcp"
	"github.com/go-sandbox-mcp/pkg/metrics"
)

// LanguageOperations handles language-specific container operations in the MCP sandbox.
// This struct provides a high-level interface for managing language environments through
// Docker containers, combining functionality from the LanguageRegistry, ContainerManager,
// and ResourceManager. It orchestrates the complete lifecycle of container-based language
// operations, including creation, execution, file management, and resource monitoring.
//
// TODO: Add support for container health checks and automatic recovery mechanisms
type LanguageOperations struct {
	config        *config.SandboxConfig     // Sandbox configuration containing paths and settings
	logger        *logging.Logger           // Logger for recording operation events and errors
	metrics       *metrics.MetricsCollector // Metrics collector for tracking operation statistics
	registry      *LanguageRegistry         // Language registry for accessing language configurations
	containerMgr  *docker.ContainerManager  // Container manager for Docker container operations
	resourceMgr   *docker.ResourceManager   // Resource manager for monitoring and limiting container resources
}

// NewLanguageOperations creates and initializes a new LanguageOperations handler.
// This function sets up a LanguageOperations instance with all required dependencies
// for managing language environments through Docker containers. It initializes the
// operations handler with the necessary configuration, logging, metrics, registry,
// and management components to provide a complete language environment interface.
//
// Parameters:
//   - cfg: Sandbox configuration containing paths and settings
//   - logger: Logger for recording operation events and errors
//   - metrics: Metrics collector for tracking operation statistics
//   - registry: Language registry for accessing language configurations
//   - containerMgr: Container manager for Docker container operations
//   - resourceMgr: Resource manager for monitoring and limiting container resources
//
// Returns:
//   - *LanguageOperations: Initialized language operations handler
func NewLanguageOperations(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	registry *LanguageRegistry,
	containerMgr *docker.ContainerManager,
	resourceMgr *docker.ResourceManager,
) *LanguageOperations {
	// Initialize the language operations handler with all required dependencies
	// TODO: Add support for custom operation configuration options and customization
	lo := &LanguageOperations{
		config:       cfg,
		logger:       logger,
		metrics:      metrics,
		registry:     registry,
		containerMgr: containerMgr,
		resourceMgr:  resourceMgr,
	}

	logger.Info("Language operations initialized successfully")
	return lo
}

// CreateContainer creates a new Docker container for a specific language environment.
// This method orchestrates the complete container creation process, including language
// validation, container preparation, resource limit configuration, and container startup.
// It also handles registration of the container with the language registry for
// tracking and management purposes.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - languageName: Name of the language environment to create a container for
//   - options: Container options including name, environment variables, mounts, and network settings
//
// Returns:
//   - *docker.ContainerInfo: Information about the created container if successful
//   - error: Error if container creation fails at any step
func (lo *LanguageOperations) CreateContainer(ctx context.Context, languageName string, options *ContainerOptions) (*docker.ContainerInfo, error) {
	lo.logger.Debugf("Creating container for language: %s", languageName)

	// Retrieve the language configuration from the registry
	// TODO: Add support for automatic language initialization if not already initialized
	language, err := lo.registry.GetLanguage(languageName)
	if err != nil {
		return nil, fmt.Errorf("failed to get language: %w", err)
	}

	// Validate that the language environment is enabled for use
	// TODO: Add support for dynamic language enabling with resource checks
	if !language.Config.Enabled {
		return nil, fmt.Errorf("language is disabled: %s", languageName)
	}

	// Prepare container options based on language configuration and user preferences
	// TODO: Add support for container option validation and sanitization
	containerOptions, err := lo.prepareContainerOptions(language, options)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare container options: %w", err)
	}

	// Create the Docker container using the container manager
	// TODO: Add support for container creation with custom Docker options
	container, err := lo.containerMgr.CreateContainer(ctx, containerOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	// Register the container with the language registry for tracking and management
	// TODO: Add support for container metadata and custom registration options
	if err := lo.registry.RegisterContainer(languageName, container.ID); err != nil {
		// Clean up container if registration fails to prevent orphaned containers
		lo.containerMgr.RemoveContainer(ctx, container.ID, true)
		return nil, fmt.Errorf("failed to register container: %w", err)
	}

	// Configure resource limits for the container based on language configuration
	// TODO: Add support for dynamic resource limit adjustment based on system load
	if err := lo.setContainerResourceLimits(ctx, container.ID, language); err != nil {
		lo.logger.Warnf("Failed to set resource limits for container %s: %v", container.ID, err)
	}

	// Start the container to make it ready for command execution
	// TODO: Add support for container health checks and startup validation
	if err := lo.containerMgr.StartContainer(ctx, container.ID); err != nil {
		// Clean up container if start fails to prevent orphaned containers
		lo.containerMgr.RemoveContainer(ctx, container.ID, true)
		lo.registry.UnregisterContainer(languageName, container.ID)
		return nil, fmt.Errorf("failed to start container: %w", err)
	}

	lo.logger.Infof("Created container %s for language %s", container.ID, languageName)
	return container, nil
}

// ExecuteCommand executes a command within a specific Docker container.
// This method handles the complete command execution process, including container
// validation, language detection, command preparation, and execution with proper
// timeout handling. It supports input/output streaming for interactive commands
// and returns detailed execution results including exit codes and output.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to execute the command in
//   - command: Base command to execute (e.g., "python", "gcc", "node")
//   - args: Arguments to pass to the command
//   - input: Reader for providing input to the command (can be nil)
//   - output: Writer for capturing command output (can be nil)
//
// Returns:
//   - *docker.ExecutionResult: Execution result including exit code, stdout, and stderr
//   - error: Error if command execution fails at any step
func (lo *LanguageOperations) ExecuteCommand(ctx context.Context, containerID, command string, args []string, input io.Reader, output io.Writer) (*docker.ExecutionResult, error) {
	lo.logger.Debugf("Executing command in container %s: %s", containerID, command)

	// Retrieve container information to validate its existence and status
	// TODO: Add support for container status validation before command execution
	container, err := lo.containerMgr.GetContainer(containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get container: %w", err)
	}

	// Determine the language environment associated with the container
	// TODO: Add support for container language override for multi-language containers
	languageName := lo.getLanguageForContainer(containerID)
	if languageName == "" {
		return nil, fmt.Errorf("language not found for container: %s", containerID)
	}

	// Retrieve the language configuration for command validation and preparation
	// TODO: Add support for dynamic language configuration updates during execution
	language, err := lo.registry.GetLanguage(languageName)
	if err != nil {
		return nil, fmt.Errorf("failed to get language: %w", err)
	}

	// Prepare the command for execution based on language-specific requirements
	// TODO: Add support for command path resolution and environment variable expansion
	preparedCommand, err := lo.prepareCommand(language, command, args)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare command: %w", err)
	}

	// Set command timeout based on language configuration to prevent runaway processes
	// TODO: Add support for dynamic timeout adjustment based on command complexity
	timeout := time.Duration(language.Config.Timeout) * time.Second
	
	// Execute the command within the container with the prepared parameters
	// TODO: Add support for command execution with custom Docker options
	result, err := lo.containerMgr.ExecuteCommand(ctx, containerID, preparedCommand, input, output, timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to execute command: %w", err)
	}

	lo.logger.Debugf("Executed command in container %s: exit code %d", containerID, result.ExitCode)
	return result, nil
}

// RunScript creates and executes a script file within a specific Docker container.
// This method handles the complete script execution process, including script file
// creation, language detection, command preparation, and execution with proper
// timeout handling. It supports passing script content directly, which is then
// written to a temporary file within the container before execution.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to execute the script in
//   - scriptPath: Path where the script file should be created within the container
//   - scriptContent: Content of the script to be executed
//   - args: Arguments to pass to the script
//   - output: Writer for capturing script output (can be nil)
//
// Returns:
//   - *docker.ExecutionResult: Execution result including exit code, stdout, and stderr
//   - error: Error if script creation or execution fails at any step
func (lo *LanguageOperations) RunScript(ctx context.Context, containerID, scriptPath string, scriptContent string, args []string, output io.Writer) (*docker.ExecutionResult, error) {
	lo.logger.Debugf("Running script in container %s: %s", containerID, scriptPath)

	// Retrieve container information to validate its existence and status
	// TODO: Add support for container status validation before script execution
	container, err := lo.containerMgr.GetContainer(containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get container: %w", err)
	}

	// Determine the language environment associated with the container
	// TODO: Add support for container language override for multi-language containers
	languageName := lo.getLanguageForContainer(containerID)
	if languageName == "" {
		return nil, fmt.Errorf("language not found for container: %s", containerID)
	}

	// Retrieve the language configuration for script validation and preparation
	// TODO: Add support for dynamic language configuration updates during execution
	language, err := lo.registry.GetLanguage(languageName)
	if err != nil {
		return nil, fmt.Errorf("failed to get language: %w", err)
	}

	// Create the script file within the container with the provided content
	// TODO: Add support for script content validation and syntax checking
	if err := lo.createScriptFile(ctx, containerID, scriptPath, scriptContent, language); err != nil {
		return nil, fmt.Errorf("failed to create script file: %w", err)
	}

	// Prepare the script command for execution based on language-specific requirements
	// TODO: Add support for script interpreter detection and path resolution
	scriptCommand, err := lo.prepareScriptCommand(language, scriptPath, args)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare script command: %w", err)
	}

	// Set script timeout based on language configuration to prevent runaway processes
	// TODO: Add support for dynamic timeout adjustment based on script complexity
	timeout := time.Duration(language.Config.Timeout) * time.Second
	
	// Execute the script within the container with the prepared parameters
	// TODO: Add support for script execution with custom Docker options
	result, err := lo.containerMgr.ExecuteCommand(ctx, containerID, scriptCommand, nil, output, timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to execute script: %w", err)
	}

	lo.logger.Debugf("Ran script in container %s: exit code %d", containerID, result.ExitCode)
	return result, nil
}

// CopyFile copies a file from the host system to a specific Docker container.
// This method handles the file transfer process, including container validation,
// host file existence checking, and the actual file copy operation. It ensures
// that files can be securely transferred between the host and container for
// development and testing purposes.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to copy the file to
//   - hostPath: Path of the file on the host system to copy from
//   - containerPath: Path where the file should be copied within the container
//
// Returns:
//   - error: Error if the file copy operation fails at any step
func (lo *LanguageOperations) CopyFile(ctx context.Context, containerID, hostPath, containerPath string) error {
	lo.logger.Debugf("Copying file from %s to container %s:%s", hostPath, containerID, containerPath)

	// Retrieve container information to validate its existence and status
	// TODO: Add support for container status validation before file copy
	container, err := lo.containerMgr.GetContainer(containerID)
	if err != nil {
		return fmt.Errorf("failed to get container: %w", err)
	}

	// Verify that the source file exists on the host system
	// TODO: Add support for file permission validation before copy
	if _, err := os.Stat(hostPath); os.IsNotExist(err) {
		return fmt.Errorf("host file does not exist: %s", hostPath)
	}

	// Perform the actual file copy operation from host to container
	// TODO: Add support for progress tracking and large file handling
	if err := lo.containerMgr.CopyToContainer(ctx, containerID, hostPath, containerPath); err != nil {
		return fmt.Errorf("failed to copy file to container: %w", err)
	}

	lo.logger.Debugf("Copied file to container %s:%s", containerID, containerPath)
	return nil
}

// CopyFileFromContainer copies a file from a Docker container to the host system.
// This method handles the file transfer process, including container validation,
// host directory creation, and the actual file copy operation. It ensures that
// files can be securely retrieved from containers for result analysis and
// further processing on the host system.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to copy the file from
//   - containerPath: Path of the file within the container to copy
//   - hostPath: Path where the file should be copied on the host system
//
// Returns:
//   - error: Error if the file copy operation fails at any step
func (lo *LanguageOperations) CopyFileFromContainer(ctx context.Context, containerID, containerPath, hostPath string) error {
	lo.logger.Debugf("Copying file from container %s:%s to %s", containerID, containerPath, hostPath)

	// Retrieve container information to validate its existence and status
	// TODO: Add support for container status validation before file copy
	container, err := lo.containerMgr.GetContainer(containerID)
	if err != nil {
		return fmt.Errorf("failed to get container: %w", err)
	}

	// Create the destination directory on the host system if it doesn't exist
	// TODO: Add support for custom directory permissions and ownership
	hostDir := filepath.Dir(hostPath)
	if err := os.MkdirAll(hostDir, 0755); err != nil {
		return fmt.Errorf("failed to create host directory: %w", err)
	}

	// Perform the actual file copy operation from container to host
	// TODO: Add support for progress tracking and large file handling
	if err := lo.containerMgr.CopyFromContainer(ctx, containerID, containerPath, hostPath); err != nil {
		return fmt.Errorf("failed to copy file from container: %w", err)
	}

	lo.logger.Debugf("Copied file from container %s:%s to %s", containerID, containerPath, hostPath)
	return nil
}

// ListFiles retrieves a list of files and directories within a specific path in a container.
// This method handles the directory listing process, including container validation
// and the actual file listing operation. It provides a simple interface for
// exploring the filesystem within containers to understand the directory structure
// and locate files of interest.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to list files in
//   - dirPath: Path of the directory within the container to list
//
// Returns:
//   - []string: Slice of file and directory names within the specified path
//   - error: Error if the file listing operation fails at any step
func (lo *LanguageOperations) ListFiles(ctx context.Context, containerID, dirPath string) ([]string, error) {
	lo.logger.Debugf("Listing files in container %s:%s", containerID, dirPath)

	// Retrieve container information to validate its existence and status
	// TODO: Add support for container status validation before file listing
	container, err := lo.containerMgr.GetContainer(containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get container: %w", err)
	}

	// Perform the actual file listing operation within the container
	// TODO: Add support for recursive directory listing and file filtering
	files, err := lo.containerMgr.ListFiles(ctx, containerID, dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	lo.logger.Debugf("Listed %d files in container %s:%s", len(files), containerID, dirPath)
	return files, nil
}

// RemoveContainer removes a Docker container from the system.
// This method handles the complete container removal process, including container
// validation, language registry unregistration, and the actual container removal
// operation. It supports both graceful removal and force removal for containers
// that may be in problematic states. The container is also unregistered from
// its associated language to maintain accurate tracking.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to remove
//   - force: Boolean flag indicating whether to force removal even if the container is running
//
// Returns:
//   - error: Error if the container removal operation fails at any step
func (lo *LanguageOperations) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	lo.logger.Debugf("Removing container: %s (force: %v)", containerID, force)

	// Retrieve container information to validate its existence and status
	// TODO: Add support for container status validation before removal
	container, err := lo.containerMgr.GetContainer(containerID)
	if err != nil {
		return fmt.Errorf("failed to get container: %w", err)
	}

	// Determine the language environment associated with the container
	// TODO: Add support for handling containers with multiple language associations
	languageName := lo.getLanguageForContainer(containerID)
	if languageName != "" {
		// Unregister the container from its language registry to maintain accurate tracking
		// TODO: Add support for graceful cleanup of language-specific resources
		if err := lo.registry.UnregisterContainer(languageName, containerID); err != nil {
			lo.logger.Warnf("Failed to unregister container: %v", err)
		}
	}

	// Perform the actual container removal operation
	// TODO: Add support for container cleanup verification and resource reclamation
	if err := lo.containerMgr.RemoveContainer(ctx, containerID, force); err != nil {
		return fmt.Errorf("failed to remove container: %w", err)
	}

	lo.logger.Infof("Removed container: %s", containerID)
	return nil
}

// GetContainerStatus gets the status of a Docker container.
// This method retrieves the current status of a container, which can include states
// such as "running", "stopped", "paused", "exited", or "created". This information
// is useful for monitoring container lifecycle and determining if a container is
// ready for command execution or other operations.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to get status for
//
// Returns:
//   - string: Current status of the container if successful
//   - error: Error if container status retrieval fails at any step
func (lo *LanguageOperations) GetContainerStatus(ctx context.Context, containerID string) (string, error) {
	lo.logger.Debugf("Getting status of container: %s", containerID)

	// Retrieve container information from the container manager
	// TODO: Add support for container status validation and normalization
	container, err := lo.containerMgr.GetContainer(containerID)
	if err != nil {
		return "", fmt.Errorf("failed to get container: %w", err)
	}

	lo.logger.Debugf("Status of container %s: %s", containerID, container.Status)
	return container.Status, nil
}

// GetContainerInfo gets detailed information about a Docker container.
// This method retrieves comprehensive information about a container, including
// its status, configuration, resource usage, and associated language environment.
// The method enhances the basic container information by adding language-specific
// metadata such as the language name and version, providing a complete view
// of the container's configuration and state.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to get information for
//
// Returns:
//   - *docker.ContainerInfo: Detailed container information if successful
//   - error: Error if container information retrieval fails at any step
func (lo *LanguageOperations) GetContainerInfo(ctx context.Context, containerID string) (*docker.ContainerInfo, error) {
	lo.logger.Debugf("Getting info for container: %s", containerID)

	// Retrieve basic container information from the container manager
	// TODO: Add support for container information caching to improve performance
	container, err := lo.containerMgr.GetContainer(containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get container: %w", err)
	}

	// Determine the language environment associated with the container
	// TODO: Add support for containers with multiple language associations
	languageName := lo.getLanguageForContainer(containerID)
	if languageName != "" {
		// Retrieve language configuration to enhance container information
		// TODO: Add support for graceful handling of language configuration errors
		language, err := lo.registry.GetLanguage(languageName)
		if err == nil {
			// Add language-specific metadata to container labels for easy identification
			// TODO: Add support for additional language metadata and configuration details
			container.Labels["mcp.sandbox.language"] = languageName
			container.Labels["mcp.sandbox.language.version"] = language.Config.Version
		}
	}

	lo.logger.Debugf("Got info for container: %s", containerID)
	return container, nil
}

// GetContainerResourceUsage gets resource usage statistics for a Docker container.
// This method retrieves real-time resource usage information for a container,
// including CPU utilization, memory consumption, network I/O, and disk I/O.
// This information is essential for monitoring container performance, identifying
// resource bottlenecks, and enforcing resource limits to ensure fair usage.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to get resource usage for
//
// Returns:
//   - *docker.ResourceUsage: Resource usage statistics if successful
//   - error: Error if resource usage retrieval fails at any step
func (lo *LanguageOperations) GetContainerResourceUsage(ctx context.Context, containerID string) (*docker.ResourceUsage, error) {
	lo.logger.Debugf("Getting resource usage for container: %s", containerID)

	// Retrieve current resource usage statistics from the resource manager
	// TODO: Add support for historical resource usage data and trend analysis
	usage, err := lo.resourceMgr.GetResourceUsage(ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get resource usage: %w", err)
	}

	lo.logger.Debugf("Got resource usage for container: %s", containerID)
	return usage, nil
}

// ContainerOptions represents options for creating a Docker container.
// This struct defines the configurable options that can be specified when
// creating a new container in the MCP sandbox environment. These options
// allow for customization of the container's name, environment, storage,
// network configuration, and cleanup behavior.
//
// Fields:
//   - Name: Name to assign to the container for identification
//   - EnvVars: Map of environment variables to set in the container
//   - Mounts: List of volume mounts to attach to the container
//   - Network: Network configuration for the container
//   - AutoRemove: Whether to automatically remove the container when it exits
type ContainerOptions struct {
	Name       string            // Container name for identification and management
	EnvVars    map[string]string // Environment variables to configure the container runtime
	Mounts     []docker.Mount    // Volume mounts for accessing host files and directories
	Network    string            // Network configuration for container connectivity
	AutoRemove bool              // Automatic cleanup flag for container lifecycle management
}

// prepareContainerOptions prepares container options based on language configuration.
// This helper method transforms the user-provided container options into a complete
// Docker container configuration by combining them with language-specific settings.
// It merges environment variables from both the language configuration and user
// input to ensure the container has the proper runtime environment for the specific
// language environment.
//
// Parameters:
//   - language: Language configuration containing image ID and environment variables
//   - options: User-provided container options for customization
//
// Returns:
//   - *docker.ContainerOptions: Complete container options ready for container creation
//   - error: Error if option preparation fails (currently always returns nil)
func (lo *LanguageOperations) prepareContainerOptions(language *Language, options *ContainerOptions) (*docker.ContainerOptions, error) {
	// Initialize container options with the language-specific Docker image
	// TODO: Add support for custom image tags and version selection
	containerOptions := &docker.ContainerOptions{
		Image:      language.ImageID,      // Use the language-specific Docker image
		Name:       options.Name,          // Apply user-specified container name
		Env:        make(map[string]string), // Initialize environment variable map
		Mounts:     options.Mounts,        // Apply user-specified volume mounts
		Network:    options.Network,       // Apply user-specified network configuration
		AutoRemove: options.AutoRemove,    // Apply user-specified auto-removal setting
	}

	// Apply language-specific environment variables for proper runtime configuration
	// TODO: Add support for environment variable validation and sanitization
	for k, v := range language.Config.Environment {
		containerOptions.Env[k] = v
	}

	// Apply user-specified environment variables, overriding language defaults if needed
	// TODO: Add support for environment variable expansion and value validation
	for k, v := range options.EnvVars {
		containerOptions.Env[k] = v
	}

	return containerOptions, nil
}

// setContainerResourceLimits sets and enforces resource limits for a container.
// This helper method configures resource constraints for a container based on the
// language configuration to ensure fair resource usage and prevent resource abuse.
// It sets up CPU, memory, and process limits, then activates monitoring to track
// resource usage and enforce the configured limits in real-time.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to configure resource limits for
//   - language: Language configuration containing resource limit specifications
//
// Returns:
//   - error: Error if resource limit configuration or enforcement fails at any step
func (lo *LanguageOperations) setContainerResourceLimits(ctx context.Context, containerID string, language *Language) error {
	// Convert language-specific resource limits to Docker-compatible resource limit format
	// TODO: Add support for dynamic resource limit adjustment based on system load
	resourceLimits := &docker.ResourceLimit{
		CPUShares:      language.Config.ResourceLimits.CPUShares,      // CPU weight (relative to other containers)
		Memory:         language.Config.ResourceLimits.Memory,         // Memory limit in bytes
		MemorySwap:     language.Config.ResourceLimits.MemorySwap,     // Memory + swap limit in bytes
		CPUQuota:       language.Config.ResourceLimits.CPUQuota,       // CPU time in microseconds per period
		CPUPeriod:      language.Config.ResourceLimits.CPUPeriod,      // CPU scheduling period in microseconds
		BlkioWeight:    language.Config.ResourceLimits.BlkioWeight,    // Block I/O weight (relative to other containers)
		PIDsLimit:      language.Config.ResourceLimits.PIDsLimit,      // Maximum number of processes
	}

	// Apply the configured resource limits to the container
	// TODO: Add support for resource limit validation and conflict resolution
	if err := lo.resourceMgr.SetResourceLimits(containerID, resourceLimits); err != nil {
		return fmt.Errorf("failed to set resource limits: %w", err)
	}

	// Enforce the resource limits immediately to ensure compliance
	// TODO: Add support for gradual resource limit enforcement to prevent service disruption
	if err := lo.resourceMgr.EnforceResourceLimits(ctx, containerID); err != nil {
		return fmt.Errorf("failed to enforce resource limits: %w", err)
	}

	// Start continuous resource monitoring with 5-second intervals
	// TODO: Add support for configurable monitoring intervals based on resource type
	if err := lo.resourceMgr.StartMonitoring(ctx, containerID, 5*time.Second); err != nil {
		return fmt.Errorf("failed to start resource monitoring: %w", err)
	}

	return nil
}

// prepareCommand prepares and validates a command for execution based on language configuration.
// This helper method ensures that the command is valid for the specified language
// environment by checking against the allowed commands in the language configuration.
// It prevents execution of unauthorized commands and prepares the command with
// the provided arguments for proper execution within the container.
//
// Parameters:
//   - language: Language configuration containing valid commands
//   - command: Base command to validate and prepare for execution
//   - args: Arguments to append to the command
//
// Returns:
//   - []string: Prepared command with arguments ready for execution
//   - error: Error if the command is not valid for the language
func (lo *LanguageOperations) prepareCommand(language *Language, command string, args []string) ([]string, error) {
	// Validate that the command is allowed for this language environment
	// TODO: Add support for command aliases and pattern-based command validation
	validCommand := false
	for _, langCmd := range language.Config.Commands {
		if command == langCmd {
			validCommand = true
			break
		}
	}

	// Return an error if the command is not in the allowed list for security
	// TODO: Add support for dynamic command authorization based on user permissions
	if !validCommand {
		return nil, fmt.Errorf("invalid command for language %s: %s", language.Name, command)
	}

	// Prepare the full command by combining the base command with arguments
	// TODO: Add support for command argument validation and sanitization
	cmd := []string{command}
	cmd = append(cmd, args...)

	return cmd, nil
}

// prepareScriptCommand prepares a script execution command based on language configuration.
// This helper method identifies the appropriate command for running scripts in the
// specified language environment. It looks for commands containing "run" or "execute"
// keywords, which are typically used for script execution. If no specific script
// execution command is found, it defaults to the first available command.
//
// Parameters:
//   - language: Language configuration containing available commands
//   - scriptPath: Path to the script file to be executed
//   - args: Additional arguments to pass to the script
//
// Returns:
//   - []string: Prepared script execution command with arguments
//   - error: Error if script command preparation fails (currently always returns nil)
func (lo *LanguageOperations) prepareScriptCommand(language *Language, scriptPath string, args []string) ([]string, error) {
	// Identify the appropriate command for script execution in this language
	// TODO: Add support for language-specific script execution patterns and configuration
	scriptCmd := ""
	for _, cmd := range language.Config.Commands {
		// Look for commands that are typically used for script execution
		// TODO: Add support for more sophisticated script command detection
		if strings.Contains(cmd, "run") || strings.Contains(cmd, "execute") {
			scriptCmd = cmd
			break
		}
	}

	// Fall back to the first available command if no script-specific command is found
	// TODO: Add support for user-configurable script execution commands
	if scriptCmd == "" {
		scriptCmd = language.Config.Commands[0]
	}

	// Prepare the full command by combining the script command, path, and arguments
	// TODO: Add support for script argument validation and path resolution
	cmd := []string{scriptCmd, scriptPath}
	cmd = append(cmd, args...)

	return cmd, nil
}

// createScriptFile creates a script file within a Docker container.
// This helper method handles the complete process of creating a script file in a
// container by first creating a temporary file on the host system, writing the
// script content to it, copying it to the container, and setting the appropriate
// execution permissions. This approach ensures that scripts can be dynamically
// created and executed within the container environment.
//
// Parameters:
//   - ctx: Context for operation cancellation and timeouts
//   - containerID: ID of the container to create the script file in
//   - scriptPath: Path where the script file should be created within the container
//   - scriptContent: Content of the script to be written to the file
//   - language: Language configuration for naming the temporary file
//
// Returns:
//   - error: Error if script file creation or copying fails at any step
func (lo *LanguageOperations) createScriptFile(ctx context.Context, containerID, scriptPath, scriptContent string, language *Language) error {
	// Create a temporary file on the host system with a language-specific prefix
	// TODO: Add support for custom temporary file directories and permissions
	tempFile, err := os.CreateTemp("", fmt.Sprintf("%s-", language.Name))
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	// Ensure the temporary file is cleaned up after use, even if an error occurs
	// TODO: Add support for temporary file content validation and sanitization
	defer os.Remove(tempFile.Name())

	// Write the script content to the temporary file on the host system
	// TODO: Add support for script content validation and syntax checking
	if _, err := tempFile.WriteString(scriptContent); err != nil {
		return fmt.Errorf("failed to write script content: %w", err)
	}
	tempFile.Close()

	// Copy the script file from the host system to the container
	// TODO: Add support for atomic file operations and conflict resolution
	if err := lo.containerMgr.CopyToContainer(ctx, containerID, tempFile.Name(), scriptPath); err != nil {
		return fmt.Errorf("failed to copy script file to container: %w", err)
	}

	// Set execute permissions on the script file within the container
	// TODO: Add support for custom file permissions and ownership settings
	chmodCmd := []string{"chmod", "+x", scriptPath}
	if _, err := lo.containerMgr.ExecuteCommand(ctx, containerID, chmodCmd, nil, nil, 10*time.Second); err != nil {
		return fmt.Errorf("failed to set script file permissions: %w", err)
	}

	return nil
}

// getLanguageForContainer determines which language environment is associated with a container.
// This helper method searches through all registered languages to find which one
// contains the specified container ID in its container registry. This is essential
// for identifying the language context of a container, which is needed for
// language-specific operations and configuration.
//
// Parameters:
//   - containerID: ID of the container to find the language for
//
// Returns:
//   - string: Name of the language associated with the container, or empty string if not found
func (lo *LanguageOperations) getLanguageForContainer(containerID string) string {
	// Retrieve all registered languages from the language registry
	// TODO: Add support for caching frequently accessed container-language mappings
	languages := lo.registry.GetAllLanguages()

	// Search through each language to find the one that contains the container
	// TODO: Add support for containers with multiple language associations
	for name, language := range languages {
		// Acquire a read lock to safely access the language's container registry
		// TODO: Add support for more efficient container lookup mechanisms
		language.Mutex.RLock()
		if _, exists := language.Containers[containerID]; exists {
			// Release the read lock and return the language name immediately when found
			// TODO: Add support for language context validation and verification
			language.Mutex.RUnlock()
			return name
		}
		// Release the read lock if the container is not found in this language
		language.Mutex.RUnlock()
	}

	// Return an empty string if no language association is found for the container
	// TODO: Add support for default language assignment for unregistered containers
	return ""
}

// GetContainerLanguage gets the language for a container
func (lo *LanguageOperations) GetContainerLanguage(containerID string) (string, error) {
	languageName := lo.getLanguageForContainer(containerID)
	if languageName == "" {
		return "", fmt.Errorf("language not found for container: %s", containerID)
	}

	return languageName, nil
}

// GetLanguageContainers gets all containers for a language
func (lo *LanguageOperations) GetLanguageContainers(languageName string) ([]string, error) {
	return lo.registry.GetLanguageContainers(languageName)
}

// GetLanguageStats gets statistics for a language
func (lo *LanguageOperations) GetLanguageStats(languageName string) (map[string]interface{}, error) {
	return lo.registry.GetLanguageStats(languageName)
}

// GetAllLanguageStats gets statistics for all languages
func (lo *LanguageOperations) GetAllLanguageStats() map[string]map[string]interface{} {
	return lo.registry.GetAllLanguageStats()
}

// IsLanguageEnabled checks if a language is enabled
func (lo *LanguageOperations) IsLanguageEnabled(languageName string) bool {
	return lo.registry.IsLanguageEnabled(languageName)
}

// EnableLanguage enables a language
func (lo *LanguageOperations) EnableLanguage(languageName string) error {
	return lo.registry.EnableLanguage(languageName)
}

// DisableLanguage disables a language
func (lo *LanguageOperations) DisableLanguage(languageName string) error {
	return lo.registry.DisableLanguage(languageName)
}

// ReloadLanguage reloads a language configuration
func (lo *LanguageOperations) ReloadLanguage(languageName string) error {
	return lo.registry.ReloadLanguage(languageName)
}

// ReloadAllLanguages reloads all language configurations
func (lo *LanguageOperations) ReloadAllLanguages() error {
	return lo.registry.ReloadAllLanguages()
}

// DetectLanguage detects the language based on file extension
func (lo *LanguageOperations) DetectLanguage(filename string) (string, error) {
	return lo.registry.DetectLanguage(filename)
}

// GetLanguageCount returns the total number of languages
func (lo *LanguageOperations) GetLanguageCount() int {
	return lo.registry.GetLanguageCount()
}

// GetEnabledLanguageCount returns the number of enabled languages
func (lo *LanguageOperations) GetEnabledLanguageCount() int {
	return lo.registry.GetEnabledLanguageCount()
}

// GetMostUsedLanguages returns the most used languages
func (lo *LanguageOperations) GetMostUsedLanguages(limit int) []string {
	return lo.registry.GetMostUsedLanguages(limit)
}

// GetRecentlyUsedLanguages returns the recently used languages
func (lo *LanguageOperations) GetRecentlyUsedLanguages(limit int) []string {
	return lo.registry.GetRecentlyUsedLanguages(limit)
}

// GetLanguageDescription returns the description of a language
func (lo *LanguageOperations) GetLanguageDescription(languageName string) (string, error) {
	return lo.registry.GetLanguageDescription(languageName)
}

// GetLanguageTags returns the tags of a language
func (lo *LanguageOperations) GetLanguageTags(languageName string) ([]string, error) {
	return lo.registry.GetLanguageTags(languageName)
}

// GetLanguageExamples returns the examples of a language
func (lo *LanguageOperations) GetLanguageExamples(languageName string) ([]Example, error) {
	return lo.registry.GetLanguageExamples(languageName)
}

// GetLanguageFileExtensions returns the file extensions of a language
func (lo *LanguageOperations) GetLanguageFileExtensions(languageName string) ([]string, error) {
	return lo.registry.GetLanguageFileExtensions(languageName)
}

// GetLanguageCommands returns the commands of a language
func (lo *LanguageOperations) GetLanguageCommands(languageName string) ([]string, error) {
	return lo.registry.GetLanguageCommands(languageName)
}

// GetLanguageEnvironment returns the environment variables of a language
func (lo *LanguageOperations) GetLanguageEnvironment(languageName string) (map[string]string, error) {
	return lo.registry.GetLanguageEnvironment(languageName)
}

// GetLanguageResourceLimits returns the resource limits of a language
func (lo *LanguageOperations) GetLanguageResourceLimits(languageName string) (ResourceLimits, error) {
	return lo.registry.GetLanguageResourceLimits(languageName)
}

// GetLanguageTimeout returns the timeout of a language
func (lo *LanguageOperations) GetLanguageTimeout(languageName string) (int, error) {
	return lo.registry.GetLanguageTimeout(languageName)
}