package mcp

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequest_ID(t *testing.T) {
	// Test case 1: Get ID
	t.Run("GetID", func(t *testing.T) {
		request := &Request{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  nil,
		}

		id := request.ID()

		// Verify ID is returned
		assert.Equal(t, "test-id", id)
	})
}

func TestRequest_Method(t *testing.T) {
	// Test case 1: Get method
	t.Run("GetMethod", func(t *testing.T) {
		request := &Request{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  nil,
		}

		method := request.Method()

		// Verify method is returned
		assert.Equal(t, "test-method", method)
	})
}

func TestRequest_Params(t *testing.T) {
	// Test case 1: Get params
	t.Run("GetParams", func(t *testing.T) {
		params := map[string]interface{}{
			"key": "value",
		}
		request := &Request{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  params,
		}

		result := request.Params()

		// Verify params are returned
		assert.Equal(t, params, result)
	})
}

func TestNewRequest(t *testing.T) {
	// Test case 1: Create new request
	t.Run("NewRequest", func(t *testing.T) {
		params := map[string]interface{}{
			"key": "value",
		}
		request := NewRequest("test-id", "test-method", params)

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "2.0", request.JSONRPC)
		assert.Equal(t, "test-id", request.ID)
		assert.Equal(t, "test-method", request.Method)
		assert.Equal(t, params, request.Params)
	})
}

func TestResponse_ID(t *testing.T) {
	// Test case 1: Get ID
	t.Run("GetID", func(t *testing.T) {
		response := &Response{
			JSONRPC: "2.0",
			ID:      "test-id",
			Result:  nil,
			Error:   nil,
		}

		id := response.ID()

		// Verify ID is returned
		assert.Equal(t, "test-id", id)
	})
}

func TestResponse_Result(t *testing.T) {
	// Test case 1: Get result
	t.Run("GetResult", func(t *testing.T) {
		result := map[string]interface{}{
			"key": "value",
		}
		response := &Response{
			JSONRPC: "2.0",
			ID:      "test-id",
			Result:  result,
			Error:   nil,
		}

		res := response.Result()

		// Verify result is returned
		assert.Equal(t, result, res)
	})
}

func TestResponse_Error(t *testing.T) {
	// Test case 1: Get error
	t.Run("GetError", func(t *testing.T) {
		err := &Error{
			Code:    -32000,
			Message: "Test error",
			Data:    nil,
		}
		response := &Response{
			JSONRPC: "2.0",
			ID:      "test-id",
			Result:  nil,
			Error:   err,
		}

		resErr := response.Error()

		// Verify error is returned
		assert.Equal(t, err, resErr)
	})
}

func TestNewSuccessResponse(t *testing.T) {
	// Test case 1: Create new success response
	t.Run("NewSuccessResponse", func(t *testing.T) {
		result := map[string]interface{}{
			"key": "value",
		}
		response := NewSuccessResponse("test-id", result)

		// Verify response is created
		require.NotNil(t, response)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		assert.Equal(t, result, response.Result)
		assert.Nil(t, response.Error)
	})
}

func TestNewErrorResponse(t *testing.T) {
	// Test case 1: Create new error response
	t.Run("NewErrorResponse", func(t *testing.T) {
		err := &Error{
			Code:    -32000,
			Message: "Test error",
			Data:    nil,
		}
		response := NewErrorResponse("test-id", err)

		// Verify response is created
		require.NotNil(t, response)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		assert.Nil(t, response.Result)
		assert.Equal(t, err, response.Error)
	})

	// Test case 2: Create new error response with code and message
	t.Run("NewErrorResponseWithCodeAndMessage", func(t *testing.T) {
		response := NewErrorResponse("test-id", -32000, "Test error")

		// Verify response is created
		require.NotNil(t, response)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		assert.Nil(t, response.Result)
		require.NotNil(t, response.Error)
		assert.Equal(t, -32000, response.Error.Code)
		assert.Equal(t, "Test error", response.Error.Message)
	})
}

func TestError_Error(t *testing.T) {
	// Test case 1: Get error string
	t.Run("GetErrorString", func(t *testing.T) {
		err := &Error{
			Code:    -32000,
			Message: "Test error",
			Data:    nil,
		}

		errStr := err.Error()

		// Verify error string is returned
		assert.Equal(t, "Test error", errStr)
	})
}

func TestNewError(t *testing.T) {
	// Test case 1: Create new error
	t.Run("NewError", func(t *testing.T) {
		data := map[string]interface{}{
			"key": "value",
		}
		err := NewError(-32000, "Test error", data)

		// Verify error is created
		require.NotNil(t, err)
		assert.Equal(t, -32000, err.Code)
		assert.Equal(t, "Test error", err.Message)
		assert.Equal(t, data, err.Data)
	})
}

func TestNewParseError(t *testing.T) {
	// Test case 1: Create new parse error
	t.Run("NewParseError", func(t *testing.T) {
		err := NewParseError("Invalid JSON")

		// Verify error is created
		require.NotNil(t, err)
		assert.Equal(t, ParseErrorCode, err.Code)
		assert.Equal(t, "Invalid JSON", err.Message)
	})
}

func TestNewInvalidRequestError(t *testing.T) {
	// Test case 1: Create new invalid request error
	t.Run("NewInvalidRequestError", func(t *testing.T) {
		err := NewInvalidRequestError("Invalid request")

		// Verify error is created
		require.NotNil(t, err)
		assert.Equal(t, InvalidRequestErrorCode, err.Code)
		assert.Equal(t, "Invalid request", err.Message)
	})
}

func TestNewMethodNotFoundError(t *testing.T) {
	// Test case 1: Create new method not found error
	t.Run("NewMethodNotFoundError", func(t *testing.T) {
		err := NewMethodNotFoundError("Method not found")

		// Verify error is created
		require.NotNil(t, err)
		assert.Equal(t, MethodNotFoundCode, err.Code)
		assert.Equal(t, "Method not found", err.Message)
	})
}

func TestNewInvalidParamsError(t *testing.T) {
	// Test case 1: Create new invalid params error
	t.Run("NewInvalidParamsError", func(t *testing.T) {
		err := NewInvalidParamsError("Invalid params")

		// Verify error is created
		require.NotNil(t, err)
		assert.Equal(t, InvalidParamsCode, err.Code)
		assert.Equal(t, "Invalid params", err.Message)
	})
}

func TestNewInternalError(t *testing.T) {
	// Test case 1: Create new internal error
	t.Run("NewInternalError", func(t *testing.T) {
		err := NewInternalError("Internal error")

		// Verify error is created
		require.NotNil(t, err)
		assert.Equal(t, InternalErrorCode, err.Code)
		assert.Equal(t, "Internal error", err.Message)
	})
}

func TestNotification_ID(t *testing.T) {
	// Test case 1: Get ID
	t.Run("GetID", func(t *testing.T) {
		notification := &Notification{
			JSONRPC: "2.0",
			Method:  "test-method",
			Params:  nil,
		}

		id := notification.ID()

		// Verify ID is returned
		assert.Equal(t, "", id)
	})
}

func TestNotification_Method(t *testing.T) {
	// Test case 1: Get method
	t.Run("GetMethod", func(t *testing.T) {
		notification := &Notification{
			JSONRPC: "2.0",
			Method:  "test-method",
			Params:  nil,
		}

		method := notification.Method()

		// Verify method is returned
		assert.Equal(t, "test-method", method)
	})
}

func TestNotification_Params(t *testing.T) {
	// Test case 1: Get params
	t.Run("GetParams", func(t *testing.T) {
		params := map[string]interface{}{
			"key": "value",
		}
		notification := &Notification{
			JSONRPC: "2.0",
			Method:  "test-method",
			Params:  params,
		}

		result := notification.Params()

		// Verify params are returned
		assert.Equal(t, params, result)
	})
}

func TestNewNotification(t *testing.T) {
	// Test case 1: Create new notification
	t.Run("NewNotification", func(t *testing.T) {
		params := map[string]interface{}{
			"key": "value",
		}
		notification := NewNotification("test-method", params)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "2.0", notification.JSONRPC)
		assert.Equal(t, "test-method", notification.Method)
		assert.Equal(t, params, notification.Params)
	})
}

func TestRequest_MarshalJSON(t *testing.T) {
	// Test case 1: Marshal request
	t.Run("MarshalRequest", func(t *testing.T) {
		params := map[string]interface{}{
			"key": "value",
		}
		request := &Request{
			JSONRPC: "2.0",
			ID:      "test-id",
			Method:  "test-method",
			Params:  params,
		}

		data, err := json.Marshal(request)

		// Verify request is marshaled
		require.NoError(t, err)
		require.NotNil(t, data)

		// Verify JSON content
		var jsonMap map[string]interface{}
		err = json.Unmarshal(data, &jsonMap)
		require.NoError(t, err)
		assert.Equal(t, "2.0", jsonMap["jsonrpc"])
		assert.Equal(t, "test-id", jsonMap["id"])
		assert.Equal(t, "test-method", jsonMap["method"])
		assert.Equal(t, params, jsonMap["params"])
	})
}

func TestRequest_UnmarshalJSON(t *testing.T) {
	// Test case 1: Unmarshal request
	t.Run("UnmarshalRequest", func(t *testing.T) {
		jsonStr := `{"jsonrpc":"2.0","id":"test-id","method":"test-method","params":{"key":"value"}}`

		var request Request
		err := json.Unmarshal([]byte(jsonStr), &request)

		// Verify request is unmarshaled
		require.NoError(t, err)
		assert.Equal(t, "2.0", request.JSONRPC)
		assert.Equal(t, "test-id", request.ID)
		assert.Equal(t, "test-method", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "value", request.Params["key"])
	})
}

func TestResponse_MarshalJSON(t *testing.T) {
	// Test case 1: Marshal success response
	t.Run("MarshalSuccessResponse", func(t *testing.T) {
		result := map[string]interface{}{
			"key": "value",
		}
		response := &Response{
			JSONRPC: "2.0",
			ID:      "test-id",
			Result:  result,
			Error:   nil,
		}

		data, err := json.Marshal(response)

		// Verify response is marshaled
		require.NoError(t, err)
		require.NotNil(t, data)

		// Verify JSON content
		var jsonMap map[string]interface{}
		err = json.Unmarshal(data, &jsonMap)
		require.NoError(t, err)
		assert.Equal(t, "2.0", jsonMap["jsonrpc"])
		assert.Equal(t, "test-id", jsonMap["id"])
		assert.Equal(t, result, jsonMap["result"])
		assert.NotContains(t, jsonMap, "error")
	})

	// Test case 2: Marshal error response
	t.Run("MarshalErrorResponse", func(t *testing.T) {
		err := &Error{
			Code:    -32000,
			Message: "Test error",
			Data:    nil,
		}
		response := &Response{
			JSONRPC: "2.0",
			ID:      "test-id",
			Result:  nil,
			Error:   err,
		}

		data, err := json.Marshal(response)

		// Verify response is marshaled
		require.NoError(t, err)
		require.NotNil(t, data)

		// Verify JSON content
		var jsonMap map[string]interface{}
		err = json.Unmarshal(data, &jsonMap)
		require.NoError(t, err)
		assert.Equal(t, "2.0", jsonMap["jsonrpc"])
		assert.Equal(t, "test-id", jsonMap["id"])
		assert.NotContains(t, jsonMap, "result")
		require.Contains(t, jsonMap, "error")
		errorMap := jsonMap["error"].(map[string]interface{})
		assert.Equal(t, float64(-32000), errorMap["code"])
		assert.Equal(t, "Test error", errorMap["message"])
	})
}

func TestResponse_UnmarshalJSON(t *testing.T) {
	// Test case 1: Unmarshal success response
	t.Run("UnmarshalSuccessResponse", func(t *testing.T) {
		jsonStr := `{"jsonrpc":"2.0","id":"test-id","result":{"key":"value"}}`

		var response Response
		err := json.Unmarshal([]byte(jsonStr), &response)

		// Verify response is unmarshaled
		require.NoError(t, err)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		require.NotNil(t, response.Result)
		assert.Equal(t, "value", response.Result["key"])
		assert.Nil(t, response.Error)
	})

	// Test case 2: Unmarshal error response
	t.Run("UnmarshalErrorResponse", func(t *testing.T) {
		jsonStr := `{"jsonrpc":"2.0","id":"test-id","error":{"code":-32000,"message":"Test error"}}`

		var response Response
		err := json.Unmarshal([]byte(jsonStr), &response)

		// Verify response is unmarshaled
		require.NoError(t, err)
		assert.Equal(t, "2.0", response.JSONRPC)
		assert.Equal(t, "test-id", response.ID)
		assert.Nil(t, response.Result)
		require.NotNil(t, response.Error)
		assert.Equal(t, -32000, response.Error.Code)
		assert.Equal(t, "Test error", response.Error.Message)
	})
}

func TestError_MarshalJSON(t *testing.T) {
	// Test case 1: Marshal error
	t.Run("MarshalError", func(t *testing.T) {
		data := map[string]interface{}{
			"key": "value",
		}
		err := &Error{
			Code:    -32000,
			Message: "Test error",
			Data:    data,
		}

		jsonData, err := json.Marshal(err)

		// Verify error is marshaled
		require.NoError(t, err)
		require.NotNil(t, jsonData)

		// Verify JSON content
		var jsonMap map[string]interface{}
		err = json.Unmarshal(jsonData, &jsonMap)
		require.NoError(t, err)
		assert.Equal(t, float64(-32000), jsonMap["code"])
		assert.Equal(t, "Test error", jsonMap["message"])
		assert.Equal(t, data, jsonMap["data"])
	})
}

func TestError_UnmarshalJSON(t *testing.T) {
	// Test case 1: Unmarshal error
	t.Run("UnmarshalError", func(t *testing.T) {
		jsonStr := `{"code":-32000,"message":"Test error","data":{"key":"value"}}`

		var err Error
		unmarshalErr := json.Unmarshal([]byte(jsonStr), &err)

		// Verify error is unmarshaled
		require.NoError(t, unmarshalErr)
		assert.Equal(t, -32000, err.Code)
		assert.Equal(t, "Test error", err.Message)
		require.NotNil(t, err.Data)
		assert.Equal(t, "value", err.Data["key"])
	})
}

func TestNotification_MarshalJSON(t *testing.T) {
	// Test case 1: Marshal notification
	t.Run("MarshalNotification", func(t *testing.T) {
		params := map[string]interface{}{
			"key": "value",
		}
		notification := &Notification{
			JSONRPC: "2.0",
			Method:  "test-method",
			Params:  params,
		}

		data, err := json.Marshal(notification)

		// Verify notification is marshaled
		require.NoError(t, err)
		require.NotNil(t, data)

		// Verify JSON content
		var jsonMap map[string]interface{}
		err = json.Unmarshal(data, &jsonMap)
		require.NoError(t, err)
		assert.Equal(t, "2.0", jsonMap["jsonrpc"])
		assert.Equal(t, "test-method", jsonMap["method"])
		assert.Equal(t, params, jsonMap["params"])
		assert.NotContains(t, jsonMap, "id")
	})
}

func TestNotification_UnmarshalJSON(t *testing.T) {
	// Test case 1: Unmarshal notification
	t.Run("UnmarshalNotification", func(t *testing.T) {
		jsonStr := `{"jsonrpc":"2.0","method":"test-method","params":{"key":"value"}}`

		var notification Notification
		err := json.Unmarshal([]byte(jsonStr), &notification)

		// Verify notification is unmarshaled
		require.NoError(t, err)
		assert.Equal(t, "2.0", notification.JSONRPC)
		assert.Equal(t, "test-method", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, "value", notification.Params["key"])
	})
}

func TestCreateSessionRequest(t *testing.T) {
	// Test case 1: Create session request
	t.Run("CreateSessionRequest", func(t *testing.T) {
		request := CreateSessionRequest("python", "test-session", map[string]string{
			"key": "value",
		})

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "createSession", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "python", request.Params["language"])
		assert.Equal(t, "test-session", request.Params["name"])
		require.NotNil(t, request.Params["metadata"])
		metadata := request.Params["metadata"].(map[string]string)
		assert.Equal(t, "value", metadata["key"])
	})
}

func TestDeleteSessionRequest(t *testing.T) {
	// Test case 1: Delete session request
	t.Run("DeleteSessionRequest", func(t *testing.T) {
		request := DeleteSessionRequest("test-session-id")

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "deleteSession", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
	})
}

func TestExecuteCommandRequest(t *testing.T) {
	// Test case 1: Execute command request
	t.Run("ExecuteCommandRequest", func(t *testing.T) {
		command := []string{"ls", "-la"}
		env := map[string]string{
			"PATH": "/usr/bin:/bin",
		}
		timeout := 30 * time.Second
		request := ExecuteCommandRequest("test-session-id", command, "/tmp", env, timeout)

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "executeCommand", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, command, request.Params["command"])
		assert.Equal(t, "/tmp", request.Params["workingDir"])
		assert.Equal(t, env, request.Params["environment"])
		assert.Equal(t, int64(timeout.Seconds()), request.Params["timeout"])
	})
}

func TestExecuteScriptRequest(t *testing.T) {
	// Test case 1: Execute script request
	t.Run("ExecuteScriptRequest", func(t *testing.T) {
		script := "print('Hello, world!')"
		env := map[string]string{
			"PYTHONPATH": "/app",
		}
		timeout := 30 * time.Second
		request := ExecuteScriptRequest("test-session-id", "python", script, "/tmp", env, timeout)

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "executeScript", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, "python", request.Params["language"])
		assert.Equal(t, script, request.Params["script"])
		assert.Equal(t, "/tmp", request.Params["workingDir"])
		assert.Equal(t, env, request.Params["environment"])
		assert.Equal(t, int64(timeout.Seconds()), request.Params["timeout"])
	})
}

func TestReadFileRequest(t *testing.T) {
	// Test case 1: Read file request
	t.Run("ReadFileRequest", func(t *testing.T) {
		request := ReadFileRequest("test-session-id", "/tmp/test.txt")

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "readFile", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, "/tmp/test.txt", request.Params["path"])
	})
}

func TestWriteFileRequest(t *testing.T) {
	// Test case 1: Write file request
	t.Run("WriteFileRequest", func(t *testing.T) {
		content := "Hello, world!"
		permissions := "0644"
		request := WriteFileRequest("test-session-id", "/tmp/test.txt", content, permissions)

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "writeFile", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, "/tmp/test.txt", request.Params["path"])
		assert.Equal(t, content, request.Params["content"])
		assert.Equal(t, permissions, request.Params["permissions"])
	})
}

func TestListFilesRequest(t *testing.T) {
	// Test case 1: List files request
	t.Run("ListFilesRequest", func(t *testing.T) {
		request := ListFilesRequest("test-session-id", "/tmp", true)

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "listFiles", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, "/tmp", request.Params["path"])
		assert.Equal(t, true, request.Params["recursive"])
	})
}

func TestCreateDirectoryRequest(t *testing.T) {
	// Test case 1: Create directory request
	t.Run("CreateDirectoryRequest", func(t *testing.T) {
		permissions := "0755"
		request := CreateDirectoryRequest("test-session-id", "/tmp/testdir", permissions, true)

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "createDirectory", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, "/tmp/testdir", request.Params["path"])
		assert.Equal(t, permissions, request.Params["permissions"])
		assert.Equal(t, true, request.Params["recursive"])
	})
}

func TestDeleteDirectoryRequest(t *testing.T) {
	// Test case 1: Delete directory request
	t.Run("DeleteDirectoryRequest", func(t *testing.T) {
		request := DeleteDirectoryRequest("test-session-id", "/tmp/testdir", true)

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "deleteDirectory", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, "/tmp/testdir", request.Params["path"])
		assert.Equal(t, true, request.Params["recursive"])
	})
}

func TestTransferFileRequest(t *testing.T) {
	// Test case 1: Transfer file request
	t.Run("TransferFileRequest", func(t *testing.T) {
		request := TransferFileRequest("test-session-id", "/tmp/source.txt", "/tmp/dest.txt", "host-to-container")

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "transferFile", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, "/tmp/source.txt", request.Params["sourcePath"])
		assert.Equal(t, "/tmp/dest.txt", request.Params["destPath"])
		assert.Equal(t, "host-to-container", request.Params["direction"])
	})
}

func TestGetFileTransferStatusRequest(t *testing.T) {
	// Test case 1: Get file transfer status request
	t.Run("GetFileTransferStatusRequest", func(t *testing.T) {
		request := GetFileTransferStatusRequest("test-session-id", "test-transfer-id")

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "getFileTransferStatus", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
		assert.Equal(t, "test-transfer-id", request.Params["transferId"])
	})
}

func TestGetSessionListRequest(t *testing.T) {
	// Test case 1: Get session list request
	t.Run("GetSessionListRequest", func(t *testing.T) {
		request := GetSessionListRequest()

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "getSessionList", request.Method)
		assert.Nil(t, request.Params)
	})
}

func TestGetSessionInfoRequest(t *testing.T) {
	// Test case 1: Get session info request
	t.Run("GetSessionInfoRequest", func(t *testing.T) {
		request := GetSessionInfoRequest("test-session-id")

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "getSessionInfo", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "test-session-id", request.Params["sessionId"])
	})
}

func TestGetLanguageListRequest(t *testing.T) {
	// Test case 1: Get language list request
	t.Run("GetLanguageListRequest", func(t *testing.T) {
		request := GetLanguageListRequest()

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "getLanguageList", request.Method)
		assert.Nil(t, request.Params)
	})
}

func TestGetLanguageInfoRequest(t *testing.T) {
	// Test case 1: Get language info request
	t.Run("GetLanguageInfoRequest", func(t *testing.T) {
		request := GetLanguageInfoRequest("python")

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "getLanguageInfo", request.Method)
		require.NotNil(t, request.Params)
		assert.Equal(t, "python", request.Params["language"])
	})
}

func TestGetServerInfoRequest(t *testing.T) {
	// Test case 1: Get server info request
	t.Run("GetServerInfoRequest", func(t *testing.T) {
		request := GetServerInfoRequest()

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "getServerInfo", request.Method)
		assert.Nil(t, request.Params)
	})
}

func TestGetServerMetricsRequest(t *testing.T) {
	// Test case 1: Get server metrics request
	t.Run("GetServerMetricsRequest", func(t *testing.T) {
		request := GetServerMetricsRequest()

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "getServerMetrics", request.Method)
		assert.Nil(t, request.Params)
	})
}

func TestGetServerHealthRequest(t *testing.T) {
	// Test case 1: Get server health request
	t.Run("GetServerHealthRequest", func(t *testing.T) {
		request := GetServerHealthRequest()

		// Verify request is created
		require.NotNil(t, request)
		assert.Equal(t, "getServerHealth", request.Method)
		assert.Nil(t, request.Params)
	})
}

func TestSessionCreatedNotification(t *testing.T) {
	// Test case 1: Session created notification
	t.Run("SessionCreatedNotification", func(t *testing.T) {
		sessionInfo := map[string]interface{}{
			"id":       "test-session-id",
			"language": "python",
			"name":     "test-session",
		}
		notification := SessionCreatedNotification(sessionInfo)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "sessionCreated", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, sessionInfo, notification.Params["session"])
	})
}

func TestSessionDeletedNotification(t *testing.T) {
	// Test case 1: Session deleted notification
	t.Run("SessionDeletedNotification", func(t *testing.T) {
		notification := SessionDeletedNotification("test-session-id")

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "sessionDeleted", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, "test-session-id", notification.Params["sessionId"])
	})
}

func TestExecutionStartedNotification(t *testing.T) {
	// Test case 1: Execution started notification
	t.Run("ExecutionStartedNotification", func(t *testing.T) {
		executionInfo := map[string]interface{}{
			"id":       "test-execution-id",
			"type":     "command",
			"command":  []string{"ls", "-la"},
			"language": "python",
		}
		notification := ExecutionStartedNotification(executionInfo)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "executionStarted", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, executionInfo, notification.Params["execution"])
	})
}

func TestExecutionCompletedNotification(t *testing.T) {
	// Test case 1: Execution completed notification
	t.Run("ExecutionCompletedNotification", func(t *testing.T) {
		executionResult := map[string]interface{}{
			"id":        "test-execution-id",
			"exitCode": 0,
			"stdout":   "output",
			"stderr":   "",
		}
		notification := ExecutionCompletedNotification(executionResult)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "executionCompleted", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, executionResult, notification.Params["execution"])
	})
}

func TestExecutionFailedNotification(t *testing.T) {
	// Test case 1: Execution failed notification
	t.Run("ExecutionFailedNotification", func(t *testing.T) {
		executionError := map[string]interface{}{
			"id":      "test-execution-id",
			"error":   "Command failed",
			"exitCode": 1,
		}
		notification := ExecutionFailedNotification(executionError)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "executionFailed", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, executionError, notification.Params["execution"])
	})
}

func TestExecutionTimeoutNotification(t *testing.T) {
	// Test case 1: Execution timeout notification
	t.Run("ExecutionTimeoutNotification", func(t *testing.T) {
		notification := ExecutionTimeoutNotification("test-execution-id")

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "executionTimeout", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, "test-execution-id", notification.Params["executionId"])
	})
}

func TestFileTransferProgressNotification(t *testing.T) {
	// Test case 1: File transfer progress notification
	t.Run("FileTransferProgressNotification", func(t *testing.T) {
		transferInfo := map[string]interface{}{
			"id":        "test-transfer-id",
			"progress":  50,
			"totalSize": 1024,
			"speed":     512,
		}
		notification := FileTransferProgressNotification(transferInfo)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "fileTransferProgress", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, transferInfo, notification.Params["transfer"])
	})
}

func TestFileTransferCompletedNotification(t *testing.T) {
	// Test case 1: File transfer completed notification
	t.Run("FileTransferCompletedNotification", func(t *testing.T) {
		transferResult := map[string]interface{}{
			"id":        "test-transfer-id",
			"totalSize": 1024,
			"duration":  2.5,
		}
		notification := FileTransferCompletedNotification(transferResult)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "fileTransferCompleted", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, transferResult, notification.Params["transfer"])
	})
}

func TestFileTransferFailedNotification(t *testing.T) {
	// Test case 1: File transfer failed notification
	t.Run("FileTransferFailedNotification", func(t *testing.T) {
		transferError := map[string]interface{}{
			"id":    "test-transfer-id",
			"error": "Transfer failed",
		}
		notification := FileTransferFailedNotification(transferError)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "fileTransferFailed", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, transferError, notification.Params["transfer"])
	})
}

func TestServerStatusNotification(t *testing.T) {
	// Test case 1: Server status notification
	t.Run("ServerStatusNotification", func(t *testing.T) {
		statusInfo := map[string]interface{}{
			"status":    "running",
			"uptime":    3600,
			"sessions":  10,
			"memory":    512,
			"cpu":       25.5,
		}
		notification := ServerStatusNotification(statusInfo)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "serverStatus", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, statusInfo, notification.Params["status"])
	})
}

func TestSecurityAlertNotification(t *testing.T) {
	// Test case 1: Security alert notification
	t.Run("SecurityAlertNotification", func(t *testing.T) {
		alertInfo := map[string]interface{}{
			"id":       "test-alert-id",
			"severity": "high",
			"message":  "Security breach detected",
			"category": "network",
		}
		notification := SecurityAlertNotification(alertInfo)

		// Verify notification is created
		require.NotNil(t, notification)
		assert.Equal(t, "securityAlert", notification.Method)
		require.NotNil(t, notification.Params)
		assert.Equal(t, alertInfo, notification.Params["alert"])
	})
}