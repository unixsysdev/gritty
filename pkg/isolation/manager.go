// Package isolation provides functionality for managing container isolation and security.
// It handles network, filesystem, process, resource, and security isolation for Docker containers.
package isolation

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
	"github.com/go-sandbox-mcp/pkg/sessions"
)

// IsolationManager manages container isolation and security settings.
// It provides functionality for configuring and managing network, filesystem, process, resource, and security isolation.
type IsolationManager struct {
	config        *config.SandboxConfig      // Configuration for sandbox behavior
	logger        *logging.Logger            // Logger for isolation operations
	metrics       *metrics.MetricsCollector  // Metrics collector for isolation operation statistics
	sessionMgr    *sessions.SessionManager   // Manager for sandbox sessions
	dockerMgr     *docker.Manager           // Manager for Docker operations
	stateMgr      *sessions.StateManager     // Manager for session state
	networkPools  map[string]*IPPool        // Network IP pools for container networking
	mutex         sync.RWMutex              // Mutex for thread-safe access to isolation operations
}

// ContainerIsolationConfig represents the complete isolation configuration for a container.
// It includes all aspects of isolation: network, filesystem, process, resource, and security.
type ContainerIsolationConfig struct {
	NetworkIsolation    NetworkIsolationConfig    `json:"networkIsolation"`    // Network isolation settings
	FilesystemIsolation FilesystemIsolationConfig `json:"filesystemIsolation"` // Filesystem isolation settings
	ProcessIsolation   ProcessIsolationConfig   `json:"processIsolation"`   // Process isolation settings
	ResourceIsolation  ResourceIsolationConfig  `json:"resourceIsolation"`  // Resource isolation settings
	SecurityIsolation  SecurityIsolationConfig  `json:"securityIsolation"`  // Security isolation settings
}

// NetworkIsolationConfig represents the network isolation configuration for a container.
// It controls how the container interacts with the network and external services.
type NetworkIsolationConfig struct {
	Enabled       bool     `json:"enabled"`       // Whether network isolation is enabled
	NetworkMode   string   `json:"networkMode"`   // Network mode (bridge, host, isolated, etc.)
	IPAddress     string   `json:"ipAddress"`     // IP address for the container
	Subnet        string   `json:"subnet"`        // Subnet for the container network
	Gateway       string   `json:"gateway"`       // Gateway for the container network
	DNS           string   `json:"dns"`           // DNS server for the container
	AllowedHosts  []string `json:"allowedHosts"`  // List of allowed hostnames
	AllowedPorts  []int    `json:"allowedPorts"`  // List of allowed ports
	BlockedHosts  []string `json:"blockedHosts"`  // List of blocked hostnames
	BlockedPorts  []int    `json:"blockedPorts"`  // List of blocked ports
	ProxyEnabled  bool     `json:"proxyEnabled"`  // Whether proxy is enabled
	ProxyAddress  string   `json:"proxyAddress"`  // Proxy server address
	TLSCert       string   `json:"tlsCert"`       // TLS certificate for secure connections
	TLSKey        string   `json:"tlsKey"`        // TLS key for secure connections
}

// FilesystemIsolationConfig represents the filesystem isolation configuration for a container.
// It controls how the container interacts with the filesystem and what files it can access.
type FilesystemIsolationConfig struct {
	Enabled         bool        `json:"enabled"`         // Whether filesystem isolation is enabled
	ReadOnlyPaths   []string    `json:"readOnlyPaths"`   // List of read-only paths
	ReadWritePaths  []string    `json:"readWritePaths"`  // List of read-write paths
	TmpfsPaths      []string    `json:"tmpfsPaths"`      // List of tmpfs mount paths
	MountPoints     []MountPoint `json:"mountPoints"`     // List of mount points
	CapDrop         []string    `json:"capDrop"`         // List of capabilities to drop
	CapAdd          []string    `json:"capAdd"`          // List of capabilities to add
	NoNewPrivileges bool        `json:"noNewPrivileges"` // Whether to disable new privileges
	User            string      `json:"user"`            // User to run as
	Group           string      `json:"group"`           // Group to run as
	MaskedPaths     []string    `json:"maskedPaths"`     // List of masked paths
	ReadOnlyPathsFS []string    `json:"readOnlyPathsFS"` // List of read-only filesystem paths
}

// ProcessIsolationConfig represents the process isolation configuration for a container.
// It controls how processes are isolated and secured within the container.
type ProcessIsolationConfig struct {
	Enabled    bool              `json:"enabled"`    // Whether process isolation is enabled
	PidLimit   int               `json:"pidLimit"`   // Process ID limit
	NoSuid     bool              `json:"noSuid"`     // Whether to disable SUID
	NoDev      bool              `json:"noDev"`      // Whether to disable device access
	ProcFs     bool              `json:"procFs"`     // Whether to mount proc filesystem
	Sysctl     map[string]string `json:"sysctl"`     // Sysctl parameters
	Seccomp    string            `json:"seccomp"`    // Seccomp profile
	Apparmor   string            `json:"apparmor"`   // AppArmor profile
}

// ResourceIsolationConfig represents the resource isolation configuration for a container.
// It controls how system resources are allocated and limited for the container.
type ResourceIsolationConfig struct {
	Enabled           bool           `json:"enabled"`           // Whether resource isolation is enabled
	CPUShares         int            `json:"cpuShares"`         // CPU shares (relative weight)
	CPUPeriod         int            `json:"cpuPeriod"`         // CPU period in microseconds
	CPUQuota          int            `json:"cpuQuota"`          // CPU quota in microseconds
	CPUSet            string         `json:"cpuSet"`            // CPU set (CPU cores)
	MemoryLimit       int64          `json:"memoryLimit"`       // Memory limit in bytes
	MemorySwap        int64          `json:"memorySwap"`        // Memory swap limit in bytes
	MemorySwappiness  int            `json:"memorySwappiness"`  // Memory swappiness (0-100)
	KernelMemory      int64          `json:"kernelMemory"`      // Kernel memory limit in bytes
	BlkioWeight       uint16         `json:"blkioWeight"`       // Block I/O weight
	Devices           []DeviceAccess `json:"devices"`           // Device access configuration
}

// SecurityIsolationConfig represents the security isolation configuration for a container.
// It controls security features and access controls for the container.
type SecurityIsolationConfig struct {
	Enabled        bool     `json:"enabled"`        // Whether security isolation is enabled
	SelinuxContext string   `json:"selinuxContext"` // SELinux context
	ApparmorProfile string   `json:"apparmorProfile"` // AppArmor profile
	SeccompProfile string   `json:"seccompProfile"` // Seccomp profile
	NoPrivileges   bool     `json:"noPrivileges"`   // Whether to disable all privileges
	ReadonlyRootfs bool     `json:"readonlyRootfs"` // Whether root filesystem is read-only
	MaskedPaths    []string `json:"maskedPaths"`    // List of masked paths
	ReadonlyPaths  []string `json:"readonlyPaths"`  // List of read-only paths
	EnvBlacklist   []string `json:"envBlacklist"`   // List of blacklisted environment variables
	EnvWhitelist   []string `json:"envWhitelist"`   // List of whitelisted environment variables
}

// MountPoint represents a filesystem mount point configuration.
// It defines how a volume is mounted into a container.
type MountPoint struct {
	Source      string `json:"source"`      // Source path on the host
	Destination string `json:"destination"` // Destination path in the container
	Options     string `json:"options"`     // Mount options
	ReadOnly    bool   `json:"readOnly"`    // Whether the mount is read-only
}

// DeviceAccess represents device access configuration for a container.
// It defines which devices can be accessed from within the container.
type DeviceAccess struct {
	PathOnHost        string `json:"pathOnHost"`        // Path to the device on the host
	PathInContainer   string `json:"pathInContainer"`   // Path to the device in the container
	Permissions       string `json:"permissions"`       // Device permissions (r, w, m)
}

// IPPool represents a pool of IP addresses for container networking.
// It manages the allocation and deallocation of IP addresses within a subnet.
type IPPool struct {
	Subnet    *net.IPNet        // Subnet for the IP pool
	Gateway   net.IP           // Gateway IP address
	Allocated map[string]bool  // Map of allocated IP addresses
	mutex     sync.Mutex       // Mutex for thread-safe access to the pool
}

// IsolationRequest represents a request to configure isolation for a container.
// It contains the session ID and the isolation configuration to apply.
type IsolationRequest struct {
	SessionID    string                   `json:"sessionId"`    // ID of the session to configure isolation for
	Config       ContainerIsolationConfig `json:"config"`       // Isolation configuration to apply
	Metadata     map[string]string        `json:"metadata"`     // Additional metadata for the request
}

// IsolationResponse represents the response to an isolation configuration request.
// It contains the results of the isolation configuration operation.
type IsolationResponse struct {
	Success  bool                         `json:"success"`      // Whether the operation was successful
	SessionID string                       `json:"sessionId"`   // ID of the session that was configured
	Config   ContainerIsolationConfig     `json:"config"`      // The applied isolation configuration
	Error    string                       `json:"error,omitempty"` // Error message if the operation failed
	Metadata map[string]string            `json:"metadata,omitempty"` // Additional metadata about the operation
}

// NewIsolationManager creates a new isolation manager with the provided dependencies.
// It initializes the manager for isolation operations and sets up network IP pools.
//
// Parameters:
//   - cfg: Configuration for sandbox behavior
//   - logger: Logger for isolation operations
//   - metrics: Metrics collector for isolation operation statistics
//   - sessionMgr: Manager for sandbox sessions
//   - dockerMgr: Manager for Docker operations
//   - stateMgr: Manager for session state
//
// Returns:
//   - *IsolationManager: A new isolation manager instance
func NewIsolationManager(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	dockerMgr *docker.Manager,
	stateMgr *sessions.StateManager,
) *IsolationManager {
	// Create a new isolation manager instance
	im := &IsolationManager{
		config:       cfg,
		logger:       logger,
		metrics:      metrics,
		sessionMgr:   sessionMgr,
		dockerMgr:    dockerMgr,
		stateMgr:     stateMgr,
		networkPools: make(map[string]*IPPool),
	}

	// Initialize the network IP pools
	if err := im.initializeNetworkPools(); err != nil {
		logger.Errorf("Failed to initialize network pools: %v", err)
	}

	logger.Info("Isolation manager initialized successfully")
	return im
}

// ConfigureIsolation configures isolation for a container based on the provided request.
// It applies all enabled isolation settings (network, filesystem, process, resource, and security).
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The isolation configuration request
//
// Returns:
//   - *IsolationResponse: The response indicating success or failure
//   - error: Error if configuring the isolation fails
func (im *IsolationManager) ConfigureIsolation(ctx context.Context, request *IsolationRequest) (*IsolationResponse, error) {
	im.logger.Debugf("Configuring isolation for session %s", request.SessionID)

	// Get the session to retrieve the container ID
	session, err := im.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate the isolation configuration
	if err := im.validateIsolationConfig(&request.Config); err != nil {
		return nil, fmt.Errorf("invalid isolation configuration: %w", err)
	}

	// Apply network isolation if enabled
	if request.Config.NetworkIsolation.Enabled {
		if err := im.applyNetworkIsolation(ctx, session.ContainerID, &request.Config.NetworkIsolation); err != nil {
			return nil, fmt.Errorf("failed to apply network isolation: %w", err)
		}
	}

	// Apply filesystem isolation if enabled
	if request.Config.FilesystemIsolation.Enabled {
		if err := im.applyFilesystemIsolation(ctx, session.ContainerID, &request.Config.FilesystemIsolation); err != nil {
			return nil, fmt.Errorf("failed to apply filesystem isolation: %w", err)
		}
	}

	// Apply process isolation if enabled
	if request.Config.ProcessIsolation.Enabled {
		if err := im.applyProcessIsolation(ctx, session.ContainerID, &request.Config.ProcessIsolation); err != nil {
			return nil, fmt.Errorf("failed to apply process isolation: %w", err)
		}
	}

	// Apply resource isolation if enabled
	if request.Config.ResourceIsolation.Enabled {
		if err := im.applyResourceIsolation(ctx, session.ContainerID, &request.Config.ResourceIsolation); err != nil {
			return nil, fmt.Errorf("failed to apply resource isolation: %w", err)
		}
	}

	// Apply security isolation if enabled
	if request.Config.SecurityIsolation.Enabled {
		if err := im.applySecurityIsolation(ctx, session.ContainerID, &request.Config.SecurityIsolation); err != nil {
			return nil, fmt.Errorf("failed to apply security isolation: %w", err)
		}
	}

	// Store the isolation configuration in session metadata
	im.stateMgr.UpdateSessionMetadata(request.SessionID, map[string]string{
		"isolationConfig": im.serializeIsolationConfig(&request.Config),
	})

	// Record metrics for the isolation configuration operation
	im.metrics.RecordContainerIsolationConfigure()

	im.logger.Debugf("Configured isolation for session %s", request.SessionID)
	return &IsolationResponse{
		Success:  true,
		SessionID: request.SessionID,
		Config:   request.Config,
		Metadata: request.Metadata,
	}, nil
}

// GetIsolationConfig retrieves the isolation configuration for a container.
// It returns the stored configuration or a default configuration if none exists.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to get the isolation configuration for
//
// Returns:
//   - *ContainerIsolationConfig: The isolation configuration if found
//   - error: Error if getting the isolation configuration fails
func (im *IsolationManager) GetIsolationConfig(ctx context.Context, sessionID string) (*ContainerIsolationConfig, error) {
	im.logger.Debugf("Getting isolation configuration for session %s", sessionID)

	// Get the session to retrieve the container ID
	session, err := im.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Get the isolation configuration from session metadata
	metadata := im.stateMgr.GetSessionMetadata(sessionID)
	isolationConfigStr, exists := metadata["isolationConfig"]
	if !exists {
		// Return the default configuration if none exists
		return im.getDefaultIsolationConfig(), nil
	}

	// Deserialize the isolation configuration
	config, err := im.deserializeIsolationConfig(isolationConfigStr)
	if err != nil {
		return nil, fmt.Errorf("failed to deserialize isolation configuration: %w", err)
	}

	im.logger.Debugf("Got isolation configuration for session %s", sessionID)
	return config, nil
}

// UpdateIsolationConfig updates the isolation configuration for a container.
// It merges the new configuration with the existing one and applies the result.
//
// Parameters:
//   - ctx: Context for the operation
//   - request: The isolation configuration update request
//
// Returns:
//   - *IsolationResponse: The response indicating success or failure
//   - error: Error if updating the isolation configuration fails
func (im *IsolationManager) UpdateIsolationConfig(ctx context.Context, request *IsolationRequest) (*IsolationResponse, error) {
	im.logger.Debugf("Updating isolation configuration for session %s", request.SessionID)

	// Get the session to retrieve the container ID
	session, err := im.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate the isolation configuration
	if err := im.validateIsolationConfig(&request.Config); err != nil {
		return nil, fmt.Errorf("invalid isolation configuration: %w", err)
	}

	// Get the current isolation configuration
	currentConfig, err := im.GetIsolationConfig(ctx, request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get current isolation configuration: %w", err)
	}

	// Merge the current configuration with the update
	updatedConfig := im.mergeIsolationConfigs(currentConfig, &request.Config)

	// Apply the updated isolation configuration
	updateRequest := &IsolationRequest{
		SessionID: request.SessionID,
		Config:    *updatedConfig,
		Metadata:  request.Metadata,
	}

	return im.ConfigureIsolation(ctx, updateRequest)
}

// RemoveIsolation removes all isolation from a container by disabling all isolation settings.
// It effectively disables network, filesystem, process, resource, and security isolation.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to remove isolation from
//
// Returns:
//   - *IsolationResponse: The response indicating success or failure
//   - error: Error if removing the isolation fails
func (im *IsolationManager) RemoveIsolation(ctx context.Context, sessionID string) (*IsolationResponse, error) {
	im.logger.Debugf("Removing isolation from session %s", sessionID)

	// Get the session to retrieve the container ID
	session, err := im.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if the session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Get the current isolation configuration
	currentConfig, err := im.GetIsolationConfig(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get current isolation configuration: %w", err)
	}

	// Disable all isolation types
	currentConfig.NetworkIsolation.Enabled = false
	currentConfig.FilesystemIsolation.Enabled = false
	currentConfig.ProcessIsolation.Enabled = false
	currentConfig.ResourceIsolation.Enabled = false
	currentConfig.SecurityIsolation.Enabled = false

	// Apply the updated isolation configuration
	updateRequest := &IsolationRequest{
		SessionID: sessionID,
		Config:    *currentConfig,
	}

	return im.ConfigureIsolation(ctx, updateRequest)
}

// IsolateNetwork enables or disables network isolation for a container.
// It updates the network isolation setting and applies the new configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to modify network isolation for
//   - enabled: Whether to enable network isolation
//
// Returns:
//   - *IsolationResponse: The response indicating success or failure
//   - error: Error if modifying the network isolation fails
func (im *IsolationManager) IsolateNetwork(ctx context.Context, sessionID string, enabled bool) (*IsolationResponse, error) {
	im.logger.Debugf("Setting network isolation for session %s to %v", sessionID, enabled)

	// Get the current isolation configuration
	config, err := im.GetIsolationConfig(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get isolation configuration: %w", err)
	}

	// Update the network isolation setting
	config.NetworkIsolation.Enabled = enabled

	// Apply the updated isolation configuration
	updateRequest := &IsolationRequest{
		SessionID: sessionID,
		Config:    *config,
	}

	return im.ConfigureIsolation(ctx, updateRequest)
}

// IsolateFilesystem enables or disables filesystem isolation for a container.
// It updates the filesystem isolation setting and applies the new configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to modify filesystem isolation for
//   - enabled: Whether to enable filesystem isolation
//
// Returns:
//   - *IsolationResponse: The response indicating success or failure
//   - error: Error if modifying the filesystem isolation fails
func (im *IsolationManager) IsolateFilesystem(ctx context.Context, sessionID string, enabled bool) (*IsolationResponse, error) {
	im.logger.Debugf("Setting filesystem isolation for session %s to %v", sessionID, enabled)

	// Get the current isolation configuration
	config, err := im.GetIsolationConfig(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get isolation configuration: %w", err)
	}

	// Update the filesystem isolation setting
	config.FilesystemIsolation.Enabled = enabled

	// Apply the updated isolation configuration
	updateRequest := &IsolationRequest{
		SessionID: sessionID,
		Config:    *config,
	}

	return im.ConfigureIsolation(ctx, updateRequest)
}

// IsolateProcess enables or disables process isolation for a container.
// It updates the process isolation setting and applies the new configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to modify process isolation for
//   - enabled: Whether to enable process isolation
//
// Returns:
//   - *IsolationResponse: The response indicating success or failure
//   - error: Error if modifying the process isolation fails
func (im *IsolationManager) IsolateProcess(ctx context.Context, sessionID string, enabled bool) (*IsolationResponse, error) {
	im.logger.Debugf("Setting process isolation for session %s to %v", sessionID, enabled)

	// Get the current isolation configuration
	config, err := im.GetIsolationConfig(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get isolation configuration: %w", err)
	}

	// Update the process isolation setting
	config.ProcessIsolation.Enabled = enabled

	// Apply the updated isolation configuration
	updateRequest := &IsolationRequest{
		SessionID: sessionID,
		Config:    *config,
	}

	return im.ConfigureIsolation(ctx, updateRequest)
}

// IsolateResources enables or disables resource isolation for a container.
// It updates the resource isolation setting and applies the new configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to modify resource isolation for
//   - enabled: Whether to enable resource isolation
//
// Returns:
//   - *IsolationResponse: The response indicating success or failure
//   - error: Error if modifying the resource isolation fails
func (im *IsolationManager) IsolateResources(ctx context.Context, sessionID string, enabled bool) (*IsolationResponse, error) {
	im.logger.Debugf("Setting resource isolation for session %s to %v", sessionID, enabled)

	// Get the current isolation configuration
	config, err := im.GetIsolationConfig(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get isolation configuration: %w", err)
	}

	// Update the resource isolation setting
	config.ResourceIsolation.Enabled = enabled

	// Apply the updated isolation configuration
	updateRequest := &IsolationRequest{
		SessionID: sessionID,
		Config:    *config,
	}

	return im.ConfigureIsolation(ctx, updateRequest)
}

// IsolateSecurity enables or disables security isolation for a container.
// It updates the security isolation setting and applies the new configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - sessionID: ID of the session to modify security isolation for
//   - enabled: Whether to enable security isolation
//
// Returns:
//   - *IsolationResponse: The response indicating success or failure
//   - error: Error if modifying the security isolation fails
func (im *IsolationManager) IsolateSecurity(ctx context.Context, sessionID string, enabled bool) (*IsolationResponse, error) {
	im.logger.Debugf("Setting security isolation for session %s to %v", sessionID, enabled)

	// Get the current isolation configuration
	config, err := im.GetIsolationConfig(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get isolation configuration: %w", err)
	}

	// Update the security isolation setting
	config.SecurityIsolation.Enabled = enabled

	// Apply the updated isolation configuration
	updateRequest := &IsolationRequest{
		SessionID: sessionID,
		Config:    *config,
	}

	return im.ConfigureIsolation(ctx, updateRequest)
}

// applyNetworkIsolation applies network isolation settings to a container.
// It handles IP allocation and applies the network configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - containerID: ID of the container to apply network isolation to
//   - config: Network isolation configuration to apply
//
// Returns:
//   - error: Error if applying the network isolation fails
func (im *IsolationManager) applyNetworkIsolation(ctx context.Context, containerID string, config *NetworkIsolationConfig) error {
	im.logger.Debugf("Applying network isolation to container %s", containerID)

	// Create a network if needed
	if config.NetworkMode == "isolated" && config.IPAddress == "" {
		// Allocate an IP address from the pool
		ipAddress, err := im.allocateIPAddress("default")
		if err != nil {
			return fmt.Errorf("failed to allocate IP address: %w", err)
		}
		config.IPAddress = ipAddress
	}

	// Apply the network settings to the container
	if err := im.dockerMgr.UpdateNetworkSettings(ctx, containerID, config); err != nil {
		return fmt.Errorf("failed to update network settings: %w", err)
	}

	im.logger.Debugf("Applied network isolation to container %s", containerID)
	return nil
}

// applyFilesystemIsolation applies filesystem isolation settings to a container.
// It delegates to the Docker manager to apply the filesystem configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - containerID: ID of the container to apply filesystem isolation to
//   - config: Filesystem isolation configuration to apply
//
// Returns:
//   - error: Error if applying the filesystem isolation fails
func (im *IsolationManager) applyFilesystemIsolation(ctx context.Context, containerID string, config *FilesystemIsolationConfig) error {
	im.logger.Debugf("Applying filesystem isolation to container %s", containerID)

	// Apply the filesystem settings to the container
	if err := im.dockerMgr.UpdateFilesystemSettings(ctx, containerID, config); err != nil {
		return fmt.Errorf("failed to update filesystem settings: %w", err)
	}

	im.logger.Debugf("Applied filesystem isolation to container %s", containerID)
	return nil
}

// applyProcessIsolation applies process isolation settings to a container.
// It delegates to the Docker manager to apply the process configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - containerID: ID of the container to apply process isolation to
//   - config: Process isolation configuration to apply
//
// Returns:
//   - error: Error if applying the process isolation fails
func (im *IsolationManager) applyProcessIsolation(ctx context.Context, containerID string, config *ProcessIsolationConfig) error {
	im.logger.Debugf("Applying process isolation to container %s", containerID)

	// Apply the process settings to the container
	if err := im.dockerMgr.UpdateProcessSettings(ctx, containerID, config); err != nil {
		return fmt.Errorf("failed to update process settings: %w", err)
	}

	im.logger.Debugf("Applied process isolation to container %s", containerID)
	return nil
}

// applyResourceIsolation applies resource isolation settings to a container.
// It delegates to the Docker manager to apply the resource configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - containerID: ID of the container to apply resource isolation to
//   - config: Resource isolation configuration to apply
//
// Returns:
//   - error: Error if applying the resource isolation fails
func (im *IsolationManager) applyResourceIsolation(ctx context.Context, containerID string, config *ResourceIsolationConfig) error {
	im.logger.Debugf("Applying resource isolation to container %s", containerID)

	// Apply the resource settings to the container
	if err := im.dockerMgr.UpdateResourceSettings(ctx, containerID, config); err != nil {
		return fmt.Errorf("failed to update resource settings: %w", err)
	}

	im.logger.Debugf("Applied resource isolation to container %s", containerID)
	return nil
}

// applySecurityIsolation applies security isolation settings to a container.
// It delegates to the Docker manager to apply the security configuration.
//
// Parameters:
//   - ctx: Context for the operation
//   - containerID: ID of the container to apply security isolation to
//   - config: Security isolation configuration to apply
//
// Returns:
//   - error: Error if applying the security isolation fails
func (im *IsolationManager) applySecurityIsolation(ctx context.Context, containerID string, config *SecurityIsolationConfig) error {
	im.logger.Debugf("Applying security isolation to container %s", containerID)

	// Apply the security settings to the container
	if err := im.dockerMgr.UpdateSecuritySettings(ctx, containerID, config); err != nil {
		return fmt.Errorf("failed to update security settings: %w", err)
	}

	im.logger.Debugf("Applied security isolation to container %s", containerID)
	return nil
}

// validateIsolationConfig validates an isolation configuration for correctness and security.
// It validates all enabled isolation settings (network, filesystem, process, resource, and security).
//
// Parameters:
//   - config: The isolation configuration to validate
//
// Returns:
//   - error: Error if the configuration is invalid
func (im *IsolationManager) validateIsolationConfig(config *ContainerIsolationConfig) error {
	// Validate the network isolation configuration if enabled
	if config.NetworkIsolation.Enabled {
		if err := im.validateNetworkIsolationConfig(&config.NetworkIsolation); err != nil {
			return fmt.Errorf("invalid network isolation configuration: %w", err)
		}
	}

	// Validate the filesystem isolation configuration if enabled
	if config.FilesystemIsolation.Enabled {
		if err := im.validateFilesystemIsolationConfig(&config.FilesystemIsolation); err != nil {
			return fmt.Errorf("invalid filesystem isolation configuration: %w", err)
		}
	}

	// Validate the process isolation configuration if enabled
	if config.ProcessIsolation.Enabled {
		if err := im.validateProcessIsolationConfig(&config.ProcessIsolation); err != nil {
			return fmt.Errorf("invalid process isolation configuration: %w", err)
		}
	}

	// Validate the resource isolation configuration if enabled
	if config.ResourceIsolation.Enabled {
		if err := im.validateResourceIsolationConfig(&config.ResourceIsolation); err != nil {
			return fmt.Errorf("invalid resource isolation configuration: %w", err)
		}
	}

	// Validate the security isolation configuration if enabled
	if config.SecurityIsolation.Enabled {
		if err := im.validateSecurityIsolationConfig(&config.SecurityIsolation); err != nil {
			return fmt.Errorf("invalid security isolation configuration: %w", err)
		}
	}

	return nil
}

// validateNetworkIsolationConfig validates a network isolation configuration.
// It checks that all network settings are valid and well-formed.
//
// Parameters:
//   - config: The network isolation configuration to validate
//
// Returns:
//   - error: Error if the configuration is invalid
func (im *IsolationManager) validateNetworkIsolationConfig(config *NetworkIsolationConfig) error {
	// Validate the network mode
	if config.NetworkMode == "" {
		return fmt.Errorf("network mode cannot be empty")
	}

	// Validate the IP address if provided
	if config.IPAddress != "" {
		if net.ParseIP(config.IPAddress) == nil {
			return fmt.Errorf("invalid IP address: %s", config.IPAddress)
		}
	}

	// Validate the subnet if provided
	if config.Subnet != "" {
		if _, _, err := net.ParseCIDR(config.Subnet); err != nil {
			return fmt.Errorf("invalid subnet: %s", config.Subnet)
		}
	}

	// Validate the gateway if provided
	if config.Gateway != "" {
		if net.ParseIP(config.Gateway) == nil {
			return fmt.Errorf("invalid gateway: %s", config.Gateway)
		}
	}

	// Validate the DNS if provided
	if config.DNS != "" {
		if net.ParseIP(config.DNS) == nil {
			return fmt.Errorf("invalid DNS: %s", config.DNS)
		}
	}

	// Validate the allowed ports
	for _, port := range config.AllowedPorts {
		if port < 1 || port > 65535 {
			return fmt.Errorf("invalid allowed port: %d", port)
		}
	}

	// Validate the blocked ports
	for _, port := range config.BlockedPorts {
		if port < 1 || port > 65535 {
			return fmt.Errorf("invalid blocked port: %d", port)
		}
	}

	return nil
}

// validateFilesystemIsolationConfig validates a filesystem isolation configuration.
// It checks that all filesystem settings are valid and well-formed.
//
// Parameters:
//   - config: The filesystem isolation configuration to validate
//
// Returns:
//   - error: Error if the configuration is invalid
func (im *IsolationManager) validateFilesystemIsolationConfig(config *FilesystemIsolationConfig) error {
	// Validate the read-only paths
	for _, path := range config.ReadOnlyPaths {
		if path == "" {
			return fmt.Errorf("read-only path cannot be empty")
		}
	}

	// Validate the read-write paths
	for _, path := range config.ReadWritePaths {
		if path == "" {
			return fmt.Errorf("read-write path cannot be empty")
		}
	}

	// Validate the tmpfs paths
	for _, path := range config.TmpfsPaths {
		if path == "" {
			return fmt.Errorf("tmpfs path cannot be empty")
		}
	}

	// Validate the mount points
	for _, mount := range config.MountPoints {
		if mount.Source == "" {
			return fmt.Errorf("mount source cannot be empty")
		}
		if mount.Destination == "" {
			return fmt.Errorf("mount destination cannot be empty")
		}
	}

	return nil
}

// validateProcessIsolationConfig validates a process isolation configuration.
// It checks that all process settings are valid and well-formed.
//
// Parameters:
//   - config: The process isolation configuration to validate
//
// Returns:
//   - error: Error if the configuration is invalid
func (im *IsolationManager) validateProcessIsolationConfig(config *ProcessIsolationConfig) error {
	// Validate the Pid limit
	if config.PidLimit < -1 {
		return fmt.Errorf("invalid pid limit: %d", config.PidLimit)
	}

	return nil
}

// validateResourceIsolationConfig validates a resource isolation configuration.
// It checks that all resource settings are valid and well-formed.
//
// Parameters:
//   - config: The resource isolation configuration to validate
//
// Returns:
//   - error: Error if the configuration is invalid
func (im *IsolationManager) validateResourceIsolationConfig(config *ResourceIsolationConfig) error {
	// Validate the CPU shares
	if config.CPUShares < 0 {
		return fmt.Errorf("invalid CPU shares: %d", config.CPUShares)
	}

	// Validate the CPU period
	if config.CPUPeriod < 0 {
		return fmt.Errorf("invalid CPU period: %d", config.CPUPeriod)
	}

	// Validate the CPU quota
	if config.CPUQuota < -1 {
		return fmt.Errorf("invalid CPU quota: %d", config.CPUQuota)
	}

	// Validate the memory limit
	if config.MemoryLimit < 0 {
		return fmt.Errorf("invalid memory limit: %d", config.MemoryLimit)
	}

	// Validate the memory swap
	if config.MemorySwap < -1 {
		return fmt.Errorf("invalid memory swap: %d", config.MemorySwap)
	}

	// Validate the memory swappiness
	if config.MemorySwappiness < 0 || config.MemorySwappiness > 100 {
		return fmt.Errorf("invalid memory swappiness: %d", config.MemorySwappiness)
	}

	// Validate the kernel memory
	if config.KernelMemory < 0 {
		return fmt.Errorf("invalid kernel memory: %d", config.KernelMemory)
	}

	// Validate the blkio weight
	if config.BlkioWeight < 0 || config.BlkioWeight > 1000 {
		return fmt.Errorf("invalid blkio weight: %d", config.BlkioWeight)
	}

	return nil
}

// validateSecurityIsolationConfig validates a security isolation configuration.
// It checks that all security settings are valid and well-formed.
//
// Parameters:
//   - config: The security isolation configuration to validate
//
// Returns:
//   - error: Error if the configuration is invalid
func (im *IsolationManager) validateSecurityIsolationConfig(config *SecurityIsolationConfig) error {
	// Validate the masked paths
	for _, path := range config.MaskedPaths {
		if path == "" {
			return fmt.Errorf("masked path cannot be empty")
		}
	}

	// Validate the readonly paths
	for _, path := range config.ReadonlyPaths {
		if path == "" {
			return fmt.Errorf("readonly path cannot be empty")
		}
	}

	// Validate the environment blacklist
	for _, env := range config.EnvBlacklist {
		if env == "" {
			return fmt.Errorf("environment blacklist item cannot be empty")
		}
	}

	// Validate the environment whitelist
	for _, env := range config.EnvWhitelist {
		if env == "" {
			return fmt.Errorf("environment whitelist item cannot be empty")
		}
	}

	return nil
}

// getDefaultIsolationConfig returns the default isolation configuration.
// It provides a secure baseline configuration with reasonable defaults for all isolation types.
//
// Returns:
//   - *ContainerIsolationConfig: The default isolation configuration
func (im *IsolationManager) getDefaultIsolationConfig() *ContainerIsolationConfig {
	return &ContainerIsolationConfig{
		NetworkIsolation: NetworkIsolationConfig{
			Enabled:     true,
			NetworkMode: "isolated",
			DNS:         "8.8.8.8",
		},
		FilesystemIsolation: FilesystemIsolationConfig{
			Enabled:         true,
			NoNewPrivileges: true,
			User:            "sandbox",
			MaskedPaths:     []string{"/proc/kcore", "/proc/latency_stats", "/proc/timer_list", "/proc/timer_stats", "/proc/sched_debug"},
			ReadOnlyPathsFS: []string{"/proc/asound", "/proc/bus", "/proc/fs", "/proc/irq", "/proc/sys", "/proc/sysrq-trigger"},
		},
		ProcessIsolation: ProcessIsolationConfig{
			Enabled:  true,
			PidLimit: 100,
			NoSuid:   true,
			NoDev:    true,
			ProcFs:   true,
		},
		ResourceIsolation: ResourceIsolationConfig{
			Enabled:          true,
			CPUShares:        512,
			CPUPeriod:        100000,
			CPUQuota:         50000,
			MemoryLimit:      512 * 1024 * 1024, // 512MB
			MemorySwap:       768 * 1024 * 1024, // 768MB
			MemorySwappiness: 60,
			KernelMemory:     64 * 1024 * 1024, // 64MB
			BlkioWeight:      500,
		},
		SecurityIsolation: SecurityIsolationConfig{
			Enabled:        true,
			NoPrivileges:   true,
			ReadonlyRootfs: true,
			MaskedPaths:    []string{"/proc/kcore", "/proc/latency_stats", "/proc/timer_list", "/proc/timer_stats", "/proc/sched_debug"},
			ReadonlyPaths:   []string{"/proc/asound", "/proc/bus", "/proc/fs", "/proc/irq", "/proc/sys", "/proc/sysrq-trigger"},
		},
	}
}

// mergeIsolationConfigs merges two isolation configurations.
// It updates the current configuration with the values from the update configuration.
//
// Parameters:
//   - current: The current isolation configuration
//   - update: The update isolation configuration
//
// Returns:
//   - *ContainerIsolationConfig: The merged isolation configuration
func (im *IsolationManager) mergeIsolationConfigs(current, update *ContainerIsolationConfig) *ContainerIsolationConfig {
	merged := *current

	// Update the enabled flags
	merged.NetworkIsolation.Enabled = update.NetworkIsolation.Enabled
	merged.FilesystemIsolation.Enabled = update.FilesystemIsolation.Enabled
	merged.ProcessIsolation.Enabled = update.ProcessIsolation.Enabled
	merged.ResourceIsolation.Enabled = update.ResourceIsolation.Enabled
	merged.SecurityIsolation.Enabled = update.SecurityIsolation.Enabled

	// Update network isolation settings
	if update.NetworkIsolation.NetworkMode != "" {
		merged.NetworkIsolation.NetworkMode = update.NetworkIsolation.NetworkMode
	}
	if update.NetworkIsolation.IPAddress != "" {
		merged.NetworkIsolation.IPAddress = update.NetworkIsolation.IPAddress
	}
	if update.NetworkIsolation.Subnet != "" {
		merged.NetworkIsolation.Subnet = update.NetworkIsolation.Subnet
	}
	if update.NetworkIsolation.Gateway != "" {
		merged.NetworkIsolation.Gateway = update.NetworkIsolation.Gateway
	}
	if update.NetworkIsolation.DNS != "" {
		merged.NetworkIsolation.DNS = update.NetworkIsolation.DNS
	}
	if len(update.NetworkIsolation.AllowedHosts) > 0 {
		merged.NetworkIsolation.AllowedHosts = update.NetworkIsolation.AllowedHosts
	}
	if len(update.NetworkIsolation.AllowedPorts) > 0 {
		merged.NetworkIsolation.AllowedPorts = update.NetworkIsolation.AllowedPorts
	}
	if len(update.NetworkIsolation.BlockedHosts) > 0 {
		merged.NetworkIsolation.BlockedHosts = update.NetworkIsolation.BlockedHosts
	}
	if len(update.NetworkIsolation.BlockedPorts) > 0 {
		merged.NetworkIsolation.BlockedPorts = update.NetworkIsolation.BlockedPorts
	}
	merged.NetworkIsolation.ProxyEnabled = update.NetworkIsolation.ProxyEnabled
	if update.NetworkIsolation.ProxyAddress != "" {
		merged.NetworkIsolation.ProxyAddress = update.NetworkIsolation.ProxyAddress
	}
	if update.NetworkIsolation.TLSCert != "" {
		merged.NetworkIsolation.TLSCert = update.NetworkIsolation.TLSCert
	}
	if update.NetworkIsolation.TLSKey != "" {
		merged.NetworkIsolation.TLSKey = update.NetworkIsolation.TLSKey
	}

	// Update filesystem isolation settings
	if len(update.FilesystemIsolation.ReadOnlyPaths) > 0 {
		merged.FilesystemIsolation.ReadOnlyPaths = update.FilesystemIsolation.ReadOnlyPaths
	}
	if len(update.FilesystemIsolation.ReadWritePaths) > 0 {
		merged.FilesystemIsolation.ReadWritePaths = update.FilesystemIsolation.ReadWritePaths
	}
	if len(update.FilesystemIsolation.TmpfsPaths) > 0 {
		merged.FilesystemIsolation.TmpfsPaths = update.FilesystemIsolation.TmpfsPaths
	}
	if len(update.FilesystemIsolation.MountPoints) > 0 {
		merged.FilesystemIsolation.MountPoints = update.FilesystemIsolation.MountPoints
	}
	if len(update.FilesystemIsolation.CapDrop) > 0 {
		merged.FilesystemIsolation.CapDrop = update.FilesystemIsolation.CapDrop
	}
	if len(update.FilesystemIsolation.CapAdd) > 0 {
		merged.FilesystemIsolation.CapAdd = update.FilesystemIsolation.CapAdd
	}
	merged.FilesystemIsolation.NoNewPrivileges = update.FilesystemIsolation.NoNewPrivileges
	if update.FilesystemIsolation.User != "" {
		merged.FilesystemIsolation.User = update.FilesystemIsolation.User
	}
	if update.FilesystemIsolation.Group != "" {
		merged.FilesystemIsolation.Group = update.FilesystemIsolation.Group
	}
	if len(update.FilesystemIsolation.MaskedPaths) > 0 {
		merged.FilesystemIsolation.MaskedPaths = update.FilesystemIsolation.MaskedPaths
	}
	if len(update.FilesystemIsolation.ReadOnlyPathsFS) > 0 {
		merged.FilesystemIsolation.ReadOnlyPathsFS = update.FilesystemIsolation.ReadOnlyPathsFS
	}

	// Update process isolation settings
	if update.ProcessIsolation.PidLimit != 0 {
		merged.ProcessIsolation.PidLimit = update.ProcessIsolation.PidLimit
	}
	merged.ProcessIsolation.NoSuid = update.ProcessIsolation.NoSuid
	merged.ProcessIsolation.NoDev = update.ProcessIsolation.NoDev
	merged.ProcessIsolation.ProcFs = update.ProcessIsolation.ProcFs
	if len(update.ProcessIsolation.Sysctl) > 0 {
		merged.ProcessIsolation.Sysctl = update.ProcessIsolation.Sysctl
	}
	if update.ProcessIsolation.Seccomp != "" {
		merged.ProcessIsolation.Seccomp = update.ProcessIsolation.Seccomp
	}
	if update.ProcessIsolation.Apparmor != "" {
		merged.ProcessIsolation.Apparmor = update.ProcessIsolation.Apparmor
	}

	// Update resource isolation settings
	if update.ResourceIsolation.CPUShares != 0 {
		merged.ResourceIsolation.CPUShares = update.ResourceIsolation.CPUShares
	}
	if update.ResourceIsolation.CPUPeriod != 0 {
		merged.ResourceIsolation.CPUPeriod = update.ResourceIsolation.CPUPeriod
	}
	if update.ResourceIsolation.CPUQuota != 0 {
		merged.ResourceIsolation.CPUQuota = update.ResourceIsolation.CPUQuota
	}
	if update.ResourceIsolation.CPUSet != "" {
		merged.ResourceIsolation.CPUSet = update.ResourceIsolation.CPUSet
	}
	if update.ResourceIsolation.MemoryLimit != 0 {
		merged.ResourceIsolation.MemoryLimit = update.ResourceIsolation.MemoryLimit
	}
	if update.ResourceIsolation.MemorySwap != 0 {
		merged.ResourceIsolation.MemorySwap = update.ResourceIsolation.MemorySwap
	}
	if update.ResourceIsolation.MemorySwappiness != 0 {
		merged.ResourceIsolation.MemorySwappiness = update.ResourceIsolation.MemorySwappiness
	}
	if update.ResourceIsolation.KernelMemory != 0 {
		merged.ResourceIsolation.KernelMemory = update.ResourceIsolation.KernelMemory
	}
	if update.ResourceIsolation.BlkioWeight != 0 {
		merged.ResourceIsolation.BlkioWeight = update.ResourceIsolation.BlkioWeight
	}
	if len(update.ResourceIsolation.Devices) > 0 {
		merged.ResourceIsolation.Devices = update.ResourceIsolation.Devices
	}

	// Update security isolation settings
	if update.SecurityIsolation.SelinuxContext != "" {
		merged.SecurityIsolation.SelinuxContext = update.SecurityIsolation.SelinuxContext
	}
	if update.SecurityIsolation.ApparmorProfile != "" {
		merged.SecurityIsolation.ApparmorProfile = update.SecurityIsolation.ApparmorProfile
	}
	if update.SecurityIsolation.SeccompProfile != "" {
		merged.SecurityIsolation.SeccompProfile = update.SecurityIsolation.SeccompProfile
	}
	merged.SecurityIsolation.NoPrivileges = update.SecurityIsolation.NoPrivileges
	merged.SecurityIsolation.ReadonlyRootfs = update.SecurityIsolation.ReadonlyRootfs
	if len(update.SecurityIsolation.MaskedPaths) > 0 {
		merged.SecurityIsolation.MaskedPaths = update.SecurityIsolation.MaskedPaths
	}
	if len(update.SecurityIsolation.ReadonlyPaths) > 0 {
		merged.SecurityIsolation.ReadonlyPaths = update.SecurityIsolation.ReadonlyPaths
	}
	if len(update.SecurityIsolation.EnvBlacklist) > 0 {
		merged.SecurityIsolation.EnvBlacklist = update.SecurityIsolation.EnvBlacklist
	}
	if len(update.SecurityIsolation.EnvWhitelist) > 0 {
		merged.SecurityIsolation.EnvWhitelist = update.SecurityIsolation.EnvWhitelist
	}

	return &merged
}

// serializeIsolationConfig serializes an isolation configuration to a string.
// This is used to store the configuration in session metadata.
//
// Parameters:
//   - config: The isolation configuration to serialize
//
// Returns:
//   - string: The serialized configuration
func (im *IsolationManager) serializeIsolationConfig(config *ContainerIsolationConfig) string {
	// In a real implementation, you would use JSON or another serialization format
	// For simplicity, we'll use a simple string representation
	return fmt.Sprintf("network:%v,filesystem:%v,process:%v,resource:%v,security:%v",
		config.NetworkIsolation.Enabled,
		config.FilesystemIsolation.Enabled,
		config.ProcessIsolation.Enabled,
		config.ResourceIsolation.Enabled,
		config.SecurityIsolation.Enabled)
}

// deserializeIsolationConfig deserializes an isolation configuration from a string.
// This is used to restore the configuration from session metadata.
//
// Parameters:
//   - configStr: The serialized configuration string
//
// Returns:
//   - *ContainerIsolationConfig: The deserialized configuration
//   - error: Error if deserialization fails
func (im *IsolationManager) deserializeIsolationConfig(configStr string) (*ContainerIsolationConfig, error) {
	// In a real implementation, you would use JSON or another deserialization format
	// For simplicity, we'll just return the default configuration
	return im.getDefaultIsolationConfig(), nil
}

// initializeNetworkPools initializes the network IP pools for container networking.
// It creates a default IP pool with a predefined subnet and gateway.
//
// Returns:
//   - error: Error if initialization fails
func (im *IsolationManager) initializeNetworkPools() error {
	im.mutex.Lock()
	defer im.mutex.Unlock()

	// Create the default IP pool
	_, subnet, err := net.ParseCIDR("172.18.0.0/16")
	if err != nil {
		return fmt.Errorf("failed to parse subnet: %w", err)
	}

	gateway := net.ParseIP("172.18.0.1")
	if gateway == nil {
		return fmt.Errorf("failed to parse gateway")
	}

	im.networkPools["default"] = &IPPool{
		Subnet:    subnet,
		Gateway:   gateway,
		Allocated: make(map[string]bool),
	}

	return nil
}

// allocateIPAddress allocates an IP address from a specified pool.
// It finds the next available IP address in the pool and marks it as allocated.
//
// Parameters:
//   - poolName: Name of the IP pool to allocate from
//
// Returns:
//   - string: The allocated IP address
//   - error: Error if allocation fails
func (im *IsolationManager) allocateIPAddress(poolName string) (string, error) {
	im.mutex.RLock()
	pool, exists := im.networkPools[poolName]
	im.mutex.RUnlock()

	if !exists {
		return "", fmt.Errorf("network pool not found: %s", poolName)
	}

	pool.mutex.Lock()
	defer pool.mutex.Unlock()

	// Find an available IP address
	ip := pool.Gateway
	for {
		ip = im.nextIP(ip)
		ipStr := ip.String()

		// Check if the IP is within the subnet
		if !pool.Subnet.Contains(ip) {
			return "", fmt.Errorf("no available IP addresses in pool: %s", poolName)
		}

		// Check if the IP is already allocated
		if !pool.Allocated[ipStr] {
			pool.Allocated[ipStr] = true
			return ipStr, nil
		}
	}
}

// releaseIPAddress releases an IP address back to a specified pool.
// It marks the IP address as available for future allocation.
//
// Parameters:
//   - poolName: Name of the IP pool to release to
//   - ipAddress: The IP address to release
//
// Returns:
//   - error: Error if the release fails
func (im *IsolationManager) releaseIPAddress(poolName, ipAddress string) error {
	im.mutex.RLock()
	pool, exists := im.networkPools[poolName]
	im.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("network pool not found: %s", poolName)
	}

	pool.mutex.Lock()
	defer pool.mutex.Unlock()

	// Check if the IP is allocated
	if allocated, exists := pool.Allocated[ipAddress]; exists && allocated {
		pool.Allocated[ipAddress] = false
		return nil
	}

	return fmt.Errorf("IP address not allocated: %s", ipAddress)
}

// nextIP gets the next IP address in sequence.
// It increments the IP address by 1, handling overflow correctly.
//
// Parameters:
//   - ip: The current IP address
//
// Returns:
//   - net.IP: The next IP address
func (im *IsolationManager) nextIP(ip net.IP) net.IP {
	next := make(net.IP, len(ip))
	copy(next, ip)

	for j := len(next) - 1; j >= 0; j-- {
		next[j]++
		if next[j] > 0 {
			break
		}
	}

	return next
}

// IsIPInPool checks if an IP address is within a specified pool.
// It validates that the IP address belongs to the pool's subnet.
//
// Parameters:
//   - poolName: Name of the IP pool to check
//   - ipAddress: The IP address to check
//
// Returns:
//   - bool: True if the IP address is in the pool
//   - error: Error if the check fails
func (im *IsolationManager) IsIPInPool(poolName, ipAddress string) (bool, error) {
	im.mutex.RLock()
	pool, exists := im.networkPools[poolName]
	im.mutex.RUnlock()

	if !exists {
		return false, fmt.Errorf("network pool not found: %s", poolName)
	}

	pool.mutex.Lock()
	defer pool.mutex.Unlock()

	ip := net.ParseIP(ipAddress)
	if ip == nil {
		return false, fmt.Errorf("invalid IP address: %s", ipAddress)
	}

	return pool.Subnet.Contains(ip), nil
}

// GetPoolStats gets statistics about a network pool.
// It calculates the total, allocated, and available IP addresses in the pool.
//
// Parameters:
//   - poolName: Name of the IP pool to get statistics for
//
// Returns:
//   - map[string]interface{}: Pool statistics
//   - error: Error if getting statistics fails
func (im *IsolationManager) GetPoolStats(poolName string) (map[string]interface{}, error) {
	im.mutex.RLock()
	pool, exists := im.networkPools[poolName]
	im.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("network pool not found: %s", poolName)
	}

	pool.mutex.Lock()
	defer pool.mutex.Unlock()

	// Calculate pool statistics
	total := im.countIPsInSubnet(pool.Subnet)
	allocated := 0
	for _, alloc := range pool.Allocated {
		if alloc {
			allocated++
		}
	}

	available := total - allocated

	return map[string]interface{}{
		"total":     total,
		"allocated": allocated,
		"available": available,
		"usage":     float64(allocated) / float64(total) * 100,
	}, nil
}

// countIPsInSubnet counts the number of IP addresses in a subnet.
// It calculates the total number of addresses based on the subnet mask.
//
// Parameters:
//   - subnet: The subnet to count IP addresses for
//
// Returns:
//   - int: The number of IP addresses in the subnet
func (im *IsolationManager) countIPsInSubnet(subnet *net.IPNet) int {
	ones, bits := subnet.Mask.Size()
	return 1 << (bits - ones)
}