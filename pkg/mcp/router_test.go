package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockHandler implements the Handler interface for testing
type MockRouterHandler struct {
	HandleFunc func(ctx context.Context, request *MCPRequest) *MCPResponse
}

func (h *MockRouterHandler) Handle(ctx context.Context, request *MCPRequest) *MCPResponse {
	return h.HandleFunc(ctx, request)
}

func TestNewRouter(t *testing.T) {
	// Test case 1: Create new router
	t.Run("NewRouter", func(t *testing.T) {
		router := NewRouter()

		// Verify router is created
		require.NotNil(t, router)
		assert.NotNil(t, router.muxRouter)
		assert.NotNil(t, router.middleware)
		assert.NotNil(t, router.routes)
		assert.NotNil(t, router.routeGroups)
	})
}

func TestRouter_RegisterRoute(t *testing.T) {
	// Test case 1: Register route
	t.Run("RegisterRoute", func(t *testing.T) {
		router := NewRouter()

		handler := &MockRouterHandler{
			HandleFunc: func(ctx context.Context, request *MCPRequest) *MCPResponse {
				return NewMCPResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		router.RegisterRoute("test-method", handler)

		// Verify route is registered
		assert.Contains(t, router.routes, "test-method")
		assert.Equal(t, handler, router.routes["test-method"])
	})
}

func TestRouter_RegisterMiddleware(t *testing.T) {
	// Test case 1: Register middleware
	t.Run("RegisterMiddleware", func(t *testing.T) {
		router := NewRouter()

		middleware := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r)
			})
		}

		router.RegisterMiddleware(middleware)

		// Verify middleware is registered
		assert.Len(t, router.middleware, 1)
		assert.Equal(t, middleware, router.middleware[0])
	})
}

func TestRouter_CreateGroup(t *testing.T) {
	// Test case 1: Create group
	t.Run("CreateGroup", func(t *testing.T) {
		router := NewRouter()

		group := router.CreateGroup("/api")

		// Verify group is created
		require.NotNil(t, group)
		assert.Equal(t, "/api", group.prefix)
		assert.Equal(t, router, group.router)
		assert.Contains(t, router.routeGroups, "/api")
		assert.Equal(t, group, router.routeGroups["/api"])
	})
}

func TestRouter_GetHTTPHandler(t *testing.T) {
	// Test case 1: Get HTTP handler
	t.Run("GetHTTPHandler", func(t *testing.T) {
		router := NewRouter()

		handler := &MockRouterHandler{
			HandleFunc: func(ctx context.Context, request *Request) *Response {
				return NewSuccessResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		router.RegisterRoute("test-method", handler)

		httpHandler := router.GetHTTPHandler()

		// Verify HTTP handler is created
		require.NotNil(t, httpHandler)

		// Test the handler
		req := httptest.NewRequest("POST", "/rpc", nil)
		rr := httptest.NewRecorder()
		httpHandler.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestRouter_handleRPC(t *testing.T) {
	// Test case 1: Handle RPC request with valid method
	t.Run("HandleValidRPCRequest", func(t *testing.T) {
		router := NewRouter()

		handler := &MockRouterHandler{
			HandleFunc: func(ctx context.Context, request *Request) *Response {
				return NewSuccessResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		router.RegisterRoute("test-method", handler)

		request := &MCPRequest{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  map[string]interface{}{"key": "value"},
		}

		response := router.handleRPC(context.Background(), request)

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
		router := NewRouter()

		request := &MCPRequest{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "invalid-method",
			Params:  map[string]interface{}{"key": "value"},
		}

		response := router.handleRPC(context.Background(), request)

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

func TestRouter_handleHTTP(t *testing.T) {
	// Test case 1: Handle HTTP request with valid JSON
	t.Run("HandleValidHTTPRequest", func(t *testing.T) {
		router := NewRouter()

		handler := &MockRouterHandler{
			HandleFunc: func(ctx context.Context, request *MCPRequest) *MCPResponse {
				return NewMCPResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		router.RegisterRoute("test-method", handler)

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

		router.handleHTTP(rr, req)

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
		router := NewRouter()

		req := httptest.NewRequest("POST", "/rpc", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()

		router.handleHTTP(rr, req)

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
		router := NewRouter()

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

		router.handleHTTP(rr, req)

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
		router := NewRouter()

		req := httptest.NewRequest("GET", "/rpc", nil)
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()

		router.handleHTTP(rr, req)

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
		router := NewRouter()

		req := httptest.NewRequest("POST", "/rpc", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "text/plain")

		rr := httptest.NewRecorder()

		router.handleHTTP(rr, req)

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

func TestRouter_applyMiddleware(t *testing.T) {
	// Test case 1: Apply middleware
	t.Run("ApplyMiddleware", func(t *testing.T) {
		router := NewRouter()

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

		router.RegisterMiddleware(middleware1)
		router.RegisterMiddleware(middleware2)

		// Create a final handler that adds a response
		finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Final response"))
		})

		// Apply middleware
		handler := router.applyMiddleware(finalHandler)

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

func TestRouter_setupRoutes(t *testing.T) {
	// Test case 1: Setup routes
	t.Run("SetupRoutes", func(t *testing.T) {
		router := NewRouter()

		router.setupRoutes()

		// Test RPC route
		req := httptest.NewRequest("POST", "/rpc", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		router.muxRouter.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestRouteGroup_RegisterRoute(t *testing.T) {
	// Test case 1: Register route in group
	t.Run("RegisterRouteInGroup", func(t *testing.T) {
		router := NewRouter()
		group := router.CreateGroup("/api")

		handler := &MockRouterHandler{
			HandleFunc: func(ctx context.Context, request *MCPRequest) *MCPResponse {
				return NewMCPResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		group.RegisterRoute("test-method", handler)

		// Verify route is registered in group
		assert.Contains(t, group.routes, "test-method")
		assert.Equal(t, handler, group.routes["test-method"])
	})
}

func TestRouteGroup_RegisterMiddleware(t *testing.T) {
	// Test case 1: Register middleware in group
	t.Run("RegisterMiddlewareInGroup", func(t *testing.T) {
		router := NewRouter()
		group := router.CreateGroup("/api")

		middleware := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r)
			})
		}

		group.RegisterMiddleware(middleware)

		// Verify middleware is registered in group
		assert.Len(t, group.middleware, 1)
		assert.Equal(t, middleware, group.middleware[0])
	})
}

func TestRouteGroup_CreateGroup(t *testing.T) {
	// Test case 1: Create nested group
	t.Run("CreateNestedGroup", func(t *testing.T) {
		router := NewRouter()
		group := router.CreateGroup("/api")
		subGroup := group.CreateGroup("/v1")

		// Verify nested group is created
		require.NotNil(t, subGroup)
		assert.Equal(t, "/api/v1", subGroup.prefix)
		assert.Equal(t, router, subGroup.router)
		assert.Contains(t, group.routeGroups, "/v1")
		assert.Equal(t, subGroup, group.routeGroups["/v1"])
	})
}

func TestRouteGroup_GetHTTPHandler(t *testing.T) {
	// Test case 1: Get HTTP handler for group
	t.Run("GetHTTPHandlerForGroup", func(t *testing.T) {
		router := NewRouter()
		group := router.CreateGroup("/api")

		handler := &MockRouterHandler{
			HandleFunc: func(ctx context.Context, request *Request) *Response {
				return NewSuccessResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		group.RegisterRoute("test-method", handler)

		httpHandler := group.GetHTTPHandler()

		// Verify HTTP handler is created
		require.NotNil(t, httpHandler)

		// Test the handler
		req := httptest.NewRequest("POST", "/api/rpc", nil)
		rr := httptest.NewRecorder()
		httpHandler.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestRouteGroup_handleRPC(t *testing.T) {
	// Test case 1: Handle RPC request in group with valid method
	t.Run("HandleValidRPCRequestInGroup", func(t *testing.T) {
		router := NewRouter()
		group := router.CreateGroup("/api")

		handler := &MockRouterHandler{
			HandleFunc: func(ctx context.Context, request *MCPRequest) *MCPResponse {
				return NewMCPResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		group.RegisterRoute("test-method", handler)

		request := &MCPRequest{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  map[string]interface{}{"key": "value"},
		}

		response := group.handleRPC(context.Background(), request)

		// Verify response
		require.NotNil(t, response)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		require.NotNil(t, response.Result)
		assert.Equal(t, "success", response.Result["result"])
		assert.Nil(t, response.Error)
	})
}

func TestRouteGroup_handleHTTP(t *testing.T) {
	// Test case 1: Handle HTTP request in group with valid JSON
	t.Run("HandleValidHTTPRequestInGroup", func(t *testing.T) {
		router := NewRouter()
		group := router.CreateGroup("/api")

		handler := &MockRouterHandler{
			HandleFunc: func(ctx context.Context, request *Request) *Response {
				return NewSuccessResponse(request.ID, map[string]interface{}{
					"result": "success",
				})
			},
		}

		group.RegisterRoute("test-method", handler)

		request := &Request{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  map[string]interface{}{"key": "value"},
		}

		requestBody, err := json.Marshal(request)
		require.NoError(t, err)

		req := httptest.NewRequest("POST", "/api/rpc", bytes.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()

		group.handleHTTP(rr, req)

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
}

func TestRouteGroup_applyMiddleware(t *testing.T) {
	// Test case 1: Apply middleware in group
	t.Run("ApplyMiddlewareInGroup", func(t *testing.T) {
		router := NewRouter()
		group := router.CreateGroup("/api")

		// Add middleware that adds a header
		middleware1 := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Group-Middleware-1", "applied")
				next.ServeHTTP(w, r)
			})
		}

		// Add middleware that adds another header
		middleware2 := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Group-Middleware-2", "applied")
				next.ServeHTTP(w, r)
			})
		}

		group.RegisterMiddleware(middleware1)
		group.RegisterMiddleware(middleware2)

		// Create a final handler that adds a response
		finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Final response"))
		})

		// Apply middleware
		handler := group.applyMiddleware(finalHandler)

		// Test the handler
		req := httptest.NewRequest("GET", "/api/test", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Equal(t, "Final response", rr.Body.String())
		assert.Equal(t, "applied", rr.Header().Get("X-Group-Middleware-1"))
		assert.Equal(t, "applied", rr.Header().Get("X-Group-Middleware-2"))
	})
}

func TestRouteGroup_setupRoutes(t *testing.T) {
	// Test case 1: Setup routes in group
	t.Run("SetupRoutesInGroup", func(t *testing.T) {
		router := NewRouter()
		group := router.CreateGroup("/api")

		group.setupRoutes()

		// Test RPC route
		req := httptest.NewRequest("POST", "/api/rpc", bytes.NewReader([]byte("{}")))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		group.muxRouter.ServeHTTP(rr, req)

		// Verify response
		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}