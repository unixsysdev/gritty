# Design Document

## Overview

This document outlines the technical design for a scholastic MCP (Model Context Protocol) server implementation that creates Docker sandbox environments. The server will enable clients to execute commands, run scripts, and work with codebases in various programming languages within isolated Docker containers. The implementation will follow Go-specific standards and include comprehensive documentation with educational comments, allowing for interactive learning where every third line of code is left for the user to implement with specific guidance.

The system will be built as a standalone Go application that implements the MCP protocol specification, providing a clean API for clients to interact with Docker containers configured for different programming environments.

## Architecture

The system will follow a modular architecture with clear separation of concerns:

```mermaid
graph TB
    subgraph "MCP Docker Sandbox Server"
        MCPServer[MCP Server Core]
        Router[Request Router]
        AuthManager[Authentication Manager]
        SessionManager[Session Manager]
        
        subgraph "Docker Management Layer"
            DockerManager[Docker Manager]
            ContainerManager[Container Manager]
            ImageManager[Image Manager]
        end
        
        subgraph "Language Support Layer"
            LanguageRegistry[Language Registry]
            ConfigLoader[Config Loader]
        end
        
        subgraph "Execution Layer"
            CommandExecutor[Command Executor]
            FileManager[File Manager]
            ResourceManager[Resource Manager]
        end
        
        subgraph "Monitoring Layer"
            Logger[Logger]
            Metrics[Metrics Collector]
        end
    end
    
    subgraph "External Systems"
        Docker[Docker Engine]
        FileSystem[Host File System]
        MCPClient[MCP Client]
    end
    
    MCPServer --> Router
    Router --> AuthManager
    Router --> SessionManager
    SessionManager --> DockerManager
    DockerManager --> ContainerManager
    DockerManager --> ImageManager
    ContainerManager --> LanguageRegistry
    LanguageRegistry --> ConfigLoader
    ContainerManager --> CommandExecutor
    ContainerManager --> FileManager
    ContainerManager --> ResourceManager
    MCPServer --> Logger
    MCPServer --> Metrics
    
    DockerManager --> Docker
    FileManager --> FileSystem
    MCPServer --> MCPClient
```

### Component Responsibilities

1. **MCP Server Core**: Handles MCP protocol communication, request parsing, and response formatting
2. **Request Router**: Routes incoming requests to appropriate handlers based on request type
3. **Authentication Manager**: Manages client authentication and authorization
4. **Session Manager**: Maintains sandbox sessions and their state
5. **Docker Manager**: Coordinates Docker operations and container lifecycle
6. **Container Manager**: Manages individual container instances and their operations
7. **Image Manager**: Handles Docker image building and management
8. **Language Registry**: Maintains registry of supported programming languages
9. **Config Loader**: Loads and validates language-specific configurations
10. **Command Executor**: Executes commands within containers
11. **FileManager**: Handles file operations between host and containers
12. **ResourceManager**: Manages resource limits and monitoring
13. **Logger**: Provides structured logging throughout the system
14. **Metrics Collector**: Collects and exposes system metrics

## Components and Interfaces

### MCP Server Core

```go
// MCPServer represents the main MCP server implementation
type MCPServer struct {
    config     *Config
    router     *RequestRouter
    authMgr    *AuthManager
    sessionMgr *SessionManager
    logger     *Logger
    metrics    *MetricsCollector
}

// MCPServerInterface defines the interface for MCP server operations
type MCPServerInterface interface {
    Start() error
    Stop() error
    HandleRequest(req *MCPRequest) (*MCPResponse, error)
    RegisterHandler(method string, handler HandlerFunc)
}
```

### Docker Management Layer

```go
// DockerManager manages Docker operations
type DockerManager struct {
    client     *docker.Client
    imageMgr   *ImageManager
    containerMgr *ContainerManager
    logger     *Logger
}

// DockerManagerInterface defines the interface for Docker operations
type DockerManagerInterface interface {
    CreateContainer(ctx context.Context, config *ContainerConfig) (*Container, error)
    RemoveContainer(ctx context.Context, containerID string) error
    ExecuteCommand(ctx context.Context, containerID string, cmd []string) (*ExecutionResult, error)
    CopyFiles(ctx context.Context, containerID string, src, dst string) error
    ListContainers(ctx context.Context) ([]*Container, error)
}
```

### Language Support Layer

```go
// LanguageRegistry maintains supported programming languages
type LanguageRegistry struct {
    languages map[string]*LanguageConfig
    configDir string
    logger    *Logger
}

// LanguageRegistryInterface defines the interface for language registry
type LanguageRegistryInterface interface {
    LoadLanguages() error
    GetLanguage(name string) (*LanguageConfig, error)
    ListLanguages() []string
    ValidateLanguage(name string) error
}
```

### Execution Layer

```go
// CommandExecutor handles command execution in containers
type CommandExecutor struct {
    dockerMgr DockerManagerInterface
    logger    *Logger
    timeout   time.Duration
}

// CommandExecutorInterface defines the interface for command execution
type CommandExecutorInterface interface {
    Execute(ctx context.Context, containerID string, command []string, env map[string]string) (*ExecutionResult, error)
    ExecuteScript(ctx context.Context, containerID string, script string, env map[string]string) (*ExecutionResult, error)
}
```

### Session Management

```go
// SessionManager manages sandbox sessions
type SessionManager struct {
    sessions map[string]*Session
    mutex    sync.RWMutex
    dockerMgr DockerManagerInterface
    logger   *Logger
}

// SessionManagerInterface defines the interface for session management
type SessionManagerInterface interface {
    CreateSession(language string, config *SessionConfig) (*Session, error)
    GetSession(sessionID string) (*Session, error)
    DestroySession(sessionID string) error
    ListSessions() []*Session
}
```

## Data Model

### Container Configuration

```go
// ContainerConfig defines the configuration for a Docker container
type ContainerConfig struct {
    Language    string            `json:"language"`
    Image       string            `json:"image"`
    Environment map[string]string `json:"environment"`
    Resources   *ResourceLimits   `json:"resources"`
    Mounts      []Mount           `json:"mounts"`
    Network     NetworkConfig     `json:"network"`
}

// ResourceLimits defines resource constraints for containers
type ResourceLimits struct {
    MemoryMB     int64 `json:"memoryMB"`
    CPUShares    int64 `json:"cpuShares"`
    PidsLimit    int64 `json:"pidsLimit"`
    DiskSpaceMB  int64 `json:"diskSpaceMB"`
}
```

### Session Management

```go
// Session represents a sandbox session
type Session struct {
    ID          string            `json:"id"`
    Language    string            `json:"language"`
    ContainerID string            `json:"containerId"`
    Status      SessionStatus     `json:"status"`
    CreatedAt   time.Time         `json:"createdAt"`
    LastUsed    time.Time         `json:"lastUsed"`
    Metadata    map[string]string `json:"metadata"`
}

// SessionStatus represents the status of a session
type SessionStatus string

const (
    SessionStatusCreating   SessionStatus = "creating"
    SessionStatusActive     SessionStatus = "active"
    SessionStatusInactive   SessionStatus = "inactive"
    SessionStatusTerminated SessionStatus = "terminated"
    SessionStatusError      SessionStatus = "error"
)
```

### Execution Results

```go
// ExecutionResult represents the result of a command execution
type ExecutionResult struct {
    ExitCode   int    `json:"exitCode"`
    Stdout     string `json:"stdout"`
    Stderr     string `json:"stderr"`
    Duration   int64  `json:"durationMs"` // Duration in milliseconds
    TimedOut   bool   `json:"timedOut"`
    Error      string `json:"error,omitempty"`
}
```

### Language Configuration

```go
// LanguageConfig defines the configuration for a programming language
type LanguageConfig struct {
    Name        string            `json:"name"`
    DisplayName string            `json:"displayName"`
    Description string            `json:"description"`
    Dockerfile  string            `json:"dockerfile"`
    Config      map[string]interface{} `json:"config"`
    Commands    map[string]string `json:"commands"`
    Extensions  []string          `json:"extensions"`
}
```

## Error Handling

The system will implement a comprehensive error handling strategy:

### Error Types

```go
// MCPError represents an MCP protocol error
type MCPError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

// ContainerError represents container-related errors
type ContainerError struct {
    ContainerID string `json:"containerId"`
    Operation   string `json:"operation"`
    Err         error  `json:"error"`
}

// SessionError represents session-related errors
type SessionError struct {
    SessionID string `json:"sessionId"`
    Operation string `json:"operation"`
    Err       error  `json:"error"`
}
```

### Error Handling Strategy

1. **Input Validation**: All inputs will be validated before processing
2. **Graceful Degradation**: The system will continue operating even when some components fail
3. **Error Recovery**: Automatic recovery mechanisms for common failure scenarios
4. **Error Logging**: Comprehensive error logging with context for debugging
5. **User-Friendly Errors**: Clear error messages for clients with actionable information

### Error Recovery Flow

```mermaid
graph TD
    A[Error Occurs] --> B{Error Type}
    B -->|Container Error| C[Container Recovery]
    B -->|Session Error| D[Session Recovery]
    B -->|System Error| E[System Recovery]
    
    C --> F[Terminate Container]
    F --> G[Create New Container]
    G --> H[Update Session]
    
    D --> I[Destroy Session]
    I --> J[Create New Session]
    
    E --> K[Log Critical Error]
    K --> L[Notify Administrator]
    L --> M[Graceful Shutdown if Needed]
```

## Testing Strategy

### Unit Testing

1. **Component Testing**: Each component will have comprehensive unit tests
2. **Interface Testing**: All interfaces will have contract tests
3. **Error Scenarios**: Testing of all error paths and edge cases
4. **Mock Dependencies**: Use mocks for external dependencies

### Integration Testing

1. **Docker Integration**: Test actual Docker operations
2. **MCP Protocol**: Test MCP protocol compliance
3. **Multi-Language Support**: Test all supported language environments
4. **File Operations**: Test file transfer and management

### Performance Testing

1. **Concurrent Sessions**: Test with multiple concurrent sessions
2. **Resource Limits**: Verify resource limits are enforced
3. **Stress Testing**: High load scenarios with many operations
4. **Memory Usage**: Monitor memory usage and leaks

### Security Testing

1. **Container Isolation**: Verify containers cannot access host resources
2. **Input Sanitization**: Test all input for security vulnerabilities
3. **Resource Limits**: Ensure resource limits prevent abuse
4. **Authentication**: Test authentication and authorization mechanisms

### Testing Tools

1. **Go Testing**: Standard Go testing framework
2. **Testify**: Assertion and mocking library
3. **Docker Test Environment**: Docker containers for testing
4. **MCP Test Client**: Custom MCP client for testing
5. **Benchmarking**: Go benchmarking tools for performance