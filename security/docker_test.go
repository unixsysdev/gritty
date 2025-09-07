package security

import (
	"bytes"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/go-sandbox-mcp/integration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDockerMalformedImageName tests handling of malformed Docker image names
func TestDockerMalformedImageName(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed image names
	testCases := []struct {
		name        string
		imageName   string
		expectError bool
	}{
		{"Empty image name", "", true},
		{"Invalid characters", "invalid/imag£name", true},
		{"Too long name", "very-long-image-name-that-is-much-longer-than-the-maximum-allowed-length-for-docker-image-names", true},
		{"Invalid format", "invalid::format", true},
		{"Valid image name", "alpine", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to pull the image
			err := client.PullImage(tc.imageName)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed image name")
			} else {
				assert.NoError(t, err, "Expected no error for valid image name")
			}
		})
	}
}

// TestDockerMalformedContainerName tests handling of malformed Docker container names
func TestDockerMalformedContainerName(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed container names
	testCases := []struct {
		name           string
		containerName  string
		expectError    bool
	}{
		{"Empty container name", "", true},
		{"Invalid characters", "invalid/container£name", true},
		{"Too long name", "very-long-container-name-that-is-much-longer-than-the-maximum-allowed-length-for-docker-container-names", true},
		{"Invalid format", "invalid::format", true},
		{"Valid container name", "test-container", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed name
			containerID, err := client.CreateContainer(tc.containerName, "alpine", []string{})

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed container name")
				assert.Empty(t, containerID, "Expected empty container ID for malformed container name")
			} else {
				assert.NoError(t, err, "Expected no error for valid container name")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid container name")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedVolumeName tests handling of malformed Docker volume names
func TestDockerMalformedVolumeName(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed volume names
	testCases := []struct {
		name        string
		volumeName  string
		expectError bool
	}{
		{"Empty volume name", "", true},
		{"Invalid characters", "invalid/volume£name", true},
		{"Too long name", "very-long-volume-name-that-is-much-longer-than-the-maximum-allowed-length-for-docker-volume-names", true},
		{"Invalid format", "invalid::format", true},
		{"Valid volume name", "test-volume", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a volume with the malformed name
			volumeID, err := client.CreateVolume(tc.volumeName)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed volume name")
				assert.Empty(t, volumeID, "Expected empty volume ID for malformed volume name")
			} else {
				assert.NoError(t, err, "Expected no error for valid volume name")
				assert.NotEmpty(t, volumeID, "Expected non-empty volume ID for valid volume name")

				// Clean up
				client.RemoveVolume(volumeID)
			}
		})
	}
}

// TestDockerMalformedNetworkName tests handling of malformed Docker network names
func TestDockerMalformedNetworkName(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed network names
	testCases := []struct {
		name         string
		networkName  string
		expectError  bool
	}{
		{"Empty network name", "", true},
		{"Invalid characters", "invalid/network£name", true},
		{"Too long name", "very-long-network-name-that-is-much-longer-than-the-maximum-allowed-length-for-docker-network-names", true},
		{"Invalid format", "invalid::format", true},
		{"Valid network name", "test-network", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a network with the malformed name
			networkID, err := client.CreateNetwork(tc.networkName)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed network name")
				assert.Empty(t, networkID, "Expected empty network ID for malformed network name")
			} else {
				assert.NoError(t, err, "Expected no error for valid network name")
				assert.NotEmpty(t, networkID, "Expected non-empty network ID for valid network name")

				// Clean up
				client.RemoveNetwork(networkID)
			}
		})
	}
}

// TestDockerMalformedContainerConfig tests handling of malformed Docker container configuration
func TestDockerMalformedContainerConfig(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed container configurations
	testCases := []struct {
		name           string
		config         integration.ContainerConfig
		expectError    bool
	}{
		{"Negative memory limit", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-negative-memory",
			Memory:     -1,
			CPUShares:  512,
		}, true},
		{"Negative CPU shares", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-negative-cpu",
			Memory:     256,
			CPUShares:  -1,
		}, true},
		{"Invalid environment variable", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-invalid-env",
			Env:        []string{"INVALID_ENV_VAR"},
		}, false}, // This might not fail, but it's good to test
		{"Invalid port mapping", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-invalid-port",
			PortBindings: map[string]string{
				"invalid-port": "8080",
			},
		}, true},
		{"Valid container config", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-valid",
			Memory:     256,
			CPUShares:  512,
			Env:        []string{"VALID_ENV=value"},
			PortBindings: map[string]string{
				"80/tcp": "8080",
			},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed configuration
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed container configuration")
				assert.Empty(t, containerID, "Expected empty container ID for malformed container configuration")
			} else {
				assert.NoError(t, err, "Expected no error for valid container configuration")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid container configuration")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedBuildContext tests handling of malformed Docker build contexts
func TestDockerMalformedBuildContext(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed build contexts
	testCases := []struct {
		name           string
		dockerfile     string
		buildContext   []byte
		expectError    bool
	}{
		{"Empty Dockerfile", "", []byte{}, true},
		{"Invalid Dockerfile syntax", "INVALID DOCKERFILE SYNTAX", []byte{}, true},
		{"Empty build context", "FROM alpine", []byte{}, true},
		{"Valid Dockerfile and build context", "FROM alpine\nRUN echo 'Hello, World!'", []byte{}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to build an image with the malformed build context
			imageID, err := client.BuildImage(tc.dockerfile, tc.buildContext, "test-image")

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed build context")
				assert.Empty(t, imageID, "Expected empty image ID for malformed build context")
			} else {
				assert.NoError(t, err, "Expected no error for valid build context")
				assert.NotEmpty(t, imageID, "Expected non-empty image ID for valid build context")

				// Clean up
				client.RemoveImage(imageID)
			}
		})
	}
}

// TestDockerMalformedCommand tests handling of malformed Docker commands
func TestDockerMalformedCommand(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Create a container
	containerID, err := client.CreateContainer("test-container", "alpine", []string{})
	require.NoError(t, err, "Failed to create container")
	defer client.RemoveContainer(containerID)

	// Test malformed commands
	testCases := []struct {
		name        string
		command     string
		expectError bool
	}{
		{"Empty command", "", true},
		{"Command with invalid characters", "echo \"invalid\x00command\"", true},
		{"Very long command", "echo " + generateLongString(10000), false}, // This might not fail, but it's good to test
		{"Valid command", "echo 'Hello, World!'", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to execute the command in the container
			output, err := client.ExecuteCommand(containerID, tc.command)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed command")
				assert.Empty(t, output, "Expected empty output for malformed command")
			} else {
				assert.NoError(t, err, "Expected no error for valid command")
				assert.NotEmpty(t, output, "Expected non-empty output for valid command")
			}
		})
	}
}

// TestDockerMalformedCopySource tests handling of malformed Docker copy sources
func TestDockerMalformedCopySource(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Create a container
	containerID, err := client.CreateContainer("test-container", "alpine", []string{})
	require.NoError(t, err, "Failed to create container")
	defer client.RemoveContainer(containerID)

	// Test malformed copy sources
	testCases := []struct {
		name         string
		source       string
		destination  string
		expectError  bool
	}{
		{"Empty source", "", "/tmp", true},
		{"Empty destination", "/tmp", "", true},
		{"Invalid source path", "/invalid/path/that/does/not/exist", "/tmp", true},
		{"Invalid destination path", "/tmp", "/invalid/path/that/does/not/exist", true},
		{"Valid copy operation", "/tmp", "/tmp/copy", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to copy files with the malformed source/destination
			err := client.CopyFiles(containerID, tc.source, tc.destination)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed copy operation")
			} else {
				assert.NoError(t, err, "Expected no error for valid copy operation")
			}
		})
	}
}

// TestDockerMalformedVolumeMount tests handling of malformed Docker volume mounts
func TestDockerMalformedVolumeMount(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Create a volume
	volumeID, err := client.CreateVolume("test-volume")
	require.NoError(t, err, "Failed to create volume")
	defer client.RemoveVolume(volumeID)

	// Test malformed volume mounts
	testCases := []struct {
		name         string
		volumeMounts map[string]string
		expectError  bool
	}{
		{"Empty volume mount", map[string]string{}, true},
		{"Invalid source path", map[string]string{
			"/invalid/path/that/does/not/exist": "/tmp",
		}, true},
		{"Invalid destination path", map[string]string{
			"/tmp": "/invalid/path/that/does/not/exist",
		}, true},
		{"Valid volume mount", map[string]string{
			"/tmp": "/tmp/mount",
		}, false},
		{"Valid named volume mount", map[string]string{
			volumeID: "/tmp/volume",
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed volume mounts
			config := integration.ContainerConfig{
				Image:         "alpine",
				Name:          "test-container-" + tc.name,
				VolumeMounts:  tc.volumeMounts,
			}

			containerID, err := client.CreateContainerWithConfig(config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed volume mounts")
				assert.Empty(t, containerID, "Expected empty container ID for malformed volume mounts")
			} else {
				assert.NoError(t, err, "Expected no error for valid volume mounts")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid volume mounts")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedNetworkConfig tests handling of malformed Docker network configurations
func TestDockerMalformedNetworkConfig(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Create a network
	networkID, err := client.CreateNetwork("test-network")
	require.NoError(t, err, "Failed to create network")
	defer client.RemoveNetwork(networkID)

	// Test malformed network configurations
	testCases := []struct {
		name         string
		networks     []string
		expectError  bool
	}{
		{"Empty network list", []string{}, false}, // This is valid, no network
		{"Invalid network ID", []string{"invalid-network-id"}, true},
		{"Valid network ID", []string{networkID}, false},
		{"Mixed valid and invalid network IDs", []string{networkID, "invalid-network-id"}, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed network configuration
			config := integration.ContainerConfig{
				Image:    "alpine",
				Name:     "test-container-" + tc.name,
				Networks: tc.networks,
			}

			containerID, err := client.CreateContainerWithConfig(config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed network configuration")
				assert.Empty(t, containerID, "Expected empty container ID for malformed network configuration")
			} else {
				assert.NoError(t, err, "Expected no error for valid network configuration")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid network configuration")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedSecurityConfig tests handling of malformed Docker security configurations
func TestDockerMalformedSecurityConfig(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed security configurations
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Invalid user", integration.ContainerConfig{
			Image: "alpine",
			Name:  "test-container-invalid-user",
			User:  "invalid-user",
		}, false}, // This might not fail, but it's good to test
		{"Invalid privileged mode", integration.ContainerConfig{
			Image:       "alpine",
			Name:        "test-container-invalid-privileged",
			Privileged:  true,
			ReadOnly:    true, // Conflicting with privileged
		}, false}, // This might not fail, but it's good to test
		{"Valid security config", integration.ContainerConfig{
			Image:    "alpine",
			Name:     "test-container-valid-security",
			User:     "root",
			ReadOnly: false,
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed security configuration
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed security configuration")
				assert.Empty(t, containerID, "Expected empty container ID for malformed security configuration")
			} else {
				assert.NoError(t, err, "Expected no error for valid security configuration")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid security configuration")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedResourceConfig tests handling of malformed Docker resource configurations
func TestDockerMalformedResourceConfig(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed resource configurations
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Negative memory limit", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-negative-memory",
			Memory:  -1,
		}, true},
		{"Negative CPU shares", integration.ContainerConfig{
			Image:     "alpine",
			Name:      "test-container-negative-cpu",
			CPUShares: -1,
		}, true},
		{"Negative CPU period", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-negative-cpu-period",
			CPUPeriod:  -1,
		}, true},
		{"Negative CPU quota", integration.ContainerConfig{
			Image:     "alpine",
			Name:      "test-container-negative-cpu-quota",
			CPUQuota:  -1,
		}, true},
		{"Valid resource config", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-valid-resources",
			Memory:     256,
			CPUShares:  512,
			CPUPeriod:  100000,
			CPUQuota:   50000,
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed resource configuration
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed resource configuration")
				assert.Empty(t, containerID, "Expected empty container ID for malformed resource configuration")
			} else {
				assert.NoError(t, err, "Expected no error for valid resource configuration")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid resource configuration")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedLoggingConfig tests handling of malformed Docker logging configurations
func TestDockerMalformedLoggingConfig(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed logging configurations
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Invalid log driver", integration.ContainerConfig{
			Image:     "alpine",
			Name:      "test-container-invalid-log-driver",
			LogDriver: "invalid-log-driver",
		}, true},
		{"Invalid log option", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-invalid-log-option",
			LogDriver:  "json-file",
			LogOptions: map[string]string{
				"invalid-option": "invalid-value",
			},
		}, false}, // This might not fail, but it's good to test
		{"Valid logging config", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-valid-logging",
			LogDriver:  "json-file",
			LogOptions: map[string]string{
				"max-size": "10m",
				"max-file": "3",
			},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed logging configuration
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed logging configuration")
				assert.Empty(t, containerID, "Expected empty container ID for malformed logging configuration")
			} else {
				assert.NoError(t, err, "Expected no error for valid logging configuration")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid logging configuration")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedHealthCheckConfig tests handling of malformed Docker health check configurations
func TestDockerMalformedHealthCheckConfig(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed health check configurations
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Empty health check command", integration.ContainerConfig{
			Image:           "alpine",
			Name:            "test-container-empty-health-check",
			HealthCheckCmd:  []string{},
		}, true},
		{"Invalid health check interval", integration.ContainerConfig{
			Image:            "alpine",
			Name:             "test-container-invalid-health-check-interval",
			HealthCheckCmd:   []string{"CMD-SHELL", "echo 'healthy'"},
			HealthCheckInterval: -1,
		}, true},
		{"Invalid health check timeout", integration.ContainerConfig{
			Image:            "alpine",
			Name:             "test-container-invalid-health-check-timeout",
			HealthCheckCmd:   []string{"CMD-SHELL", "echo 'healthy'"},
			HealthCheckTimeout: -1,
		}, true},
		{"Invalid health check retries", integration.ContainerConfig{
			Image:            "alpine",
			Name:             "test-container-invalid-health-check-retries",
			HealthCheckCmd:   []string{"CMD-SHELL", "echo 'healthy'"},
			HealthCheckRetries: -1,
		}, true},
		{"Valid health check config", integration.ContainerConfig{
			Image:            "alpine",
			Name:             "test-container-valid-health-check",
			HealthCheckCmd:   []string{"CMD-SHELL", "echo 'healthy'"},
			HealthCheckInterval: 30,
			HealthCheckTimeout: 10,
			HealthCheckRetries: 3,
			HealthCheckStartPeriod: 5,
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed health check configuration
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed health check configuration")
				assert.Empty(t, containerID, "Expected empty container ID for malformed health check configuration")
			} else {
				assert.NoError(t, err, "Expected no error for valid health check configuration")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid health check configuration")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedRestartPolicy tests handling of malformed Docker restart policies
func TestDockerMalformedRestartPolicy(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed restart policies
	testCases := []struct {
		name           string
		config         integration.ContainerConfig
		expectError    bool
	}{
		{"Invalid restart policy name", integration.ContainerConfig{
			Image:         "alpine",
			Name:          "test-container-invalid-restart-policy-name",
			RestartPolicyName: "invalid-restart-policy",
		}, true},
		{"Invalid restart policy max retry count", integration.ContainerConfig{
			Image:         "alpine",
			Name:          "test-container-invalid-restart-policy-max-retry",
			RestartPolicyName: "on-failure",
			RestartPolicyMaxRetry: -1,
		}, true},
		{"Valid restart policy", integration.ContainerConfig{
			Image:         "alpine",
			Name:          "test-container-valid-restart-policy",
			RestartPolicyName: "on-failure",
			RestartPolicyMaxRetry: 3,
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed restart policy
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed restart policy")
				assert.Empty(t, containerID, "Expected empty container ID for malformed restart policy")
			} else {
				assert.NoError(t, err, "Expected no error for valid restart policy")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid restart policy")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedLabel tests handling of malformed Docker labels
func TestDockerMalformedLabel(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed labels
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Empty label key", integration.ContainerConfig{
			Image:  "alpine",
			Name:   "test-container-empty-label-key",
			Labels: map[string]string{
				"": "value",
			},
		}, true},
		{"Invalid label key", integration.ContainerConfig{
			Image:  "alpine",
			Name:   "test-container-invalid-label-key",
			Labels: map[string]string{
				"invalid-label-key": "value",
			},
		}, false}, // This might not fail, but it's good to test
		{"Valid labels", integration.ContainerConfig{
			Image:  "alpine",
			Name:   "test-container-valid-labels",
			Labels: map[string]string{
				"com.example.label1": "value1",
				"com.example.label2": "value2",
			},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed labels
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed labels")
				assert.Empty(t, containerID, "Expected empty container ID for malformed labels")
			} else {
				assert.NoError(t, err, "Expected no error for valid labels")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid labels")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedDevice tests handling of malformed Docker device mappings
func TestDockerMalformedDevice(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed device mappings
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Empty device path", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-empty-device",
			Devices: []string{""},
		}, true},
		{"Invalid device path", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-invalid-device",
			Devices: []string{"/invalid/device/path"},
		}, true},
		{"Valid device", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-valid-device",
			Devices: []string{"/dev/null:/dev/null:rw"},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed device mappings
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed device mappings")
				assert.Empty(t, containerID, "Expected empty container ID for malformed device mappings")
			} else {
				assert.NoError(t, err, "Expected no error for valid device mappings")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid device mappings")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedSysctl tests handling of malformed Docker sysctl settings
func TestDockerMalformedSysctl(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed sysctl settings
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Empty sysctl key", integration.ContainerConfig{
			Image:  "alpine",
			Name:   "test-container-empty-sysctl-key",
			Sysctls: map[string]string{
				"": "value",
			},
		}, true},
		{"Invalid sysctl key", integration.ContainerConfig{
			Image:  "alpine",
			Name:   "test-container-invalid-sysctl-key",
			Sysctls: map[string]string{
				"invalid.sysctl.key": "value",
			},
		}, true},
		{"Valid sysctl", integration.ContainerConfig{
			Image:  "alpine",
			Name:   "test-container-valid-sysctl",
			Sysctls: map[string]string{
				"net.core.somaxconn": "1024",
			},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed sysctl settings
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed sysctl settings")
				assert.Empty(t, containerID, "Expected empty container ID for malformed sysctl settings")
			} else {
				assert.NoError(t, err, "Expected no error for valid sysctl settings")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid sysctl settings")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedCapAdd tests handling of malformed Docker capability additions
func TestDockerMalformedCapAdd(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed capability additions
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Empty capability", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-empty-cap",
			CapAdd:  []string{""},
		}, true},
		{"Invalid capability", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-invalid-cap",
			CapAdd:  []string{"CAP_INVALID"},
		}, true},
		{"Valid capability", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-valid-cap",
			CapAdd:  []string{"CAP_NET_ADMIN"},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed capability additions
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed capability additions")
				assert.Empty(t, containerID, "Expected empty container ID for malformed capability additions")
			} else {
				assert.NoError(t, err, "Expected no error for valid capability additions")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid capability additions")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedCapDrop tests handling of malformed Docker capability drops
func TestDockerMalformedCapDrop(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed capability drops
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Empty capability", integration.ContainerConfig{
			Image:    "alpine",
			Name:     "test-container-empty-cap",
			CapDrop:  []string{""},
		}, true},
		{"Invalid capability", integration.ContainerConfig{
			Image:    "alpine",
			Name:     "test-container-invalid-cap",
			CapDrop:  []string{"CAP_INVALID"},
		}, true},
		{"Valid capability", integration.ContainerConfig{
			Image:    "alpine",
			Name:     "test-container-valid-cap",
			CapDrop:  []string{"CAP_NET_RAW"},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed capability drops
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed capability drops")
				assert.Empty(t, containerID, "Expected empty container ID for malformed capability drops")
			} else {
				assert.NoError(t, err, "Expected no error for valid capability drops")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid capability drops")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedUlimits tests handling of malformed Docker ulimits
func TestDockerMalformedUlimits(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed ulimits
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Empty ulimit name", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-empty-ulimit",
			Ulimits: map[string]string{
				"": "1024",
			},
		}, true},
		{"Invalid ulimit name", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-invalid-ulimit",
			Ulimits: map[string]string{
				"invalid-ulimit": "1024",
			},
		}, true},
		{"Invalid ulimit value", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-invalid-ulimit-value",
			Ulimits: map[string]string{
				"nofile": "invalid-value",
			},
		}, true},
		{"Valid ulimit", integration.ContainerConfig{
			Image:   "alpine",
			Name:    "test-container-valid-ulimit",
			Ulimits: map[string]string{
				"nofile": "1024:2048",
			},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed ulimits
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed ulimits")
				assert.Empty(t, containerID, "Expected empty container ID for malformed ulimits")
			} else {
				assert.NoError(t, err, "Expected no error for valid ulimits")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid ulimits")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// TestDockerMalformedStorageOpt tests handling of malformed Docker storage options
func TestDockerMalformedStorageOpt(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Pull a valid image first
	err = client.PullImage("alpine")
	require.NoError(t, err, "Failed to pull alpine image")

	// Test malformed storage options
	testCases := []struct {
		name         string
		config       integration.ContainerConfig
		expectError  bool
	}{
		{"Empty storage option key", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-empty-storage-opt",
			StorageOpt: map[string]string{
				"": "value",
			},
		}, true},
		{"Invalid storage option key", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-invalid-storage-opt",
			StorageOpt: map[string]string{
				"invalid-storage-opt": "value",
			},
		}, true},
		{"Valid storage option", integration.ContainerConfig{
			Image:      "alpine",
			Name:       "test-container-valid-storage-opt",
			StorageOpt: map[string]string{
				"size": "20G",
			},
		}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a container with the malformed storage options
			containerID, err := client.CreateContainerWithConfig(tc.config)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed storage options")
				assert.Empty(t, containerID, "Expected empty container ID for malformed storage options")
			} else {
				assert.NoError(t, err, "Expected no error for valid storage options")
				assert.NotEmpty(t, containerID, "Expected non-empty container ID for valid storage options")

				// Clean up
				client.RemoveContainer(containerID)
			}
		})
	}
}

// generateLongString generates a long string with the specified length
func generateLongString(length int) string {
	var buf bytes.Buffer
	for i := 0; i < length; i++ {
		buf.WriteByte('a')
	}
	return buf.String()
}