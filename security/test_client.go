package security

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-sandbox-mcp/integration"
	"github.com/go-sandbox-mcp/performance"
)

// SecurityTestClient is a test client for security testing
type SecurityTestClient struct {
	serverURL string
	client    *http.Client
}

// NewSecurityTestClient creates a new security test client
func NewSecurityTestClient(serverURL string) *SecurityTestClient {
	return &SecurityTestClient{
		serverURL: serverURL,
		client:    &http.Client{Timeout: 30 * time.Second},
	}
}

// SendMalformedJSON sends a malformed JSON request to the server
func (c *SecurityTestClient) SendMalformedJSON() (*http.Response, error) {
	// Create malformed JSON
	malformedJSON := []byte("{ invalid json }")

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", malformedJSON)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// SendInvalidJSONRPCVersion sends a request with an invalid JSON-RPC version
func (c *SecurityTestClient) SendInvalidJSONRPCVersion() (*http.Response, error) {
	// Create a request with invalid JSON-RPC version
	request := map[string]interface{}{
		"jsonrpc": "1.0",
		"method":  "ping",
		"id":      1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// SendOversizedRequest sends an oversized request to the server
func (c *SecurityTestClient) SendOversizedRequest() (*http.Response, error) {
	// Create a large payload
	largePayload := make([]byte, 1024*1024) // 1MB
	for i := range largePayload {
		largePayload[i] = 'a'
	}

	// Create a request with the large payload
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "initialize",
		"params": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"logging": map[string]interface{}{},
			},
			"clientInfo": map[string]interface{}{
				"name":    "test-client",
				"version": "1.0.0",
			},
			"largePayload": string(largePayload),
		},
		"id": 1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// SendInvalidContentType sends a request with an invalid content type
func (c *SecurityTestClient) SendInvalidContentType() (*http.Response, error) {
	// Create a valid request
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "ping",
		"id":      1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request with invalid content type
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/plain")

	// Send the request
	return c.client.Do(req)
}

// SendInvalidHTTPMethod sends a request with an invalid HTTP method
func (c *SecurityTestClient) SendInvalidHTTPMethod() (*http.Response, error) {
	// Create a GET request
	req, err := http.NewRequest("GET", c.serverURL+"/mcp", nil)
	if err != nil {
		return nil, err
	}

	// Send the request
	return c.client.Do(req)
}

// SendInvalidRequestID sends a request with an invalid request ID
func (c *SecurityTestClient) SendInvalidRequestID() (*http.Response, error) {
	// Create a request with invalid request ID
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "ping",
		"id":      "invalid-id",
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// SendMissingMethod sends a request with a missing method
func (c *SecurityTestClient) SendMissingMethod() (*http.Response, error) {
	// Create a request with missing method
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// SendUnknownMethod sends a request with an unknown method
func (c *SecurityTestClient) SendUnknownMethod() (*http.Response, error) {
	// Create a request with unknown method
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "unknown_method",
		"id":      1,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// CreateSessionWithAuthentication creates a session with authentication
func (c *SecurityTestClient) CreateSessionWithAuthentication(language string, timeout int) (string, string, *http.Response, error) {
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
		return "", "", nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return "", "", nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	resp, err := c.client.Do(req)
	if err != nil {
		return "", "", nil, err
	}
	defer resp.Body.Close()

	// Parse response
	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return "", "", resp, err
	}

	// Extract session ID and token from response
	result := response["result"].(map[string]interface{})
	sessionID := result["id"].(string)
	sessionToken := result["token"].(string)

	return sessionID, sessionToken, resp, nil
}

// ExecuteCommandWithoutAuthentication executes a command without authentication
func (c *SecurityTestClient) ExecuteCommandWithoutAuthentication(sessionID string, command string) (*http.Response, error) {
	// Create a command execution request without authentication
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "sessions/execute",
		"params": map[string]interface{}{
			"id":      sessionID,
			"command": command,
		},
		"id": 2,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// ExecuteCommandWithAuthentication executes a command with authentication
func (c *SecurityTestClient) ExecuteCommandWithAuthentication(sessionID string, sessionToken string, command string) (*http.Response, error) {
	// Create a command execution request with authentication
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "sessions/execute",
		"params": map[string]interface{}{
			"id":      sessionID,
			"token":   sessionToken,
			"command": command,
		},
		"id": 3,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// ExecuteCommandWithInjection executes a command with potential injection
func (c *SecurityTestClient) ExecuteCommandWithInjection(sessionID string, sessionToken string, command string) (*http.Response, error) {
	// Create a command execution request with potential injection
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "sessions/execute",
		"params": map[string]interface{}{
			"id":      sessionID,
			"token":   sessionToken,
			"command": command,
		},
		"id": 4,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// CloseSessionWithAuthentication closes a session with authentication
func (c *SecurityTestClient) CloseSessionWithAuthentication(sessionID string, sessionToken string) (*http.Response, error) {
	// Create a session close request
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "sessions/close",
		"params": map[string]interface{}{
			"id":    sessionID,
			"token": sessionToken,
		},
		"id": 5,
	}

	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	return c.client.Do(req)
}

// BruteForceAttack performs a brute force attack on session creation
func (c *SecurityTestClient) BruteForceAttack(numAttempts int) ([]*http.Response, error) {
	var responses []*http.Response

	for i := 0; i < numAttempts; i++ {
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
		if err != nil {
			return nil, err
		}

		// Create HTTP request
		req, err := http.NewRequest("POST", c.serverURL+"/mcp", requestBody)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")

		// Send the request
		resp, err := c.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		responses = append(responses, resp)
	}

	return responses, nil
}

// PrintSecurityTestResult prints the result of a security test
func PrintSecurityTestResult(testName string, expectedStatus int, actualStatus int, passed bool) {
	status := "PASSED"
	if !passed {
		status = "FAILED"
	}

	fmt.Printf("Security Test: %s\n", testName)
	fmt.Printf("Expected Status: %d, Actual Status: %d\n", expectedStatus, actualStatus)
	fmt.Printf("Result: %s\n", status)
	fmt.Println("----------------------------------")
}

// NewTestServer creates a new test server for security testing
func NewTestServer() *integration.TestServer {
	return integration.NewTestServer()
}

// NewDockerTestClient creates a new Docker test client for security testing
func NewDockerTestClient() *integration.DockerTestClient {
	return integration.NewDockerTestClient()
}

// NewPerformanceTestClient creates a new performance test client for security testing
func NewPerformanceTestClient(serverURL string) *performance.PerformanceTestClient {
	return performance.NewPerformanceTestClient(serverURL)
}