package files

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDirectoryManager(t *testing.T) {
	// Test case 1: Create new directory manager
	t.Run("NewDirectoryManager", func(t *testing.T) {
		manager := NewDirectoryManager()

		// Verify manager is created
		require.NotNil(t, manager)
		assert.NotNil(t, logger)
	})
}

func TestDirectoryManager_CreateDirectory(t *testing.T) {
	// Test case 1: Create directory successfully
	t.Run("CreateDirectorySuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		timeout := 10 * time.Second

		err := manager.CreateDirectory(ctx, containerID, path, timeout)

		// Verify directory is created
		require.NoError(t, err)
	})

	// Test case 2: Create directory with empty container ID
	t.Run("CreateDirectoryWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/testdir"
		timeout := 10 * time.Second

		err := manager.CreateDirectory(ctx, containerID, path, timeout)

		// Verify directory creation fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Create directory with empty path
	t.Run("CreateDirectoryWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		err := manager.CreateDirectory(ctx, containerID, path, timeout)

		// Verify directory creation fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
	})

	// Test case 4: Create directory with zero timeout
	t.Run("CreateDirectoryWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		timeout := 0 * time.Second

		err := manager.CreateDirectory(ctx, containerID, path, timeout)

		// Verify directory creation fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})

	// Test case 5: Create nested directory successfully
	t.Run("CreateNestedDirectorySuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/nested/directory"
		timeout := 10 * time.Second

		err := manager.CreateDirectory(ctx, containerID, path, timeout)

		// Verify nested directory is created
		require.NoError(t, err)
	})
}

func TestDirectoryManager_RemoveDirectory(t *testing.T) {
	// Test case 1: Remove directory successfully
	t.Run("RemoveDirectorySuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		timeout := 10 * time.Second

		err := manager.RemoveDirectory(ctx, containerID, path, timeout)

		// Verify directory is removed
		require.NoError(t, err)
	})

	// Test case 2: Remove directory with empty container ID
	t.Run("RemoveDirectoryWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/testdir"
		timeout := 10 * time.Second

		err := manager.RemoveDirectory(ctx, containerID, path, timeout)

		// Verify directory removal fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Remove directory with empty path
	t.Run("RemoveDirectoryWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		err := manager.RemoveDirectory(ctx, containerID, path, timeout)

		// Verify directory removal fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
	})

	// Test case 4: Remove directory with zero timeout
	t.Run("RemoveDirectoryWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		timeout := 0 * time.Second

		err := manager.RemoveDirectory(ctx, containerID, path, timeout)

		// Verify directory removal fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})

	// Test case 5: Remove non-empty directory
	t.Run("RemoveNonEmptyDirectory", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		timeout := 10 * time.Second

		err := manager.RemoveDirectory(ctx, containerID, path, timeout)

		// Verify directory removal fails if not recursive
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not empty")
	})
}

func TestDirectoryManager_RemoveDirectoryRecursive(t *testing.T) {
	// Test case 1: Remove directory recursively successfully
	t.Run("RemoveDirectoryRecursiveSuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		timeout := 10 * time.Second

		err := manager.RemoveDirectoryRecursive(ctx, containerID, path, timeout)

		// Verify directory is removed recursively
		require.NoError(t, err)
	})

	// Test case 2: Remove directory recursively with empty container ID
	t.Run("RemoveDirectoryRecursiveWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/testdir"
		timeout := 10 * time.Second

		err := manager.RemoveDirectoryRecursive(ctx, containerID, path, timeout)

		// Verify directory removal fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Remove directory recursively with empty path
	t.Run("RemoveDirectoryRecursiveWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		err := manager.RemoveDirectoryRecursive(ctx, containerID, path, timeout)

		// Verify directory removal fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
	})

	// Test case 4: Remove directory recursively with zero timeout
	t.Run("RemoveDirectoryRecursiveWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		timeout := 0 * time.Second

		err := manager.RemoveDirectoryRecursive(ctx, containerID, path, timeout)

		// Verify directory removal fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestDirectoryManager_ListDirectory(t *testing.T) {
	// Test case 1: List directory successfully
	t.Run("ListDirectorySuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 10 * time.Second

		entries, err := manager.ListDirectory(ctx, containerID, path, timeout)

		// Verify directory is listed
		require.NoError(t, err)
		assert.NotEmpty(t, entries)
	})

	// Test case 2: List directory with empty container ID
	t.Run("ListDirectoryWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp"
		timeout := 10 * time.Second

		entries, err := manager.ListDirectory(ctx, containerID, path, timeout)

		// Verify directory listing fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Empty(t, entries)
	})

	// Test case 3: List directory with empty path
	t.Run("ListDirectoryWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		entries, err := manager.ListDirectory(ctx, containerID, path, timeout)

		// Verify directory listing fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.Empty(t, entries)
	})

	// Test case 4: List directory with zero timeout
	t.Run("ListDirectoryWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 0 * time.Second

		entries, err := manager.ListDirectory(ctx, containerID, path, timeout)

		// Verify directory listing fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Empty(t, entries)
	})

	// Test case 5: List non-existent directory
	t.Run("ListNonExistentDirectory", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/nonexistent"
		timeout := 10 * time.Second

		entries, err := manager.ListDirectory(ctx, containerID, path, timeout)

		// Verify directory listing fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not exist")
		assert.Empty(t, entries)
	})
}

func TestDirectoryManager_CopyDirectory(t *testing.T) {
	// Test case 1: Copy directory successfully
	t.Run("CopyDirectorySuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/srcdir"
		dstPath := "/tmp/dstdir"
		timeout := 10 * time.Second

		err := manager.CopyDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory is copied
		require.NoError(t, err)
	})

	// Test case 2: Copy directory with empty container ID
	t.Run("CopyDirectoryWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		srcPath := "/tmp/srcdir"
		dstPath := "/tmp/dstdir"
		timeout := 10 * time.Second

		err := manager.CopyDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory copy fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Copy directory with empty source path
	t.Run("CopyDirectoryWithEmptySourcePath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := ""
		dstPath := "/tmp/dstdir"
		timeout := 10 * time.Second

		err := manager.CopyDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory copy fails
		require.Error(t, err)
		assert.Equal(t, "source path cannot be empty", err.Error())
	})

	// Test case 4: Copy directory with empty destination path
	t.Run("CopyDirectoryWithEmptyDestinationPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/srcdir"
		dstPath := ""
		timeout := 10 * time.Second

		err := manager.CopyDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory copy fails
		require.Error(t, err)
		assert.Equal(t, "destination path cannot be empty", err.Error())
	})

	// Test case 5: Copy directory with zero timeout
	t.Run("CopyDirectoryWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/srcdir"
		dstPath := "/tmp/dstdir"
		timeout := 0 * time.Second

		err := manager.CopyDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory copy fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestDirectoryManager_MoveDirectory(t *testing.T) {
	// Test case 1: Move directory successfully
	t.Run("MoveDirectorySuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/srcdir"
		dstPath := "/tmp/dstdir"
		timeout := 10 * time.Second

		err := manager.MoveDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory is moved
		require.NoError(t, err)
	})

	// Test case 2: Move directory with empty container ID
	t.Run("MoveDirectoryWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		srcPath := "/tmp/srcdir"
		dstPath := "/tmp/dstdir"
		timeout := 10 * time.Second

		err := manager.MoveDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory move fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Move directory with empty source path
	t.Run("MoveDirectoryWithEmptySourcePath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := ""
		dstPath := "/tmp/dstdir"
		timeout := 10 * time.Second

		err := manager.MoveDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory move fails
		require.Error(t, err)
		assert.Equal(t, "source path cannot be empty", err.Error())
	})

	// Test case 4: Move directory with empty destination path
	t.Run("MoveDirectoryWithEmptyDestinationPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/srcdir"
		dstPath := ""
		timeout := 10 * time.Second

		err := manager.MoveDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory move fails
		require.Error(t, err)
		assert.Equal(t, "destination path cannot be empty", err.Error())
	})

	// Test case 5: Move directory with zero timeout
	t.Run("MoveDirectoryWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		srcPath := "/tmp/srcdir"
		dstPath := "/tmp/dstdir"
		timeout := 0 * time.Second

		err := manager.MoveDirectory(ctx, containerID, srcPath, dstPath, timeout)

		// Verify directory move fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestDirectoryManager_DirectoryExists(t *testing.T) {
	// Test case 1: Check if directory exists successfully
	t.Run("DirectoryExistsSuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 10 * time.Second

		exists, err := manager.DirectoryExists(ctx, containerID, path, timeout)

		// Verify directory existence is checked
		require.NoError(t, err)
		assert.True(t, exists)
	})

	// Test case 2: Check if directory exists with empty container ID
	t.Run("DirectoryExistsWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp"
		timeout := 10 * time.Second

		exists, err := manager.DirectoryExists(ctx, containerID, path, timeout)

		// Verify directory existence check fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.False(t, exists)
	})

	// Test case 3: Check if directory exists with empty path
	t.Run("DirectoryExistsWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		exists, err := manager.DirectoryExists(ctx, containerID, path, timeout)

		// Verify directory existence check fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.False(t, exists)
	})

	// Test case 4: Check if directory exists with zero timeout
	t.Run("DirectoryExistsWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 0 * time.Second

		exists, err := manager.DirectoryExists(ctx, containerID, path, timeout)

		// Verify directory existence check fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.False(t, exists)
	})

	// Test case 5: Check if non-existent directory exists
	t.Run("CheckIfNonExistentDirectoryExists", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/nonexistent"
		timeout := 10 * time.Second

		exists, err := manager.DirectoryExists(ctx, containerID, path, timeout)

		// Verify directory does not exist
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

func TestDirectoryManager_GetDirectorySize(t *testing.T) {
	// Test case 1: Get directory size successfully
	t.Run("GetDirectorySizeSuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 10 * time.Second

		size, err := manager.GetDirectorySize(ctx, containerID, path, timeout)

		// Verify directory size is retrieved
		require.NoError(t, err)
		assert.GreaterOrEqual(t, size, int64(0))
	})

	// Test case 2: Get directory size with empty container ID
	t.Run("GetDirectorySizeWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp"
		timeout := 10 * time.Second

		size, err := manager.GetDirectorySize(ctx, containerID, path, timeout)

		// Verify directory size retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, int64(-1), size)
	})

	// Test case 3: Get directory size with empty path
	t.Run("GetDirectorySizeWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		size, err := manager.GetDirectorySize(ctx, containerID, path, timeout)

		// Verify directory size retrieval fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.Equal(t, int64(-1), size)
	})

	// Test case 4: Get directory size with zero timeout
	t.Run("GetDirectorySizeWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 0 * time.Second

		size, err := manager.GetDirectorySize(ctx, containerID, path, timeout)

		// Verify directory size retrieval fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, int64(-1), size)
	})

	// Test case 5: Get size of non-existent directory
	t.Run("GetSizeOfNonExistentDirectory", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/nonexistent"
		timeout := 10 * time.Second

		size, err := manager.GetDirectorySize(ctx, containerID, path, timeout)

		// Verify directory size retrieval fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not exist")
		assert.Equal(t, int64(-1), size)
	})
}

func TestDirectoryManager_GetDirectoryPermissions(t *testing.T) {
	// Test case 1: Get directory permissions successfully
	t.Run("GetDirectoryPermissionsSuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 10 * time.Second

		permissions, err := manager.GetDirectoryPermissions(ctx, containerID, path, timeout)

		// Verify directory permissions are retrieved
		require.NoError(t, err)
		assert.NotEqual(t, "", permissions)
	})

	// Test case 2: Get directory permissions with empty container ID
	t.Run("GetDirectoryPermissionsWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp"
		timeout := 10 * time.Second

		permissions, err := manager.GetDirectoryPermissions(ctx, containerID, path, timeout)

		// Verify directory permissions retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, "", permissions)
	})

	// Test case 3: Get directory permissions with empty path
	t.Run("GetDirectoryPermissionsWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		permissions, err := manager.GetDirectoryPermissions(ctx, containerID, path, timeout)

		// Verify directory permissions retrieval fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.Equal(t, "", permissions)
	})

	// Test case 4: Get directory permissions with zero timeout
	t.Run("GetDirectoryPermissionsWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 0 * time.Second

		permissions, err := manager.GetDirectoryPermissions(ctx, containerID, path, timeout)

		// Verify directory permissions retrieval fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, "", permissions)
	})
}

func TestDirectoryManager_SetDirectoryPermissions(t *testing.T) {
	// Test case 1: Set directory permissions successfully
	t.Run("SetDirectoryPermissionsSuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		permissions := "755"
		timeout := 10 * time.Second

		err := manager.SetDirectoryPermissions(ctx, containerID, path, permissions, timeout)

		// Verify directory permissions are set
		require.NoError(t, err)
	})

	// Test case 2: Set directory permissions with empty container ID
	t.Run("SetDirectoryPermissionsWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp/testdir"
		permissions := "755"
		timeout := 10 * time.Second

		err := manager.SetDirectoryPermissions(ctx, containerID, path, permissions, timeout)

		// Verify directory permissions setting fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})

	// Test case 3: Set directory permissions with empty path
	t.Run("SetDirectoryPermissionsWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		permissions := "755"
		timeout := 10 * time.Second

		err := manager.SetDirectoryPermissions(ctx, containerID, path, permissions, timeout)

		// Verify directory permissions setting fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
	})

	// Test case 4: Set directory permissions with empty permissions
	t.Run("SetDirectoryPermissionsWithEmptyPermissions", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		permissions := ""
		timeout := 10 * time.Second

		err := manager.SetDirectoryPermissions(ctx, containerID, path, permissions, timeout)

		// Verify directory permissions setting fails
		require.Error(t, err)
		assert.Equal(t, "permissions cannot be empty", err.Error())
	})

	// Test case 5: Set directory permissions with zero timeout
	t.Run("SetDirectoryPermissionsWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp/testdir"
		permissions := "755"
		timeout := 0 * time.Second

		err := manager.SetDirectoryPermissions(ctx, containerID, path, permissions, timeout)

		// Verify directory permissions setting fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
	})
}

func TestDirectoryManager_GetDirectoryModificationTime(t *testing.T) {
	// Test case 1: Get directory modification time successfully
	t.Run("GetDirectoryModificationTimeSuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 10 * time.Second

		modTime, err := manager.GetDirectoryModificationTime(ctx, containerID, path, timeout)

		// Verify directory modification time is retrieved
		require.NoError(t, err)
		assert.False(t, modTime.IsZero())
	})

	// Test case 2: Get directory modification time with empty container ID
	t.Run("GetDirectoryModificationTimeWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp"
		timeout := 10 * time.Second

		modTime, err := manager.GetDirectoryModificationTime(ctx, containerID, path, timeout)

		// Verify directory modification time retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.True(t, modTime.IsZero())
	})

	// Test case 3: Get directory modification time with empty path
	t.Run("GetDirectoryModificationTimeWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		modTime, err := manager.GetDirectoryModificationTime(ctx, containerID, path, timeout)

		// Verify directory modification time retrieval fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.True(t, modTime.IsZero())
	})

	// Test case 4: Get directory modification time with zero timeout
	t.Run("GetDirectoryModificationTimeWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 0 * time.Second

		modTime, err := manager.GetDirectoryModificationTime(ctx, containerID, path, timeout)

		// Verify directory modification time retrieval fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.True(t, modTime.IsZero())
	})
}

func TestDirectoryManager_GetDirectoryFileCount(t *testing.T) {
	// Test case 1: Get directory file count successfully
	t.Run("GetDirectoryFileCountSuccessfully", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 10 * time.Second

		count, err := manager.GetDirectoryFileCount(ctx, containerID, path, timeout)

		// Verify directory file count is retrieved
		require.NoError(t, err)
		assert.GreaterOrEqual(t, count, 0)
	})

	// Test case 2: Get directory file count with empty container ID
	t.Run("GetDirectoryFileCountWithEmptyContainerID", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := ""
		path := "/tmp"
		timeout := 10 * time.Second

		count, err := manager.GetDirectoryFileCount(ctx, containerID, path, timeout)

		// Verify directory file count retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Equal(t, -1, count)
	})

	// Test case 3: Get directory file count with empty path
	t.Run("GetDirectoryFileCountWithEmptyPath", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := ""
		timeout := 10 * time.Second

		count, err := manager.GetDirectoryFileCount(ctx, containerID, path, timeout)

		// Verify directory file count retrieval fails
		require.Error(t, err)
		assert.Equal(t, "path cannot be empty", err.Error())
		assert.Equal(t, -1, count)
	})

	// Test case 4: Get directory file count with zero timeout
	t.Run("GetDirectoryFileCountWithZeroTimeout", func(t *testing.T) {
		manager := NewDirectoryManager()

		ctx := context.Background()
		containerID := "test-container-id"
		path := "/tmp"
		timeout := 0 * time.Second

		count, err := manager.GetDirectoryFileCount(ctx, containerID, path, timeout)

		// Verify directory file count retrieval fails
		require.Error(t, err)
		assert.Equal(t, "timeout duration must be positive", err.Error())
		assert.Equal(t, -1, count)
	})
}