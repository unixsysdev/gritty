package performance

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/integration"
)

// PerformanceTestClient is a test client for performance testing
type PerformanceTestClient struct {
	serverURL string
	client    *http.Client
}

// NewPerformanceTestClient creates a new performance test client
func NewPerformanceTestClient(serverURL string) *PerformanceTestClient {
	return &PerformanceTestClient{
		serverURL: serverURL,
		client:    &http.Client{},
	}
}

// Ping sends a ping request to the server
func (c *PerformanceTestClient) Ping() (time.Duration, error) {
	// Create a ping request
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "ping",
		"id":      1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return 0, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Record start time
	startTime := time.Now()

	// Send the request
	resp, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	// Record end time
	endTime := time.Now()

	// Calculate response time
	responseTime := endTime.Sub(startTime)

	return responseTime, nil
}

// CreateSession sends a session creation request to the server
func (c *PerformanceTestClient) CreateSession(language string, timeout int) (string, time.Duration, error) {
	// Create a session creation request
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "sessions/create",
		"params": map[string]interface{}{
			"language": language,
			"timeout":  timeout,
		},
		"id": 1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", 0, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Record start time
	startTime := time.Now()

	// Send the request
	resp, err := c.client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	// Record end time
	endTime := time.Now()

	// Calculate response time
	responseTime := endTime.Sub(startTime)

	// Parse response
	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return "", responseTime, err
	}

	// Extract session ID from response
	result := response["result"].(map[string]interface{})
	sessionID := result["id"].(string)

	return sessionID, responseTime, nil
}

// CloseSession sends a session close request to the server
func (c *PerformanceTestClient) CloseSession(sessionID string) (time.Duration, error) {
	// Create a session close request
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "sessions/close",
		"params": map[string]interface{}{
			"id": sessionID,
		},
		"id": 1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return 0, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Record start time
	startTime := time.Now()

	// Send the request
	resp, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	// Record end time
	endTime := time.Now()

	// Calculate response time
	responseTime := endTime.Sub(startTime)

	return responseTime, nil
}

// ExecuteCommand sends a command execution request to the server
func (c *PerformanceTestClient) ExecuteCommand(sessionID string, command string) (string, time.Duration, error) {
	// Create a command execution request
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "sessions/execute",
		"params": map[string]interface{}{
			"id":      sessionID,
			"command": command,
		},
		"id": 1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", 0, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Record start time
	startTime := time.Now()

	// Send the request
	resp, err := c.client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	// Record end time
	endTime := time.Now()

	// Calculate response time
	responseTime := endTime.Sub(startTime)

	// Parse response
	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return "", responseTime, err
	}

	// Extract output from response
	result := response["result"].(map[string]interface{})
	output := result["output"].(string)

	return output, responseTime, nil
}

// LoadTest performs a load test on the server
func (c *PerformanceTestClient) LoadTest(numRequests int, numConcurrent int) ([]time.Duration, error) {
	// Create a wait group to wait for all requests to complete
	var wg sync.WaitGroup
	wg.Add(numConcurrent)

	// Channel to collect response times
	responseTimes := make(chan time.Duration, numRequests)

	// Create a request queue
	requestQueue := make(chan int, numRequests)
	for i := 0; i < numRequests; i++ {
		requestQueue <- i
	}
	close(requestQueue)

	// Create workers to send requests
	for i := 0; i < numConcurrent; i++ {
		go func() {
			defer wg.Done()

			// Process requests from the queue
			for range requestQueue {
				// Send a ping request
				responseTime, err := c.Ping()
				if err != nil {
					// Log the error and continue
					fmt.Printf("Error sending ping request: %v\n", err)
					continue
				}

				// Send response time to channel
				responseTimes <- responseTime
			}
		}()
	}

	// Wait for all requests to complete
	wg.Wait()
	close(responseTimes)

	// Collect response times
	var times []time.Duration
	for responseTime := range responseTimes {
		times = append(times, responseTime)
	}

	return times, nil
}

// SessionLoadTest performs a session load test on the server
func (c *PerformanceTestClient) SessionLoadTest(numSessions int, numConcurrent int) ([]time.Duration, []time.Duration, error) {
	// Create a wait group to wait for all sessions to be created
	var wg sync.WaitGroup
	wg.Add(numConcurrent)

	// Channels to collect response times
	creationTimes := make(chan time.Duration, numSessions)
	closureTimes := make(chan time.Duration, numSessions)

	// Create a session queue
	sessionQueue := make(chan int, numSessions)
	for i := 0; i < numSessions; i++ {
		sessionQueue <- i
	}
	close(sessionQueue)

	// Create workers to create sessions
	for i := 0; i < numConcurrent; i++ {
		go func() {
			defer wg.Done()

			// Process sessions from the queue
			for range sessionQueue {
				// Create a session
				sessionID, creationTime, err := c.CreateSession("python", 300)
				if err != nil {
					// Log the error and continue
					fmt.Printf("Error creating session: %v\n", err)
					continue
				}

				// Send creation time to channel
				creationTimes <- creationTime

				// Close the session
				closureTime, err := c.CloseSession(sessionID)
				if err != nil {
					// Log the error and continue
					fmt.Printf("Error closing session: %v\n", err)
					continue
				}

				// Send closure time to channel
				closureTimes <- closureTime
			}
		}()
	}

	// Wait for all sessions to be created and closed
	wg.Wait()
	close(creationTimes)
	close(closureTimes)

	// Collect response times
	var creationTimesList []time.Duration
	for creationTime := range creationTimes {
		creationTimesList = append(creationTimesList, creationTime)
	}

	var closureTimesList []time.Duration
	for closureTime := range closureTimes {
		closureTimesList = append(closureTimesList, closureTime)
	}

	return creationTimesList, closureTimesList, nil
}

// CommandLoadTest performs a command load test on the server
func (c *PerformanceTestClient) CommandLoadTest(numCommands int, numConcurrent int, sessionID string) ([]time.Duration, error) {
	// Create a wait group to wait for all commands to be executed
	var wg sync.WaitGroup
	wg.Add(numConcurrent)

	// Channel to collect response times
	responseTimes := make(chan time.Duration, numCommands)

	// Create a command queue
	commandQueue := make(chan int, numCommands)
	for i := 0; i < numCommands; i++ {
		commandQueue <- i
	}
	close(commandQueue)

	// Create workers to execute commands
	for i := 0; i < numConcurrent; i++ {
		go func() {
			defer wg.Done()

			// Process commands from the queue
			for range commandQueue {
				// Execute a command
				_, responseTime, err := c.ExecuteCommand(sessionID, "print('Hello, world!')")
				if err != nil {
					// Log the error and continue
					fmt.Printf("Error executing command: %v\n", err)
					continue
				}

				// Send response time to channel
				responseTimes <- responseTime
			}
		}()
	}

	// Wait for all commands to be executed
	wg.Wait()
	close(responseTimes)

	// Collect response times
	var times []time.Duration
	for responseTime := range responseTimes {
		times = append(times, responseTime)
	}

	return times, nil
}

// NewTestServer creates a new test server for performance testing
func NewTestServer() *integration.TestServer {
	return integration.NewTestServer()
}

// NewDockerTestClient creates a new Docker test client for performance testing
func NewDockerTestClient() *integration.DockerTestClient {
	return integration.NewDockerTestClient()
}