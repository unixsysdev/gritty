package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockHandler implements the Handler interface for testing
type MockHandler struct {
	HandleFunc func(ctx context.Context, request *MCPRequest) *MCPResponse
}

func (h *MockHandler) Handle(ctx context.Context, request *MCPRequest) *MCPResponse {
	return h.HandleFunc(ctx, request)
}

func TestNewServer(t *testing.T) {
	// Test case 1: Create new server
	t.Run("NewServer", func(t *testing.T) {
		config := &ServerConfig{
			Host:         "localhost",
			Port:         8080,
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		server := NewServer(config)

		// Verify server is created
		require.NotNil(t, server)
		assert.Equal(t, config, server.config)
		assert.NotNil(t, server.httpServer)
		assert.NotNil(t, server.router)
		assert.NotNil(t, server.handlers)
		assert.NotNil(t, server.middleware)
		assert.NotNil(t, server.logger)
		assert.NotNil(t, server.metrics)
	})
}

func TestServer_RegisterHandler(t *testing.T) {
	// Test case 1: Register handler
	t.Run("RegisterHandler", func(t *testing.T) {
		server := &Server{
			handlers: make(map[string]Handler),
		}

		handler := &MockHandler{
			HandleFunc: func(ctx context.Context, request *MCPRequest) *MCPResponse {
				return NewMCPResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		server.RegisterHandler("test-method", handler)

		// Verify handler is registered
		assert.Contains(t, server.handlers, "test-method")
		assert.Equal(t, handler, server.handlers["test-method"])
	})
}

func TestServer_RegisterMiddleware(t *testing.T) {
	// Test case 1: Register middleware
	t.Run("RegisterMiddleware", func(t *testing.T) {
		server := &Server{
			middleware: make([]Middleware, 0),
		}

		middleware := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r)
			})
		}

		server.RegisterMiddleware(middleware)

		// Verify middleware is registered
		assert.Len(t, server.middleware, 1)
		assert.Equal(t, middleware, server.middleware[0])
	})
}

func TestServer_RegisterRoute(t *testing.T) {
	// Test case 1: Register GET route
	t.Run("RegisterGETRoute", func(t *testing.T) {
		server := &Server{
			router: mux.NewRouter(),
		}

		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("GET response"))
		})

		server.RegisterRoute("GET", "/test", handler)

		// Verify route is registered
		req := httptest.NewRequest("GET", "/test", nil)
		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "GET response", rr.Body.String())
	})

	// Test case 2: Register POST route
	t.Run("RegisterPOSTRoute", func(t *testing.T) {
		server := &Server{
			router: mux.NewRouter(),
		}

		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("POST response"))
		})

		server.RegisterRoute("POST", "/test", handler)

		// Verify route is registered
		req := httptest.NewRequest("POST", "/test", nil)
		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "POST response", rr.Body.String())
	})
}

func TestServer_Start(t *testing.T) {
	// Test case 1: Start server
	t.Run("StartServer", func(t *testing.T) {
		config := &ServerConfig{
			Host:         "localhost",
			Port:         0, // Use random port
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		server := NewServer(config)

		// Start server in goroutine
		go func() {
			err := server.Start()
			assert.NoError(t, err)
		}()

		// Wait for server to start
		time.Sleep(100 * time.Millisecond)

		// Verify server is running
		assert.True(t, server.IsRunning())

		// Stop server
		err := server.Stop()
		assert.NoError(t, err)

		// Wait for server to stop
		time.Sleep(100 * time.Millisecond)

		// Verify server is stopped
		assert.False(t, server.IsRunning())
	})
}

func TestServer_Stop(t *testing.T) {
	// Test case 1: Stop server
	t.Run("StopServer", func(t *testing.T) {
		config := &ServerConfig{
			Host:         "localhost",
			Port:         0, // Use random port
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		server := NewServer(config)

		// Start server in goroutine
		go func() {
			err := server.Start()
			assert.NoError(t, err)
		}()

		// Wait for server to start
		time.Sleep(100 * time.Millisecond)

		// Verify server is running
		assert.True(t, server.IsRunning())

		// Stop server
		err := server.Stop()
		assert.NoError(t, err)

		// Wait for server to stop
		time.Sleep(100 * time.Millisecond)

		// Verify server is stopped
		assert.False(t, server.IsRunning())
	})

	// Test case 2: Stop stopped server
	t.Run("StopStoppedServer", func(t *testing.T) {
		config := &ServerConfig{
			Host:         "localhost",
			Port:         0, // Use random port
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		server := NewServer(config)

		// Verify server is not running
		assert.False(t, server.IsRunning())

		// Stop server
		err := server.Stop()
		assert.NoError(t, err)

		// Verify server is still not running
		assert.False(t, server.IsRunning())
	})
}

func TestServer_IsRunning(t *testing.T) {
	// Test case 1: Check if server is running
	t.Run("IsRunning", func(t *testing.T) {
		config := &ServerConfig{
			Host:         "localhost",
			Port:         0, // Use random port
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		server := NewServer(config)

		// Verify server is not running
		assert.False(t, server.IsRunning())

		// Start server in goroutine
		go func() {
			err := server.Start()
			assert.NoError(t, err)
		}()

		// Wait for server to start
		time.Sleep(100 * time.Millisecond)

		// Verify server is running
		assert.True(t, server.IsRunning())

		// Stop server
		err := server.Stop()
		assert.NoError(t, err)

		// Wait for server to stop
		time.Sleep(100 * time.Millisecond)

		// Verify server is stopped
		assert.False(t, server.IsRunning())
	})
}

func TestServer_handleRPC(t *testing.T) {
	// Test case 1: Handle RPC request with valid method
	t.Run("HandleValidRPCRequest", func(t *testing.T) {
		server := &Server{
			handlers: make(map[string]Handler),
		}

		handler := &MockHandler{
			HandleFunc: func(ctx context.Context, request *MCPRequest) *MCPResponse {
				return NewMCPResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		server.RegisterHandler("test-method", handler)

		request := &MCPRequest{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  map[string]interface{}{"key": "value"},
		}

		response := server.handleRPC(context.Background(), request)

		// Verify response
		require.NotNil(t, response)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		require.NotNil(t, response.Result)
		assert.Equal(t, "success", response.Result["result"])
		assert.Nil(t, response.Error)
	})

	// Test case 2: Handle RPC request with invalid method
	t.Run("HandleInvalidRPCRequest", func(t *testing.T) {
		server := &Server{
			handlers: make(map[string]Handler),
		}

		request := &MCPRequest{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "invalid-method",
			Params:  map[string]interface{}{"key": "value"},
		}

		response := server.handleRPC(context.Background(), request)

		// Verify response
		require.NotNil(t, response)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		assert.Nil(t, response.Result)
		require.NotNil(t, response.Error)
		assert.Equal(t, MethodNotFoundCode, response.Error.Code)
		assert.Equal(t, "Method not found: invalid-method", response.Error.Message)
	})
}

func TestServer_handleHTTP(t *testing.T) {
	// Test case 1: Handle HTTP request with valid JSON
	t.Run("HandleValidHTTPRequest", func(t *testing.T) {
		server := &Server{
			handlers: make(map[string]Handler),
		}

		handler := &MockHandler{
			HandleFunc: func(ctx context.Context, request *MCPRequest) *MCPResponse {
				return NewMCPResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		server.RegisterHandler("test-method", handler)

		request := &MCPRequest{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  map[string]interface{}{"key": "value"},
		}

		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		req := httptest.NewRequest("POST", "/rpc", bytes.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()

		server.handleHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response MCPResponse
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		require.NotNil(t, response.Result)
		assert.Equal(t, "success", response.Result["result"])
		assert.Nil(t, response.Error)
	})

	// Test case 2: Handle HTTP request with invalid JSON
	t.Run("HandleInvalidHTTPRequest", func(t *testing.T) {
		server := &Server{
			handlers: make(map[string]Handler),
		}

		req := httptest.NewRequest("POST", "/rpc", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()

		server.handleHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response MCPResponse
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Nil(t, response.ID)
		assert.Nil(t, response.Result)
		require.NotNil(t, response.Error)
		assert.Equal(t, ParseErrorCode, response.Error.Code)
		assert.Contains(t, response.Error.Message, "invalid character")
	})

	// Test case 3: Handle HTTP request with invalid method
	t.Run("HandleHTTPRequestWithInvalidMethod", func(t *testing.T) {
		server := &Server{
			handlers: make(map[string]Handler),
		}

		request := &MCPRequest{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "invalid-method",
			Params:  map[string]interface{}{"key": "value"},
		}

		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		req := httptest.NewRequest("POST", "/rpc", bytes.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()

		server.handleHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response MCPResponse
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		assert.Nil(t, response.Result)
		require.NotNil(t, response.Error)
		assert.Equal(t, MethodNotFoundCode, response.Error.Code)
		assert.Equal(t, "Method not found: invalid-method", response.Error.Message)
	})

	// Test case 4: Handle HTTP request with invalid HTTP method
	t.Run("HandleHTTPRequestWithInvalidHTTPMethod", func(t *testing.T) {
		server := &Server{
			handlers: make(map[string]Handler),
		}

		req := httptest.NewRequest("GET", "/rpc", nil)
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()

		server.handleHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusMethodNotAllowed, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response MCPResponse
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Nil(t, response.ID)
		assert.Nil(t, response.Result)
		require.NotNil(t, response.Error)
		assert.Equal(t, InvalidRequestErrorCode, response.Error.Code)
		assert.Equal(t, "Invalid request method: GET", response.Error.Message)
	})

	// Test case 5: Handle HTTP request with invalid content type
	t.Run("HandleHTTPRequestWithInvalidContentType", func(t *testing.T) {
		server := &Server{
			handlers: make(map[string]Handler),
		}

		req := httptest.NewRequest("POST", "/rpc", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "text/plain")

		rr := httptest.NewRecorder()

		server.handleHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusUnsupportedMediaType, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response Response
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Nil(t, response.ID)
		assert.Nil(t, response.Result)
		require.NotNil(t, response.Error)
		assert.Equal(t, InvalidRequestErrorCode, response.Error.Code)
		assert.Equal(t, "Invalid content type: text/plain", response.Error.Message)
	})
}

func TestServer_applyMiddleware(t *testing.T) {
	// Test case 1: Apply middleware
	t.Run("ApplyMiddleware", func(t *testing.T) {
		server := &Server{
			middleware: make([]Middleware, 0),
		}

		// Add middleware that adds a header
		middleware1 := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Middleware-1", "applied")
				next.ServeHTTP(w, r)
			})
		}

		// Add middleware that adds another header
		middleware2 := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Middleware-2", "applied")
				next.ServeHTTP(w, r)
			})
		}

		server.RegisterMiddleware(middleware1)
		server.RegisterMiddleware(middleware2)

		// Create a final handler that adds a response
		finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Final response"))
		})

		// Apply middleware
		handler := server.applyMiddleware(finalHandler)

		// Test the handler
		req := httptest.NewRequest("GET", "/test", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "Final response", rr.Body.String())
		assert.Equal(t, "applied", rr.Header().Get("X-Middleware-1"))
		assert.Equal(t, "applied", rr.Header().Get("X-Middleware-2"))
	})
}

func TestServer_setupRoutes(t *testing.T) {
	// Test case 1: Setup routes
	t.Run("SetupRoutes", func(t *testing.T) {
		server := &Server{
			router: mux.NewRouter(),
		}

		server.setupRoutes()

		// Test RPC route
		req := httptest.NewRequest("POST", "/rpc", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)

		// Test health route
		req = httptest.NewRequest("GET", "/health", nil)
		rr = httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var healthResponse map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &healthResponse)
		require.NoError(t, err)
		assert.Equal(t, "ok", healthResponse["status"])

		// Test metrics route
		req = httptest.NewRequest("GET", "/metrics", nil)
		rr = httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "text/plain; version=0.0.4; charset=utf-8", rr.Header().Get("Content-Type"))
	})
}

func TestServer_handleHealth(t *testing.T) {
	// Test case 1: Handle health check
	t.Run("HandleHealthCheck", func(t *testing.T) {
		server := &Server{}

		req := httptest.NewRequest("GET", "/health", nil)
		rr := httptest.NewRecorder()

		server.handleHealth(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var healthResponse map[string]interface{}
		err := json.Unmarshal(rr.Body.Bytes(), &healthResponse)
		require.NoError(t, err)
		assert.Equal(t, "ok", healthResponse["status"])
		assert.Contains(t, healthResponse, "timestamp")
		assert.Contains(t, healthResponse, "version")
	})
}

func TestServer_handleMetrics(t *testing.T) {
	// Test case 1: Handle metrics
	t.Run("HandleMetrics", func(t *testing.T) {
		server := &Server{}

		req := httptest.NewRequest("GET", "/metrics", nil)
		rr := httptest.NewRecorder()

		server.handleMetrics(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "text/plain; version=0.0.4; charset=utf-8", rr.Header().Get("Content-Type"))
		assert.NotEmpty(t, rr.Body.String())
		assert.Contains(t, rr.Body.String(), "# HELP")
		assert.Contains(t, rr.Body.String(), "# TYPE")
	})
}