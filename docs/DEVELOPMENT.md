# MCP Docker Sandbox Server Development Guide

This guide provides information for developers who want to contribute to the MCP Docker Sandbox Server project.

## Development Setup

### Prerequisites

- Go 1.19 or later
- Docker and Docker Compose
- Git
- Make (optional, but recommended)

### Clone the Repository

```bash
git clone https://github.com/your-org/mcp-docker-sandbox.git
cd mcp-docker-sandbox
```

### Install Dependencies

```bash
# Download Go dependencies
go mod download

# Install development tools
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/air-verse/air@latest
go install golang.org/x/tools/cmd/goimports@latest
```

### Development Environment

#### Using Air for Hot Reloading

```bash
# Install Air for hot reloading
go install github.com/air-verse/air@latest

# Create Air configuration
cat > .air.toml <<EOF
root = "."
testdata_dir = "testdata"
tmp_dir = "tmp"

[build]
  args_bin = []
  bin = "./tmp/main"
  cmd = "go build -o ./tmp/main ./cmd/server"
  delay = 1000
  exclude_dir = ["assets", "tmp", "vendor", "testdata"]
  exclude_file = []
  exclude_regex = ["_test.go"]
  exclude_unchanged = false
  follow_symlink = false
  full_bin = ""
  include_dir = []
  include_ext = ["go", "tpl", "tmpl", "html"]
  kill_delay = "0s"
  log = "build-errors.log"
  send_interrupt = false
  stop_on_root = false

[color]
  app = ""
  build = "yellow"
  main = "magenta"
  runner = "green"
  watcher = "cyan"

[log]
  time = false

[misc]
  clean_on_exit = false

[screen]
  clear_on_rebuild = false
  keep_scroll = true
EOF

# Run with Air
air
```

#### Using Docker for Development

```bash
# Create Dockerfile for development
cat > Dockerfile.dev <<EOF
FROM golang:1.19-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git docker

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

# Runtime stage
FROM alpine:latest

# Install Docker client
RUN apk add --no-cache docker

# Copy binary from builder
COPY --from=builder /app/main .
COPY --from=builder /app/sandboxes ./sandboxes

# Create directories
RUN mkdir -p /var/lib/mcp-sandbox /tmp/mcp-sandbox

EXPOSE 8080 9090

CMD ["./main"]
EOF

# Build development image
docker build -f Dockerfile.dev -t mcp-server:dev .

# Run development container
docker run -it --rm \
  -p 8080:8080 \
  -p 9090:9090 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  mcp-server:dev
```

## Project Structure

```
mcp-docker-sandbox/
├── cmd/server/           # Application entry point
│   └── main.go          # Main application file
├── pkg/                 # Packages
│   ├── config/          # Configuration management
│   │   ├── config.go    # Configuration implementation
│   │   └── config_test.go
│   ├── logging/         # Logging system
│   │   ├── logger.go    # Logger implementation
│   │   └── logger_test.go
│   ├── metrics/         # Metrics collection
│   │   ├── metrics.go   # Metrics implementation
│   │   └── metrics_test.go
│   ├── mcp/             # MCP protocol implementation
│   │   ├── types.go     # MCP types
│   │   ├── server.go    # MCP server
│   │   ├── router.go    # Request router
│   │   └── errors.go    # Error handling
│   ├── docker/          # Docker operations
│   │   ├── client.go    # Docker client wrapper
│   │   ├── manager.go   # Container management
│   │   ├── images.go    # Image management
│   │   └── resources.go # Resource management
│   ├── languages/       # Language support
│   │   ├── config.go    # Language configuration
│   │   ├── registry.go  # Language registry
│   │   └── operations.go # Language operations
│   ├── sessions/        # Session management
│   │   ├── manager.go   # Session manager
│   │   ├── state.go     # Session state
│   │   └── auth.go      # Authentication
│   ├── executor/        # Command execution
│   │   ├── command.go   # Command executor
│   │   ├── script.go    # Script execution
│   │   └── timeout.go   # Timeout handling
│   ├── files/           # File operations
│   │   ├── manager.go   # File manager
│   │   ├── directory.go # Directory operations
│   │   └── permissions.go # Permission handling
│   ├── isolation/       # Container isolation
│   │   ├── manager.go   # Isolation manager
│   │   ├── network.go   # Network isolation
│   │   ├── filesystem.go # Filesystem isolation
│   │   ├── process.go   # Process isolation
│   │   ├── resources.go # Resource isolation
│   │   └── security.go  # Security isolation
│   ├── limits/          # Resource limits
│   │   ├── enforcer.go  # Limit enforcer
│   │   ├── rules.go     # Limit rules
│   │   └── actions.go   # Limit actions
│   └── monitoring/      # Security monitoring
│       ├── monitor.go   # Security monitor
│       ├── rules.go     # Monitoring rules
│       └── alerts.go    # Alerts
├── sandboxes/           # Language-specific sandboxes
│   ├── python/          # Python sandbox
│   │   ├── Dockerfile
│   │   └── config.json
│   ├── node/            # Node.js sandbox
│   │   ├── Dockerfile
│   │   └── config.json
│   └── go/              # Go sandbox
│       ├── Dockerfile
│       └── config.json
├── docs/                # Documentation
│   ├── API.md           # API documentation
│   ├── DEPLOYMENT.md    # Deployment guide
│   └── DEVELOPMENT.md   # Development guide
├── integration/         # Integration tests
├── performance/         # Performance tests
├── security/            # Security tests
├── .spec/               # Project specifications
├── Makefile             # Build automation
├── go.mod               # Go module definition
├── go.sum               # Go module checksums
└── README.md            # Project overview
```

## Code Standards

### Go Code Style

- Follow the [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Use `gofmt` for code formatting
- Use `goimports` for import management
- Follow the [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

### Naming Conventions

- **Packages**: Use short, lowercase names
- **Functions**: Use CamelCase for exported names, camelCase for unexported
- **Variables**: Use CamelCase for exported names, camelCase for unexported
- **Constants**: Use SCREAMING_SNAKE_CASE
- **Interfaces**: Use `-er` suffix for interfaces with single method

### Error Handling

- Use `errors.New()` for simple errors
- Use `fmt.Errorf()` for formatted errors
- Wrap errors with `fmt.Errorf("context: %w", err)`
- Create custom error types for complex scenarios

### Logging

- Use structured logging with the `pkg/logging` package
- Include relevant context in log messages
- Use appropriate log levels (Debug, Info, Warn, Error)
- Avoid logging sensitive information

### Testing

- Write unit tests for all packages
- Use table-driven tests for multiple test cases
- Mock external dependencies
- Test both success and error scenarios
- Aim for high test coverage

## Development Workflow

### 1. Create a Branch

```bash
# Create a new feature branch
git checkout -b feature/your-feature-name

# Or create a bugfix branch
git checkout -b bugfix/your-bugfix-name
```

### 2. Make Changes

- Write code following the project standards
- Add tests for new functionality
- Update documentation as needed
- Ensure all tests pass

### 3. Run Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests for a specific package
go test ./pkg/config

# Run tests with verbose output
go test -v ./...
```

### 4. Run Linters

```bash
# Run golangci-lint
golangci-lint run

# Run with specific linters
golangci-lint run --enable-all --disable=exhaustive,structcheck
```

### 5. Build and Test

```bash
# Build the application
go build ./cmd/server

# Run the application
./cmd/server/main

# Or use make
make build
make run
```

### 6. Commit Changes

```bash
# Add changes
git add .

# Commit changes
git commit -m "feat: add new feature"

# Or use conventional commits
git commit -m "fix: resolve issue with container creation"
git commit -m "docs: update API documentation"
```

### 7. Push and Create Pull Request

```bash
# Push changes
git push origin feature/your-feature-name

# Create pull request on GitHub
```

## Testing

### Unit Tests

Write unit tests for all packages:

```go
// Example unit test
func TestConfig_Load(t *testing.T) {
    tests := []struct {
        name    string
        config  string
        want    *Config
        wantErr bool
    }{
        {
            name: "valid config",
            config: `
server:
  host: "localhost"
  port: 8080
`,
            want: &Config{
                Server: ServerConfig{
                    Host: "localhost",
                    Port: 8080,
                },
            },
            wantErr: false,
        },
        {
            name:    "invalid config",
            config:  "invalid",
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Create temporary config file
            tmpFile, err := ioutil.TempFile("", "config-*.yaml")
            if err != nil {
                t.Fatalf("failed to create temp file: %v", err)
            }
            defer os.Remove(tmpFile.Name())

            // Write config to file
            if _, err := tmpFile.WriteString(tt.config); err != nil {
                t.Fatalf("failed to write config: %v", err)
            }

            // Load config
            got, err := LoadConfig(tmpFile.Name())
            if (err != nil) != tt.wantErr {
                t.Errorf("LoadConfig() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
                t.Errorf("LoadConfig() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Integration Tests

Write integration tests to verify component interactions:

```go
// Example integration test
func TestDockerManager_CreateContainer(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    // Skip if Docker is not available
    if _, err := exec.LookPath("docker"); err != nil {
        t.Skip("docker not available")
    }

    // Create Docker client
    client, err := docker.NewClient()
    if err != nil {
        t.Fatalf("failed to create Docker client: %v", err)
    }

    // Create container manager
    manager := docker.NewManager(client)

    // Test container creation
    config := &docker.ContainerConfig{
        Image: "alpine:latest",
        Cmd:   []string{"echo", "hello"},
    }

    container, err := manager.CreateContainer(context.Background(), config)
    if err != nil {
        t.Fatalf("failed to create container: %v", err)
    }

    // Clean up
    defer manager.RemoveContainer(context.Background(), container.ID)

    // Verify container exists
    _, err = client.InspectContainer(context.Background(), container.ID)
    if err != nil {
        t.Errorf("container does not exist: %v", err)
    }
}
```

### Performance Tests

Write performance tests to measure response times and resource usage:

```go
// Example performance test
func BenchmarkServer_Request(b *testing.B) {
    // Create test server
    server := NewTestServer()
    defer server.Close()

    // Create HTTP client
    client := http.Client{
        Timeout: 10 * time.Second,
    }

    // Benchmark request
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            resp, err := client.Get(server.URL + "/health")
            if err != nil {
                b.Fatalf("request failed: %v", err)
            }
            resp.Body.Close()
        }
    })
}
```

### Security Tests

Write security tests to validate input sanitization and access control:

```go
// Example security test
func TestServer_InputValidation(t *testing.T) {
    tests := []struct {
        name        string
        request     string
        wantStatus  int
    }{
        {
            name:        "valid request",
            request:     `{"jsonrpc":"2.0","method":"echo","params":{"message":"hello"},"id":1}`,
            wantStatus:  http.StatusOK,
        },
        {
            name:        "invalid JSON",
            request:     `{"jsonrpc":"2.0","method":"echo","params":{"message":"hello"}`,
            wantStatus:  http.StatusBadRequest,
        },
        {
            name:        "malicious input",
            request:     `{"jsonrpc":"2.0","method":"echo","params":{"message":"<script>alert('xss')</script>"},"id":1}`,
            wantStatus:  http.StatusBadRequest,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Create test server
            server := NewTestServer()
            defer server.Close()

            // Send request
            resp, err := http.Post(server.URL, "application/json", strings.NewReader(tt.request))
            if err != nil {
                t.Fatalf("request failed: %v", err)
            }
            defer resp.Body.Close()

            // Check status
            if resp.StatusCode != tt.wantStatus {
                t.Errorf("status = %v, want %v", resp.StatusCode, tt.wantStatus)
            }
        })
    }
}
```

## Debugging

### Debugging with Delve

```bash
# Install Delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug the application
dlv debug ./cmd/server

# Or debug a running process
dlv attach <pid>
```

### Debugging with VS Code

Create `.vscode/launch.json`:

```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch Package",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${fileDirname}",
            "env": {},
            "args": [],
            "showLog": true
        },
        {
            "name": "Launch Test",
            "type": "go",
            "request": "launch",
            "mode": "test",
            "program": "${workspaceFolder}",
            "env": {},
            "args": [],
            "showLog": true
        }
    ]
}
```

### Debugging Docker Containers

```bash
# Run container with debug port
docker run -it --rm \
  -p 8080:8080 \
  -p 9090:9090 \
  -p 2345:2345 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  mcp-server:dev dlv debug --headless --listen=:2345 --api-version=2

# Connect with Delve
dlv connect localhost:2345
```

## Contributing

### Pull Request Process

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Update documentation
7. Submit a pull request

### Pull Request Checklist

- [ ] Code follows project standards
- [ ] Tests are included and passing
- [ ] Documentation is updated
- [ ] Changes are backwards compatible
- [ ] Performance impact is considered
- [ ] Security implications are addressed

### Code Review Process

1. All pull requests must be reviewed by at least one maintainer
2. Changes must pass all automated checks
3. Documentation must be updated for any API changes
4. Breaking changes must be approved by multiple maintainers

## Release Process

### Versioning

The project follows [Semantic Versioning](https://semver.org/):

- Major version for incompatible API changes
- Minor version for new functionality in a backwards compatible manner
- Patch version for backwards compatible bug fixes

### Release Steps

1. Update version in `cmd/server/main.go`
2. Update `CHANGELOG.md`
3. Create a Git tag
4. Build and publish release artifacts
5. Update documentation

### Publishing

```bash
# Create a new release
git tag -a v1.0.0 -m "Version 1.0.0"
git push origin v1.0.0

# Build release binaries
make release

# Publish to GitHub
gh release create v1.0.0 ./bin/*
```

## Resources

### Documentation

- [Go Documentation](https://golang.org/doc/)
- [Docker Documentation](https://docs.docker.com/)
- [MCP Protocol Specification](https://modelcontextprotocol.io/)
- [Effective Go](https://golang.org/doc/effective_go.html)

### Tools

- [GoLand](https://www.jetbrains.com/go/) - Go IDE
- [VS Code](https://code.visualstudio.com/) - Code editor with Go extension
- [golangci-lint](https://golangci-lint.run/) - Go linter
- [Delve](https://github.com/go-delve/delve) - Go debugger
- [Air](https://github.com/air-verse/air) - Live reloading for Go apps

### Community

- [Go Forum](https://forum.golangbridge.org/)
- [Docker Community](https://www.docker.com/community)
- [Stack Overflow](https://stackoverflow.com/)
- [GitHub Issues](https://github.com/your-org/mcp-docker-sandbox/issues)