// Package config provides configuration management for the MCP Docker Sandbox Server.
// It handles loading configuration from environment variables with default values,
// validation, and provides a centralized configuration structure for all server components.
// This package follows the 12-factor app methodology for configuration management.
package config

import (
	"fmt"    // For formatted error messages
	"os"     // For accessing environment variables
	"strconv" // For converting string values to other types
	"time"   // For time-related configuration values
)

// Config holds all configuration for the MCP server. This is the top-level configuration
// structure that contains all sub-configurations for different components of the server.
// It is designed to be loaded from environment variables with sensible defaults.
type Config struct {
	Server     ServerConfig     `json:"server"`     // Server-specific configuration like host, port, and timeouts
	Docker     DockerConfig     `json:"docker"`     // Docker-specific configuration for container management
	Sessions   SessionConfig   `json:"sessions"`   // Session management configuration
	Logging    LoggingConfig    `json:"logging"`    // Logging configuration for log levels and outputs
	Metrics    MetricsConfig    `json:"metrics"`    // Metrics configuration for monitoring and observability
	Security   SecurityConfig   `json:"security"`   // Security-related configuration
}

// ServerConfig holds server-specific configuration. This includes network settings,
// timeouts, and other HTTP server related parameters that control how the server
// accepts and processes incoming requests.
type ServerConfig struct {
	Host         string        `json:"host" env:"SERVER_HOST" default:"0.0.0.0"`         // Host address to bind the server to
	Port         int           `json:"port" env:"SERVER_PORT" default:"8080"`           // Port to listen on for incoming connections
	ReadTimeout  time.Duration `json:"readTimeout" env:"SERVER_READ_TIMEOUT" default:"30s"`  // Maximum duration for reading the entire request
	WriteTimeout time.Duration `json:"writeTimeout" env:"SERVER_WRITE_TIMEOUT" default:"30s"` // Maximum duration before timing out writes of the response
	IdleTimeout  time.Duration `json:"idleTimeout" env:"SERVER_IDLE_TIMEOUT" default:"60s"`  // Maximum amount of time to wait for the next request
}

// DockerConfig holds Docker-specific configuration. These settings control how the
// server interacts with the Docker daemon, including connection parameters,
// API version, and sandbox-specific settings.
type DockerConfig struct {
	Host         string `json:"host" env:"DOCKER_HOST" default:"unix:///var/run/docker.sock"` // Docker daemon connection URL
	APIVersion   string `json:"apiVersion" env:"DOCKER_API_VERSION" default:"1.41"`         // Docker API version to use
	TLSVerify    bool   `json:"tlsVerify" env:"DOCKER_TLS_VERIFY" default:"false"`          // Whether to verify TLS certificates
	CertPath     string `json:"certPath" env:"DOCKER_CERT_PATH" default:""`                 // Path to TLS certificates
	SandboxDir   string `json:"sandboxDir" env:"SANDBOX_DIR" default:"./sandboxes"`         // Directory for sandbox files
	NetworkName  string `json:"networkName" env:"DOCKER_NETWORK_NAME" default:"mcp-sandbox-network"` // Docker network name for containers
}

// SessionConfig holds session management configuration. These settings control how
// user sessions are managed, including limits, timeouts, and cleanup processes.
type SessionConfig struct {
	MaxSessions     int           `json:"maxSessions" env:"MAX_SESSIONS" default:"100"`       // Maximum number of concurrent sessions
	SessionTimeout  time.Duration `json:"sessionTimeout" env:"SESSION_TIMEOUT" default:"30m"` // Duration after which a session expires
	CleanupInterval time.Duration `json:"cleanupInterval" env:"CLEANUP_INTERVAL" default:"5m"` // Interval for cleaning up expired sessions
}

// LoggingConfig holds logging configuration. These settings control how logs are
// generated, formatted, and stored, including log levels, output formats, and rotation policies.
type LoggingConfig struct {
	Level      string `json:"level" env:"LOG_LEVEL" default:"info"`             // Logging level (debug, info, warn, error, fatal)
	Format     string `json:"format" env:"LOG_FORMAT" default:"json"`           // Log output format (json, text)
	Output     string `json:"output" env:"LOG_OUTPUT" default:"stdout"`         // Log output destination (stdout, stderr, file path)
	MaxSize    int    `json:"maxSize" env:"LOG_MAX_SIZE" default:"100"`        // Maximum log file size in MB before rotation
	MaxBackups int    `json:"maxBackups" env:"LOG_MAX_BACKUPS" default:"3"`    // Maximum number of old log files to retain
	MaxAge     int    `json:"maxAge" env:"LOG_MAX_AGE" default:"28"`           // Maximum number of days to retain old log files
	Compress   bool   `json:"compress" env:"LOG_COMPRESS" default:"true"`      // Whether to compress rotated log files
}

// MetricsConfig holds metrics configuration. These settings control how metrics
// are collected, exposed, and organized for monitoring and observability purposes.
type MetricsConfig struct {
	Enabled    bool   `json:"enabled" env:"METRICS_ENABLED" default:"true"`     // Whether metrics collection is enabled
	Path       string `json:"path" env:"METRICS_PATH" default:"/metrics"`       // HTTP path for exposing metrics
	Namespace  string `json:"namespace" env:"METRICS_NAMESPACE" default:"mcp"`   // Metrics namespace for Prometheus
	Subsystem  string `json:"subsystem" env:"METRICS_SUBSYSTEM" default:"sandbox"` // Metrics subsystem for Prometheus
}

// SecurityConfig holds security-related configuration. These settings control
// authentication, authorization, and other security aspects of the server.
type SecurityConfig struct {
	EnableAuth     bool   `json:"enableAuth" env:"ENABLE_AUTH" default:"false"`       // Whether authentication is enabled
	AuthToken      string `json:"authToken" env:"AUTH_TOKEN" default:""`             // Authentication token for API access
	AllowedOrigins string `json:"allowedOrigins" env:"ALLOWED_ORIGINS" default:"*"` // CORS allowed origins
	MaxBodySize    int64  `json:"maxBodySize" env:"MAX_BODY_SIZE" default:"10485760"` // Maximum request body size in bytes (10MB)
}

// Load loads configuration from environment variables with default values.
// This function creates a complete configuration structure by reading environment variables
// and applying appropriate default values for any that are not set. It also validates
// the configuration to ensure all values are within acceptable ranges.
//
// Returns:
//   *Config: A pointer to the loaded configuration structure
//   error: An error if configuration loading or validation fails
func Load() (*Config, error) {
	// Create a new configuration structure with values from environment variables or defaults
	config := &Config{
		// Initialize server configuration with environment variables or defaults
		Server: ServerConfig{
			Host:         getEnvWithDefault("SERVER_HOST", "0.0.0.0"),         // Bind to all interfaces by default
			Port:         getEnvIntWithDefault("SERVER_PORT", 8080),           // Use standard HTTP port
			ReadTimeout:  getEnvDurationWithDefault("SERVER_READ_TIMEOUT", 30*time.Second),  // 30 seconds to read request
			WriteTimeout: getEnvDurationWithDefault("SERVER_WRITE_TIMEOUT", 30*time.Second), // 30 seconds to write response
			IdleTimeout:  getEnvDurationWithDefault("SERVER_IDLE_TIMEOUT", 60*time.Second),  // 60 seconds of idle time
		},
		// Initialize Docker configuration with environment variables or defaults
		Docker: DockerConfig{
			Host:        getEnvWithDefault("DOCKER_HOST", "unix:///var/run/docker.sock"), // Default Docker socket location
			APIVersion:  getEnvWithDefault("DOCKER_API_VERSION", "1.41"),         // Stable Docker API version
			TLSVerify:   getEnvBoolWithDefault("DOCKER_TLS_VERIFY", false),      // Disable TLS verification by default
			CertPath:    getEnvWithDefault("DOCKER_CERT_PATH", ""),               // Empty cert path by default
			SandboxDir:  getEnvWithDefault("SANDBOX_DIR", "./sandboxes"),         // Sandboxes in current directory
			NetworkName: getEnvWithDefault("DOCKER_NETWORK_NAME", "mcp-sandbox-network"), // Default network name
		},
		// Initialize session configuration with environment variables or defaults
		Sessions: SessionConfig{
			MaxSessions:     getEnvIntWithDefault("MAX_SESSIONS", 100),       // Allow up to 100 concurrent sessions
			SessionTimeout:  getEnvDurationWithDefault("SESSION_TIMEOUT", 30*time.Minute), // Sessions expire after 30 minutes
			CleanupInterval: getEnvDurationWithDefault("CLEANUP_INTERVAL", 5*time.Minute), // Clean up every 5 minutes
		},
		// Initialize logging configuration with environment variables or defaults
		Logging: LoggingConfig{
			Level:      getEnvWithDefault("LOG_LEVEL", "info"),             // Info level by default
			Format:     getEnvWithDefault("LOG_FORMAT", "json"),           // JSON format for structured logging
			Output:     getEnvWithDefault("LOG_OUTPUT", "stdout"),         // Output to stdout by default
			MaxSize:    getEnvIntWithDefault("LOG_MAX_SIZE", 100),        // Rotate logs at 100MB
			MaxBackups: getEnvIntWithDefault("LOG_MAX_BACKUPS", 3),       // Keep 3 backup log files
			MaxAge:     getEnvIntWithDefault("LOG_MAX_AGE", 28),           // Keep logs for 28 days
			Compress:   getEnvBoolWithDefault("LOG_COMPRESS", true),      // Compress rotated logs
		},
		// Initialize metrics configuration with environment variables or defaults
		Metrics: MetricsConfig{
			Enabled:   getEnvBoolWithDefault("METRICS_ENABLED", true),     // Enable metrics by default
			Path:      getEnvWithDefault("METRICS_PATH", "/metrics"),       // Expose metrics at /metrics
			Namespace: getEnvWithDefault("METRICS_NAMESPACE", "mcp"),       // Use 'mcp' as namespace
			Subsystem: getEnvWithDefault("METRICS_SUBSYSTEM", "sandbox"),   // Use 'sandbox' as subsystem
		},
		// Initialize security configuration with environment variables or defaults
		Security: SecurityConfig{
			EnableAuth:     getEnvBoolWithDefault("ENABLE_AUTH", false),       // Disable auth by default for development
			AuthToken:      getEnvWithDefault("AUTH_TOKEN", ""),               // Empty token by default
			AllowedOrigins: getEnvWithDefault("ALLOWED_ORIGINS", "*"),        // Allow all origins by default
			MaxBodySize:    getEnvInt64WithDefault("MAX_BODY_SIZE", 10*1024*1024), // 10MB max body size
		},
	}

	// Validate the loaded configuration to ensure all values are acceptable
	if err := validateConfig(config); err != nil {
		// If validation fails, return a wrapped error for better context
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	// Return the validated configuration
	return config, nil
}

// getEnvWithDefault returns the value of an environment variable or a default value.
// This helper function simplifies the process of reading string environment variables
// by providing a fallback value when the environment variable is not set.
//
// Parameters:
//   key: The name of the environment variable to retrieve
//   defaultValue: The default value to return if the environment variable is not set
//
// Returns:
//   string: The value of the environment variable or the default value
func getEnvWithDefault(key, defaultValue string) string {
	// Attempt to get the environment variable
	if value := os.Getenv(key); value != "" {
		// If the environment variable is set and not empty, return its value
		return value
	}
	// If the environment variable is not set or is empty, return the default value
	return defaultValue
}

// getEnvIntWithDefault returns the value of an environment variable as an integer or a default value.
// This helper function simplifies the process of reading integer environment variables
// by providing a fallback value when the environment variable is not set or invalid.
//
// Parameters:
//   key: The name of the environment variable to retrieve
//   defaultValue: The default value to return if the environment variable is not set or invalid
//
// Returns:
//   int: The integer value of the environment variable or the default value
func getEnvIntWithDefault(key string, defaultValue int) int {
	// Attempt to get the environment variable
	if value := os.Getenv(key); value != "" {
		// If the environment variable is set and not empty, try to parse it as an integer
		if intValue, err := strconv.Atoi(value); err == nil {
			// If parsing succeeds, return the integer value
			return intValue
		}
	}
	// If the environment variable is not set, empty, or invalid, return the default value
	return defaultValue
}

// getEnvInt64WithDefault returns the value of an environment variable as an int64 or a default value.
// This helper function simplifies the process of reading 64-bit integer environment variables
// by providing a fallback value when the environment variable is not set or invalid.
//
// Parameters:
//   key: The name of the environment variable to retrieve
//   defaultValue: The default value to return if the environment variable is not set or invalid
//
// Returns:
//   int64: The 64-bit integer value of the environment variable or the default value
func getEnvInt64WithDefault(key string, defaultValue int64) int64 {
	// Attempt to get the environment variable
	if value := os.Getenv(key); value != "" {
		// If the environment variable is set and not empty, try to parse it as a 64-bit integer
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			// If parsing succeeds, return the 64-bit integer value
			return intValue
		}
	}
	// If the environment variable is not set, empty, or invalid, return the default value
	return defaultValue
}

// getEnvBoolWithDefault returns the value of an environment variable as a boolean or a default value.
// This helper function simplifies the process of reading boolean environment variables
// by providing a fallback value when the environment variable is not set or invalid.
//
// Parameters:
//   key: The name of the environment variable to retrieve
//   defaultValue: The default value to return if the environment variable is not set or invalid
//
// Returns:
//   bool: The boolean value of the environment variable or the default value
func getEnvBoolWithDefault(key string, defaultValue bool) bool {
	// Attempt to get the environment variable
	if value := os.Getenv(key); value != "" {
		// If the environment variable is set and not empty, try to parse it as a boolean
		if boolValue, err := strconv.ParseBool(value); err == nil {
			// If parsing succeeds, return the boolean value
			return boolValue
		}
	}
	// If the environment variable is not set, empty, or invalid, return the default value
	return defaultValue
}

// getEnvDurationWithDefault returns the value of an environment variable as a duration or a default value.
// This helper function simplifies the process of reading time duration environment variables
// by providing a fallback value when the environment variable is not set or invalid.
//
// Parameters:
//   key: The name of the environment variable to retrieve
//   defaultValue: The default value to return if the environment variable is not set or invalid
//
// Returns:
//   time.Duration: The duration value of the environment variable or the default value
func getEnvDurationWithDefault(key string, defaultValue time.Duration) time.Duration {
	// Attempt to get the environment variable
	if value := os.Getenv(key); value != "" {
		// If the environment variable is set and not empty, try to parse it as a duration
		if durationValue, err := time.ParseDuration(value); err == nil {
			// If parsing succeeds, return the duration value
			return durationValue
		}
	}
	// If the environment variable is not set, empty, or invalid, return the default value
	return defaultValue
}

// validateConfig validates the configuration values to ensure they are within acceptable ranges.
// This function performs comprehensive validation of all configuration parameters and returns
// an error if any value is invalid. This helps prevent configuration errors from causing
// runtime issues or security vulnerabilities.
//
// Parameters:
//   config: A pointer to the configuration structure to validate
//
// Returns:
//   error: An error describing the validation failure, or nil if all values are valid
func validateConfig(config *Config) error {
	// Validate server configuration parameters
	// Check that the server port is within the valid range (1-65535)
	if config.Server.Port < 1 || config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", config.Server.Port)
	}

	// Check that the server read timeout is not negative
	if config.Server.ReadTimeout < 0 {
		return fmt.Errorf("server read timeout cannot be negative")
	}

	// Check that the server write timeout is not negative
	if config.Server.WriteTimeout < 0 {
		return fmt.Errorf("server write timeout cannot be negative")
	}

	// Check that the server idle timeout is not negative
	if config.Server.IdleTimeout < 0 {
		return fmt.Errorf("server idle timeout cannot be negative")
	}

	// Validate sessions configuration parameters
	// Check that the maximum number of sessions is at least 1
	if config.Sessions.MaxSessions < 1 {
		return fmt.Errorf("max sessions must be at least 1")
	}

	// Check that the session timeout is not negative
	if config.Sessions.SessionTimeout < 0 {
		return fmt.Errorf("session timeout cannot be negative")
	}

	// Check that the cleanup interval is not negative
	if config.Sessions.CleanupInterval < 0 {
		return fmt.Errorf("cleanup interval cannot be negative")
	}

	// Validate logging configuration parameters
	// Define valid log levels for validation
	validLogLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true, "fatal": true,
	}
	// Check that the log level is one of the valid values
	if !validLogLevels[config.Logging.Level] {
		return fmt.Errorf("invalid log level: %s", config.Logging.Level)
	}

	// Define valid log formats for validation
	validLogFormats := map[string]bool{
		"json": true, "text": true,
	}
	// Check that the log format is one of the valid values
	if !validLogFormats[config.Logging.Format] {
		return fmt.Errorf("invalid log format: %s", config.Logging.Format)
	}

	// Validate metrics configuration parameters
	// Check that the metrics path is not empty
	if config.Metrics.Path == "" {
		return fmt.Errorf("metrics path cannot be empty")
	}

	// Validate security configuration parameters
	// Check that an auth token is provided when authentication is enabled
	if config.Security.EnableAuth && config.Security.AuthToken == "" {
		return fmt.Errorf("auth token is required when authentication is enabled")
	}

	// Check that the maximum body size is positive
	if config.Security.MaxBodySize <= 0 {
		return fmt.Errorf("max body size must be positive")
	}

	// If all validation checks pass, return nil to indicate success
	return nil
}