package files

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFileManager(t *testing.T) {
	// Test case 1: Create new file manager
	t.Run("NewFileManager", func(t *testing.T) {
		manager := NewFileManager()

		// Verify manager is created
		require.NotNil(t, manager)
		assert.NotNil(t, logger)
	})
}

func TestFileManager_CopyFile(t *testing.T) {
	// Test case 1: Copy file successfully
	t.Run("CopyFileSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file is copied
		require.NoError(t, err)
	})

	// Test case 2: Copy file with empty container ID
	t.Run("CopyFileWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Copy file with empty source path
	t.Run("CopyFileWithEmptySourcePath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := ""
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "source path cannot be empty", err.Error())
	})

	// Test case 4: Copy file with empty destination path
	t.Run("CopyFileWithEmptyDestinationPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := ""
		timeout := 10 * time.Second

		err := manager.CopyFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "destination path cannot be empty", err.Error())
	})

	// Test case 5: Copy file with zero timeout
	t.Run("CopyFileWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 0 * time.Second

		err := manager.CopyFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})

	// Test case 6: Copy file that times out
	t.Run("CopyFileThatTimesOut", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 1 * time.Millisecond // Very short timeout

		err := manager.CopyFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy times out
		require.Error(t, err)
		assert.Contains(t, err.Error(), "timed out")
	})
}

func TestFileManager_CopyFileFromContainer(t *testing.T) {
	// Test case 1: Copy file from container successfully
	t.Run("CopyFileFromContainerSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFileFromContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file is copied
		require.NoError(t, err)
	})

	// Test case 2: Copy file from container with empty container ID
	t.Run("CopyFileFromContainerWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFileFromContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Copy file from container with empty source path
	t.Run("CopyFileFromContainerWithEmptySourcePath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := ""
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFileFromContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "source path cannot be empty", err.Error())
	})

	// Test case 4: Copy file from container with empty destination path
	t.Run("CopyFileFromContainerWithEmptyDestinationPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := ""
		timeout := 10 * time.Second

		err := manager.CopyFileFromContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "destination path cannot be empty", err.Error())
	})

	// Test case 5: Copy file from container with zero timeout
	t.Run("CopyFileFromContainerWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 0 * time.Second

		err := manager.CopyFileFromContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestFileManager_CopyFileToContainer(t *testing.T) {
	// Test case 1: Copy file to container successfully
	t.Run("CopyFileToContainerSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFileToContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file is copied
		require.NoError(t, err)
	})

	// Test case 2: Copy file to container with empty container ID
	t.Run("CopyFileToContainerWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFileToContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Copy file to container with empty source path
	t.Run("CopyFileToContainerWithEmptySourcePath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := ""
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.CopyFileToContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "source path cannot be empty", err.Error())
	})

	// Test case 4: Copy file to container with empty destination path
	t.Run("CopyFileToContainerWithEmptyDestinationPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := ""
		timeout := 10 * time.Second

		err := manager.CopyFileToContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "destination path cannot be empty", err.Error())
	})

	// Test case 5: Copy file to container with zero timeout
	t.Run("CopyFileToContainerWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 0 * time.Second

		err := manager.CopyFileToContainer(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file copy fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestFileManager_MoveFile(t *testing.T) {
	// Test case 1: Move file successfully
	t.Run("MoveFileSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.MoveFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file is moved
		require.NoError(t, err)
	})

	// Test case 2: Move file with empty container ID
	t.Run("MoveFileWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.MoveFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file move fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Move file with empty source path
	t.Run("MoveFileWithEmptySourcePath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := ""
		dstPath := "/tmp/dst.txt"
		timeout := 10 * time.Second

		err := manager.MoveFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file move fails
		require.Error(t, err)
		assert.Equal(t, "source path cannot be empty", err.Error())
	})

	// Test case 4: Move file with empty destination path
	t.Run("MoveFileWithEmptyDestinationPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := ""
		timeout := 10 * time.Second

		err := manager.MoveFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file move fails
		require.Error(t, err)
		assert.Equal(t, "destination path cannot be empty", err.Error())
	})

	// Test case 5: Move file with zero timeout
	t.Run("MoveFileWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/src.txt"
		dstPath := "/tmp/dst.txt"
		timeout := 0 * time.Second

		err := manager.MoveFile(ctx, containerID, srcPath, dstPath, timeout)

		// Verify file move fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestFileManager_RemoveFile(t *testing.T) {
	// Test case 1: Remove file successfully
	t.Run("RemoveFileSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		err := manager.RemoveFile(ctx, containerID, path, timeout)

		// Verify file is removed
		require.NoError(t, err)
	})

	// Test case 2: Remove file with empty container ID
	t.Run("RemoveFileWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		err := manager.RemoveFile(ctx, containerID, path, timeout)

		// Verify file removal fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Remove file with empty path
	t.Run("RemoveFileWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		err := manager.RemoveFile(ctx, containerID, path, timeout)

		// Verify file removal fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
	})

	// Test case 4: Remove file with zero timeout
	t.Run("RemoveFileWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 0 * time.Second

		err := manager.RemoveFile(ctx, containerID, path, timeout)

		// Verify file removal fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestFileManager_ReadFile(t *testing.T) {
	// Test case 1: Read file successfully
	t.Run("ReadFileSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		content, err := manager.ReadFile(ctx, containerID, path, timeout)

		// Verify file is read
		require.NoError(t, err)
		assert.NotEmpty(t, content)
	})

	// Test case 2: Read file with empty container ID
	t.Run("ReadFileWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		content, err := manager.ReadFile(ctx, containerID, path, timeout)

		// Verify file read fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Empty(t, content)
	})

	// Test case 3: Read file with empty path
	t.Run("ReadFileWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		content, err := manager.ReadFile(ctx, containerID, path, timeout)

		// Verify file read fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.Empty(t, content)
	})

	// Test case 4: Read file with zero timeout
	t.Run("ReadFileWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 0 * time.Second

		content, err := manager.ReadFile(ctx, containerID, path, timeout)

		// Verify file read fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Empty(t, content)
	})
}

func TestFileManager_WriteFile(t *testing.T) {
	// Test case 1: Write file successfully
	t.Run("WriteFileSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		content := "Hello, World!"
		timeout := 10 * time.Second

		err := manager.WriteFile(ctx, containerID, path, content, timeout)

		// Verify file is written
		require.NoError(t, err)
	})

	// Test case 2: Write file with empty container ID
	t.Run("WriteFileWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		content := "Hello, World!"
		timeout := 10 * time.Second

		err := manager.WriteFile(ctx, containerID, path, content, timeout)

		// Verify file write fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Write file with empty path
	t.Run("WriteFileWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		content := "Hello, World!"
		timeout := 10 * time.Second

		err := manager.WriteFile(ctx, containerID, path, content, timeout)

		// Verify file write fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
	})

	// Test case 4: Write file with zero timeout
	t.Run("WriteFileWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		content := "Hello, World!"
		timeout := 0 * time.Second

		err := manager.WriteFile(ctx, containerID, path, content, timeout)

		// Verify file write fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestFileManager_AppendToFile(t *testing.T) {
	// Test case 1: Append to file successfully
	t.Run("AppendToFileSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		content := "Hello, World!"
		timeout := 10 * time.Second

		err := manager.AppendToFile(ctx, containerID, path, content, timeout)

		// Verify content is appended to file
		require.NoError(t, err)
	})

	// Test case 2: Append to file with empty container ID
	t.Run("AppendToFileWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		content := "Hello, World!"
		timeout := 10 * time.Second

		err := manager.AppendToFile(ctx, containerID, path, content, timeout)

		// Verify file append fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Append to file with empty path
	t.Run("AppendToFileWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		content := "Hello, World!"
		timeout := 10 * time.Second

		err := manager.AppendToFile(ctx, containerID, path, content, timeout)

		// Verify file append fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
	})

	// Test case 4: Append to file with zero timeout
	t.Run("AppendToFileWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		content := "Hello, World!"
		timeout := 0 * time.Second

		err := manager.AppendToFile(ctx, containerID, path, content, timeout)

		// Verify file append fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestFileManager_FileExists(t *testing.T) {
	// Test case 1: Check if file exists successfully
	t.Run("FileExistsSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		exists, err := manager.FileExists(ctx, containerID, path, timeout)

		// Verify file existence is checked
		require.NoError(t, err)
		assert.True(t, exists)
	})

	// Test case 2: Check if file exists with empty container ID
	t.Run("FileExistsWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		exists, err := manager.FileExists(ctx, containerID, path, timeout)

		// Verify file existence check fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.False(t, exists)
	})

	// Test case 3: Check if file exists with empty path
	t.Run("FileExistsWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		exists, err := manager.FileExists(ctx, containerID, path, timeout)

		// Verify file existence check fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.False(t, exists)
	})

	// Test case 4: Check if file exists with zero timeout
	t.Run("FileExistsWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 0 * time.Second

		exists, err := manager.FileExists(ctx, containerID, path, timeout)

		// Verify file existence check fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.False(t, exists)
	})
}

func TestFileManager_GetFileSize(t *testing.T) {
	// Test case 1: Get file size successfully
	t.Run("GetFileSizeSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		size, err := manager.GetFileSize(ctx, containerID, path, timeout)

		// Verify file size is retrieved
		require.NoError(t, err)
		assert.Greater(t, size, int64(0))
	})

	// Test case 2: Get file size with empty container ID
	t.Run("GetFileSizeWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		size, err := manager.GetFileSize(ctx, containerID, path, timeout)

		// Verify file size retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, int64(-1), size)
	})

	// Test case 3: Get file size with empty path
	t.Run("GetFileSizeWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		size, err := manager.GetFileSize(ctx, containerID, path, timeout)

		// Verify file size retrieval fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.Equal(t, int64(-1), size)
	})

	// Test case 4: Get file size with zero timeout
	t.Run("GetFileSizeWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 0 * time.Second

		size, err := manager.GetFileSize(ctx, containerID, path, timeout)

		// Verify file size retrieval fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, int64(-1), size)
	})
}

func TestFileManager_GetFilePermissions(t *testing.T) {
	// Test case 1: Get file permissions successfully
	t.Run("GetFilePermissionsSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		permissions, err := manager.GetFilePermissions(ctx, containerID, path, timeout)

		// Verify file permissions are retrieved
		require.NoError(t, err)
		assert.NotEqual(t, "", permissions)
	})

	// Test case 2: Get file permissions with empty container ID
	t.Run("GetFilePermissionsWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		permissions, err := manager.GetFilePermissions(ctx, containerID, path, timeout)

		// Verify file permissions retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, "", permissions)
	})

	// Test case 3: Get file permissions with empty path
	t.Run("GetFilePermissionsWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		permissions, err := manager.GetFilePermissions(ctx, containerID, path, timeout)

		// Verify file permissions retrieval fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.Equal(t, "", permissions)
	})

	// Test case 4: Get file permissions with zero timeout
	t.Run("GetFilePermissionsWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 0 * time.Second

		permissions, err := manager.GetFilePermissions(ctx, containerID, path, timeout)

		// Verify file permissions retrieval fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, "", permissions)
	})
}

func TestFileManager_SetFilePermissions(t *testing.T) {
	// Test case 1: Set file permissions successfully
	t.Run("SetFilePermissionsSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		permissions := "644"
		timeout := 10 * time.Second

		err := manager.SetFilePermissions(ctx, containerID, path, permissions, timeout)

		// Verify file permissions are set
		require.NoError(t, err)
	})

	// Test case 2: Set file permissions with empty container ID
	t.Run("SetFilePermissionsWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		permissions := "644"
		timeout := 10 * time.Second

		err := manager.SetFilePermissions(ctx, containerID, path, permissions, timeout)

		// Verify file permissions setting fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Set file permissions with empty path
	t.Run("SetFilePermissionsWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		permissions := "644"
		timeout := 10 * time.Second

		err := manager.SetFilePermissions(ctx, containerID, path, permissions, timeout)

		// Verify file permissions setting fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
	})

	// Test case 4: Set file permissions with empty permissions
	t.Run("SetFilePermissionsWithEmptyPermissions", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		permissions := ""
		timeout := 10 * time.Second

		err := manager.SetFilePermissions(ctx, containerID, path, permissions, timeout)

		// Verify file permissions setting fails
		require.Error(t, err)
		assert.Equal(t, "permissions cannot be empty", err.Error())
	})

	// Test case 5: Set file permissions with zero timeout
	t.Run("SetFilePermissionsWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		permissions := "644"
		timeout := 0 * time.Second

		err := manager.SetFilePermissions(ctx, containerID, path, permissions, timeout)

		// Verify file permissions setting fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestFileManager_GetFileModificationTime(t *testing.T) {
	// Test case 1: Get file modification time successfully
	t.Run("GetFileModificationTimeSuccessfully", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		modTime, err := manager.GetFileModificationTime(ctx, containerID, path, timeout)

		// Verify file modification time is retrieved
		require.NoError(t, err)
		assert.False(t, modTime.IsZero())
	})

	// Test case 2: Get file modification time with empty container ID
	t.Run("GetFileModificationTimeWithEmptyContainerID", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/file.txt"
		timeout := 10 * time.Second

		modTime, err := manager.GetFileModificationTime(ctx, containerID, path, timeout)

		// Verify file modification time retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.True(t, modTime.IsZero())
	})

	// Test case 3: Get file modification time with empty path
	t.Run("GetFileModificationTimeWithEmptyPath", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		modTime, err := manager.GetFileModificationTime(ctx, containerID, path, timeout)

		// Verify file modification time retrieval fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.True(t, modTime.IsZero())
	})

	// Test case 4: Get file modification time with zero timeout
	t.Run("GetFileModificationTimeWithZeroTimeout", func(t *testing.T) {
		manager := NewFileManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/file.txt"
		timeout := 0 * time.Second

		modTime, err := manager.GetFileModificationTime(ctx, containerID, path, timeout)

		// Verify file modification time retrieval fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.True(t, modTime.IsZero())
	})
}