package files

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPermissionManager(t *testing.T) {
	// Test case 1: Create new permission manager
	t.Run("NewPermissionManager", func(t *testing.T) {
		manager := NewPermissionManager()

		// Verify manager is created
		require.NotNil(t, manager)
		assert.NotNil(t, logger)
	})
}

func TestPermissionManager_ParsePermissions(t *testing.T) {
	// Test case 1: Parse permissions successfully
	t.Run("ParsePermissionsSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		permissions := "644"

		mode, err := manager.ParsePermissions(permissions)

		// Verify permissions are parsed
		require.NoError(t, err)
		assert.Equal(t, uint32(0644), mode)
	})

	// Test case 2: Parse permissions with empty permissions
	t.Run("ParsePermissionsWithEmptyPermissions", func(t *testing.T) {
		manager := NewPermissionManager()

		permissions := ""

		mode, err := manager.ParsePermissions(permissions)

		// Verify permissions parsing fails
		require.Error(t, err)
		assert.Equal(t, "permissions cannot be empty", err.Error())
		assert.Equal(t, uint32(0), mode)
	})

	// Test case 3: Parse permissions with invalid permissions
	t.Run("ParsePermissionsWithInvalidPermissions", func(t *testing.T) {
		manager := NewPermissionManager()

		permissions := "invalid"

		mode, err := manager.ParsePermissions(permissions)

		// Verify permissions parsing fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid permission format")
		assert.Equal(t, uint32(0), mode)
	})

	// Test case 4: Parse permissions with permissions that are too short
	t.Run("ParsePermissionsWithPermissionsTooShort", func(t *testing.T) {
		manager := NewPermissionManager()

		permissions := "64" // Only 2 digits

		mode, err := manager.ParsePermissions(permissions)

		// Verify permissions parsing fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid permission format")
		assert.Equal(t, uint32(0), mode)
	})

	// Test case 5: Parse permissions with permissions that are too long
	t.Run("ParsePermissionsWithPermissionsTooLong", func(t *testing.T) {
		manager := NewPermissionManager()

		permissions := "6444" // 4 digits

		mode, err := manager.ParsePermissions(permissions)

		// Verify permissions parsing fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid permission format")
		assert.Equal(t, uint32(0), mode)
	})
}

func TestPermissionManager_FormatPermissions(t *testing.T) {
	// Test case 1: Format permissions successfully
	t.Run("FormatPermissionsSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644)

		permissions, err := manager.FormatPermissions(mode)

		// Verify permissions are formatted
		require.NoError(t, err)
		assert.Equal(t, "644", permissions)
	})

	// Test case 2: Format permissions with invalid mode
	t.Run("FormatPermissionsWithInvalidMode", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(07777) // Invalid mode (setuid, setgid, sticky bits)

		permissions, err := manager.FormatPermissions(mode)

		// Verify permissions formatting fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid permission mode")
		assert.Empty(t, permissions)
	})
}

func TestPermissionManager_CheckReadPermission(t *testing.T) {
	// Test case 1: Check read permission successfully
	t.Run("CheckReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644)
		userID := "test-user"
		groupID := "test-group"

		hasPermission, err := manager.CheckReadPermission(mode, userID, groupID)

		// Verify read permission is checked
		require.NoError(t, err)
		assert.True(t, hasPermission)
	})

	// Test case 2: Check read permission with no read permission
	t.Run("CheckReadPermissionWithNoReadPermission", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000) // No permissions
		userID := "test-user"
		groupID := "test-group"

		hasPermission, err := manager.CheckReadPermission(mode, userID, groupID)

		// Verify read permission is not granted
		require.NoError(t, err)
		assert.False(t, hasPermission)
	})

	// Test case 3: Check read permission with empty user ID
	t.Run("CheckReadPermissionWithEmptyUserID", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644)
		userID := ""
		groupID := "test-group"

		hasPermission, err := manager.CheckReadPermission(mode, userID, groupID)

		// Verify read permission check fails
		require.Error(t, err)
		assert.Equal(t, "user ID cannot be empty", err.Error())
		assert.False(t, hasPermission)
	})

	// Test case 4: Check read permission with empty group ID
	t.Run("CheckReadPermissionWithEmptyGroupID", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644)
		userID := "test-user"
		groupID := ""

		hasPermission, err := manager.CheckReadPermission(mode, userID, groupID)

		// Verify read permission check fails
		require.Error(t, err)
		assert.Equal(t, "group ID cannot be empty", err.Error())
		assert.False(t, hasPermission)
	})
}

func TestPermissionManager_CheckWritePermission(t *testing.T) {
	// Test case 1: Check write permission successfully
	t.Run("CheckWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644)
		userID := "test-user"
		groupID := "test-group"

		hasPermission, err := manager.CheckWritePermission(mode, userID, groupID)

		// Verify write permission is checked
		require.NoError(t, err)
		assert.True(t, hasPermission)
	})

	// Test case 2: Check write permission with no write permission
	t.Run("CheckWritePermissionWithNoWritePermission", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0444) // Read-only
		userID := "test-user"
		groupID := "test-group"

		hasPermission, err := manager.CheckWritePermission(mode, userID, groupID)

		// Verify write permission is not granted
		require.NoError(t, err)
		assert.False(t, hasPermission)
	})

	// Test case 3: Check write permission with empty user ID
	t.Run("CheckWritePermissionWithEmptyUserID", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644)
		userID := ""
		groupID := "test-group"

		hasPermission, err := manager.CheckWritePermission(mode, userID, groupID)

		// Verify write permission check fails
		require.Error(t, err)
		assert.Equal(t, "user ID cannot be empty", err.Error())
		assert.False(t, hasPermission)
	})

	// Test case 4: Check write permission with empty group ID
	t.Run("CheckWritePermissionWithEmptyGroupID", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644)
		userID := "test-user"
		groupID := ""

		hasPermission, err := manager.CheckWritePermission(mode, userID, groupID)

		// Verify write permission check fails
		require.Error(t, err)
		assert.Equal(t, "group ID cannot be empty", err.Error())
		assert.False(t, hasPermission)
	})
}

func TestPermissionManager_CheckExecutePermission(t *testing.T) {
	// Test case 1: Check execute permission successfully
	t.Run("CheckExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0755)
		userID := "test-user"
		groupID := "test-group"

		hasPermission, err := manager.CheckExecutePermission(mode, userID, groupID)

		// Verify execute permission is checked
		require.NoError(t, err)
		assert.True(t, hasPermission)
	})

	// Test case 2: Check execute permission with no execute permission
	t.Run("CheckExecutePermissionWithNoExecutePermission", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644) // No execute permission
		userID := "test-user"
		groupID := "test-group"

		hasPermission, err := manager.CheckExecutePermission(mode, userID, groupID)

		// Verify execute permission is not granted
		require.NoError(t, err)
		assert.False(t, hasPermission)
	})

	// Test case 3: Check execute permission with empty user ID
	t.Run("CheckExecutePermissionWithEmptyUserID", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0755)
		userID := ""
		groupID := "test-group"

		hasPermission, err := manager.CheckExecutePermission(mode, userID, groupID)

		// Verify execute permission check fails
		require.Error(t, err)
		assert.Equal(t, "user ID cannot be empty", err.Error())
		assert.False(t, hasPermission)
	})

	// Test case 4: Check execute permission with empty group ID
	t.Run("CheckExecutePermissionWithEmptyGroupID", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0755)
		userID := "test-user"
		groupID := ""

		hasPermission, err := manager.CheckExecutePermission(mode, userID, groupID)

		// Verify execute permission check fails
		require.Error(t, err)
		assert.Equal(t, "group ID cannot be empty", err.Error())
		assert.False(t, hasPermission)
	})
}

func TestPermissionManager_SetReadPermission(t *testing.T) {
	// Test case 1: Set read permission successfully
	t.Run("SetReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetReadPermission(mode, enable)

		// Verify read permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0444), newMode)
	})

	// Test case 2: Disable read permission successfully
	t.Run("DisableReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0444)
		enable := false

		newMode, err := manager.SetReadPermission(mode, enable)

		// Verify read permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetWritePermission(t *testing.T) {
	// Test case 1: Set write permission successfully
	t.Run("SetWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetWritePermission(mode, enable)

		// Verify write permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0200), newMode)
	})

	// Test case 2: Disable write permission successfully
	t.Run("DisableWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0200)
		enable := false

		newMode, err := manager.SetWritePermission(mode, enable)

		// Verify write permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetExecutePermission(t *testing.T) {
	// Test case 1: Set execute permission successfully
	t.Run("SetExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetExecutePermission(mode, enable)

		// Verify execute permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0111), newMode)
	})

	// Test case 2: Disable execute permission successfully
	t.Run("DisableExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0111)
		enable := false

		newMode, err := manager.SetExecutePermission(mode, enable)

		// Verify execute permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetUserReadPermission(t *testing.T) {
	// Test case 1: Set user read permission successfully
	t.Run("SetUserReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetUserReadPermission(mode, enable)

		// Verify user read permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0400), newMode)
	})

	// Test case 2: Disable user read permission successfully
	t.Run("DisableUserReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0400)
		enable := false

		newMode, err := manager.SetUserReadPermission(mode, enable)

		// Verify user read permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetUserWritePermission(t *testing.T) {
	// Test case 1: Set user write permission successfully
	t.Run("SetUserWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetUserWritePermission(mode, enable)

		// Verify user write permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0200), newMode)
	})

	// Test case 2: Disable user write permission successfully
	t.Run("DisableUserWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0200)
		enable := false

		newMode, err := manager.SetUserWritePermission(mode, enable)

		// Verify user write permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetUserExecutePermission(t *testing.T) {
	// Test case 1: Set user execute permission successfully
	t.Run("SetUserExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetUserExecutePermission(mode, enable)

		// Verify user execute permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0100), newMode)
	})

	// Test case 2: Disable user execute permission successfully
	t.Run("DisableUserExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0100)
		enable := false

		newMode, err := manager.SetUserExecutePermission(mode, enable)

		// Verify user execute permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetGroupReadPermission(t *testing.T) {
	// Test case 1: Set group read permission successfully
	t.Run("SetGroupReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetGroupReadPermission(mode, enable)

		// Verify group read permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0040), newMode)
	})

	// Test case 2: Disable group read permission successfully
	t.Run("DisableGroupReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0040)
		enable := false

		newMode, err := manager.SetGroupReadPermission(mode, enable)

		// Verify group read permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetGroupWritePermission(t *testing.T) {
	// Test case 1: Set group write permission successfully
	t.Run("SetGroupWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetGroupWritePermission(mode, enable)

		// Verify group write permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0020), newMode)
	})

	// Test case 2: Disable group write permission successfully
	t.Run("DisableGroupWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0020)
		enable := false

		newMode, err := manager.SetGroupWritePermission(mode, enable)

		// Verify group write permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetGroupExecutePermission(t *testing.T) {
	// Test case 1: Set group execute permission successfully
	t.Run("SetGroupExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetGroupExecutePermission(mode, enable)

		// Verify group execute permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0010), newMode)
	})

	// Test case 2: Disable group execute permission successfully
	t.Run("DisableGroupExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0010)
		enable := false

		newMode, err := manager.SetGroupExecutePermission(mode, enable)

		// Verify group execute permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetOtherReadPermission(t *testing.T) {
	// Test case 1: Set other read permission successfully
	t.Run("SetOtherReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetOtherReadPermission(mode, enable)

		// Verify other read permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0004), newMode)
	})

	// Test case 2: Disable other read permission successfully
	t.Run("DisableOtherReadPermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0004)
		enable := false

		newMode, err := manager.SetOtherReadPermission(mode, enable)

		// Verify other read permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetOtherWritePermission(t *testing.T) {
	// Test case 1: Set other write permission successfully
	t.Run("SetOtherWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetOtherWritePermission(mode, enable)

		// Verify other write permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0002), newMode)
	})

	// Test case 2: Disable other write permission successfully
	t.Run("DisableOtherWritePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0002)
		enable := false

		newMode, err := manager.SetOtherWritePermission(mode, enable)

		// Verify other write permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_SetOtherExecutePermission(t *testing.T) {
	// Test case 1: Set other execute permission successfully
	t.Run("SetOtherExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)
		enable := true

		newMode, err := manager.SetOtherExecutePermission(mode, enable)

		// Verify other execute permission is set
		require.NoError(t, err)
		assert.Equal(t, uint32(0001), newMode)
	})

	// Test case 2: Disable other execute permission successfully
	t.Run("DisableOtherExecutePermissionSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0001)
		enable := false

		newMode, err := manager.SetOtherExecutePermission(mode, enable)

		// Verify other execute permission is disabled
		require.NoError(t, err)
		assert.Equal(t, uint32(0000), newMode)
	})
}

func TestPermissionManager_GetPermissionString(t *testing.T) {
	// Test case 1: Get permission string successfully
	t.Run("GetPermissionStringSuccessfully", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0755)

		permissionString, err := manager.GetPermissionString(mode)

		// Verify permission string is retrieved
		require.NoError(t, err)
		assert.Equal(t, "rwxr-xr-x", permissionString)
	})

	// Test case 2: Get permission string with no permissions
	t.Run("GetPermissionStringWithNoPermissions", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0000)

		permissionString, err := manager.GetPermissionString(mode)

		// Verify permission string is retrieved
		require.NoError(t, err)
		assert.Equal(t, "---------", permissionString)
	})

	// Test case 3: Get permission string with all permissions
	t.Run("GetPermissionStringWithAllPermissions", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0777)

		permissionString, err := manager.GetPermissionString(mode)

		// Verify permission string is retrieved
		require.NoError(t, err)
		assert.Equal(t, "rwxrwxrwx", permissionString)
	})

	// Test case 4: Get permission string with mixed permissions
	t.Run("GetPermissionStringWithMixedPermissions", func(t *testing.T) {
		manager := NewPermissionManager()

		mode := uint32(0644)

		permissionString, err := manager.GetPermissionString(mode)

		// Verify permission string is retrieved
		require.NoError(t, err)
		assert.Equal(t, "rw-r--r--", permissionString)
	})
}