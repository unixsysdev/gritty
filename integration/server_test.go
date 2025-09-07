package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServerIntegration(t *testing.T) {
	// Test case 1: Server initialization and basic request handling
	t.Run("ServerInitializationAndBasicRequestHandling", func(t *testing.T) {
		// Create a new server instance
		server := NewTestServer()

		// Verify server is initialized
		require.NotNil(t, server)

		// Create a test request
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
		req := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(requestBody))
		req.Header.Set("Content-Type", "application/json")

		// Create HTTP response recorder
		w := httptest.NewRecorder()

		// Handle the request
		server.ServeHTTP(w, req)

		// Verify response status
		assert.Equal(t, http.StatusOK, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["result"])
	})

	// Test case 2: Server handles multiple requests
	t.Run("ServerHandlesMultipleRequests", func(t *testing.T) {
		// Create a new server instance
		server := NewTestServer()

		// Verify server is initialized
		require.NotNil(t, server)

		// Create first request
		request1 := map[string]interface{}{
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

		// Convert first request to JSON
		requestBody1, err := json.Marshal(request1)
		require.NoError(t, err)

		// Create first HTTP request
		req1 := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(requestBody1))
		req1.Header.Set("Content-Type", "application/json")

		// Create first HTTP response recorder
		w1 := httptest.NewRecorder()

		// Handle the first request
		server.ServeHTTP(w1, req1)

		// Verify first response status
		assert.Equal(t, http.StatusOK, w1.Code)

		// Create second request
		request2 := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "ping",
			"id":      2,
		}

		// Convert second request to JSON
		requestBody2, err := json.Marshal(request2)
		require.NoError(t, err)

		// Create second HTTP request
		req2 := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(requestBody2))
		req2.Header.Set("Content-Type", "application/json")

		// Create second HTTP response recorder
		w2 := httptest.NewRecorder()

		// Handle the second request
		server.ServeHTTP(w2, req2)

		// Verify second response status
		assert.Equal(t, http.StatusOK, w2.Code)

		// Parse second response
		var response2 map[string]interface{}
		err = json.Unmarshal(w2.Body.Bytes(), &response2)
		require.NoError(t, err)

		// Verify second response structure
		assert.Equal(t, "2.0", response2["jsonrpc"])
		assert.Equal(t, float64(2), response2["id"])
		assert.NotNil(t, response2["result"])
	})

	// Test case 3: Server handles invalid JSON
	t.Run("ServerHandlesInvalidJSON", func(t *testing.T) {
		// Create a new server instance
		server := NewTestServer()

		// Verify server is initialized
		require.NotNil(t, server)

		// Create invalid JSON request
		requestBody := []byte("{ invalid json }")

		// Create HTTP request
		req := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(requestBody))
		req.Header.Set("Content-Type", "application/json")

		// Create HTTP response recorder
		w := httptest.NewRecorder()

		// Handle the request
		server.ServeHTTP(w, req)

		// Verify response status
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	// Test case 4: Server handles invalid JSON-RPC
	t.Run("ServerHandlesInvalidJSONRPC", func(t *testing.T) {
		// Create a new server instance
		server := NewTestServer()

		// Verify server is initialized
		require.NotNil(t, server)

		// Create invalid JSON-RPC request
		request := map[string]interface{}{
			"jsonrpc": "1.0",
			"method":  "initialize",
			"id":      1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		// Create HTTP request
		req := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(requestBody))
		req.Header.Set("Content-Type", "application/json")

		// Create HTTP response recorder
		w := httptest.NewRecorder()

		// Handle the request
		server.ServeHTTP(w, req)

		// Verify response status
		assert.Equal(t, http.StatusBadRequest, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["error"])
	})

	// Test case 5: Server handles unknown method
	t.Run("ServerHandlesUnknownMethod", func(t *testing.T) {
		// Create a new server instance
		server := NewTestServer()

		// Verify server is initialized
		require.NotNil(t, server)

		// Create request with unknown method
		request := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "unknown_method",
			"id":      1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		// Create HTTP request
		req := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(requestBody))
		req.Header.Set("Content-Type", "application/json")

		// Create HTTP response recorder
		w := httptest.NewRecorder()

		// Handle the request
		server.ServeHTTP(w, req)

		// Verify response status
		assert.Equal(t, http.StatusNotFound, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["error"])
	})
}

func TestServerContainerIntegration(t *testing.T) {
	// Test case 1: Server container creation and management
	t.Run("ServerContainerCreationAndManagement", func(t *testing.T) {
		// Create a new server instance
		server := NewTestServer()

		// Verify server is initialized
		require.NotNil(t, server)

		// Create container creation request
		request := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "containers/create",
			"params": map[string]interface{}{
				"image":   "alpine:latest",
				"name":    "test-container",
				"command": []string{"echo", "hello"},
			},
			"id": 1,
		}

		// Convert request to JSON
		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		// Create HTTP request
		req := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(requestBody))
		req.Header.Set("Content-Type", "application/json")

		// Create HTTP response recorder
		w := httptest.NewRecorder()

		// Handle the request
		server.ServeHTTP(w, req)

		// Verify response status
		assert.Equal(t, http.StatusOK, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["result"])

		// Extract container ID from response
		result := response["result"].(map[string]interface{})
		containerID := result["id"].(string)
		assert.NotEmpty(t, containerID)

		// Create container status request
		statusRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "containers/status",
			"params": map[string]interface{}{
				"id": containerID,
			},
			"id": 2,
		}

		// Convert status request to JSON
		statusRequestBody, err := json.Marshal(statusRequest)
		require.NoError(t, err)

		// Create status HTTP request
		statusReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(statusRequestBody))
		statusReq.Header.Set("Content-Type", "application/json")

		// Create status HTTP response recorder
		statusW := httptest.NewRecorder()

		// Handle the status request
		server.ServeHTTP(statusW, statusReq)

		// Verify status response status
		assert.Equal(t, http.StatusOK, statusW.Code)

		// Parse status response
		var statusResponse map[string]interface{}
		err = json.Unmarshal(statusW.Body.Bytes(), &statusResponse)
		require.NoError(t, err)

		// Verify status response structure
		assert.Equal(t, "2.0", statusResponse["jsonrpc"])
		assert.Equal(t, float64(2), statusResponse["id"])
		assert.NotNil(t, statusResponse["result"])

		// Create container stop request
		stopRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "containers/stop",
			"params": map[string]interface{}{
				"id": containerID,
			},
			"id": 3,
		}

		// Convert stop request to JSON
		stopRequestBody, err := json.Marshal(stopRequest)
		require.NoError(t, err)

		// Create stop HTTP request
		stopReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(stopRequestBody))
		stopReq.Header.Set("Content-Type", "application/json")

		// Create stop HTTP response recorder
		stopW := httptest.NewRecorder()

		// Handle the stop request
		server.ServeHTTP(stopW, stopReq)

		// Verify stop response status
		assert.Equal(t, http.StatusOK, stopW.Code)

		// Parse stop response
		var stopResponse map[string]interface{}
		err = json.Unmarshal(stopW.Body.Bytes(), &stopResponse)
		require.NoError(t, err)

		// Verify stop response structure
		assert.Equal(t, "2.0", stopResponse["jsonrpc"])
		assert.Equal(t, float64(3), stopResponse["id"])
		assert.NotNil(t, stopResponse["result"])
	})
}

func TestServerSessionIntegration(t *testing.T) {
	// Test case 1: Server session creation and management
	t.Run("ServerSessionCreationAndManagement", func(t *testing.T) {
		// Create a new server instance
		server := NewTestServer()

		// Verify server is initialized
		require.NotNil(t, server)

		// Create session creation request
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
		req := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(requestBody))
		req.Header.Set("Content-Type", "application/json")

		// Create HTTP response recorder
		w := httptest.NewRecorder()

		// Handle the request
		server.ServeHTTP(w, req)

		// Verify response status
		assert.Equal(t, http.StatusOK, w.Code)

		// Parse response
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Verify response structure
		assert.Equal(t, "2.0", response["jsonrpc"])
		assert.Equal(t, float64(1), response["id"])
		assert.NotNil(t, response["result"])

		// Extract session ID from response
		result := response["result"].(map[string]interface{})
		sessionID := result["id"].(string)
		assert.NotEmpty(t, sessionID)

		// Create session status request
		statusRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/status",
			"params": map[string]interface{}{
				"id": sessionID,
			},
			"id": 2,
		}

		// Convert status request to JSON
		statusRequestBody, err := json.Marshal(statusRequest)
		require.NoError(t, err)

		// Create status HTTP request
		statusReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(statusRequestBody))
		statusReq.Header.Set("Content-Type", "application/json")

		// Create status HTTP response recorder
		statusW := httptest.NewRecorder()

		// Handle the status request
		server.ServeHTTP(statusW, statusReq)

		// Verify status response status
		assert.Equal(t, http.StatusOK, statusW.Code)

		// Parse status response
		var statusResponse map[string]interface{}
		err = json.Unmarshal(statusW.Body.Bytes(), &statusResponse)
		require.NoError(t, err)

		// Verify status response structure
		assert.Equal(t, "2.0", statusResponse["jsonrpc"])
		assert.Equal(t, float64(2), statusResponse["id"])
		assert.NotNil(t, statusResponse["result"])

		// Create session execution request
		execRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/execute",
			"params": map[string]interface{}{
				"id":      sessionID,
				"command": "print('Hello, world!')",
			},
			"id": 3,
		}

		// Convert execution request to JSON
		execRequestBody, err := json.Marshal(execRequest)
		require.NoError(t, err)

		// Create execution HTTP request
		execReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(execRequestBody))
		execReq.Header.Set("Content-Type", "application/json")

		// Create execution HTTP response recorder
		execW := httptest.NewRecorder()

		// Handle the execution request
		server.ServeHTTP(execW, execReq)

		// Verify execution response status
		assert.Equal(t, http.StatusOK, execW.Code)

		// Parse execution response
		var execResponse map[string]interface{}
		err = json.Unmarshal(execW.Body.Bytes(), &execResponse)
		require.NoError(t, err)

		// Verify execution response structure
		assert.Equal(t, "2.0", execResponse["jsonrpc"])
		assert.Equal(t, float64(3), execResponse["id"])
		assert.NotNil(t, execResponse["result"])

		// Create session close request
		closeRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/close",
			"params": map[string]interface{}{
				"id": sessionID,
			},
			"id": 4,
		}

		// Convert close request to JSON
		closeRequestBody, err := json.Marshal(closeRequest)
		require.NoError(t, err)

		// Create close HTTP request
		closeReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(closeRequestBody))
		closeReq.Header.Set("Content-Type", "application/json")

		// Create close HTTP response recorder
		closeW := httptest.NewRecorder()

		// Handle the close request
		server.ServeHTTP(closeW, closeReq)

		// Verify close response status
		assert.Equal(t, http.StatusOK, closeW.Code)

		// Parse close response
		var closeResponse map[string]interface{}
		err = json.Unmarshal(closeW.Body.Bytes(), &closeResponse)
		require.NoError(t, err)

		// Verify close response structure
		assert.Equal(t, "2.0", closeResponse["jsonrpc"])
		assert.Equal(t, float64(4), closeResponse["id"])
		assert.NotNil(t, closeResponse["result"])
	})
}

func TestServerFileIntegration(t *testing.T) {
	// Test case 1: Server file operations
	t.Run("ServerFileOperations", func(t *testing.T) {
		// Create a new server instance
		server := NewTestServer()

		// Verify server is initialized
		require.NotNil(t, server)

		// Create session creation request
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
		sessionReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(sessionRequestBody))
		sessionReq.Header.Set("Content-Type", "application/json")

		// Create session HTTP response recorder
		sessionW := httptest.NewRecorder()

		// Handle the session request
		server.ServeHTTP(sessionW, sessionReq)

		// Verify session response status
		assert.Equal(t, http.StatusOK, sessionW.Code)

		// Parse session response
		var sessionResponse map[string]interface{}
		err = json.Unmarshal(sessionW.Body.Bytes(), &sessionResponse)
		require.NoError(t, err)

		// Verify session response structure
		assert.Equal(t, "2.0", sessionResponse["jsonrpc"])
		assert.Equal(t, float64(1), sessionResponse["id"])
		assert.NotNil(t, sessionResponse["result"])

		// Extract session ID from response
		result := sessionResponse["result"].(map[string]interface{})
		sessionID := result["id"].(string)
		assert.NotEmpty(t, sessionID)

		// Create file write request
		writeRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "files/write",
			"params": map[string]interface{}{
				"id":     sessionID,
				"path":   "/tmp/test.txt",
				"content": "Hello, world!",
			},
			"id": 2,
		}

		// Convert write request to JSON
		writeRequestBody, err := json.Marshal(writeRequest)
		require.NoError(t, err)

		// Create write HTTP request
		writeReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(writeRequestBody))
		writeReq.Header.Set("Content-Type", "application/json")

		// Create write HTTP response recorder
		writeW := httptest.NewRecorder()

		// Handle the write request
		server.ServeHTTP(writeW, writeReq)

		// Verify write response status
		assert.Equal(t, http.StatusOK, writeW.Code)

		// Parse write response
		var writeResponse map[string]interface{}
		err = json.Unmarshal(writeW.Body.Bytes(), &writeResponse)
		require.NoError(t, err)

		// Verify write response structure
		assert.Equal(t, "2.0", writeResponse["jsonrpc"])
		assert.Equal(t, float64(2), writeResponse["id"])
		assert.NotNil(t, writeResponse["result"])

		// Create file read request
		readRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "files/read",
			"params": map[string]interface{}{
				"id":   sessionID,
				"path": "/tmp/test.txt",
			},
			"id": 3,
		}

		// Convert read request to JSON
		readRequestBody, err := json.Marshal(readRequest)
		require.NoError(t, err)

		// Create read HTTP request
		readReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(readRequestBody))
		readReq.Header.Set("Content-Type", "application/json")

		// Create read HTTP response recorder
		readW := httptest.NewRecorder()

		// Handle the read request
		server.ServeHTTP(readW, readReq)

		// Verify read response status
		assert.Equal(t, http.StatusOK, readW.Code)

		// Parse read response
		var readResponse map[string]interface{}
		err = json.Unmarshal(readW.Body.Bytes(), &readResponse)
		require.NoError(t, err)

		// Verify read response structure
		assert.Equal(t, "2.0", readResponse["jsonrpc"])
		assert.Equal(t, float64(3), readResponse["id"])
		assert.NotNil(t, readResponse["result"])

		// Verify file content
		readResult := readResponse["result"].(map[string]interface{})
		content := readResult["content"].(string)
		assert.Equal(t, "Hello, world!", content)

		// Create file list request
		listRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "files/list",
			"params": map[string]interface{}{
				"id":   sessionID,
				"path": "/tmp",
			},
			"id": 4,
		}

		// Convert list request to JSON
		listRequestBody, err := json.Marshal(listRequest)
		require.NoError(t, err)

		// Create list HTTP request
		listReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(listRequestBody))
		listReq.Header.Set("Content-Type", "application/json")

		// Create list HTTP response recorder
		listW := httptest.NewRecorder()

		// Handle the list request
		server.ServeHTTP(listW, listReq)

		// Verify list response status
		assert.Equal(t, http.StatusOK, listW.Code)

		// Parse list response
		var listResponse map[string]interface{}
		err = json.Unmarshal(listW.Body.Bytes(), &listResponse)
		require.NoError(t, err)

		// Verify list response structure
		assert.Equal(t, "2.0", listResponse["jsonrpc"])
		assert.Equal(t, float64(4), listResponse["id"])
		assert.NotNil(t, listResponse["result"])

		// Verify file is in the list
		listResult := listResponse["result"].(map[string]interface{})
		files := listResult["files"].([]interface{})
		assert.True(t, len(files) > 0)

		// Create session close request
		closeRequest := map[string]interface{}{
			"jsonrpc": "2.0",
			"method":  "sessions/close",
			"params": map[string]interface{}{
				"id": sessionID,
			},
			"id": 5,
		}

		// Convert close request to JSON
		closeRequestBody, err := json.Marshal(closeRequest)
		require.NoError(t, err)

		// Create close HTTP request
		closeReq := httptest.NewRequest("POST", "/mcp", bytes.NewBuffer(closeRequestBody))
		closeReq.Header.Set("Content-Type", "application/json")

		// Create close HTTP response recorder
		closeW := httptest.NewRecorder()

		// Handle the close request
		server.ServeHTTP(closeW, closeReq)

		// Verify close response status
		assert.Equal(t, http.StatusOK, closeW.Code)

		// Parse close response
		var closeResponse map[string]interface{}
		err = json.Unmarshal(closeW.Body.Bytes(), &closeResponse)
		require.NoError(t, err)

		// Verify close response structure
		assert.Equal(t, "2.0", closeResponse["jsonrpc"])
		assert.Equal(t, float64(5), closeResponse["id"])
		assert.NotNil(t, closeResponse["result"])
	})
}