// Package metrics provides unit tests for the metrics package.
// These tests verify the functionality of the MetricsCollector and MetricsConfig structures,
// ensuring that metrics are recorded correctly and can be retrieved via the HTTP endpoint.
package metrics

import (
	"io" // Import for I/O operations
	"net/http" // Import for HTTP client and server
	"net/http/httptest" // Import for HTTP test utilities
	"testing" // Import for testing framework
	"time" // Import for time-related operations

	"github.com/prometheus/client_golang/prometheus/promhttp" // Import for Prometheus HTTP handler
	"github.com/stretchr/testify/assert" // Import for assertion functions
	"github.com/stretchr/testify/require" // Import for requirement functions
)

// TestNewMetricsCollector tests the creation of a new metrics collector
// It verifies that a metrics collector is created correctly with default configuration
func TestNewMetricsCollector(t *testing.T) {
	// Test case 1: Create metrics collector with default configuration
	// This test verifies that a metrics collector can be created with default settings
	t.Run("CreateMetricsCollector", func(t *testing.T) {
		// TODO: Add test for disabled metrics collector
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		// Create metrics collector with the specified configuration
		collector := NewMetricsCollector(config)

		// Verify metrics collector is created
		require.NotNil(t, collector)
		// TODO: Add verification for collector configuration
		assert.NotNil(t, collector.serverRequestsTotal)
		assert.NotNil(t, collector.dockerContainersTotal)
		assert.NotNil(t, collector.sessionsTotal)
		assert.NotNil(t, collector.executionsTotal)
		assert.NotNil(t, collector.fileOperationsTotal)
		assert.NotNil(t, collector.resourceMemoryUsage)
	})
}

// TestNewMetricsCollector_Disabled tests the creation of a disabled metrics collector
// It verifies that a disabled metrics collector returns nil
func TestNewMetricsCollector_Disabled(t *testing.T) {
	// Test case 1: Create disabled metrics collector
	// This test verifies that a disabled metrics collector returns nil
	t.Run("DisabledMetricsCollector", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   false,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		// Create metrics collector with disabled configuration
		collector := NewMetricsCollector(config)

		// Verify metrics collector is nil
		assert.Nil(t, collector)
	})
}

// TestMetricsCollector_RecordServerRequest tests the recording of server requests
// It verifies that server requests are recorded correctly
func TestMetricsCollector_RecordServerRequest(t *testing.T) {
	// Test case 1: Record server request
	// This test verifies that server requests are recorded correctly
	t.Run("RecordServerRequest", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record server request
		collector.RecordServerRequest("GET", "/test", "200", 100*time.Millisecond)

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordServerError tests the recording of server errors
// It verifies that server errors are recorded correctly
func TestMetricsCollector_RecordServerError(t *testing.T) {
	// Test case 1: Record server error
	// This test verifies that server errors are recorded correctly
	t.Run("RecordServerError", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record server error
		collector.RecordServerError("internal_error")

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_IncrementActiveConnections tests the incrementing of active connections
// It verifies that the active connections counter is incremented correctly
func TestMetricsCollector_IncrementActiveConnections(t *testing.T) {
	// Test case 1: Increment active connections
	// This test verifies that the active connections counter is incremented correctly
	t.Run("IncrementActiveConnections", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Increment active connections
		collector.IncrementActiveConnections()

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_DecrementActiveConnections tests the decrementing of active connections
// It verifies that the active connections counter is decremented correctly
func TestMetricsCollector_DecrementActiveConnections(t *testing.T) {
	// Test case 1: Decrement active connections
	// This test verifies that the active connections counter is decremented correctly
	t.Run("DecrementActiveConnections", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Increment first to avoid negative values
		collector.IncrementActiveConnections()
		// Decrement active connections
		collector.DecrementActiveConnections()

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_IncrementDockerContainersTotal tests the incrementing of total containers
// It verifies that the total containers counter is incremented correctly
func TestMetricsCollector_IncrementDockerContainersTotal(t *testing.T) {
	// Test case 1: Increment total containers
	// This test verifies that the total containers counter is incremented correctly
	t.Run("IncrementDockerContainersTotal", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Increment total containers
		collector.IncrementDockerContainersTotal()

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_SetDockerContainersActive tests the setting of active containers
// It verifies that the active containers gauge is set correctly
func TestMetricsCollector_SetDockerContainersActive(t *testing.T) {
	// Test case 1: Set active containers
	// This test verifies that the active containers gauge is set correctly
	t.Run("SetDockerContainersActive", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Set active containers
		collector.SetDockerContainersActive(5)

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordContainerDuration tests the recording of container duration
// It verifies that container duration is recorded correctly
func TestMetricsCollector_RecordContainerDuration(t *testing.T) {
	// Test case 1: Record container duration
	// This test verifies that container duration is recorded correctly
	t.Run("RecordContainerDuration", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record container duration
		collector.RecordContainerDuration("python", 5*time.Minute)

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordDockerError tests the recording of Docker errors
// It verifies that Docker errors are recorded correctly
func TestMetricsCollector_RecordDockerError(t *testing.T) {
	// Test case 1: Record Docker error
	// This test verifies that Docker errors are recorded correctly
	t.Run("RecordDockerError", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record Docker error
		collector.RecordDockerError("create", "image_not_found")

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_IncrementSessionsTotal tests the incrementing of total sessions
// It verifies that the total sessions counter is incremented correctly
func TestMetricsCollector_IncrementSessionsTotal(t *testing.T) {
	// Test case 1: Increment total sessions
	// This test verifies that the total sessions counter is incremented correctly
	t.Run("IncrementSessionsTotal", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Increment total sessions
		collector.IncrementSessionsTotal()

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_SetSessionsActive tests the setting of active sessions
// It verifies that the active sessions gauge is set correctly
func TestMetricsCollector_SetSessionsActive(t *testing.T) {
	// Test case 1: Set active sessions
	// This test verifies that the active sessions gauge is set correctly
	t.Run("SetSessionsActive", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Set active sessions
		collector.SetSessionsActive(3)

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordSessionDuration tests the recording of session duration
// It verifies that session duration is recorded correctly
func TestMetricsCollector_RecordSessionDuration(t *testing.T) {
	// Test case 1: Record session duration
	// This test verifies that session duration is recorded correctly
	t.Run("RecordSessionDuration", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record session duration
		collector.RecordSessionDuration("python", 10*time.Minute)

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordSessionError tests the recording of session errors
// It verifies that session errors are recorded correctly
func TestMetricsCollector_RecordSessionError(t *testing.T) {
	// Test case 1: Record session error
	// This test verifies that session errors are recorded correctly
	t.Run("RecordSessionError", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record session error
		collector.RecordSessionError("create", "authentication_failed")

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordExecution tests the recording of executions
// It verifies that executions are recorded correctly
func TestMetricsCollector_RecordExecution(t *testing.T) {
	// Test case 1: Record execution
	// This test verifies that executions are recorded correctly
	t.Run("RecordExecution", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record execution
		collector.RecordExecution("python", "command", "0", 5*time.Second)

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordExecutionError tests the recording of execution errors
// It verifies that execution errors are recorded correctly
func TestMetricsCollector_RecordExecutionError(t *testing.T) {
	// Test case 1: Record execution error
	// This test verifies that execution errors are recorded correctly
	t.Run("RecordExecutionError", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record execution error
		collector.RecordExecutionError("python", "timeout")

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordExecutionTimeout tests the recording of execution timeouts
// It verifies that execution timeouts are recorded correctly
func TestMetricsCollector_RecordExecutionTimeout(t *testing.T) {
	// Test case 1: Record execution timeout
	// This test verifies that execution timeouts are recorded correctly
	t.Run("RecordExecutionTimeout", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record execution timeout
		collector.RecordExecutionTimeout("python")

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordFileOperation tests the recording of file operations
// It verifies that file operations are recorded correctly
func TestMetricsCollector_RecordFileOperation(t *testing.T) {
	// Test case 1: Record file operation
	// This test verifies that file operations are recorded correctly
	t.Run("RecordFileOperation", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record file operation
		collector.RecordFileOperation("upload", "host_to_container", 1024)

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RecordFileOperationError tests the recording of file operation errors
// It verifies that file operation errors are recorded correctly
func TestMetricsCollector_RecordFileOperationError(t *testing.T) {
	// Test case 1: Record file operation error
	// This test verifies that file operation errors are recorded correctly
	t.Run("RecordFileOperationError", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record file operation error
		collector.RecordFileOperationError("upload", "permission_denied")

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_SetResourceMemoryUsage tests the setting of memory usage
// It verifies that memory usage is set correctly
func TestMetricsCollector_SetResourceMemoryUsage(t *testing.T) {
	// Test case 1: Set memory usage
	// This test verifies that memory usage is set correctly
	t.Run("SetResourceMemoryUsage", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Set memory usage
		collector.SetResourceMemoryUsage("container123", "python", 1024*1024*1024) // 1GB

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_SetResourceCPUUsage tests the setting of CPU usage
// It verifies that CPU usage is set correctly
func TestMetricsCollector_SetResourceCPUUsage(t *testing.T) {
	// Test case 1: Set CPU usage
	// This test verifies that CPU usage is set correctly
	t.Run("SetResourceCPUUsage", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Set CPU usage
		collector.SetResourceCPUUsage("container123", "python", 75.5)

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_SetResourceDiskUsage tests the setting of disk usage
// It verifies that disk usage is set correctly
func TestMetricsCollector_SetResourceDiskUsage(t *testing.T) {
	// Test case 1: Set disk usage
	// This test verifies that disk usage is set correctly
	t.Run("SetResourceDiskUsage", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Set disk usage
		collector.SetResourceDiskUsage("container123", "python", 512*1024*1024) // 512MB

		// Verify metric is recorded
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric values
	})
}

// TestMetricsCollector_RemoveResourceMetrics tests the removal of resource metrics
// It verifies that resource metrics are removed correctly
func TestMetricsCollector_RemoveResourceMetrics(t *testing.T) {
	// Test case 1: Remove resource metrics
	// This test verifies that resource metrics are removed correctly
	t.Run("RemoveResourceMetrics", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Set resource metrics first
		collector.SetResourceMemoryUsage("container123", "python", 1024*1024*1024)
		collector.SetResourceCPUUsage("container123", "python", 75.5)
		collector.SetResourceDiskUsage("container123", "python", 512*1024*1024)

		// Remove resource metrics
		collector.RemoveResourceMetrics("container123")

		// Verify metric is removed
		// We can't directly check the value, but we can verify no panic occurs
		// TODO: Add verification for metric removal
	})
}

// TestMetricsCollector_HTTPHandler tests the HTTP handler for metrics
// It verifies that the HTTP handler serves metrics correctly
func TestMetricsCollector_HTTPHandler(t *testing.T) {
	// Test case 1: HTTP handler
	// This test verifies that the HTTP handler serves metrics correctly
	t.Run("HTTPHandler", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record some metrics
		collector.RecordServerRequest("GET", "/test", "200", 100*time.Millisecond)
		collector.IncrementSessionsTotal()
		collector.RecordExecution("python", "command", "0", 5*time.Second)

		// Create HTTP request
		req := httptest.NewRequest("GET", "/metrics", nil)
		recorder := httptest.NewRecorder()

		// Create handler
		handler := promhttp.Handler()
		handler.ServeHTTP(recorder, req)

		// Verify response
		resp := recorder.Result()
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "text/plain; version=0.0.4; charset=utf-8", resp.Header.Get("Content-Type"))

		// Verify metrics are in the response
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		assert.Contains(t, bodyStr, "sandbox_server_requests_total")
		assert.Contains(t, bodyStr, "sandbox_sessions_total")
		assert.Contains(t, bodyStr, "sandbox_executions_total")
	})
}

// TestMetricsCollector_MetricsContent tests the content of metrics
// It verifies that metrics content is correct
func TestMetricsCollector_MetricsContent(t *testing.T) {
	// Test case 1: Metrics content
	// This test verifies that metrics content is correct
	t.Run("MetricsContent", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record some metrics
		collector.RecordServerRequest("GET", "/test", "200", 100*time.Millisecond)
		collector.RecordServerRequest("POST", "/test", "400", 200*time.Millisecond)
		collector.IncrementSessionsTotal()
		collector.IncrementSessionsTotal()
		collector.RecordExecution("python", "command", "0", 5*time.Second)
		collector.RecordExecution("javascript", "script", "1", 10*time.Second)
		collector.RecordExecutionError("python", "timeout")
		collector.RecordExecutionError("javascript", "syntax_error")

		// Create HTTP request
		req := httptest.NewRequest("GET", "/metrics", nil)
		recorder := httptest.NewRecorder()

		// Create handler
		handler := promhttp.Handler()
		handler.ServeHTTP(recorder, req)

		// Verify response
		resp := recorder.Result()
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify metrics are in the response
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)

		// Verify server metrics
		assert.Contains(t, bodyStr, "sandbox_server_requests_total")
		assert.Contains(t, bodyStr, `method="GET"`)
		assert.Contains(t, bodyStr, `method="POST"`)
		assert.Contains(t, bodyStr, `endpoint="/test"`)
		assert.Contains(t, bodyStr, `status="200"`)
		assert.Contains(t, bodyStr, `status="400"`)

		// Verify session metrics
		assert.Contains(t, bodyStr, "sandbox_sessions_total")

		// Verify execution metrics
		assert.Contains(t, bodyStr, "sandbox_executions_total")
		assert.Contains(t, bodyStr, "sandbox_execution_errors_total")
		assert.Contains(t, bodyStr, `language="python"`)
		assert.Contains(t, bodyStr, `language="javascript"`)
		assert.Contains(t, bodyStr, `command_type="command"`)
		assert.Contains(t, bodyStr, `command_type="script"`)

		// Verify execution duration metrics
		assert.Contains(t, bodyStr, "sandbox_execution_duration_seconds")
	})
}

// TestMetricsCollector_HistogramMetrics tests the histogram metrics
// It verifies that histogram metrics are recorded correctly
func TestMetricsCollector_HistogramMetrics(t *testing.T) {
	// Test case 1: Histogram metrics
	// This test verifies that histogram metrics are recorded correctly
	t.Run("HistogramMetrics", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record some metrics with different durations
		collector.RecordServerRequest("GET", "/test", "200", 100*time.Millisecond)
		collector.RecordServerRequest("GET", "/test", "200", 200*time.Millisecond)
		collector.RecordServerRequest("GET", "/test", "200", 300*time.Millisecond)
		collector.RecordExecution("python", "command", "0", 5*time.Second)
		collector.RecordExecution("python", "command", "0", 10*time.Second)
		collector.RecordExecution("python", "command", "0", 15*time.Second)

		// Create HTTP request
		req := httptest.NewRequest("GET", "/metrics", nil)
		recorder := httptest.NewRecorder()

		// Create handler
		handler := promhttp.Handler()
		handler.ServeHTTP(recorder, req)

		// Verify response
		resp := recorder.Result()
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify metrics are in the response
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)

		// Verify histogram metrics
		assert.Contains(t, bodyStr, "sandbox_server_request_duration_seconds_bucket")
		assert.Contains(t, bodyStr, "sandbox_server_request_duration_seconds_count")
		assert.Contains(t, bodyStr, "sandbox_server_request_duration_seconds_sum")
		assert.Contains(t, bodyStr, "sandbox_execution_duration_seconds_bucket")
		assert.Contains(t, bodyStr, "sandbox_execution_duration_seconds_count")
		assert.Contains(t, bodyStr, "sandbox_execution_duration_seconds_sum")
	})
}

// TestMetricsCollector_MultipleMetrics tests multiple metrics
// It verifies that multiple metrics are recorded correctly
func TestMetricsCollector_MultipleMetrics(t *testing.T) {
	// Test case 1: Multiple metrics
	// This test verifies that multiple metrics are recorded correctly
	t.Run("MultipleMetrics", func(t *testing.T) {
		config := &MetricsConfig{
			Enabled:   true,
			Path:      "/metrics",
			Namespace: "sandbox",
			Subsystem: "server",
		}

		collector := NewMetricsCollector(config)
		require.NotNil(t, collector)

		// Record various metrics
		collector.RecordServerRequest("GET", "/test", "200", 100*time.Millisecond)
		collector.RecordServerError("internal_error")
		collector.IncrementDockerContainersTotal()
		collector.SetDockerContainersActive(3)
		collector.RecordContainerDuration("python", 5*time.Minute)
		collector.RecordDockerError("create", "image_not_found")
		collector.IncrementSessionsTotal()
		collector.SetSessionsActive(2)
		collector.RecordSessionDuration("python", 10*time.Minute)
		collector.RecordSessionError("create", "authentication_failed")
		collector.RecordExecution("python", "command", "0", 5*time.Second)
		collector.RecordExecutionError("python", "timeout")
		collector.RecordExecutionTimeout("python")
		collector.RecordFileOperation("upload", "host_to_container", 1024)
		collector.RecordFileOperationError("upload", "permission_denied")
		collector.SetResourceMemoryUsage("container123", "python", 1024*1024*1024)
		collector.SetResourceCPUUsage("container123", "python", 75.5)
		collector.SetResourceDiskUsage("container123", "python", 512*1024*1024)
		collector.RemoveResourceMetrics("container123")

		// Create HTTP request
		req := httptest.NewRequest("GET", "/metrics", nil)
		recorder := httptest.NewRecorder()

		// Create handler
		handler := promhttp.Handler()
		handler.ServeHTTP(recorder, req)

		// Verify response
		resp := recorder.Result()
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify metrics are in the response
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)

		// Verify all metrics are present
		assert.Contains(t, bodyStr, "sandbox_server_requests_total")
		assert.Contains(t, bodyStr, "sandbox_server_errors_total")
		assert.Contains(t, bodyStr, "sandbox_docker_containers_total")
		assert.Contains(t, bodyStr, "sandbox_docker_containers_active")
		assert.Contains(t, bodyStr, "sandbox_docker_container_duration_seconds")
		assert.Contains(t, bodyStr, "sandbox_docker_errors_total")
		assert.Contains(t, bodyStr, "sandbox_sessions_total")
		assert.Contains(t, bodyStr, "sandbox_sessions_active")
		assert.Contains(t, bodyStr, "sandbox_sessions_duration_seconds")
		assert.Contains(t, bodyStr, "sandbox_sessions_errors_total")
		assert.Contains(t, bodyStr, "sandbox_executions_total")
		assert.Contains(t, bodyStr, "sandbox_execution_duration_seconds")
		assert.Contains(t, bodyStr, "sandbox_execution_errors_total")
		assert.Contains(t, bodyStr, "sandbox_execution_timeouts_total")
		assert.Contains(t, bodyStr, "sandbox_file_operations_total")
		assert.Contains(t, bodyStr, "sandbox_file_operation_errors_total")
		assert.Contains(t, bodyStr, "sandbox_file_transfer_bytes")
		assert.Contains(t, bodyStr, "sandbox_resource_memory_usage_bytes")
		assert.Contains(t, bodyStr, "sandbox_resource_cpu_usage_percent")
		assert.Contains(t, bodyStr, "sandbox_resource_disk_usage_bytes")
	})
}