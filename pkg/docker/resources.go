// Package docker provides comprehensive Docker resource management functionality for the MCP sandbox.
// This package implements resource monitoring, limit enforcement, and usage tracking for containers.
// It includes real-time resource usage monitoring, configurable resource limits, and violation detection
// to ensure containers operate within their allocated resource boundaries.
package docker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
)

// ResourceUsage represents comprehensive resource usage statistics for a container.
// This struct stores detailed information about a container's resource consumption
// including CPU, memory, network, block I/O, and process usage. It provides a
// snapshot of resource utilization at a specific point in time and is used for
// monitoring, analysis, and resource management decisions.
//
// TODO: Add support for GPU usage and custom resource metrics
type ResourceUsage struct {
	ContainerID    string    `json:"containerId"`    // Unique identifier of the container
	CPUUsage       float64   `json:"cpuUsage"`       // CPU usage percentage (0-100)
	MemoryUsage    uint64    `json:"memoryUsage"`    // Memory usage in bytes
	MemoryLimit    uint64    `json:"memoryLimit"`    // Memory limit in bytes
	MemoryPercent  float64   `json:"memoryPercent"`  // Memory usage percentage (0-100)
	NetworkRxBytes uint64    `json:"networkRxBytes"` // Total network bytes received
	NetworkTxBytes uint64    `json:"networkTxBytes"` // Total network bytes transmitted
	BlockReadBytes uint64    `json:"blockReadBytes"` // Total block I/O bytes read
	BlockWriteBytes uint64   `json:"blockWriteBytes"`// Total block I/O bytes written
	PIDs           uint64    `json:"pids"`           // Number of running processes
	Timestamp      time.Time `json:"timestamp"`      // Timestamp when usage was recorded
}

// ResourceLimit represents configurable resource limits for a container.
// This struct defines the resource boundaries that a container must operate within.
// These limits are enforced by the Docker daemon and help ensure fair resource
// allocation and prevent individual containers from consuming excessive system resources.
//
// TODO: Add support for GPU limits and custom resource constraints
type ResourceLimit struct {
	CPUShares      int64   `json:"cpuShares"`      // CPU shares (relative weight)
	Memory         int64   `json:"memory"`         // Memory limit in bytes
	MemorySwap     int64   `json:"memorySwap"`     // Memory + swap limit in bytes
	MemorySwappiness int64  `json:"memorySwappiness"` // Memory swappiness (0-100)
	CPUQuota       int64   `json:"cpuQuota"`       // CPU quota in microseconds
	CPUPeriod      int64   `json:"cpuPeriod"`      // CPU period in microseconds
	BlkioWeight    uint16  `json:"blkioWeight"`    // Block I/O weight (10-1000)
	PIDsLimit      int64   `json:"pidsLimit"`      // Maximum number of processes
}

// ResourceMonitor handles real-time monitoring of resource usage for containers.
// This struct manages concurrent monitoring goroutines for multiple containers,
// collecting resource usage statistics at configurable intervals. It provides
// methods for starting and stopping monitoring, and handles the collection
// and recording of resource usage metrics.
//
// TODO: Add support for custom monitoring intervals and adaptive sampling
type ResourceMonitor struct {
	client    *DockerClient         // Docker client for API operations
	logger    *logging.Logger       // Logger for monitoring operations
	config    *config.DockerConfig  // Docker configuration settings
	metrics   *metrics.MetricsCollector // Metrics collector for recording usage data
	monitors  map[string]context.CancelFunc // Map of container ID to cancel functions
	mutex     sync.RWMutex          // Mutex for thread-safe monitor access
}

// ResourceManager provides comprehensive resource management for Docker containers.
// This struct combines resource limit management with real-time monitoring capabilities.
// It handles setting and enforcing resource limits, tracking resource usage, and
// detecting resource violations. The manager maintains a cache of resource limits
// for each container and provides methods for querying and updating these limits.
//
// TODO: Add support for dynamic resource allocation and auto-scaling
type ResourceManager struct {
	client    *DockerClient         // Docker client for API operations
	logger    *logging.Logger       // Logger for resource management operations
	config    *config.DockerConfig  // Docker configuration settings
	metrics   *metrics.MetricsCollector // Metrics collector for tracking operations
	monitor   *ResourceMonitor      // Resource monitor for real-time usage tracking
	resources map[string]*ResourceLimit // Cache of resource limits by container ID
	mutex     sync.RWMutex          // Mutex for thread-safe resource limit access
}

// NewResourceManager creates and initializes a new ResourceManager instance.
// This function sets up a ResourceManager with the provided dependencies including
// the Docker client, configuration, logger, and metrics collector. It initializes
// the internal resource monitor and prepares the manager for handling resource
// limits and monitoring for containers.
//
// Parameters:
//   - client: Docker client for API operations
//   - cfg: Docker configuration settings
//   - logger: Logger for resource management operations
//   - metrics: Metrics collector for tracking operations
//
// Returns:
//   - *ResourceManager: Initialized resource manager instance
func NewResourceManager(client *DockerClient, cfg *config.DockerConfig, logger *logging.Logger, metrics *metrics.MetricsCollector) *ResourceManager {
	// Initialize resource manager with dependencies
	// TODO: Add support for validation of configuration parameters
	rm := &ResourceManager{
		client:    client,
		logger:    logger,
		config:    cfg,
		metrics:   metrics,
		resources: make(map[string]*ResourceLimit),
	}

	// Initialize resource monitor for real-time usage tracking
	// TODO: Add support for custom monitor configuration options
	rm.monitor = NewResourceMonitor(client, cfg, logger, metrics)

	logger.Info("Resource manager initialized successfully")
	return rm
}

// NewResourceMonitor creates and initializes a new ResourceMonitor instance.
// This function sets up a ResourceMonitor with the provided dependencies and
// prepares it for monitoring resource usage of containers. The monitor maintains
// a map of active monitoring goroutines and provides methods for starting and
// stopping monitoring for individual containers.
//
// Parameters:
//   - client: Docker client for API operations
//   - cfg: Docker configuration settings
//   - logger: Logger for monitoring operations
//   - metrics: Metrics collector for recording usage data
//
// Returns:
//   - *ResourceMonitor: Initialized resource monitor instance
func NewResourceMonitor(client *DockerClient, cfg *config.DockerConfig, logger *logging.Logger, metrics *metrics.MetricsCollector) *ResourceMonitor {
	// Initialize resource monitor with dependencies
	// TODO: Add support for custom monitoring intervals and thresholds
	rm := &ResourceMonitor{
		client:   client,
		logger:   logger,
		config:   cfg,
		metrics:  metrics,
		monitors: make(map[string]context.CancelFunc),
	}

	logger.Info("Resource monitor initialized successfully")
	return rm
}

// SetResourceLimits sets and validates resource limits for a container.
// This method validates the provided resource limits to ensure they are within
// acceptable ranges, then stores them in the resource manager's cache. The limits
// are not automatically applied to the container but can be enforced using the
// EnforceResourceLimits method.
//
// Parameters:
//   - containerID: ID of the container to set limits for
//   - limits: Resource limits to set for the container
//
// Returns:
//   - error: Error if setting resource limits fails
func (rm *ResourceManager) SetResourceLimits(containerID string, limits *ResourceLimit) error {
	rm.logger.Debugf("Setting resource limits for container %s", containerID)

	// Validate resource limits before storing them
	// TODO: Add support for container-specific limit validation
	if err := rm.validateResourceLimits(limits); err != nil {
		return fmt.Errorf("invalid resource limits: %w", err)
	}

	// Store validated limits in thread-safe cache
	// TODO: Add support for persistent storage of resource limits
	rm.mutex.Lock()
	rm.resources[containerID] = limits
	rm.mutex.Unlock()

	rm.logger.Debugf("Set resource limits for container %s", containerID)
	return nil
}

// GetResourceLimits retrieves the resource limits for a container.
// This method retrieves the resource limits that were previously set for a container.
// The operation is thread-safe and uses a read lock to allow concurrent access
// to the resource limits cache.
//
// Parameters:
//   - containerID: ID of the container to get limits for
//
// Returns:
//   - *ResourceLimit: Resource limits for the container if found
//   - error: Error if no resource limits are found for the container
func (rm *ResourceManager) GetResourceLimits(containerID string) (*ResourceLimit, error) {
	// Acquire read lock for thread-safe cache access
	// TODO: Add support for default limits fallback
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	// Retrieve resource limits from cache
	limits, exists := rm.resources[containerID]
	if !exists {
		return nil, fmt.Errorf("resource limits not found for container %s", containerID)
	}

	return limits, nil
}

// RemoveResourceLimits removes the resource limits for a container.
// This method removes the resource limits for a container from the manager's cache.
// This does not affect any limits that may already be applied to the container
// in the Docker daemon. The operation is thread-safe and uses a write lock.
//
// Parameters:
//   - containerID: ID of the container to remove limits for
//
// Returns:
//   - error: Error if removing resource limits fails (always returns nil)
func (rm *ResourceManager) RemoveResourceLimits(containerID string) error {
	rm.logger.Debugf("Removing resource limits for container %s", containerID)

	// Remove resource limits from thread-safe cache
	// TODO: Add support for cascading removal of applied limits
	rm.mutex.Lock()
	delete(rm.resources, containerID)
	rm.mutex.Unlock()

	rm.logger.Debugf("Removed resource limits for container %s", containerID)
	return nil
}

// StartMonitoring begins monitoring resource usage for a container.
// This method verifies that the container exists and then starts a monitoring
// goroutine that periodically collects resource usage statistics. The monitoring
// runs at the specified interval and continues until explicitly stopped.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to monitor
//   - interval: Time interval between resource usage collections
//
// Returns:
//   - error: Error if starting monitoring fails
func (rm *ResourceManager) StartMonitoring(ctx context.Context, containerID string, interval time.Duration) error {
	rm.logger.Debugf("Starting resource monitoring for container %s", containerID)

	// Verify that the container exists in Docker daemon
	// TODO: Add support for automatic container creation if not found
	if _, err := rm.client.GetContainer(ctx, containerID); err != nil {
		return fmt.Errorf("failed to get container: %w", err)
	}

	// Delegate monitoring to the resource monitor instance
	// TODO: Add support for custom monitoring configurations
	if err := rm.monitor.StartMonitoring(ctx, containerID, interval); err != nil {
		return fmt.Errorf("failed to start monitoring: %w", err)
	}

	rm.logger.Debugf("Started resource monitoring for container %s", containerID)
	return nil
}

// StopMonitoring ceases monitoring resource usage for a container.
// This method stops the monitoring goroutine for the specified container and
// cleans up any associated resources. The method is idempotent and safe to
// call multiple times or on containers that are not being monitored.
//
// Parameters:
//   - containerID: ID of the container to stop monitoring for
func (rm *ResourceManager) StopMonitoring(containerID string) {
	rm.logger.Debugf("Stopping resource monitoring for container %s", containerID)

	// Delegate monitoring stop to the resource monitor instance
	// TODO: Add support for graceful shutdown with final statistics collection
	rm.monitor.StopMonitoring(containerID)

	rm.logger.Debugf("Stopped resource monitoring for container %s", containerID)
}

// GetResourceUsage retrieves current resource usage statistics for a container.
// This method fetches the latest resource usage statistics from the Docker daemon
// and parses them into a structured ResourceUsage object. This provides a
// snapshot of the container's current resource consumption.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to get usage statistics for
//
// Returns:
//   - *ResourceUsage: Current resource usage statistics
//   - error: Error if getting resource usage fails
func (rm *ResourceManager) GetResourceUsage(ctx context.Context, containerID string) (*ResourceUsage, error) {
	rm.logger.Debugf("Getting resource usage for container %s", containerID)

	// Fetch container statistics from Docker daemon
	// TODO: Add support for cached statistics with configurable TTL
	stats, err := rm.client.GetContainerStats(ctx, containerID, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get container stats: %w", err)
	}

	// Parse raw statistics into structured usage data
	// TODO: Add support for custom metric calculations and aggregations
	usage := rm.parseContainerStats(containerID, stats)

	rm.logger.Debugf("Got resource usage for container %s", containerID)
	return usage, nil
}

// GetDefaultResourceLimits returns the default resource limits from configuration.
// This method creates a ResourceLimit struct populated with the default values
// from the Docker configuration. These defaults are used when no specific limits
// are set for a container or as a fallback for unspecified limit values.
//
// Returns:
//   - *ResourceLimit: Default resource limits from configuration
func (rm *ResourceManager) GetDefaultResourceLimits() *ResourceLimit {
	// Create resource limit struct with configuration defaults
	// TODO: Add support for dynamic default calculation based on system resources
	return &ResourceLimit{
		CPUShares:      rm.config.DefaultCPUShares,
		Memory:         rm.config.DefaultMemoryLimit,
		MemorySwap:     rm.config.DefaultMemorySwapLimit,
		CPUQuota:       rm.config.DefaultCPUQuota,
		CPUPeriod:      rm.config.DefaultCPUPeriod,
		BlkioWeight:    rm.config.DefaultBlkioWeight,
		PIDsLimit:      rm.config.DefaultPIDsLimit,
	}
}

// validateResourceLimits validates resource limits against acceptable ranges.
// This method checks that all resource limit values are within their acceptable
// ranges according to Docker specifications. This ensures that invalid or
// potentially harmful resource limits are not applied to containers.
//
// Parameters:
//   - limits: Resource limits to validate
//
// Returns:
//   - error: Error if any resource limit is invalid
func (rm *ResourceManager) validateResourceLimits(limits *ResourceLimit) error {
	// Validate CPU shares (0-1024, relative weight)
	// TODO: Add support for platform-specific validation ranges
	if limits.CPUShares < 0 || limits.CPUShares > 1024 {
		return fmt.Errorf("invalid CPU shares: %d", limits.CPUShares)
	}

	// Validate memory limit (must be non-negative)
	// TODO: Add support for validating against available system memory
	if limits.Memory < 0 {
		return fmt.Errorf("invalid memory limit: %d", limits.Memory)
	}

	// Validate memory swap limit (must be non-negative)
	// TODO: Add support for swap validation with memory constraints
	if limits.MemorySwap < 0 {
		return fmt.Errorf("invalid memory swap limit: %d", limits.MemorySwap)
	}

	// Validate CPU quota (must be non-negative)
	// TODO: Add support for quota validation with period constraints
	if limits.CPUQuota < 0 {
		return fmt.Errorf("invalid CPU quota: %d", limits.CPUQuota)
	}

	// Validate CPU period (must be non-negative)
	// TODO: Add support for period validation with valid range checks
	if limits.CPUPeriod < 0 {
		return fmt.Errorf("invalid CPU period: %d", limits.CPUPeriod)
	}

	// Validate block I/O weight (10-1000, relative weight)
	// TODO: Add support for platform-specific weight validation
	if limits.BlkioWeight < 0 || limits.BlkioWeight > 1000 {
		return fmt.Errorf("invalid blkio weight: %d", limits.BlkioWeight)
	}

	// Validate PIDs limit (must be non-negative)
	// TODO: Add support for system-specific PIDs validation
	if limits.PIDsLimit < 0 {
		return fmt.Errorf("invalid PIDs limit: %d", limits.PIDsLimit)
	}

	return nil
}

// parseContainerStats parses raw Docker container statistics into a structured ResourceUsage object.
// This method processes the detailed statistics provided by the Docker API and computes
// meaningful metrics including CPU usage percentage, memory usage percentage, and
// aggregated network and block I/O usage across all available interfaces.
//
// Parameters:
//   - containerID: ID of the container the statistics belong to
//   - stats: Raw container statistics from Docker API
//
// Returns:
//   - *ResourceUsage: Parsed and calculated resource usage statistics
func (rm *ResourceManager) parseContainerStats(containerID string, stats *types.StatsJSON) *ResourceUsage {
	// Calculate CPU usage percentage from raw CPU statistics
	// TODO: Add support for more accurate CPU usage calculation methods
	cpuUsage := rm.calculateCPUUsage(stats)
	
	// Extract memory usage and calculate percentage usage
	// TODO: Add support for memory usage breakdown by type (cache, buffer, etc.)
	memoryUsage := stats.Memory.Usage
	memoryLimit := stats.Memory.Limit
	memoryPercent := float64(memoryUsage) / float64(memoryLimit) * 100

	// Aggregate network usage across all network interfaces
	// TODO: Add support for per-interface network statistics
	var networkRxBytes, networkTxBytes uint64
	for _, network := range stats.Networks {
		networkRxBytes += network.RxBytes
		networkTxBytes += network.TxBytes
	}

	// Aggregate block I/O usage across all block devices
	// TODO: Add support for per-device block I/O statistics
	var blockReadBytes, blockWriteBytes uint64
	for _, block := range stats.BlkioStats.IoServiceBytesRecursive {
		if block.Op == "Read" {
			blockReadBytes += block.Value
		} else if block.Op == "Write" {
			blockWriteBytes += block.Value
		}
	}

	// Return structured resource usage with calculated metrics
	// TODO: Add support for additional resource metrics and custom calculations
	return &ResourceUsage{
		ContainerID:     containerID,
		CPUUsage:        cpuUsage,
		MemoryUsage:     memoryUsage,
		MemoryLimit:     memoryLimit,
		MemoryPercent:   memoryPercent,
		NetworkRxBytes:  networkRxBytes,
		NetworkTxBytes:  networkTxBytes,
		BlockReadBytes:  blockReadBytes,
		BlockWriteBytes: blockWriteBytes,
		PIDs:            stats.PidsStats.Current,
		Timestamp:       time.Now(),
	}
}

// calculateCPUUsage calculates CPU usage percentage from Docker container statistics.
// This method computes the CPU usage percentage by comparing the difference in CPU
// usage between two consecutive measurements. The calculation takes into account
// the number of CPU cores and provides a percentage value between 0 and 100.
//
// Parameters:
//   - stats: Container statistics containing current and previous CPU usage data
//
// Returns:
//   - float64: CPU usage percentage (0-100)
func (rm *ResourceManager) calculateCPUUsage(stats *types.StatsJSON) float64 {
	// Calculate CPU and system usage deltas between measurements
	// TODO: Add support for more sophisticated CPU usage calculation algorithms
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage - stats.PreCPUStats.SystemUsage)
	
	// Calculate CPU usage percentage if deltas are valid
	// TODO: Add support for weighted CPU usage calculation
	if systemDelta > 0.0 && cpuDelta > 0.0 {
		cpuPercent := (cpuDelta / systemDelta) * float64(len(stats.CPUStats.CPUUsage.PercpuUsage)) * 100.0
		return cpuPercent
	}
	
	// Return 0 if calculation is not possible
	return 0.0
}

// StartMonitoring begins monitoring resource usage for a container.
// This method creates a new monitoring goroutine for the specified container
// that periodically collects resource usage statistics. It maintains a cancel
// function that can be used to stop the monitoring later. The method is
// thread-safe and prevents duplicate monitoring for the same container.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to monitor
//   - interval: Time interval between resource usage collections
//
// Returns:
//   - error: Error if starting monitoring fails
func (rm *ResourceMonitor) StartMonitoring(ctx context.Context, containerID string, interval time.Duration) error {
	// Acquire write lock for thread-safe monitor management
	// TODO: Add support for concurrent monitoring with shared contexts
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	// Check if container is already being monitored
	// TODO: Add support for reconfiguring existing monitoring
	if _, exists := rm.monitors[containerID]; exists {
		return fmt.Errorf("container %s is already being monitored", containerID)
	}

	// Create child context for monitoring goroutine
	// TODO: Add support for custom context with timeouts and deadlines
	monitorCtx, cancel := context.WithCancel(ctx)

	// Store cancel function for later cleanup
	// TODO: Add support for monitor metadata and configuration
	rm.monitors[containerID] = cancel

	// Start monitoring goroutine for resource collection
	// TODO: Add support for goroutine pool and resource cleanup
	go rm.monitorContainer(monitorCtx, containerID, interval)

	rm.logger.Debugf("Started monitoring for container %s", containerID)
	return nil
}

// StopMonitoring ceases monitoring resource usage for a container.
// This method stops the monitoring goroutine for the specified container by
// canceling its context and cleans up the associated resources. The method
// is idempotent and safe to call multiple times or on containers that are
// not being monitored.
//
// Parameters:
//   - containerID: ID of the container to stop monitoring for
func (rm *ResourceMonitor) StopMonitoring(containerID string) {
	// Acquire write lock for thread-safe monitor management
	// TODO: Add support for graceful shutdown with final statistics collection
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	// Retrieve cancel function for the container
	// TODO: Add support for monitoring status verification
	cancel, exists := rm.monitors[containerID]
	if !exists {
		return
	}

	// Cancel the monitoring goroutine's context
	// TODO: Add support for waiting for goroutine termination
	cancel()

	// Remove the container from active monitors
	// TODO: Add support for monitor state cleanup and resource release
	delete(rm.monitors, containerID)

	rm.logger.Debugf("Stopped monitoring for container %s", containerID)
}

// monitorContainer runs the monitoring loop for a container's resource usage.
// This method runs as a goroutine and periodically collects resource usage
// statistics for a container. It processes the statistics, records metrics,
// and checks for resource violations. The loop continues until the context
// is canceled or the monitoring is stopped.
//
// Parameters:
//   - ctx: Context for monitoring cancellation
//   - containerID: ID of the container to monitor
//   - interval: Time interval between resource usage collections
func (rm *ResourceMonitor) monitorContainer(ctx context.Context, containerID string, interval time.Duration) {
	// Create ticker for periodic resource collection
	// TODO: Add support for adaptive intervals based on resource usage patterns
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Main monitoring loop with context cancellation support
	// TODO: Add support for pause/resume functionality
	for {
		select {
		case <-ctx.Done():
			// Context was canceled, stop monitoring
			rm.logger.Debugf("Monitoring stopped for container %s", containerID)
			return
		case <-ticker.C:
			// Time to collect resource usage statistics
			// TODO: Add support for asynchronous collection with timeout
			stats, err := rm.client.GetContainerStats(ctx, containerID, false)
			if err != nil {
				rm.logger.Warnf("Failed to get stats for container %s: %v", containerID, err)
				continue
			}

			// Parse raw statistics into structured usage data
			// TODO: Add support for custom metric calculations and aggregations
			usage := rm.parseContainerStats(containerID, stats)

			// Record resource usage metrics for monitoring and analysis
			// TODO: Add support for metric filtering and conditional recording
			rm.recordMetrics(containerID, usage)

			// Check for resource usage violations and alert if necessary
			// TODO: Add support for custom violation rules and actions
			rm.checkResourceViolations(containerID, usage)
		}
	}
}

// parseContainerStats parses raw Docker container statistics into a structured ResourceUsage object.
// This method processes the detailed statistics provided by the Docker API and computes
// meaningful metrics including CPU usage percentage, memory usage percentage, and
// aggregated network and block I/O usage across all available interfaces.
//
// Parameters:
//   - containerID: ID of the container the statistics belong to
//   - stats: Raw container statistics from Docker API
//
// Returns:
//   - *ResourceUsage: Parsed and calculated resource usage statistics
func (rm *ResourceMonitor) parseContainerStats(containerID string, stats *types.StatsJSON) *ResourceUsage {
	// Calculate CPU usage percentage from raw CPU statistics
	// TODO: Add support for more accurate CPU usage calculation methods
	cpuUsage := rm.calculateCPUUsage(stats)
	
	// Extract memory usage and calculate percentage usage
	// TODO: Add support for memory usage breakdown by type (cache, buffer, etc.)
	memoryUsage := stats.Memory.Usage
	memoryLimit := stats.Memory.Limit
	memoryPercent := float64(memoryUsage) / float64(memoryLimit) * 100

	// Aggregate network usage across all network interfaces
	// TODO: Add support for per-interface network statistics
	var networkRxBytes, networkTxBytes uint64
	for _, network := range stats.Networks {
		networkRxBytes += network.RxBytes
		networkTxBytes += network.TxBytes
	}

	// Aggregate block I/O usage across all block devices
	// TODO: Add support for per-device block I/O statistics
	var blockReadBytes, blockWriteBytes uint64
	for _, block := range stats.BlkioStats.IoServiceBytesRecursive {
		if block.Op == "Read" {
			blockReadBytes += block.Value
		} else if block.Op == "Write" {
			blockWriteBytes += block.Value
		}
	}

	// Return structured resource usage with calculated metrics
	// TODO: Add support for additional resource metrics and custom calculations
	return &ResourceUsage{
		ContainerID:     containerID,
		CPUUsage:        cpuUsage,
		MemoryUsage:     memoryUsage,
		MemoryLimit:     memoryLimit,
		MemoryPercent:   memoryPercent,
		NetworkRxBytes:  networkRxBytes,
		NetworkTxBytes:  networkTxBytes,
		BlockReadBytes:  blockReadBytes,
		BlockWriteBytes: blockWriteBytes,
		PIDs:            stats.PidsStats.Current,
		Timestamp:       time.Now(),
	}
}

// calculateCPUUsage calculates CPU usage percentage from Docker container statistics.
// This method computes the CPU usage percentage by comparing the difference in CPU
// usage between two consecutive measurements. The calculation takes into account
// the number of CPU cores and provides a percentage value between 0 and 100.
//
// Parameters:
//   - stats: Container statistics containing current and previous CPU usage data
//
// Returns:
//   - float64: CPU usage percentage (0-100)
func (rm *ResourceMonitor) calculateCPUUsage(stats *types.StatsJSON) float64 {
	// Calculate CPU and system usage deltas between measurements
	// TODO: Add support for more sophisticated CPU usage calculation algorithms
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage - stats.PreCPUStats.SystemUsage)
	
	// Calculate CPU usage percentage if deltas are valid
	// TODO: Add support for weighted CPU usage calculation
	if systemDelta > 0.0 && cpuDelta > 0.0 {
		cpuPercent := (cpuDelta / systemDelta) * float64(len(stats.CPUStats.CPUUsage.PercpuUsage)) * 100.0
		return cpuPercent
	}
	
	// Return 0 if calculation is not possible
	return 0.0
}

// recordMetrics records resource usage metrics for monitoring and analysis.
// This method records various resource usage metrics including CPU, memory, network,
// block I/O, and process counts to the metrics collector. These metrics can be used
// for monitoring, alerting, and capacity planning.
//
// Parameters:
//   - containerID: ID of the container the metrics belong to
//   - usage: Resource usage statistics to record as metrics
func (rm *ResourceMonitor) recordMetrics(containerID string, usage *ResourceUsage) {
	// Record CPU usage percentage for monitoring and analysis
	// TODO: Add support for custom CPU metric labels and dimensions
	rm.metrics.RecordDockerCPUUsage(containerID, usage.CPUUsage)

	// Record memory usage in bytes for capacity planning
	// TODO: Add support for memory usage breakdown metrics
	rm.metrics.RecordDockerMemoryUsage(containerID, float64(usage.MemoryUsage))

	// Record network traffic statistics for bandwidth monitoring
	// TODO: Add support for per-interface network metrics
	rm.metrics.RecordDockerNetworkUsage(containerID, float64(usage.NetworkRxBytes), float64(usage.NetworkTxBytes))

	// Record block I/O statistics for storage performance monitoring
	// TODO: Add support for per-device block I/O metrics
	rm.metrics.RecordDockerBlockIOUsage(containerID, float64(usage.BlockReadBytes), float64(usage.BlockWriteBytes))

	// Record process count for monitoring container activity
	// TODO: Add support for process state and health metrics
	rm.metrics.RecordDockerPIDsUsage(containerID, float64(usage.PIDs))
}

// checkResourceViolations checks for resource usage violations against configured thresholds.
// This method compares the current resource usage against configured maximum thresholds
// and records violations when usage exceeds these limits. Violations are logged as
// warnings and recorded as metrics for alerting and analysis.
//
// Parameters:
//   - containerID: ID of the container to check for violations
//   - usage: Current resource usage statistics to check against thresholds
func (rm *ResourceMonitor) checkResourceViolations(containerID string, usage *ResourceUsage) {
	// Check CPU usage against configured maximum threshold
	// TODO: Add support for adaptive CPU thresholds based on workload patterns
	if usage.CPUUsage > rm.config.MaxCPUUsage {
		rm.logger.Warnf("CPU usage violation for container %s: %.2f%%", containerID, usage.CPUUsage)
		rm.metrics.RecordDockerResourceViolation(containerID, "cpu", usage.CPUUsage)
	}

	// Check memory usage percentage against configured maximum threshold
	// TODO: Add support for absolute memory limit violations
	if usage.MemoryPercent > rm.config.MaxMemoryUsage {
		rm.logger.Warnf("Memory usage violation for container %s: %.2f%%", containerID, usage.MemoryPercent)
		rm.metrics.RecordDockerResourceViolation(containerID, "memory", usage.MemoryPercent)
	}

	// Check process count against configured maximum threshold
	// TODO: Add support for process rate of change violations
	if usage.PIDs > uint64(rm.config.MaxPIDs) {
		rm.logger.Warnf("PIDs usage violation for container %s: %d", containerID, usage.PIDs)
		rm.metrics.RecordDockerResourceViolation(containerID, "pids", float64(usage.PIDs))
	}
}

// IsMonitoring checks if a container is currently being monitored for resource usage.
// This method provides a thread-safe way to check if a container's resource usage
// is being actively monitored. It uses a read lock to allow concurrent access
// to the monitors map without blocking other readers.
//
// Parameters:
//   - containerID: ID of the container to check monitoring status for
//
// Returns:
//   - bool: True if the container is being monitored, false otherwise
func (rm *ResourceMonitor) IsMonitoring(containerID string) bool {
	// Acquire read lock for thread-safe monitor status check
	// TODO: Add support for monitoring status with additional metadata
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	// Check if container exists in active monitors map
	// TODO: Add support for monitoring state verification
	_, exists := rm.monitors[containerID]
	return exists
}

// GetMonitoredContainers returns a list of all containers currently being monitored.
// This method provides a thread-safe way to retrieve the IDs of all containers
// whose resource usage is being actively monitored. It uses a read lock to ensure
// consistency of the returned list without blocking other readers.
//
// Returns:
//   - []string: Slice of container IDs that are currently being monitored
func (rm *ResourceMonitor) GetMonitoredContainers() []string {
	// Acquire read lock for thread-safe monitor list retrieval
	// TODO: Add support for filtered monitors by status or criteria
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	// Pre-allocate slice with capacity for all monitored containers
	// TODO: Add support for sorted or paginated results
	containers := make([]string, 0, len(rm.monitors))
	for containerID := range rm.monitors {
		containers = append(containers, containerID)
	}

	return containers
}

// StopAllMonitoring stops monitoring resource usage for all containers.
// This method cancels all active monitoring goroutines and cleans up the
// associated resources. It is typically used during graceful shutdown or
// when the monitoring service needs to be completely reset.
func (rm *ResourceMonitor) StopAllMonitoring() {
	// Acquire write lock for thread-safe monitor cleanup
	// TODO: Add support for graceful shutdown with final statistics collection
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	// Iterate through all active monitors and cancel each one
	// TODO: Add support for concurrent cancellation with goroutine pool
	for containerID, cancel := range rm.monitors {
		cancel()
		delete(rm.monitors, containerID)
	}

	rm.logger.Info("Stopped monitoring all containers")
}

// UpdateResourceLimits updates resource limits for a container in the cache.
// This method validates the provided resource limits and updates them in the
// resource manager's cache. Note that this only updates the cached limits and
// does not automatically apply them to the container. Use EnforceResourceLimits
// to apply the limits to the container.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to update limits for
//   - limits: New resource limits to set for the container
//
// Returns:
//   - error: Error if updating resource limits fails
func (rm *ResourceManager) UpdateResourceLimits(ctx context.Context, containerID string, limits *ResourceLimit) error {
	rm.logger.Debugf("Updating resource limits for container %s", containerID)

	// Validate resource limits before updating them
	// TODO: Add support for incremental limit updates and validation
	if err := rm.validateResourceLimits(limits); err != nil {
		return fmt.Errorf("invalid resource limits: %w", err)
	}

	// Update limits in thread-safe cache
	// TODO: Add support for persistent storage of resource limits
	rm.mutex.Lock()
	rm.resources[containerID] = limits
	rm.mutex.Unlock()

	rm.logger.Debugf("Updated resource limits for container %s", containerID)
	return nil
}

// EnforceResourceLimits applies resource limits to a container via the Docker daemon.
// This method retrieves the resource limits for a container from the cache and
// applies them to the container using the Docker API. The limits are enforced
// by the Docker daemon and take effect immediately.
//
// Parameters:
//   - ctx: Context for operation cancellation
//   - containerID: ID of the container to enforce limits for
//
// Returns:
//   - error: Error if enforcing resource limits fails
func (rm *ResourceManager) EnforceResourceLimits(ctx context.Context, containerID string) error {
	rm.logger.Debugf("Enforcing resource limits for container %s", containerID)

	// Retrieve resource limits from cache
	// TODO: Add support for default limits if none are set
	limits, err := rm.GetResourceLimits(containerID)
	if err != nil {
		return fmt.Errorf("failed to get resource limits: %w", err)
	}

	// Create container update configuration with resource limits
	// TODO: Add support for additional resource constraints and settings
	updateConfig := types.ContainerUpdateConfig{
		RestartPolicy: "",
		Resources: types.Resources{
			CPUShares:     limits.CPUShares,
			Memory:        limits.Memory,
			MemorySwap:    limits.MemorySwap,
			CPUQuota:      limits.CPUQuota,
			CPUPeriod:     limits.CPUPeriod,
			BlkioWeight:   limits.BlkioWeight,
			PidsLimit:     limits.PIDsLimit,
		},
	}

	// Apply resource limits to container via Docker daemon
	// TODO: Add support for rollback on enforcement failure
	if err := rm.client.UpdateContainer(ctx, containerID, updateConfig); err != nil {
		return fmt.Errorf("failed to update container: %w", err)
	}

	rm.logger.Debugf("Enforced resource limits for container %s", containerID)
	return nil
}