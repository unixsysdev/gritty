package security

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServerSecurity(t *testing.T) {
	// Test case 1: Server handles invalid JSON-RPC version
	t.Run("ServerHandlesInvalidJSONRPCVersion", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a request with invalid JSON-RPC version
		request := map[string]interface{}{
			"jsonrpc": "1.0",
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
			},
			"id": 1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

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
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		// Parse response
		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["error"])

		// Verify error details
		error := response["error"].(map[string]interface{})
		assert.Equal(t, float64(-32600), error["code"])
		assert.Contains(t, error["message"], "Invalid JSON-RPC version")
	})

	// Test case 2: Server handles malformed JSON
	t.Run("ServerHandlesMalformedJSON", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a request with malformed JSON
		requestBody := []byte("{ invalid json }")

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
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		// Parse response
		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.NotNil(t, response["error"])

		// Verify error details
		error := response["error"].(map[string]interface{})
		assert.Equal(t, float64(-32700), error["code"])
		assert.Contains(t, error["message"], "Parse error")
	})

	// Test case 3: Server handles oversized request
	t.Run("ServerHandlesOversizedRequest", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a request with a very large payload
		largePayload := make([]byte, 1024*1024) // 1MB
		for i := range largePayload {
			largePayload[i] = 'a'
		}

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
		require.NoError(t, err)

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
		assert.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)
	})

	// Test case 4: Server handles invalid content type
	t.Run("ServerHandlesInvalidContentType", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a request with invalid content type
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
			},
			"id": 1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		// Create HTTP request
		req, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(requestBody))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "text/plain")

		// Send the request
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Verify response status
		assert.Equal(t, http.StatusUnsupportedMediaType, resp.StatusCode)
	})

	// Test case 5: Server handles HTTP method not allowed
	t.Run("ServerHandlesHTTPMethodNotAllowed", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a GET request
		req, err := http.NewRequest("GET", server.URL+"/mcp", nil)
		require.NoError(t, err)

		// Send the request
		client := &http.Client{}
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Verify response status
		assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	})

	// Test case 6: Server handles invalid request ID
	t.Run("ServerHandlesInvalidRequestID", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a request with invalid request ID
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
			},
			"id": "invalid-id",
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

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
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		// Parse response
		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, "invalid-id", response["id"])
		assert.NotNil(t, response["error"])

		// Verify error details
		error := response["error"].(map[string]interface{})
		assert.Equal(t, float64(-32600), error["code"])
		assert.Contains(t, error["message"], "Invalid request ID")
	})

	// Test case 7: Server handles missing method
	t.Run("ServerHandlesMissingMethod", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a request with missing method
		request := map[string]interface{}{
			"jsonrpc": "2.0",
			"params": map[string]interface{}{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]interface{}{
					"logging": map[string]interface{}{},
				},
				"clientInfo": map[string]interface{}{
					"name":    "test-client",
					"version": "1.0.0",
				},
			},
			"id": 1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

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
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		// Parse response
		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["error"])

		// Verify error details
		error := response["error"].(map[string]interface{})
		assert.Equal(t, float64(-32600), error["code"])
		assert.Contains(t, error["message"], "Missing method")
	})

	// Test case 8: Server handles unknown method
	t.Run("ServerHandlesUnknownMethod", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a request with unknown method
		request := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "unknown_method",
			"params": map[string]interface{}{},
			"id":      1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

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
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)

		// Parse response
		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["error"])

		// Verify error details
		error := response["error"].(map[string]interface{})
		assert.Equal(t, float64(-32601), error["code"])
		assert.Contains(t, error["message"], "Method not found")
	})
}

func TestContainerSecurity(t *testing.T) {
	// Test case 1: Container isolation
	t.Run("ContainerIsolation", func(t *testing.T) {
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

		// Create a container with limited resources
		containerID, err := client.CreateContainerWithResources(
			"alpine:latest",
			"security-test-container",
			[]string{"sh", "-c", "echo 'Hello from isolated container'"},
			map[string]string{
				"memory": "64m",
				"cpu":    "0.5",
			},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello from isolated container")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)
	})

	// Test case 2: Container with read-only filesystem
	t.Run("ContainerWithReadOnlyFilesystem", func(t *testing.T) {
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

		// Create a container with read-only filesystem
		containerID, err := client.CreateContainerWithReadOnlyFilesystem(
			"alpine:latest",
			"readonly-test-container",
			[]string{"sh", "-c", "echo 'Hello from read-only container' && touch /tmp/test.txt && echo 'Created file'"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello from read-only container")
		// The file creation should fail due to read-only filesystem
		assert.NotContains(t, logs, "Created file")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)
	})
}

func TestSessionSecurity(t *testing.T) {
	// Test case 1: Session authentication
	t.Run("SessionAuthentication", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a session creation request
		request := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/create",
			"params": map[string]interface{}{
				"language": "python",
				"timeout":  300,
			},
			"id": 1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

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

		// Parse response
		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["result"])

		// Extract session ID from response
		result := response["result"].(map[string]interface{})
		sessionID := result["id"].(string)
		assert.NotEmpty(t, sessionID)

		// Extract session token from response
		sessionToken := result["token"].(string)
		assert.NotEmpty(t, sessionToken)

		// Create a command execution request without authentication
		execRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/execute",
			"params": map[string]interface{}{
				"id":      sessionID,
				"command": "print('Hello, world!')",
			},
			"id": 2,
		}

		// Convert execution request to JSON
		execRequestBody, err := json.Marshal(execRequest)
		require.NoError(t, err)

		// Create execution HTTP request
		execReq, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(execRequestBody))
		require.NoError(t, err)
		execReq.Header.Set("Content-Type", "application/json")

		// Send the execution request
		execResp, err := client.Do(execReq)
		require.NoError(t, err)
		defer execResp.Body.Close()

		// Verify execution response status
		assert.Equal(t, http.StatusUnauthorized, execResp.StatusCode)

		// Create a command execution request with authentication
		authExecRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/execute",
			"params": map[string]interface{}{
				"id":      sessionID,
				"token":   sessionToken,
				"command": "print('Hello, world!')",
			},
			"id": 3,
		}

		// Convert authenticated execution request to JSON
		authExecRequestBody, err := json.Marshal(authExecRequest)
		require.NoError(t, err)

		// Create authenticated execution HTTP request
		authExecReq, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(authExecRequestBody))
		require.NoError(t, err)
		authExecReq.Header.Set("Content-Type", "application/json")

		// Send the authenticated execution request
		authExecResp, err := client.Do(authExecReq)
		require.NoError(t, err)
		defer authExecResp.Body.Close()

		// Verify authenticated execution response status
		assert.Equal(t, http.StatusOK, authExecResp.StatusCode)

		// Parse authenticated execution response
		var authExecResponse map[string]interface{}
		err = json.NewDecoder(authExecResp.Body).Decode(&authExecResponse)
		require.NoError(t, err)

		// Verify authenticated execution response structure
		assert.Equal(t, "2.0", authExecResponse["jsonrpc"])
		assert.Equal(t, float64(3), authExecResponse["id"])
		assert.NotNil(t, authExecResponse["result"])

		// Extract output from response
		authExecResult := authExecResponse["result"].(map[string]interface{})
		output := authExecResult["output"].(string)
		assert.Contains(t, output, "Hello, world!")

		// Create session close request
		closeRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/close",
			"params": map[string]interface{}{
				"id":    sessionID,
				"token": sessionToken,
			},
			"id": 4,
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
	})
}

func TestCommandSecurity(t *testing.T) {
	// Test case 1: Command injection prevention
	t.Run("CommandInjectionPrevention", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a session creation request
		sessionRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/create",
			"params": map[string]interface{}{
				"language": "python",
				"timeout":  300,
			},
			"id": 1,
		}

		// Convert session request to JSON
		sessionRequestBody, err := json.Marshal(sessionRequest)
		require.NoError(t, err)

		// Create session HTTP request
		sessionReq, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(sessionRequestBody))
		require.NoError(t, err)
		sessionReq.Header.Set("Content-Type", "application/json")

		// Send the session request
		client := &http.Client{}
		sessionResp, err := client.Do(sessionReq)
		require.NoError(t, err)
		defer sessionResp.Body.Close()

		// Verify session response status
		assert.Equal(t, http.StatusOK, sessionResp.StatusCode)

		// Parse session response
		var sessionResponse map[string]interface{}
		err = json.NewDecoder(sessionResp.Body).Decode(&sessionResponse)
		require.NoError(t, err)

		// Verify session response structure
		assert.Equal(t, "2.0", sessionResponse["jsonrpc"])
		assert.Equal(t, float64(1), sessionResponse["id"])
		assert.NotNil(t, sessionResponse["result"])

		// Extract session ID and token from response
		result := sessionResponse["result"].(map[string]interface{})
		sessionID := result["id"].(string)
		sessionToken := result["token"].(string)
		assert.NotEmpty(t, sessionID)
		assert.NotEmpty(t, sessionToken)

		// Create a command execution request with potential command injection
		injectionCommand := "print('Hello, world!'); os.system('echo \"INJECTED\"')"

		execRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/execute",
			"params": map[string]interface{}{
				"id":      sessionID,
				"token":   sessionToken,
				"command": injectionCommand,
			},
			"id": 2,
		}

		// Convert execution request to JSON
		execRequestBody, err := json.Marshal(execRequest)
		require.NoError(t, err)

		// Create execution HTTP request
		execReq, err := http.NewRequest("POST", server.URL+"/mcp", bytes.NewBuffer(execRequestBody))
		require.NoError(t, err)
		execReq.Header.Set("Content-Type", "application/json")

		// Send the execution request
		execResp, err := client.Do(execReq)
		require.NoError(t, err)
		defer execResp.Body.Close()

		// Verify execution response status
		assert.Equal(t, http.StatusOK, execResp.StatusCode)

		// Parse execution response
		var execResponse map[string]interface{}
		err = json.NewDecoder(execResp.Body).Decode(&execResponse)
		require.NoError(t, err)

		// Verify execution response structure
		assert.Equal(t, "2.0", execResponse["jsonrpc"])
		assert.Equal(t, float64(2), execResponse["id"])
		assert.NotNil(t, execResponse["result"])

		// Extract output from response
		execResult := execResponse["result"].(map[string]interface{})
		output := execResult["output"].(string)

		// Verify that only the legitimate command was executed
		assert.Contains(t, output, "Hello, world!")
		assert.NotContains(t, output, "INJECTED")

		// Create session close request
		closeRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/close",
			"params": map[string]interface{}{
				"id":    sessionID,
				"token": sessionToken,
			},
			"id": 3,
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
	})
}