// Package metrics provides a comprehensive metrics collection system for the MCP Docker Sandbox Server.
// It uses Prometheus for metrics collection and exposes metrics for monitoring server performance,
// Docker operations, session management, command execution, file operations, and resource usage.
package metrics

import (
	"sync" // Import for mutual exclusion locks
	"time" // Import for time-related operations

	"github.com/prometheus/client_golang/prometheus" // Import for Prometheus metrics
	"github.com/prometheus/client_golang/prometheus/promauto" // Import for automatic Prometheus metrics registration
)

// MetricsCollector represents a metrics collection system
// It encapsulates all Prometheus metrics for the MCP Docker Sandbox Server
type MetricsCollector struct {
	namespace string // Namespace for all metrics
	subsystem string // Subsystem for all metrics

	// Server metrics for tracking HTTP server operations
	serverRequestsTotal      *prometheus.CounterVec // Counter for total server requests
	serverRequestDuration    *prometheus.HistogramVec // Histogram for request duration
	serverActiveConnections  prometheus.Gauge // Gauge for active connections
	serverErrorsTotal       *prometheus.CounterVec // Counter for server errors

	// Docker metrics for tracking container operations
	dockerContainersTotal   prometheus.Gauge // Gauge for total containers created
	dockerContainersActive  prometheus.Gauge // Gauge for active containers
	dockerContainerDuration *prometheus.HistogramVec // Histogram for container lifecycle duration
	dockerErrorsTotal       *prometheus.CounterVec // Counter for Docker errors

	// Session metrics for tracking user sessions
	sessionsTotal     prometheus.Gauge // Gauge for total sessions created
	sessionsActive    prometheus.Gauge // Gauge for active sessions
	sessionsDuration  *prometheus.HistogramVec // Histogram for session duration
	sessionsErrors    *prometheus.CounterVec // Counter for session errors

	// Execution metrics for tracking command execution
	executionsTotal     *prometheus.CounterVec // Counter for total executions
	executionDuration   *prometheus.HistogramVec // Histogram for execution duration
	executionErrors     *prometheus.CounterVec // Counter for execution errors
	executionTimeouts   *prometheus.CounterVec // Counter for execution timeouts

	// File operation metrics for tracking file transfers
	fileOperationsTotal  *prometheus.CounterVec // Counter for total file operations
	fileOperationErrors  *prometheus.CounterVec // Counter for file operation errors
	fileTransferBytes    *prometheus.HistogramVec // Histogram for file transfer sizes

	// Resource metrics for tracking container resource usage
	resourceMemoryUsage  *prometheus.GaugeVec // Gauge for memory usage
	resourceCPUUsage     *prometheus.GaugeVec // Gauge for CPU usage
	resourceDiskUsage    *prometheus.GaugeVec // Gauge for disk usage

	mutex sync.RWMutex // Mutex for thread-safe operations
}

// MetricsConfig holds configuration for the metrics collector
// It defines the parameters needed to configure the metrics collection system
type MetricsConfig struct {
	Enabled   bool // Whether metrics collection is enabled
	Path      string // Path for metrics endpoint
	Namespace string // Namespace for all metrics
	Subsystem string // Subsystem for all metrics
}

// NewMetricsCollector creates a new metrics collector with the given configuration
// This is the constructor for the MetricsCollector struct
func NewMetricsCollector(config *MetricsConfig) *MetricsCollector {
	// Return nil if metrics are disabled
	if !config.Enabled {
		return nil
	}

	// Create a new metrics collector
	collector := &MetricsCollector{
		namespace: config.Namespace,
		subsystem: config.Subsystem,
	}

	// Initialize all Prometheus metrics
	collector.initializeMetrics()

	return collector
}

// initializeMetrics sets up all Prometheus metrics
// This private method initializes all the metrics with appropriate labels and help text
func (m *MetricsCollector) initializeMetrics() {
	// Server metrics for tracking HTTP server operations
	// Create a counter for total server requests with method, endpoint, and status labels
	m.serverRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "server_requests_total",
			Help:      "Total number of server requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	// Create a histogram for request duration with method and endpoint labels
	m.serverRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "server_request_duration_seconds",
			Help:      "Duration of server requests",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// Create a gauge for active connections
	m.serverActiveConnections = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: m.namespace,
		Subsystem: m.subsystem,
		Name:      "server_active_connections",
		Help:      "Number of active server connections",
	})

	// Create a counter for server errors with type label
	m.serverErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "server_errors_total",
			Help:      "Total number of server errors",
		},
		[]string{"type"},
	)

	// Docker metrics for tracking container operations
	// Create a gauge for total containers created
	m.dockerContainersTotal = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: m.namespace,
		Subsystem: m.subsystem,
		Name:      "docker_containers_total",
		Help:      "Total number of Docker containers created",
	})

	// Create a gauge for active containers
	m.dockerContainersActive = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: m.namespace,
		Subsystem: m.subsystem,
		Name:      "docker_containers_active",
		Help:      "Number of active Docker containers",
	})

	// Create a histogram for container lifecycle duration with language label
	m.dockerContainerDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "docker_container_duration_seconds",
			Help:      "Duration of Docker container lifecycle",
			Buckets:   []float64{60, 300, 600, 1800, 3600}, // 1min, 5min, 10min, 30min, 1hour
		},
		[]string{"language"},
	)

	// Create a counter for Docker errors with operation and error_type labels
	m.dockerErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "docker_errors_total",
			Help:      "Total number of Docker-related errors",
		},
		[]string{"operation", "error_type"},
	)

	// Session metrics for tracking user sessions
	// Create a gauge for total sessions created
	m.sessionsTotal = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: m.namespace,
		Subsystem: m.subsystem,
		Name:      "sessions_total",
		Help:      "Total number of sessions created",
	})

	// Create a gauge for active sessions
	m.sessionsActive = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: m.namespace,
		Subsystem: m.subsystem,
		Name:      "sessions_active",
		Help:      "Number of active sessions",
	})

	// Create a histogram for session duration with language label
	m.sessionsDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "sessions_duration_seconds",
			Help:      "Duration of sessions",
			Buckets:   []float64{60, 300, 600, 1800, 3600}, // 1min, 5min, 10min, 30min, 1hour
		},
		[]string{"language"},
	)

	// Create a counter for session errors with operation and error_type labels
	m.sessionsErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "sessions_errors_total",
			Help:      "Total number of session-related errors",
		},
		[]string{"operation", "error_type"},
	)

	// Execution metrics for tracking command execution
	// Create a counter for total executions with language and command_type labels
	m.executionsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "executions_total",
			Help:      "Total number of command executions",
		},
		[]string{"language", "command_type"},
	)

	// Create a histogram for execution duration with language and exit_code labels
	m.executionDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "execution_duration_seconds",
			Help:      "Duration of command executions",
			Buckets:   prometheus.ExponentialBuckets(0.1, 2, 15), // 0.1s to ~1638s
		},
		[]string{"language", "exit_code"},
	)

	// Create a counter for execution errors with language and error_type labels
	m.executionErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "execution_errors_total",
			Help:      "Total number of execution errors",
		},
		[]string{"language", "error_type"},
	)

	// Create a counter for execution timeouts with language label
	m.executionTimeouts = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "execution_timeouts_total",
			Help:      "Total number of execution timeouts",
		},
		[]string{"language"},
	)

	// File operation metrics for tracking file transfers
	// Create a counter for total file operations with operation and direction labels
	m.fileOperationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "file_operations_total",
			Help:      "Total number of file operations",
		},
		[]string{"operation", "direction"}, // direction: "upload", "download"
	)

	// Create a counter for file operation errors with operation and error_type labels
	m.fileOperationErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "file_operation_errors_total",
			Help:      "Total number of file operation errors",
		},
		[]string{"operation", "error_type"},
	)

	// Create a histogram for file transfer sizes with direction label
	m.fileTransferBytes = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "file_transfer_bytes",
			Help:      "Size of file transfers in bytes",
			Buckets:   prometheus.ExponentialBuckets(1024, 2, 20), // 1KB to ~1GB
		},
		[]string{"direction"},
	)

	// Resource metrics for tracking container resource usage
	// Create a gauge vector for memory usage with container_id and language labels
	m.resourceMemoryUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "resource_memory_usage_bytes",
			Help:      "Memory usage in bytes",
		},
		[]string{"container_id", "language"},
	)

	// Create a gauge vector for CPU usage with container_id and language labels
	m.resourceCPUUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "resource_cpu_usage_percent",
			Help:      "CPU usage percentage",
		},
		[]string{"container_id", "language"},
	)

	// Create a gauge vector for disk usage with container_id and language labels
	m.resourceDiskUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: m.namespace,
			Subsystem: m.subsystem,
			Name:      "resource_disk_usage_bytes",
			Help:      "Disk usage in bytes",
		},
		[]string{"container_id", "language"},
	)
}

// Server metrics methods for tracking HTTP server operations

// RecordServerRequest records a server request
// This method increments the request counter and records the request duration
func (m *MetricsCollector) RecordServerRequest(method, endpoint, status string, duration time.Duration) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the request counter with method, endpoint, and status labels
	m.serverRequestsTotal.WithLabelValues(method, endpoint, status).Inc()
	// Record the request duration with method and endpoint labels
	m.serverRequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
}

// IncrementActiveConnections increments the active connections counter
// This method is called when a new connection is established
func (m *MetricsCollector) IncrementActiveConnections() {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the active connections gauge
	m.serverActiveConnections.Inc()
}

// DecrementActiveConnections decrements the active connections counter
// This method is called when a connection is closed
func (m *MetricsCollector) DecrementActiveConnections() {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Decrement the active connections gauge
	m.serverActiveConnections.Dec()
}

// RecordServerError records a server error
// This method increments the error counter with the specified error type
func (m *MetricsCollector) RecordServerError(errorType string) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the error counter with the error type label
	m.serverErrorsTotal.WithLabelValues(errorType).Inc()
}

// Docker metrics methods for tracking container operations

// IncrementDockerContainersTotal increments the total containers counter
// This method is called when a new container is created
func (m *MetricsCollector) IncrementDockerContainersTotal() {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the total containers gauge
	m.dockerContainersTotal.Inc()
}

// SetDockerContainersActive sets the number of active containers
// This method updates the active containers gauge with the specified count
func (m *MetricsCollector) SetDockerContainersActive(count int) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Set the active containers gauge to the specified count
	m.dockerContainersActive.Set(float64(count))
}

// RecordContainerDuration records the duration of a container
// This method records the container lifecycle duration with the specified language
func (m *MetricsCollector) RecordContainerDuration(language string, duration time.Duration) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Record the container duration with the language label
	m.dockerContainerDuration.WithLabelValues(language).Observe(duration.Seconds())
}

// RecordDockerError records a Docker error
// This method increments the Docker error counter with the specified operation and error type
func (m *MetricsCollector) RecordDockerError(operation, errorType string) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the Docker error counter with operation and error type labels
	m.dockerErrorsTotal.WithLabelValues(operation, errorType).Inc()
}

// Session metrics methods for tracking user sessions

// IncrementSessionsTotal increments the total sessions counter
// This method is called when a new session is created
func (m *MetricsCollector) IncrementSessionsTotal() {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the total sessions gauge
	m.sessionsTotal.Inc()
}

// SetSessionsActive sets the number of active sessions
// This method updates the active sessions gauge with the specified count
func (m *MetricsCollector) SetSessionsActive(count int) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Set the active sessions gauge to the specified count
	m.sessionsActive.Set(float64(count))
}

// RecordSessionDuration records the duration of a session
// This method records the session duration with the specified language
func (m *MetricsCollector) RecordSessionDuration(language string, duration time.Duration) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Record the session duration with the language label
	m.sessionsDuration.WithLabelValues(language).Observe(duration.Seconds())
}

// RecordSessionError records a session error
// This method increments the session error counter with the specified operation and error type
func (m *MetricsCollector) RecordSessionError(operation, errorType string) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the session error counter with operation and error type labels
	m.sessionsErrors.WithLabelValues(operation, errorType).Inc()
}

// Execution metrics methods for tracking command execution

// RecordExecution records a command execution
// This method increments the execution counter and records the execution duration
func (m *MetricsCollector) RecordExecution(language, commandType, exitCode string, duration time.Duration) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the execution counter with language and command type labels
	m.executionsTotal.WithLabelValues(language, commandType).Inc()
	// Record the execution duration with language and exit code labels
	m.executionDuration.WithLabelValues(language, exitCode).Observe(duration.Seconds())
}

// RecordExecutionError records an execution error
// This method increments the execution error counter with the specified language and error type
func (m *MetricsCollector) RecordExecutionError(language, errorType string) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the execution error counter with language and error type labels
	m.executionErrors.WithLabelValues(language, errorType).Inc()
}

// RecordExecutionTimeout records an execution timeout
// This method increments the execution timeout counter with the specified language
func (m *MetricsCollector) RecordExecutionTimeout(language string) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the execution timeout counter with the language label
	m.executionTimeouts.WithLabelValues(language).Inc()
}

// File operation metrics methods for tracking file transfers

// RecordFileOperation records a file operation
// This method increments the file operation counter and records the file transfer size
func (m *MetricsCollector) RecordFileOperation(operation, direction string, bytes int64) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the file operation counter with operation and direction labels
	m.fileOperationsTotal.WithLabelValues(operation, direction).Inc()
	// Record the file transfer size with the direction label
	m.fileTransferBytes.WithLabelValues(direction).Observe(float64(bytes))
}

// RecordFileOperationError records a file operation error
// This method increments the file operation error counter with the specified operation and error type
func (m *MetricsCollector) RecordFileOperationError(operation, errorType string) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Increment the file operation error counter with operation and error type labels
	m.fileOperationErrors.WithLabelValues(operation, errorType).Inc()
}

// Resource metrics methods for tracking container resource usage

// SetResourceMemoryUsage sets the memory usage for a container
// This method updates the memory usage gauge with the specified container ID and language
func (m *MetricsCollector) SetResourceMemoryUsage(containerID, language string, bytes int64) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Set the memory usage gauge with container ID and language labels
	m.resourceMemoryUsage.WithLabelValues(containerID, language).Set(float64(bytes))
}

// SetResourceCPUUsage sets the CPU usage for a container
// This method updates the CPU usage gauge with the specified container ID and language
func (m *MetricsCollector) SetResourceCPUUsage(containerID, language string, percent float64) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Set the CPU usage gauge with container ID and language labels
	m.resourceCPUUsage.WithLabelValues(containerID, language).Set(percent)
}

// SetResourceDiskUsage sets the disk usage for a container
// This method updates the disk usage gauge with the specified container ID and language
func (m *MetricsCollector) SetResourceDiskUsage(containerID, language string, bytes int64) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Set the disk usage gauge with container ID and language labels
	m.resourceDiskUsage.WithLabelValues(containerID, language).Set(float64(bytes))
}

// RemoveResourceMetrics removes resource metrics for a container
// This method removes all resource metrics for the specified container ID
func (m *MetricsCollector) RemoveResourceMetrics(containerID string) {
	// Check if collector is nil
	if m == nil {
		return
	}

	// Acquire exclusive lock for thread-safe operations
	m.mutex.Lock()
	// Ensure the lock is released when the function returns
	defer m.mutex.Unlock()

	// Remove metrics for the specific container
	// Remove memory usage metrics for the container
	m.resourceMemoryUsage.DeleteLabelValues(containerID)
	// Remove CPU usage metrics for the container
	m.resourceCPUUsage.DeleteLabelValues(containerID)
	// Remove disk usage metrics for the container
	m.resourceDiskUsage.DeleteLabelValues(containerID)
}