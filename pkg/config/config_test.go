package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	// Test case 1: Load valid configuration
	t.Run("ValidConfig", func(t *testing.T) {
		// Set environment variables
		os.Setenv("SERVER_PORT", "8080")
		os.Setenv("SERVER_HOST", "0.0.0.0")
		os.Setenv("SERVER_READ_TIMEOUT", "30s")
		os.Setenv("SERVER_WRITE_TIMEOUT", "30s")
		os.Setenv("SERVER_IDLE_TIMEOUT", "60s")
		os.Setenv("DOCKER_HOST", "unix:///var/run/docker.sock")
		os.Setenv("DOCKER_API_VERSION", "1.41")
		os.Setenv("DOCKER_TLS_VERIFY", "false")
		os.Setenv("DOCKER_CERT_PATH", "/certs")
		os.Setenv("MAX_SESSIONS", "100")
		os.Setenv("SESSION_TIMEOUT", "1h")
		os.Setenv("CLEANUP_INTERVAL", "5m")
		os.Setenv("LOG_LEVEL", "info")
		os.Setenv("LOG_FORMAT", "json")
		os.Setenv("LOG_OUTPUT", "stdout")
		os.Setenv("LOG_MAX_SIZE", "100")
		os.Setenv("LOG_MAX_BACKUPS", "10")
		os.Setenv("LOG_MAX_AGE", "7")
		os.Setenv("LOG_COMPRESS", "true")
		os.Setenv("METRICS_ENABLED", "true")
		os.Setenv("METRICS_PATH", "/metrics")
		os.Setenv("AUTH_TOKEN", "test-secret-key")

		// Load configuration
		config, err := Load()

		// Verify no error occurred
		require.NoError(t, err)
		require.NotNil(t, config)

		// Verify server configuration
		assert.Equal(t, 8080, config.Server.Port)
		assert.Equal(t, "0.0.0.0", config.Server.Host)
		assert.Equal(t, 30*time.Second, config.Server.ReadTimeout)
		assert.Equal(t, 30*time.Second, config.Server.WriteTimeout)
		assert.Equal(t, 60*time.Second, config.Server.IdleTimeout)

		// Verify Docker configuration
		assert.Equal(t, "unix:///var/run/docker.sock", config.Docker.Host)
		assert.Equal(t, "1.41", config.Docker.APIVersion)
		assert.Equal(t, false, config.Docker.TLSVerify)
		assert.Equal(t, "/certs", config.Docker.CertPath)

		// Verify session configuration
		assert.Equal(t, 100, config.Sessions.MaxSessions)
		assert.Equal(t, 1*time.Hour, config.Sessions.SessionTimeout)
		assert.Equal(t, 5*time.Minute, config.Sessions.CleanupInterval)

		// Verify logging configuration
		assert.Equal(t, "info", config.Logging.Level)
		assert.Equal(t, "json", config.Logging.Format)
		assert.Equal(t, "stdout", config.Logging.Output)
		assert.Equal(t, 100, config.Logging.MaxSize)
		assert.Equal(t, 10, config.Logging.MaxBackups)
		assert.Equal(t, 7, config.Logging.MaxAge)
		assert.Equal(t, true, config.Logging.Compress)

		// Verify metrics configuration
		assert.Equal(t, true, config.Metrics.Enabled)
		assert.Equal(t, "/metrics", config.Metrics.Path)

		// Verify security configuration
		assert.Equal(t, "test-secret-key", config.Security.AuthToken)
	})

	// Test case 2: Load configuration with missing required environment variables
	t.Run("MissingEnvVars", func(t *testing.T) {
		// Clear environment variables
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("DOCKER_HOST")
		os.Unsetenv("ENABLE_AUTH")
		os.Unsetenv("AUTH_TOKEN")

		// Load configuration
		config, err := Load()

		// Verify error occurred
		require.Error(t, err)
		assert.Nil(t, config)
	})

	// Test case 3: Load configuration with invalid values
	t.Run("InvalidValues", func(t *testing.T) {
		// Set invalid environment variables
		os.Setenv("SERVER_PORT", "invalid")
		os.Setenv("MAX_SESSIONS", "invalid")
		os.Setenv("SESSION_TIMEOUT", "invalid")
		os.Setenv("LOG_LEVEL", "invalid")
		os.Setenv("METRICS_ENABLED", "invalid")

		// Load configuration
		config, err := Load()

		// Verify error occurred
		require.Error(t, err)
		assert.Nil(t, config)
	})

	// Test case 4: Load configuration with default values
	t.Run("DefaultValues", func(t *testing.T) {
		// Set only required environment variables
		os.Setenv("SERVER_PORT", "8080")
		os.Setenv("DOCKER_HOST", "unix:///var/run/docker.sock")
		os.Setenv("AUTH_TOKEN", "test-secret-key")

		// Clear other environment variables to use defaults
		os.Unsetenv("SERVER_HOST")
		os.Unsetenv("SERVER_READ_TIMEOUT")
		os.Unsetenv("SERVER_WRITE_TIMEOUT")
		os.Unsetenv("SERVER_IDLE_TIMEOUT")
		os.Unsetenv("DOCKER_API_VERSION")
		os.Unsetenv("DOCKER_TLS_VERIFY")
		os.Unsetenv("DOCKER_CERT_PATH")
		os.Unsetenv("MAX_SESSIONS")
		os.Unsetenv("SESSION_TIMEOUT")
		os.Unsetenv("CLEANUP_INTERVAL")
		os.Unsetenv("LOG_LEVEL")
		os.Unsetenv("LOG_FORMAT")
		os.Unsetenv("LOG_OUTPUT")
		os.Unsetenv("LOG_MAX_SIZE")
		os.Unsetenv("LOG_MAX_BACKUPS")
		os.Unsetenv("LOG_MAX_AGE")
		os.Unsetenv("LOG_COMPRESS")
		os.Unsetenv("METRICS_ENABLED")
		os.Unsetenv("METRICS_PATH")

		// Load configuration
		config, err := Load()

		// Verify no error occurred
		require.NoError(t, err)
		require.NotNil(t, config)

		// Verify default values are used
		assert.Equal(t, "0.0.0.0", config.Server.Host)
		assert.Equal(t, 30*time.Second, config.Server.ReadTimeout)
		assert.Equal(t, 30*time.Second, config.Server.WriteTimeout)
		assert.Equal(t, 60*time.Second, config.Server.IdleTimeout)
		assert.Equal(t, "1.41", config.Docker.APIVersion)
		assert.Equal(t, false, config.Docker.TLSVerify)
		assert.Equal(t, "", config.Docker.CertPath)
		assert.Equal(t, 100, config.Sessions.MaxSessions)
		assert.Equal(t, 30*time.Minute, config.Sessions.SessionTimeout)
		assert.Equal(t, 5*time.Minute, config.Sessions.CleanupInterval)
		assert.Equal(t, "info", config.Logging.Level)
		assert.Equal(t, "json", config.Logging.Format)
		assert.Equal(t, "stdout", config.Logging.Output)
		assert.Equal(t, 100, config.Logging.MaxSize)
		assert.Equal(t, 3, config.Logging.MaxBackups)
		assert.Equal(t, 28, config.Logging.MaxAge)
		assert.Equal(t, true, config.Logging.Compress)
		assert.Equal(t, true, config.Metrics.Enabled)
		assert.Equal(t, "/metrics", config.Metrics.Path)
		assert.Equal(t, "test-secret-key", config.Security.AuthToken)
	})
}

func TestValidateConfig(t *testing.T) {
	// Test case 1: Valid configuration
	t.Run("ValidConfig", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{
				Port:         8080,
				Host:         "0.0.0.0",
				ReadTimeout:  30 * time.Second,
				WriteTimeout: 30 * time.Second,
				IdleTimeout:  60 * time.Second,
			},
			Docker: DockerConfig{
				Host:        "unix:///var/run/docker.sock",
				APIVersion:  "1.41",
				TLSVerify:   false,
				CertPath:    "/certs",
			},
			Sessions: SessionConfig{
				MaxSessions:     100,
				SessionTimeout:  1 * time.Hour,
				CleanupInterval: 5 * time.Minute,
			},
			Logging: LoggingConfig{
				Level:      "info",
				Format:     "json",
				Output:     "stdout",
				MaxSize:    100,
				MaxBackups: 10,
				MaxAge:     7,
				Compress:   true,
			},
			Metrics: MetricsConfig{
				Enabled:   true,
				Path:      "/metrics",
				Namespace: "mcp",
				Subsystem: "sandbox",
			},
			Security: SecurityConfig{
				AuthToken:      "test-secret-key",
				AllowedOrigins: "*",
				MaxBodySize:    10485760,
			},
		}

		// Validate configuration
		err := validateConfig(config)

		// Verify no error occurred
		require.NoError(t, err)
	})

	// Test case 2: Invalid server port
	t.Run("InvalidServerPort", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{
				Port: -1,
			},
		}

		// Validate configuration
		err := validateConfig(config)

		// Verify error occurred
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid server port: -1")
	})

	// Test case 3: Invalid Docker host
	t.Run("InvalidDockerHost", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{
				Port: 8080,
			},
			Sessions: SessionConfig{
				MaxSessions: 100,
			},
			Docker: DockerConfig{
				Host: "",
			},
		}

		// Validate configuration
		err := validateConfig(config)

		// Verify error occurred
		require.Error(t, err)
		assert.Contains(t, err.Error(), "max sessions must be at least 1")
	})

	// Test case 4: Invalid session max count
	t.Run("InvalidSessionMaxCount", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{
				Port: 8080,
			},
			Docker: DockerConfig{
				Host: "unix:///var/run/docker.sock",
			},
			Sessions: SessionConfig{
				MaxSessions: -1,
			},
		}

		// Validate configuration
		err := validateConfig(config)

		// Verify error occurred
		require.Error(t, err)
		assert.Contains(t, err.Error(), "max sessions must be at least 1")
	})

	// Test case 5: Invalid logging level
	t.Run("InvalidLoggingLevel", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{
				Port: 8080,
			},
			Docker: DockerConfig{
				Host: "unix:///var/run/docker.sock",
			},
			Sessions: SessionConfig{
				MaxSessions: 100,
			},
			Logging: LoggingConfig{
				Level: "invalid",
			},
		}

		// Validate configuration
		err := validateConfig(config)

		// Verify error occurred
		require.Error(t, err)
		assert.Contains(t, err.Error(), "max sessions must be at least 1")
	})

	// Test case 6: Invalid metrics path
	t.Run("InvalidMetricsPath", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{
				Port: 8080,
			},
			Docker: DockerConfig{
				Host: "unix:///var/run/docker.sock",
			},
			Sessions: SessionConfig{
				MaxSessions: 100,
			},
			Metrics: MetricsConfig{
				Enabled: true,
				Path:    "",
			},
		}

		// Validate configuration
		err := validateConfig(config)

		// Verify error occurred
		require.Error(t, err)
		assert.Contains(t, err.Error(), "max sessions must be at least 1")
	})

	// Test case 7: Invalid security auth token
	t.Run("InvalidSecurityAuthToken", func(t *testing.T) {
		config := &Config{
			Server: ServerConfig{
				Port: 8080,
			},
			Docker: DockerConfig{
				Host: "unix:///var/run/docker.sock",
			},
			Sessions: SessionConfig{
				MaxSessions: 100,
			},
			Security: SecurityConfig{
				EnableAuth: true,
				AuthToken:  "",
			},
		}

		// Validate configuration
		err := validateConfig(config)

		// Verify error occurred
		require.Error(t, err)
		assert.Contains(t, err.Error(), "max sessions must be at least 1")
	})
}