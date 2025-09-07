# MCP Docker Sandbox Server API Documentation

This document provides detailed information about the MCP (Model Context Protocol) API implemented by the Docker Sandbox Server.

## Protocol Overview

The server implements the MCP protocol over HTTP using JSON-RPC 2.0. All requests and responses follow the JSON-RPC 2.0 specification.

### Base URL

```
http://localhost:8080/api/v1
```

### Request Format

All requests must be JSON-RPC 2.0 compliant:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "method_name",
  "params": {
    // Method-specific parameters
  }
}
```

### Response Format

All responses follow the JSON-RPC 2.0 format:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    // Method-specific result
  }
}
```

Error responses:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "error": {
    "code": -32000,
    "message": "Error message",
    "data": {
      "severity": "ERROR",
      "details": "Additional error details"
    }
  }
}
```

## Authentication

The server supports JWT-based authentication for securing API endpoints.

### Authentication Request

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "authenticate",
  "params": {
    "username": "user",
    "password": "pass"
  }
}
```

### Authentication Response

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 3600,
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

### Using the Token

Include the token in the Authorization header:

```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

## Container Management

### Create Container

Creates a new Docker container for a specific language.

**Method:** `create_container`

**Parameters:**

```json
{
  "language": "python",
  "options": {
    "name": "my-python-container",
    "env_vars": {
      "PYTHONPATH": "/app"
    },
    "mounts": [
      {
        "source": "/host/path",
        "target": "/container/path",
        "type": "bind",
        "readonly": false
      }
    ],
    "network": "bridge",
    "auto_remove": false
  }
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "id": "container-id-here",
    "name": "my-python-container",
    "status": "running",
    "image": "python:3.9-slim",
    "created": "2023-01-01T12:00:00Z",
    "ports": {},
    "labels": {
      "mcp.sandbox.language": "python",
      "mcp.sandbox.language.version": "3.9"
    }
  }
}
```

### Remove Container

Removes a Docker container.

**Method:** `remove_container`

**Parameters:**

```json
{
  "container_id": "container-id-here",
  "force": false
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "success": true,
    "message": "Container removed successfully"
  }
}
```

### Get Container Status

Gets the status of a container.

**Method:** `get_container_status`

**Parameters:**

```json
{
  "container_id": "container-id-here"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "status": "running",
    "health": "healthy"
  }
}
```

### Get Container Info

Gets detailed information about a container.

**Method:** `get_container_info`

**Parameters:**

```json
{
  "container_id": "container-id-here"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "id": "container-id-here",
    "name": "my-python-container",
    "status": "running",
    "image": "python:3.9-slim",
    "created": "2023-01-01T12:00:00Z",
    "ports": {},
    "labels": {
      "mcp.sandbox.language": "python",
      "mcp.sandbox.language.version": "3.9"
    },
    "mounts": [
      {
        "source": "/host/path",
        "target": "/container/path",
        "type": "bind",
        "readonly": false
      }
    ],
    "network_settings": {
      "networks": {
        "bridge": {
          "ip_address": "172.17.0.2"
        }
      }
    }
  }
}
```

### Get Container Resource Usage

Gets resource usage statistics for a container.

**Method:** `get_container_resource_usage`

**Parameters:**

```json
{
  "container_id": "container-id-here"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "cpu_usage": {
      "total_usage": 12345678,
      "system_usage": 98765432,
      "percent": 12.5
    },
    "memory_usage": {
      "usage": 12345678,
      "max_usage": 98765432,
      "limit": 536870912,
      "percent": 23.0
    },
    "network_io": {
      "rx_bytes": 12345,
      "rx_packets": 123,
      "tx_bytes": 54321,
      "tx_packets": 321
    },
    "block_io": {
      "read_bytes": 12345,
      "write_bytes": 54321
    },
    "pids": 5
  }
}
```

## Command Execution

### Execute Command

Executes a command in a container.

**Method:** `execute_command`

**Parameters:**

```json
{
  "container_id": "container-id-here",
  "command": "python",
  "args": ["--version"],
  "timeout": 30
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "exit_code": 0,
    "stdout": "Python 3.9.0\n",
    "stderr": "",
    "duration": 0.5
  }
}
```

### Run Script

Creates and executes a script in a container.

**Method:** `run_script`

**Parameters:**

```json
{
  "container_id": "container-id-here",
  "script_path": "/tmp/hello.py",
  "script_content": "print('Hello, World!')",
  "args": [],
  "timeout": 30
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "exit_code": 0,
    "stdout": "Hello, World!\n",
    "stderr": "",
    "duration": 0.3
  }
}
```

## File Operations

### Copy File

Copies a file from the host to a container.

**Method:** `copy_file`

**Parameters:**

```json
{
  "container_id": "container-id-here",
  "host_path": "/path/to/host/file.txt",
  "container_path": "/path/to/container/file.txt"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "success": true,
    "message": "File copied successfully"
  }
}
```

### Copy File From Container

Copies a file from a container to the host.

**Method:** `copy_file_from_container`

**Parameters:**

```json
{
  "container_id": "container-id-here",
  "container_path": "/path/to/container/file.txt",
  "host_path": "/path/to/host/file.txt"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "success": true,
    "message": "File copied successfully"
  }
}
```

### List Files

Lists files in a container directory.

**Method:** `list_files`

**Parameters:**

```json
{
  "container_id": "container-id-here",
  "dir_path": "/app"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "files": [
      "main.py",
      "requirements.txt",
      "tests/"
    ]
  }
}
```

## Language Management

### List Languages

Lists all available languages.

**Method:** `list_languages`

**Parameters:** None

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "languages": [
      {
        "name": "python",
        "version": "3.9",
        "description": "Python 3.9 programming language",
        "enabled": true,
        "image": "python:3.9-slim",
        "file_extensions": [".py", ".pyc"],
        "tags": ["interpreted", "high-level"]
      },
      {
        "name": "nodejs",
        "version": "16.0",
        "description": "Node.js 16.0 runtime",
        "enabled": true,
        "image": "node:16.0",
        "file_extensions": [".js", ".json"],
        "tags": ["interpreted", "runtime"]
      }
    ]
  }
}
```

### Get Language Info

Gets detailed information about a language.

**Method:** `get_language_info`

**Parameters:**

```json
{
  "language": "python"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "name": "python",
    "version": "3.9",
    "description": "Python 3.9 programming language",
    "enabled": true,
    "image": "python:3.9-slim",
    "commands": ["python", "pip", "python3"],
    "environment": {
      "PYTHONPATH": "/app",
      "PYTHONUNBUFFERED": "1"
    },
    "resource_limits": {
      "cpu_shares": 512,
      "memory": "512m",
      "memory_swap": "1g",
      "cpu_quota": 100000,
      "cpu_period": 100000,
      "blkio_weight": 500,
      "pids_limit": 100
    },
    "timeout": 300,
    "file_extensions": [".py", ".pyc"],
    "tags": ["interpreted", "high-level"],
    "examples": [
      {
        "name": "Hello World",
        "code": "print('Hello, World!')",
        "description": "Simple hello world example"
      }
    ]
  }
}
```

### Enable Language

Enables a language.

**Method:** `enable_language`

**Parameters:**

```json
{
  "language": "python"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "success": true,
    "message": "Language enabled successfully"
  }
}
```

### Disable Language

Disables a language.

**Method:** `disable_language`

**Parameters:**

```json
{
  "language": "python"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "success": true,
    "message": "Language disabled successfully"
  }
}
```

### Reload Language

Reloads a language configuration.

**Method:** `reload_language`

**Parameters:**

```json
{
  "language": "python"
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "success": true,
    "message": "Language configuration reloaded successfully"
  }
}
```

## Error Codes

The server uses the following error codes:

| Code | Name | Description |
|------|------|-------------|
| -32700 | Parse Error | Invalid JSON was received |
| -32600 | Invalid Request | The JSON sent is not a valid Request object |
| -32601 | Method Not Found | The method does not exist |
| -32602 | Invalid Params | Invalid method parameters |
| -32603 | Internal Error | Internal JSON-RPC error |
| -32000 | Server Error | Reserved for implementation-defined server-errors |
| -32001 | Container Not Found | The specified container was not found |
| -32002 | Language Not Found | The specified language was not found |
| -32003 | Language Disabled | The specified language is disabled |
| -32004 | Command Failed | The command execution failed |
| -32005 | File Not Found | The specified file was not found |
| -32006 | Permission Denied | Permission denied for the requested operation |
| -32007 | Resource Limit Exceeded | Resource limit exceeded |
| -32008 | Timeout | Operation timed out |
| -32009 | Authentication Failed | Authentication failed |
| -32010 | Authorization Failed | Authorization failed |

## Examples

### Basic Usage Example

```bash
# Start the server
./bin/mcp-server

# Create a container
curl -X POST http://localhost:8080/api/v1 \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "create_container",
    "params": {
      "language": "python",
      "options": {
        "name": "my-container"
      }
    }
  }'

# Execute a command
curl -X POST http://localhost:8080/api/v1 \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "execute_command",
    "params": {
      "container_id": "container-id-here",
      "command": "python",
      "args": ["--version"]
    }
  }'

# Remove the container
curl -X POST http://localhost:8080/api/v1 \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "remove_container",
    "params": {
      "container_id": "container-id-here"
    }
  }'
```

### Python Example

```python
import json
import requests

class MCPSandboxClient:
    def __init__(self, base_url="http://localhost:8080/api/v1"):
        self.base_url = base_url
        self.token = None
    
    def authenticate(self, username, password):
        response = requests.post(self.base_url, json={
            "jsonrpc": "2.0",
            "id": 1,
            "method": "authenticate",
            "params": {
                "username": username,
                "password": password
            }
        })
        
        if response.status_code == 200:
            result = response.json()
            self.token = result["result"]["token"]
            return True
        return False
    
    def create_container(self, language, options=None):
        if options is None:
            options = {}
        
        response = requests.post(self.base_url, json={
            "jsonrpc": "2.0",
            "id": 1,
            "method": "create_container",
            "params": {
                "language": language,
                "options": options
            }
        }, headers={"Authorization": f"Bearer {self.token}"})
        
        return response.json()
    
    def execute_command(self, container_id, command, args=None, timeout=30):
        if args is None:
            args = []
        
        response = requests.post(self.base_url, json={
            "jsonrpc": "2.0",
            "id": 1,
            "method": "execute_command",
            "params": {
                "container_id": container_id,
                "command": command,
                "args": args,
                "timeout": timeout
            }
        }, headers={"Authorization": f"Bearer {self.token}"})
        
        return response.json()
    
    def remove_container(self, container_id, force=False):
        response = requests.post(self.base_url, json={
            "jsonrpc": "2.0",
            "id": 1,
            "method": "remove_container",
            "params": {
                "container_id": container_id,
                "force": force
            }
        }, headers={"Authorization": f"Bearer {self.token}"})
        
        return response.json()

# Usage example
client = MCPSandboxClient()
client.authenticate("user", "pass")

# Create a container
result = client.create_container("python", {"name": "my-container"})
container_id = result["result"]["id"]

# Execute a command
result = client.execute_command(container_id, "python", ["--version"])
print(result["result"]["stdout"])

# Remove the container
client.remove_container(container_id)