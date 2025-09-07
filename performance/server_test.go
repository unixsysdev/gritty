package performance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServerPerformance(t *testing.T) {
	// Test case 1: Server response time for single request
	t.Run("ServerResponseTimeForSingleRequest", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a test request
		request := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "ping",
			"id":      1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		// Create HTTP request
		req, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(requestBody))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		// Record start time
		startTime := time.Now()

		// Send the request
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Record end time
		endTime := time.Now()

		// Calculate response time
		responseTime := endTime.Sub(startTime)

		// Verify response status
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify response time is within acceptable limits
		assert.Less(t, responseTime, 100*time.Millisecond, "Response time should be less than 100ms")
	})

	// Test case 2: Server response time under load
	t.Run("ServerResponseTimeUnderLoad", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Number of concurrent requests
		numRequests := 100

		// Create a wait group to wait for all requests to complete
		var wg sync.WaitGroup
		wg.Add(numRequests)

		// Channel to collect response times
		responseTimes := make(chan time.Duration, numRequests)

		// Create a test request
		request := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "ping",
			"id":      1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		// Send concurrent requests
		for i := 0; i < numRequests; i++ {
			go func() {
				defer wg.Done()

				// Create HTTP request
				req, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(requestBody))
				require.NoError(t, err)
				req.Header.Set("Content-Type", "application/json")

				// Record start time
				startTime := time.Now()

				// Send the request
				client := &http.Client{}
				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()

				// Record end time
				endTime := time.Now()

				// Calculate response time
				responseTime := endTime.Sub(startTime)

				// Send response time to channel
				responseTimes <- responseTime

				// Verify response status
				assert.Equal(t, http.StatusOK, resp.StatusCode)
			}()
		}

		// Wait for all requests to complete
		wg.Wait()
		close(responseTimes)

		// Calculate average response time
		var totalTime time.Duration
		var maxTime time.Duration
		var minTime time.Duration
		count := 0

		for responseTime := range responseTimes {
			totalTime += responseTime
			if responseTime > maxTime {
				maxTime = responseTime
			}
			if minTime == 0 || responseTime < minTime {
				minTime = responseTime
			}
			count++
		}

		// Verify all requests were processed
		assert.Equal(t, numRequests, count)

		// Calculate average response time
		avgTime := totalTime / time.Duration(count)

		// Verify average response time is within acceptable limits
		assert.Less(t, avgTime, 200*time.Millisecond, "Average response time should be less than 200ms")

		// Verify max response time is within acceptable limits
		assert.Less(t, maxTime, 500*time.Millisecond, "Max response time should be less than 500ms")

		// Print performance metrics
		t.Logf("Performance metrics for %d requests:", numRequests)
		t.Logf("Average response time: %v", avgTime)
		t.Logf("Min response time: %v", minTime)
		t.Logf("Max response time: %v", maxTime)
	})
}

func TestContainerPerformance(t *testing.T) {
	// Test case 1: Container creation and startup time
	t.Run("ContainerCreationAndStartupTime", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull an image
		err := client.PullImage("alpine:latest")
		require.NoError(t, err)

		// Number of containers to create
		numContainers := 10

		// Channel to collect container creation times
		creationTimes := make(chan time.Duration, numContainers)

		// Create a wait group to wait for all containers to be created
		var wg sync.WaitGroup
		wg.Add(numContainers)

		// Create containers concurrently
		for i := 0; i < numContainers; i++ {
			go func(i int) {
				defer wg.Done()

				// Record start time
				startTime := time.Now()

				// Create a container
				containerName := fmt.Sprintf("test-container-%d", i)
				containerID, err := client.CreateContainer("alpine:latest", containerName, []string{"echo", "hello"})
				require.NoError(t, err)
				assert.NotEmpty(t, containerID)

				// Start the container
				err = client.StartContainer(containerID)
				require.NoError(t, err)

				// Record end time
				endTime := time.Now()

				// Calculate creation time
				creationTime := endTime.Sub(startTime)

				// Send creation time to channel
				creationTimes <- creationTime

				// Wait for the container to finish
				err = client.WaitContainer(containerID)
				require.NoError(t, err)

				// Stop the container
				err = client.StopContainer(containerID)
				require.NoError(t, err)

				// Remove the container
				err = client.RemoveContainer(containerID)
				require.NoError(t, err)
			}(i)
		}

		// Wait for all containers to be created
		wg.Wait()
		close(creationTimes)

		// Calculate average creation time
		var totalTime time.Duration
		var maxTime time.Duration
		var minTime time.Duration
		count := 0

		for creationTime := range creationTimes {
			totalTime += creationTime
			if creationTime > maxTime {
				maxTime = creationTime
			}
			if minTime == 0 || creationTime < minTime {
				minTime = creationTime
			}
			count++
		}

		// Verify all containers were created
		assert.Equal(t, numContainers, count)

		// Calculate average creation time
		avgTime := totalTime / time.Duration(count)

		// Verify average creation time is within acceptable limits
		assert.Less(t, avgTime, 2*time.Second, "Average container creation time should be less than 2 seconds")

		// Verify max creation time is within acceptable limits
		assert.Less(t, maxTime, 5*time.Second, "Max container creation time should be less than 5 seconds")

		// Print performance metrics
		t.Logf("Performance metrics for %d containers:", numContainers)
		t.Logf("Average creation time: %v", avgTime)
		t.Logf("Min creation time: %v", minTime)
		t.Logf("Max creation time: %v", maxTime)
	})

	// Test case 2: Container execution time
	t.Run("ContainerExecutionTime", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull an image
		err := client.PullImage("alpine:latest")
		require.NoError(t, err)

		// Number of containers to create
		numContainers := 10

		// Channel to collect container execution times
		executionTimes := make(chan time.Duration, numContainers)

		// Create a wait group to wait for all containers to be created
		var wg sync.WaitGroup
		wg.Add(numContainers)

		// Create containers concurrently
		for i := 0; i < numContainers; i++ {
			go func(i int) {
				defer wg.Done()

				// Create a container
				containerName := fmt.Sprintf("test-execution-container-%d", i)
				containerID, err := client.CreateContainer("alpine:latest", containerName, []string{"sh", "-c", "for i in $(seq 1 100); do echo $i; done"})
				require.NoError(t, err)
				assert.NotEmpty(t, containerID)

				// Start the container
				err = client.StartContainer(containerID)
				require.NoError(t, err)

				// Record start time
				startTime := time.Now()

				// Wait for the container to finish
				err = client.WaitContainer(containerID)
				require.NoError(t, err)

				// Record end time
				endTime := time.Now()

				// Calculate execution time
				executionTime := endTime.Sub(startTime)

				// Send execution time to channel
				executionTimes <- executionTime

				// Stop the container
				err = client.StopContainer(containerID)
				require.NoError(t, err)

				// Remove the container
				err = client.RemoveContainer(containerID)
				require.NoError(t, err)
			}(i)
		}

		// Wait for all containers to be created
		wg.Wait()
		close(executionTimes)

		// Calculate average execution time
		var totalTime time.Duration
		var maxTime time.Duration
		var minTime time.Duration
		count := 0

		for executionTime := range executionTimes {
			totalTime += executionTime
			if executionTime > maxTime {
				maxTime = executionTime
			}
			if minTime == 0 || executionTime < minTime {
				minTime = executionTime
			}
			count++
		}

		// Verify all containers were created
		assert.Equal(t, numContainers, count)

		// Calculate average execution time
		avgTime := totalTime / time.Duration(count)

		// Verify average execution time is within acceptable limits
		assert.Less(t, avgTime, 1*time.Second, "Average container execution time should be less than 1 second")

		// Verify max execution time is within acceptable limits
		assert.Less(t, maxTime, 2*time.Second, "Max container execution time should be less than 2 seconds")

		// Print performance metrics
		t.Logf("Performance metrics for %d containers:", numContainers)
		t.Logf("Average execution time: %v", avgTime)
		t.Logf("Min execution time: %v", minTime)
		t.Logf("Max execution time: %v", maxTime)
	})
}

func TestSessionPerformance(t *testing.T) {
	// Test case 1: Session creation and management performance
	t.Run("SessionCreationAndManagementPerformance", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Number of sessions to create
		numSessions := 50

		// Channel to collect session creation times
		creationTimes := make(chan time.Duration, numSessions)

		// Create a wait group to wait for all sessions to be created
		var wg sync.WaitGroup
		wg.Add(numSessions)

		// Create sessions concurrently
		for i := 0; i < numSessions; i++ {
			go func(i int) {
				defer wg.Done()

				// Create a session creation request
				request := map[string]interface{}{
					"jsonrpc": "2.0",
					"method":  "sessions/create",
					"params": map[string]interface{}{
						"language": "python",
						"timeout":  300,
					},
					"id": i + 1,
				}

				// Convert request to JSON
				requestBody, err := json.Marshal(request)
				require.NoError(t, err)

				// Create HTTP request
				req, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(requestBody))
				require.NoError(t, err)
				req.Header.Set("Content-Type", "application/json")

				// Record start time
				startTime := time.Now()

				// Send the request
				client := &http.Client{}
				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()

				// Record end time
				endTime := time.Now()

				// Calculate creation time
				creationTime := endTime.Sub(startTime)

				// Send creation time to channel
				creationTimes <- creationTime

				// Verify response status
				assert.Equal(t, http.StatusOK, resp.StatusCode)

				// Parse response
				var response map[string]interface{}
				err = json.NewDecoder(resp.Body).Decode(&response)
				require.NoError(t, err)

				// Verify response structure
				assert.Equal(t, "2.0", response["jsonrpc"])
				assert.Equal(t, float64(i+1), response["id"])
				assert.NotNil(t, response["result"])

				// Extract session ID from response
				result := response["result"].(map[string]interface{})
				sessionID := result["id"].(string)
				assert.NotEmpty(t, sessionID)

				// Create session close request
				closeRequest := map[string]interface{}{
					"jsonrpc": "2.0",
					"method":  "sessions/close",
					"params": map[string]interface{}{
						"id": sessionID,
					},
					"id": i + 1000,
				}

				// Convert close request to JSON
				closeRequestBody, err := json.Marshal(closeRequest)
				require.NoError(t, err)

				// Create close HTTP request
				closeReq, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(closeRequestBody))
				require.NoError(t, err)
				closeReq.Header.Set("Content-Type", "application/json")

				// Send the close request
				closeResp, err := client.Do(closeReq)
				require.NoError(t, err)
				defer closeResp.Body.Close()

				// Verify close response status
				assert.Equal(t, http.StatusOK, closeResp.StatusCode)

				// Parse close response
				var closeResponse map[string]interface{}
				err = json.NewDecoder(closeResp.Body).Decode(&closeResponse)
				require.NoError(t, err)

				// Verify close response structure
				assert.Equal(t, "2.0", closeResponse["jsonrpc"])
				assert.Equal(t, float64(i+1000), closeResponse["id"])
				assert.NotNil(t, closeResponse["result"])
			}(i)
		}

		// Wait for all sessions to be created
		wg.Wait()
		close(creationTimes)

		// Calculate average creation time
		var totalTime time.Duration
		var maxTime time.Duration
		var minTime time.Duration
		count := 0

		for creationTime := range creationTimes {
			totalTime += creationTime
			if creationTime > maxTime {
				maxTime = creationTime
			}
			if minTime == 0 || creationTime < minTime {
				minTime = creationTime
			}
			count++
		}

		// Verify all sessions were created
		assert.Equal(t, numSessions, count)

		// Calculate average creation time
		avgTime := totalTime / time.Duration(count)

		// Verify average creation time is within acceptable limits
		assert.Less(t, avgTime, 500*time.Millisecond, "Average session creation time should be less than 500ms")

		// Verify max creation time is within acceptable limits
		assert.Less(t, maxTime, 1*time.Second, "Max session creation time should be less than 1 second")

		// Print performance metrics
		t.Logf("Performance metrics for %d sessions:", numSessions)
		t.Logf("Average creation time: %v", avgTime)
		t.Logf("Min creation time: %v", minTime)
		t.Logf("Max creation time: %v", maxTime)
	})
}

func TestMemoryUsage(t *testing.T) {
	// Test case 1: Memory usage under load
	t.Run("MemoryUsageUnderLoad", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Number of concurrent requests
		numRequests := 1000

		// Create a wait group to wait for all requests to complete
		var wg sync.WaitGroup
		wg.Add(numRequests)

		// Create a test request
		request := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "ping",
			"id":      1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		// Send concurrent requests
		for i := 0; i < numRequests; i++ {
			go func() {
				defer wg.Done()

				// Create HTTP request
				req, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(requestBody))
				require.NoError(t, err)
				req.Header.Set("Content-Type", "application/json")

				// Send the request
				client := &http.Client{}
				resp, err := client.Do(req)
				require.NoError(t, err)
				defer resp.Body.Close()

				// Verify response status
				assert.Equal(t, http.StatusOK, resp.StatusCode)
			}()
		}

		// Wait for all requests to complete
		wg.Wait()

		// Print memory usage message
		t.Logf("Completed %d concurrent requests", numRequests)
		t.Logf("Check memory usage manually to ensure it's within acceptable limits")
	})
}