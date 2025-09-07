package security

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-sandbox-mcp/integration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFileMalformedPath tests handling of malformed file paths
func TestFileMalformedPath(t *testing.T) {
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

	// Test malformed paths
	testCases := []struct {
		name        string
		path        string
		expectError bool
	}{
		{"Empty path", "", true},
		{"Path with null character", "/test\x00path", true},
		{"Path with invalid characters", "/test/£path", false}, // This might not fail, but it's good to test
		{"Very long path", generateLongPath(1000), false}, // This might not fail, but it's good to test
		{"Valid path", "/tmp", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a directory with the malformed path
			err := client.CreateDirectory(containerID, tc.path)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed path")
			} else {
				assert.NoError(t, err, "Expected no error for valid path")

				// Clean up
				client.RemoveDirectory(containerID, tc.path)
			}
		})
	}
}

// TestFileMalformedContent tests handling of malformed file content
func TestFileMalformedContent(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Test malformed content
	testCases := []struct {
		name        string
		content     []byte
		expectError bool
	}{
		{"Empty content", []byte{}, false},
		{"Content with null character", []byte("test\x00content"), false}, // This might not fail, but it's good to test
		{"Very large content", generateLargeContent(1024*1024), false}, // 1MB, this might not fail, but it's good to test
		{"Valid content", []byte("Hello, World!"), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to write a file with the malformed content
			err := client.WriteFile(containerID, "/tmp/test.txt", tc.content)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed content")
			} else {
				assert.NoError(t, err, "Expected no error for valid content")

				// Clean up
				client.RemoveFile(containerID, "/tmp/test.txt")
			}
		})
	}
}

// TestFileMalformedPermissions tests handling of malformed file permissions
func TestFileMalformedPermissions(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Test malformed permissions
	testCases := []struct {
		name        string
		permissions string
		expectError bool
	}{
		{"Empty permissions", "", true},
		{"Invalid permissions (non-numeric)", "invalid", true},
		{"Invalid permissions (negative)", "-1", true},
		{"Invalid permissions (too large)", "10000", true},
		{"Valid permissions", "644", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a file with the malformed permissions
			err := client.WriteFileWithPermissions(containerID, "/tmp/test.txt", []byte("Hello, World!"), tc.permissions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed permissions")
			} else {
				assert.NoError(t, err, "Expected no error for valid permissions")

				// Clean up
				client.RemoveFile(containerID, "/tmp/test.txt")
			}
		})
	}
}

// TestFileMalformedOwner tests handling of malformed file owners
func TestFileMalformedOwner(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Test malformed owners
	testCases := []struct {
		name        string
		owner       string
		expectError bool
	}{
		{"Empty owner", "", true},
		{"Invalid owner (non-numeric)", "invalid", true},
		{"Invalid owner (negative)", "-1", true},
		{"Valid owner", "0", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a file with the malformed owner
			err := client.WriteFileWithOwner(containerID, "/tmp/test.txt", []byte("Hello, World!"), tc.owner)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed owner")
			} else {
				assert.NoError(t, err, "Expected no error for valid owner")

				// Clean up
				client.RemoveFile(containerID, "/tmp/test.txt")
			}
		})
	}
}

// TestFileMalformedGroup tests handling of malformed file groups
func TestFileMalformedGroup(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Test malformed groups
	testCases := []struct {
		name        string
		group       string
		expectError bool
	}{
		{"Empty group", "", true},
		{"Invalid group (non-numeric)", "invalid", true},
		{"Invalid group (negative)", "-1", true},
		{"Valid group", "0", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a file with the malformed group
			err := client.WriteFileWithGroup(containerID, "/tmp/test.txt", []byte("Hello, World!"), tc.group)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed group")
			} else {
				assert.NoError(t, err, "Expected no error for valid group")

				// Clean up
				client.RemoveFile(containerID, "/tmp/test.txt")
			}
		})
	}
}

// TestFileMalformedTimestamp tests handling of malformed file timestamps
func TestFileMalformedTimestamp(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Test malformed timestamps
	testCases := []struct {
		name        string
		timestamp   string
		expectError bool
	}{
		{"Empty timestamp", "", true},
		{"Invalid timestamp (non-numeric)", "invalid", true},
		{"Invalid timestamp (negative)", "-1", true},
		{"Valid timestamp", "1640995200", false}, // 2022-01-01 00:00:00 UTC
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a file with the malformed timestamp
			err := client.WriteFileWithTimestamp(containerID, "/tmp/test.txt", []byte("Hello, World!"), tc.timestamp)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed timestamp")
			} else {
				assert.NoError(t, err, "Expected no error for valid timestamp")

				// Clean up
				client.RemoveFile(containerID, "/tmp/test.txt")
			}
		})
	}
}

// TestFileMalformedSymlink tests handling of malformed symlinks
func TestFileMalformedSymlink(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed symlinks
	testCases := []struct {
		name        string
		source      string
		target      string
		expectError bool
	}{
		{"Empty source", "", "/tmp/test.txt", true},
		{"Empty target", "/tmp/link", "", true},
		{"Source with null character", "/test\x00link", "/tmp/test.txt", true},
		{"Target with null character", "/tmp/link", "/test\x00target", true},
		{"Valid symlink", "/tmp/link", "/tmp/test.txt", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a symlink with the malformed source or target
			err := client.CreateSymlink(containerID, tc.source, tc.target)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed symlink")
			} else {
				assert.NoError(t, err, "Expected no error for valid symlink")

				// Clean up
				client.RemoveFile(containerID, tc.source)
			}
		})
	}
}

// TestFileMalformedHardlink tests handling of malformed hardlinks
func TestFileMalformedHardlink(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed hardlinks
	testCases := []struct {
		name        string
		source      string
		target      string
		expectError bool
	}{
		{"Empty source", "", "/tmp/test.txt", true},
		{"Empty target", "/tmp/hardlink", "", true},
		{"Source with null character", "/test\x00hardlink", "/tmp/test.txt", true},
		{"Target with null character", "/tmp/hardlink", "/test\x00target", true},
		{"Valid hardlink", "/tmp/hardlink", "/tmp/test.txt", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a hardlink with the malformed source or target
			err := client.CreateHardlink(containerID, tc.source, tc.target)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed hardlink")
			} else {
				assert.NoError(t, err, "Expected no error for valid hardlink")

				// Clean up
				client.RemoveFile(containerID, tc.source)
			}
		})
	}
}

// TestFileMalformedDevice tests handling of malformed device files
func TestFileMalformedDevice(t *testing.T) {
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

	// Create a container with privileged mode
	config := integration.ContainerConfig{
		Image:      "alpine",
		Name:       "test-container-privileged",
		Privileged: true,
	}

	containerID, err := client.CreateContainerWithConfig(config)
	require.NoError(t, err, "Failed to create container")
	defer client.RemoveContainer(containerID)

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Test malformed device files
	testCases := []struct {
		name        string
		path        string
		deviceType  string
		major       int
		minor       int
		expectError bool
	}{
		{"Empty path", "", "c", 1, 3, true},
		{"Path with null character", "/test\x00device", "c", 1, 3, true},
		{"Invalid device type", "/tmp/device", "invalid", 1, 3, true},
		{"Invalid major number", "/tmp/device", "c", -1, 3, true},
		{"Invalid minor number", "/tmp/device", "c", 1, -1, true},
		{"Valid character device", "/tmp/null", "c", 1, 3, false},
		{"Valid block device", "/tmp/sda", "b", 8, 0, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a device file with the malformed parameters
			err := client.CreateDeviceFile(containerID, tc.path, tc.deviceType, tc.major, tc.minor)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed device file")
			} else {
				assert.NoError(t, err, "Expected no error for valid device file")

				// Clean up
				client.RemoveFile(containerID, tc.path)
			}
		})
	}
}

// TestFileMalformedFifo tests handling of malformed FIFO files
func TestFileMalformedFifo(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Test malformed FIFO files
	testCases := []struct {
		name        string
		path        string
		expectError bool
	}{
		{"Empty path", "", true},
		{"Path with null character", "/test\x00fifo", true},
		{"Valid FIFO", "/tmp/fifo", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a FIFO file with the malformed path
			err := client.CreateFifoFile(containerID, tc.path)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed FIFO file")
			} else {
				assert.NoError(t, err, "Expected no error for valid FIFO file")

				// Clean up
				client.RemoveFile(containerID, tc.path)
			}
		})
	}
}

// TestFileMalformedSocket tests handling of malformed socket files
func TestFileMalformedSocket(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Test malformed socket files
	testCases := []struct {
		name        string
		path        string
		expectError bool
	}{
		{"Empty path", "", true},
		{"Path with null character", "/test\x00socket", true},
		{"Valid socket", "/tmp/socket", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a socket file with the malformed path
			err := client.CreateSocketFile(containerID, tc.path)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed socket file")
			} else {
				assert.NoError(t, err, "Expected no error for valid socket file")

				// Clean up
				client.RemoveFile(containerID, tc.path)
			}
		})
	}
}

// TestFileMalformedDirectoryTraversal tests handling of malformed directory traversal attempts
func TestFileMalformedDirectoryTraversal(t *testing.T) {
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

	// Test malformed directory traversal attempts
	testCases := []struct {
		name        string
		path        string
		expectError bool
	}{
		{"Relative path traversal", "../../../etc/passwd", true},
		{"Absolute path traversal", "/../../../../etc/passwd", true},
		{"Mixed path traversal", "/tmp/../../../etc/passwd", true},
		{"Valid path", "/tmp", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a directory with the path traversal attempt
			err := client.CreateDirectory(containerID, tc.path)

			if tc.expectError {
				assert.Error(t, err, "Expected error for directory traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid path")

				// Clean up
				client.RemoveDirectory(containerID, tc.path)
			}
		})
	}
}

// TestFileMalformedSymlinkTraversal tests handling of malformed symlink traversal attempts
func TestFileMalformedSymlinkTraversal(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed symlink traversal attempts
	testCases := []struct {
		name        string
		source      string
		target      string
		expectError bool
	}{
		{"Relative symlink traversal", "/tmp/link", "../../../etc/passwd", true},
		{"Absolute symlink traversal", "/tmp/link", "/../../../../etc/passwd", true},
		{"Mixed symlink traversal", "/tmp/link", "/tmp/../../../etc/passwd", true},
		{"Valid symlink", "/tmp/link", "/tmp/test.txt", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a symlink with the traversal attempt
			err := client.CreateSymlink(containerID, tc.source, tc.target)

			if tc.expectError {
				assert.Error(t, err, "Expected error for symlink traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid symlink")

				// Clean up
				client.RemoveFile(containerID, tc.source)
			}
		})
	}
}

// TestFileMalformedHardlinkTraversal tests handling of malformed hardlink traversal attempts
func TestFileMalformedHardlinkTraversal(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed hardlink traversal attempts
	testCases := []struct {
		name        string
		source      string
		target      string
		expectError bool
	}{
		{"Relative hardlink traversal", "/tmp/hardlink", "../../../etc/passwd", true},
		{"Absolute hardlink traversal", "/tmp/hardlink", "/../../../../etc/passwd", true},
		{"Mixed hardlink traversal", "/tmp/hardlink", "/tmp/../../../etc/passwd", true},
		{"Valid hardlink", "/tmp/hardlink", "/tmp/test.txt", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to create a hardlink with the traversal attempt
			err := client.CreateHardlink(containerID, tc.source, tc.target)

			if tc.expectError {
				assert.Error(t, err, "Expected error for hardlink traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid hardlink")

				// Clean up
				client.RemoveFile(containerID, tc.source)
			}
		})
	}
}

// TestFileMalformedCopyTraversal tests handling of malformed copy traversal attempts
func TestFileMalformedCopyTraversal(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed copy traversal attempts
	testCases := []struct {
		name        string
		source      string
		destination string
		expectError bool
	}{
		{"Relative copy traversal", "/tmp/test.txt", "/../../../../etc/passwd", true},
		{"Absolute copy traversal", "/tmp/test.txt", "/tmp/../../../etc/passwd", true},
		{"Valid copy", "/tmp/test.txt", "/tmp/copy.txt", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to copy a file with the traversal attempt
			err := client.CopyFile(containerID, tc.source, tc.destination)

			if tc.expectError {
				assert.Error(t, err, "Expected error for copy traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid copy")

				// Clean up
				client.RemoveFile(containerID, tc.destination)
			}
		})
	}
}

// TestFileMalformedMoveTraversal tests handling of malformed move traversal attempts
func TestFileMalformedMoveTraversal(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed move traversal attempts
	testCases := []struct {
		name        string
		source      string
		destination string
		expectError bool
	}{
		{"Relative move traversal", "/tmp/test.txt", "/../../../../etc/passwd", true},
		{"Absolute move traversal", "/tmp/test.txt", "/tmp/../../../etc/passwd", true},
		{"Valid move", "/tmp/test.txt", "/tmp/move.txt", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to move a file with the traversal attempt
			err := client.MoveFile(containerID, tc.source, tc.destination)

			if tc.expectError {
				assert.Error(t, err, "Expected error for move traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid move")

				// Clean up
				client.RemoveFile(containerID, tc.destination)
			}
		})
	}
}

// TestFileMalformedLinkTraversal tests handling of malformed link traversal attempts
func TestFileMalformedLinkTraversal(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed link traversal attempts
	testCases := []struct {
		name        string
		source      string
		destination string
		expectError bool
	}{
		{"Relative link traversal", "/tmp/test.txt", "/../../../../etc/passwd", true},
		{"Absolute link traversal", "/tmp/test.txt", "/tmp/../../../etc/passwd", true},
		{"Valid link", "/tmp/test.txt", "/tmp/link.txt", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to link a file with the traversal attempt
			err := client.LinkFile(containerID, tc.source, tc.destination)

			if tc.expectError {
				assert.Error(t, err, "Expected error for link traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid link")

				// Clean up
				client.RemoveFile(containerID, tc.destination)
			}
		})
	}
}

// TestFileMalformedChownTraversal tests handling of malformed chown traversal attempts
func TestFileMalformedChownTraversal(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed chown traversal attempts
	testCases := []struct {
		name        string
		path        string
		owner       string
		group       string
		expectError bool
	}{
		{"Relative chown traversal", "/../../../../etc/passwd", "0", "0", true},
		{"Absolute chown traversal", "/tmp/../../../etc/passwd", "0", "0", true},
		{"Valid chown", "/tmp/test.txt", "0", "0", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to chown a file with the traversal attempt
			err := client.ChownFile(containerID, tc.path, tc.owner, tc.group)

			if tc.expectError {
				assert.Error(t, err, "Expected error for chown traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid chown")
			}
		})
	}
}

// TestFileMalformedChmodTraversal tests handling of malformed chmod traversal attempts
func TestFileMalformedChmodTraversal(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed chmod traversal attempts
	testCases := []struct {
		name        string
		path        string
		permissions string
		expectError bool
	}{
		{"Relative chmod traversal", "/../../../../etc/passwd", "644", true},
		{"Absolute chmod traversal", "/tmp/../../../etc/passwd", "644", true},
		{"Valid chmod", "/tmp/test.txt", "644", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to chmod a file with the traversal attempt
			err := client.ChmodFile(containerID, tc.path, tc.permissions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for chmod traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid chmod")
			}
		})
	}
}

// TestFileMalformedUtimesTraversal tests handling of malformed utimes traversal attempts
func TestFileMalformedUtimesTraversal(t *testing.T) {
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

	// Create a directory
	err = client.CreateDirectory(containerID, "/tmp")
	require.NoError(t, err, "Failed to create directory")

	// Create a file
	err = client.WriteFile(containerID, "/tmp/test.txt", []byte("Hello, World!"))
	require.NoError(t, err, "Failed to create file")

	// Test malformed utimes traversal attempts
	testCases := []struct {
		name      string
		path      string
		atime     string
		mtime     string
		expectError bool
	}{
		{"Relative utimes traversal", "/../../../../etc/passwd", "1640995200", "1640995200", true},
		{"Absolute utimes traversal", "/tmp/../../../etc/passwd", "1640995200", "1640995200", true},
		{"Valid utimes", "/tmp/test.txt", "1640995200", "1640995200", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to utimes a file with the traversal attempt
			err := client.UtimesFile(containerID, tc.path, tc.atime, tc.mtime)

			if tc.expectError {
				assert.Error(t, err, "Expected error for utimes traversal attempt")
			} else {
				assert.NoError(t, err, "Expected no error for valid utimes")
			}
		})
	}
}

// generateLongPath generates a long path with the specified length
func generateLongPath(length int) string {
	path := "/"
	for i := 0; i < length/2; i++ {
		path += "a/"
	}
	return path
}

// generateLargeContent generates large content with the specified size
func generateLargeContent(size int) []byte {
	return bytes.Repeat([]byte("a"), size)
}