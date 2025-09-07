package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDockerContainerIntegration(t *testing.T) {
	// Test case 1: Docker container lifecycle
	t.Run("DockerContainerLifecycle", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create a container
		containerID, err := client.CreateContainer("alpine:latest", "test-container", []string{"echo", "hello"})
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "hello")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)
	})

	// Test case 2: Docker container with volume mounts
	t.Run("DockerContainerWithVolumeMounts", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create a test file
		testFile := "/tmp/test.txt"
		testContent := "Hello, world!"
		err := client.CreateFile(testFile, testContent)
		require.NoError(t, err)

		// Create a container with volume mounts
		containerID, err := client.CreateContainerWithVolumes(
			"alpine:latest",
			"test-container-with-volumes",
			[]string{"cat", "/tmp/test.txt"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, testContent)

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the test file
		err = client.RemoveFile(testFile)
		require.NoError(t, err)
	})

	// Test case 3: Docker container with environment variables
	t.Run("DockerContainerWithEnvironmentVariables", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create environment variables
		envVars := map[string]string{
			"TEST_VAR": "test_value",
		}

		// Create a container with environment variables
		containerID, err := client.CreateContainerWithEnv(
			"alpine:latest",
			"test-container-with-env",
			[]string{"sh", "-c", "echo $TEST_VAR"},
			envVars,
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "test_value")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)
	})

	// Test case 4: Docker container with resource limits
	t.Run("DockerContainerWithResourceLimits", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create resource limits
		resourceLimits := map[string]string{
			"memory": "128m",
			"cpu":    "0.5",
		}

		// Create a container with resource limits
		containerID, err := client.CreateContainerWithResources(
			"alpine:latest",
			"test-container-with-resources",
			[]string{"echo", "hello"},
			resourceLimits,
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "hello")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)
	})
}

func TestDockerImageIntegration(t *testing.T) {
	// Test case 1: Docker image pull
	t.Run("DockerImagePull", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull an image
		err := client.PullImage("alpine:latest")
		require.NoError(t, err)

		// Check if the image exists
		exists, err := client.ImageExists("alpine:latest")
		require.NoError(t, err)
		assert.True(t, exists)
	})

	// Test case 2: Docker image build
	t.Run("DockerImageBuild", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create a Dockerfile
		dockerfile := `FROM alpine:latest
RUN echo "hello" > /hello
CMD cat /hello`
		err := client.CreateFile("/tmp/Dockerfile", dockerfile)
		require.NoError(t, err)

		// Build an image
		imageID, err := client.BuildImage("/tmp", "test-image:latest")
		require.NoError(t, err)
		assert.NotEmpty(t, imageID)

		// Check if the image exists
		exists, err := client.ImageExists("test-image:latest")
		require.NoError(t, err)
		assert.True(t, exists)

		// Remove the image
		err = client.RemoveImage("test-image:latest")
		require.NoError(t, err)

		// Remove the Dockerfile
		err = client.RemoveFile("/tmp/Dockerfile")
		require.NoError(t, err)
	})

	// Test case 3: Docker image list
	t.Run("DockerImageList", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull an image
		err := client.PullImage("alpine:latest")
		require.NoError(t, err)

		// List images
		images, err := client.ListImages()
		require.NoError(t, err)
		assert.True(t, len(images) > 0)

		// Check if the pulled image is in the list
		found := false
		for _, image := range images {
			if image == "alpine:latest" {
				found = true
				break
			}
		}
		assert.True(t, found)
	})
}

func TestDockerNetworkIntegration(t *testing.T) {
	// Test case 1: Docker network create and remove
	t.Run("DockerNetworkCreateAndRemove", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create a network
		networkID, err := client.CreateNetwork("test-network")
		require.NoError(t, err)
		assert.NotEmpty(t, networkID)

		// Check if the network exists
		exists, err := client.NetworkExists("test-network")
		require.NoError(t, err)
		assert.True(t, exists)

		// Remove the network
		err = client.RemoveNetwork("test-network")
		require.NoError(t, err)

		// Check if the network no longer exists
		exists, err = client.NetworkExists("test-network")
		require.NoError(t, err)
		assert.False(t, exists)
	})

	// Test case 2: Docker container with custom network
	t.Run("DockerContainerWithCustomNetwork", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create a network
		networkID, err := client.CreateNetwork("test-network")
		require.NoError(t, err)
		assert.NotEmpty(t, networkID)

		// Create a container with custom network
		containerID, err := client.CreateContainerWithNetwork(
			"alpine:latest",
			"test-container-with-network",
			[]string{"echo", "hello"},
			"test-network",
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "hello")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the network
		err = client.RemoveNetwork("test-network")
		require.NoError(t, err)
	})
}

func TestDockerVolumeIntegration(t *testing.T) {
	// Test case 1: Docker volume create and remove
	t.Run("DockerVolumeCreateAndRemove", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create a volume
		volumeID, err := client.CreateVolume("test-volume")
		require.NoError(t, err)
		assert.NotEmpty(t, volumeID)

		// Check if the volume exists
		exists, err := client.VolumeExists("test-volume")
		require.NoError(t, err)
		assert.True(t, exists)

		// Remove the volume
		err = client.RemoveVolume("test-volume")
		require.NoError(t, err)

		// Check if the volume no longer exists
		exists, err = client.VolumeExists("test-volume")
		require.NoError(t, err)
		assert.False(t, exists)
	})

	// Test case 2: Docker container with custom volume
	t.Run("DockerContainerWithCustomVolume", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Create a volume
		volumeID, err := client.CreateVolume("test-volume")
		require.NoError(t, err)
		assert.NotEmpty(t, volumeID)

		// Create a container with custom volume
		containerID, err := client.CreateContainerWithVolume(
			"alpine:latest",
			"test-container-with-volume",
			[]string{"sh", "-c", "echo 'hello' > /data/hello.txt && cat /data/hello.txt"},
			"test-volume",
			"/data",
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "hello")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the volume
		err = client.RemoveVolume("test-volume")
		require.NoError(t, err)
	})
}