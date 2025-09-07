package integration

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/mcp"
)

// NewTestServer creates a new test server for integration testing
func NewTestServer() *httptest.Server {
	// Create a new MCP server
	cfg := config.NewConfig()
	logger := logging.NewLogger(&logging.LoggerConfig{
		Level:  "debug",
		Format: "text",
	})
	mcpServer := mcp.NewMCPServer(cfg, logger)

	// Create a new HTTP server
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle the request using the MCP server
		mcpServer.ServeHTTP(w, r)
	}))

	return httpServer
}

// NewTestServerWithConfig creates a new test server with custom configuration
func NewTestServerWithConfig(config interface{}) *httptest.Server {
	// Create a new MCP server with custom configuration
	cfg := config.NewConfig()
	logger := logging.NewLogger(&logging.LoggerConfig{
		Level:  "debug",
		Format: "text",
	})
	mcpServer := mcp.NewMCPServer(cfg, logger)

	// Create a new HTTP server
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle the request using the MCP server
		mcpServer.ServeHTTP(w, r)
	}))

	return httpServer
}

// NewTestClient creates a new test client for the test server
func NewTestClient(server *httptest.Server) *http.Client {
	// Create a new HTTP client
	client := &http.Client{}

	return client
}

// NewTestRequest creates a new test request for the test server
func NewTestRequest(server *httptest.Server, method string, path string, body []byte) *http.Request {
	// Create a new HTTP request
	req := httptest.NewRequest(method, server.URL+path, nil)

	// Set the content type if there is a body
	if len(body) > 0 {
		if len(body) > 0 {
			req.Body = io.NopCloser(bytes.NewReader(body))
		}
		req.Header.Set("Content-Type", "application/json")
	}

	return req
}

// NewTestJSONRequest creates a new test JSON request for the test server
func NewTestJSONRequest(server *httptest.Server, method string, path string, body interface{}) *http.Request {
	// Create a new HTTP request
	req := httptest.NewRequest(method, server.URL+path, nil)

	// Set the content type
	req.Header.Set("Content-Type", "application/json")

	return req
}