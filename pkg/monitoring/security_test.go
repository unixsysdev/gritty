package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSecurityMonitor(t *testing.T) {
	// Test case 1: Create new security monitor
	t.Run("NewSecurityMonitor", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		// Verify monitor is created
		require.NotNil(t, monitor)
		assert.NotNil(t, logger)
	})
}

func TestSecurityMonitor_MonitorContainer(t *testing.T) {
	// Test case 1: Monitor container successfully
	t.Run("MonitorContainerSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		containerID := "test-container-id"

		err := monitor.MonitorContainer(containerID)

		// Verify container is monitored
		require.NoError(t, err)
	})

	// Test case 2: Monitor container with empty container ID
	t.Run("MonitorContainerWithEmptyContainerID", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		containerID := ""

		err := monitor.MonitorContainer(containerID)

		// Verify container monitoring fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})
}

func TestSecurityMonitor_StopMonitoringContainer(t *testing.T) {
	// Test case 1: Stop monitoring container successfully
	t.Run("StopMonitoringContainerSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		containerID := "test-container-id"

		err := monitor.StopMonitoringContainer(containerID)

		// Verify container monitoring is stopped
		require.NoError(t, err)
	})

	// Test case 2: Stop monitoring container with empty container ID
	t.Run("StopMonitoringContainerWithEmptyContainerID", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		containerID := ""

		err := monitor.StopMonitoringContainer(containerID)

		// Verify container monitoring stop fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
	})
}

func TestSecurityMonitor_GetSecurityEvents(t *testing.T) {
	// Test case 1: Get security events successfully
	t.Run("GetSecurityEventsSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		containerID := "test-container-id"

		events, err := monitor.GetSecurityEvents(containerID)

		// Verify security events are retrieved
		require.NoError(t, err)
		require.NotNil(t, events)
	})

	// Test case 2: Get security events with empty container ID
	t.Run("GetSecurityEventsWithEmptyContainerID", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		containerID := ""

		events, err := monitor.GetSecurityEvents(containerID)

		// Verify security events retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Nil(t, events)
	})
}

func TestSecurityMonitor_GetSecurityAlerts(t *testing.T) {
	// Test case 1: Get security alerts successfully
	t.Run("GetSecurityAlertsSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		containerID := "test-container-id"

		alerts, err := monitor.GetSecurityAlerts(containerID)

		// Verify security alerts are retrieved
		require.NoError(t, err)
		require.NotNil(t, alerts)
	})

	// Test case 2: Get security alerts with empty container ID
	t.Run("GetSecurityAlertsWithEmptyContainerID", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		containerID := ""

		alerts, err := monitor.GetSecurityAlerts(containerID)

		// Verify security alerts retrieval fails
		require.Error(t, err)
		assert.Equal(t, "container ID cannot be empty", err.Error())
		assert.Nil(t, alerts)
	})
}

func TestSecurityMonitor_AddSecurityRule(t *testing.T) {
	// Test case 1: Add security rule successfully
	t.Run("AddSecurityRuleSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.AddSecurityRule(rule)

		// Verify security rule is added
		require.NoError(t, err)
	})

	// Test case 2: Add security rule with empty name
	t.Run("AddSecurityRuleWithEmptyName", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.AddSecurityRule(rule)

		// Verify security rule addition fails
		require.Error(t, err)
		assert.Equal(t, "security rule name cannot be empty", err.Error())
	})

	// Test case 3: Add security rule with empty type
	t.Run("AddSecurityRuleWithEmptyType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.AddSecurityRule(rule)

		// Verify security rule addition fails
		require.Error(t, err)
		assert.Equal(t, "security rule type cannot be empty", err.Error())
	})

	// Test case 4: Add security rule with empty pattern
	t.Run("AddSecurityRuleWithEmptyPattern", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.AddSecurityRule(rule)

		// Verify security rule addition fails
		require.Error(t, err)
		assert.Equal(t, "security rule pattern cannot be empty", err.Error())
	})

	// Test case 5: Add security rule with empty action
	t.Run("AddSecurityRuleWithEmptyAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "",
			Enabled:     true,
		}

		err := monitor.AddSecurityRule(rule)

		// Verify security rule addition fails
		require.Error(t, err)
		assert.Equal(t, "security rule action cannot be empty", err.Error())
	})

	// Test case 6: Add security rule with invalid type
	t.Run("AddSecurityRuleWithInvalidType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "invalid",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.AddSecurityRule(rule)

		// Verify security rule addition fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security rule type")
	})

	// Test case 7: Add security rule with invalid action
	t.Run("AddSecurityRuleWithInvalidAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "invalid",
			Enabled:     true,
		}

		err := monitor.AddSecurityRule(rule)

		// Verify security rule addition fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security rule action")
	})
}

func TestSecurityMonitor_RemoveSecurityRule(t *testing.T) {
	// Test case 1: Remove security rule successfully
	t.Run("RemoveSecurityRuleSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		ruleName := "test-rule"

		err := monitor.RemoveSecurityRule(ruleName)

		// Verify security rule is removed
		require.NoError(t, err)
	})

	// Test case 2: Remove security rule with empty rule name
	t.Run("RemoveSecurityRuleWithEmptyRuleName", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		ruleName := ""

		err := monitor.RemoveSecurityRule(ruleName)

		// Verify security rule removal fails
		require.Error(t, err)
		assert.Equal(t, "security rule name cannot be empty", err.Error())
	})
}

func TestSecurityMonitor_GetSecurityRules(t *testing.T) {
	// Test case 1: Get security rules successfully
	t.Run("GetSecurityRulesSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rules, err := monitor.GetSecurityRules()

		// Verify security rules are retrieved
		require.NoError(t, err)
		require.NotNil(t, rules)
	})
}

func TestSecurityMonitor_UpdateSecurityRule(t *testing.T) {
	// Test case 1: Update security rule successfully
	t.Run("UpdateSecurityRuleSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Updated test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.UpdateSecurityRule(rule)

		// Verify security rule is updated
		require.NoError(t, err)
	})

	// Test case 2: Update security rule with empty name
	t.Run("UpdateSecurityRuleWithEmptyName", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "",
			Description: "Updated test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.UpdateSecurityRule(rule)

		// Verify security rule update fails
		require.Error(t, err)
		assert.Equal(t, "security rule name cannot be empty", err.Error())
	})

	// Test case 3: Update security rule with empty type
	t.Run("UpdateSecurityRuleWithEmptyType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Updated test security rule",
			Type:        "",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.UpdateSecurityRule(rule)

		// Verify security rule update fails
		require.Error(t, err)
		assert.Equal(t, "security rule type cannot be empty", err.Error())
	})

	// Test case 4: Update security rule with empty pattern
	t.Run("UpdateSecurityRuleWithEmptyPattern", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Updated test security rule",
			Type:        "file-access",
			Pattern:     "",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.UpdateSecurityRule(rule)

		// Verify security rule update fails
		require.Error(t, err)
		assert.Equal(t, "security rule pattern cannot be empty", err.Error())
	})

	// Test case 5: Update security rule with empty action
	t.Run("UpdateSecurityRuleWithEmptyAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Updated test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "",
			Enabled:     true,
		}

		err := monitor.UpdateSecurityRule(rule)

		// Verify security rule update fails
		require.Error(t, err)
		assert.Equal(t, "security rule action cannot be empty", err.Error())
	})

	// Test case 6: Update security rule with invalid type
	t.Run("UpdateSecurityRuleWithInvalidType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Updated test security rule",
			Type:        "invalid",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.UpdateSecurityRule(rule)

		// Verify security rule update fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security rule type")
	})

	// Test case 7: Update security rule with invalid action
	t.Run("UpdateSecurityRuleWithInvalidAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Updated test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "invalid",
			Enabled:     true,
		}

		err := monitor.UpdateSecurityRule(rule)

		// Verify security rule update fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security rule action")
	})
}

func TestSecurityMonitor_EnableSecurityRule(t *testing.T) {
	// Test case 1: Enable security rule successfully
	t.Run("EnableSecurityRuleSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		ruleName := "test-rule"

		err := monitor.EnableSecurityRule(ruleName)

		// Verify security rule is enabled
		require.NoError(t, err)
	})

	// Test case 2: Enable security rule with empty rule name
	t.Run("EnableSecurityRuleWithEmptyRuleName", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		ruleName := ""

		err := monitor.EnableSecurityRule(ruleName)

		// Verify security rule enable fails
		require.Error(t, err)
		assert.Equal(t, "security rule name cannot be empty", err.Error())
	})
}

func TestSecurityMonitor_DisableSecurityRule(t *testing.T) {
	// Test case 1: Disable security rule successfully
	t.Run("DisableSecurityRuleSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		ruleName := "test-rule"

		err := monitor.DisableSecurityRule(ruleName)

		// Verify security rule is disabled
		require.NoError(t, err)
	})

	// Test case 2: Disable security rule with empty rule name
	t.Run("DisableSecurityRuleWithEmptyRuleName", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		ruleName := ""

		err := monitor.DisableSecurityRule(ruleName)

		// Verify security rule disable fails
		require.Error(t, err)
		assert.Equal(t, "security rule name cannot be empty", err.Error())
	})
}

func TestSecurityMonitor_HandleSecurityEvent(t *testing.T) {
	// Test case 1: Handle security event successfully
	t.Run("HandleSecurityEventSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.HandleSecurityEvent(event)

		// Verify security event is handled
		require.NoError(t, err)
	})

	// Test case 2: Handle security event with empty container ID
	t.Run("HandleSecurityEventWithEmptyContainerID", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.HandleSecurityEvent(event)

		// Verify security event handling fails
		require.Error(t, err)
		assert.Equal(t, "security event container ID cannot be empty", err.Error())
	})

	// Test case 3: Handle security event with empty type
	t.Run("HandleSecurityEventWithEmptyType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.HandleSecurityEvent(event)

		// Verify security event handling fails
		require.Error(t, err)
		assert.Equal(t, "security event type cannot be empty", err.Error())
	})

	// Test case 4: Handle security event with empty message
	t.Run("HandleSecurityEventWithEmptyMessage", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.HandleSecurityEvent(event)

		// Verify security event handling fails
		require.Error(t, err)
		assert.Equal(t, "security event message cannot be empty", err.Error())
	})

	// Test case 5: Handle security event with empty timestamp
	t.Run("HandleSecurityEventWithEmptyTimestamp", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "",
			Severity:    "high",
		}

		err := monitor.HandleSecurityEvent(event)

		// Verify security event handling fails
		require.Error(t, err)
		assert.Equal(t, "security event timestamp cannot be empty", err.Error())
	})

	// Test case 6: Handle security event with empty severity
	t.Run("HandleSecurityEventWithEmptySeverity", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "",
		}

		err := monitor.HandleSecurityEvent(event)

		// Verify security event handling fails
		require.Error(t, err)
		assert.Equal(t, "security event severity cannot be empty", err.Error())
	})

	// Test case 7: Handle security event with invalid type
	t.Run("HandleSecurityEventWithInvalidType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "invalid",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.HandleSecurityEvent(event)

		// Verify security event handling fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security event type")
	})

	// Test case 8: Handle security event with invalid severity
	t.Run("HandleSecurityEventWithInvalidSeverity", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "invalid",
		}

		err := monitor.HandleSecurityEvent(event)

		// Verify security event handling fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security event severity")
	})
}

func TestSecurityMonitor_CreateSecurityAlert(t *testing.T) {
	// Test case 1: Create security alert successfully
	t.Run("CreateSecurityAlertSuccessfully", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert is created
		require.NoError(t, err)
	})

	// Test case 2: Create security alert with empty container ID
	t.Run("CreateSecurityAlertWithEmptyContainerID", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert creation fails
		require.Error(t, err)
		assert.Equal(t, "security alert container ID cannot be empty", err.Error())
	})

	// Test case 3: Create security alert with empty rule name
	t.Run("CreateSecurityAlertWithEmptyRuleName", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert creation fails
		require.Error(t, err)
		assert.Equal(t, "security alert rule name cannot be empty", err.Error())
	})

	// Test case 4: Create security alert with empty message
	t.Run("CreateSecurityAlertWithEmptyMessage", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert creation fails
		require.Error(t, err)
		assert.Equal(t, "security alert message cannot be empty", err.Error())
	})

	// Test case 5: Create security alert with empty timestamp
	t.Run("CreateSecurityAlertWithEmptyTimestamp", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert creation fails
		require.Error(t, err)
		assert.Equal(t, "security alert timestamp cannot be empty", err.Error())
	})

	// Test case 6: Create security alert with empty severity
	t.Run("CreateSecurityAlertWithEmptySeverity", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "",
			Action:      "alert",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert creation fails
		require.Error(t, err)
		assert.Equal(t, "security alert severity cannot be empty", err.Error())
	})

	// Test case 7: Create security alert with empty action
	t.Run("CreateSecurityAlertWithEmptyAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert creation fails
		require.Error(t, err)
		assert.Equal(t, "security alert action cannot be empty", err.Error())
	})

	// Test case 8: Create security alert with invalid severity
	t.Run("CreateSecurityAlertWithInvalidSeverity", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "invalid",
			Action:      "alert",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert creation fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security alert severity")
	})

	// Test case 9: Create security alert with invalid action
	t.Run("CreateSecurityAlertWithInvalidAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "invalid",
		}

		err := monitor.CreateSecurityAlert(alert)

		// Verify security alert creation fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security alert action")
	})
}

func TestSecurityMonitor_ValidateSecurityRule(t *testing.T) {
	// Test case 1: Validate valid security rule
	t.Run("ValidateValidSecurityRule", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.ValidateSecurityRule(rule)

		// Validate security rule is valid
		require.NoError(t, err)
	})

	// Test case 2: Validate security rule with empty name
	t.Run("ValidateSecurityRuleWithEmptyName", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.ValidateSecurityRule(rule)

		// Validate security rule validation fails
		require.Error(t, err)
		assert.Equal(t, "security rule name cannot be empty", err.Error())
	})

	// Test case 3: Validate security rule with empty type
	t.Run("ValidateSecurityRuleWithEmptyType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.ValidateSecurityRule(rule)

		// Validate security rule validation fails
		require.Error(t, err)
		assert.Equal(t, "security rule type cannot be empty", err.Error())
	})

	// Test case 4: Validate security rule with empty pattern
	t.Run("ValidateSecurityRuleWithEmptyPattern", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.ValidateSecurityRule(rule)

		// Validate security rule validation fails
		require.Error(t, err)
		assert.Equal(t, "security rule pattern cannot be empty", err.Error())
	})

	// Test case 5: Validate security rule with empty action
	t.Run("ValidateSecurityRuleWithEmptyAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "",
			Enabled:     true,
		}

		err := monitor.ValidateSecurityRule(rule)

		// Validate security rule validation fails
		require.Error(t, err)
		assert.Equal(t, "security rule action cannot be empty", err.Error())
	})

	// Test case 6: Validate security rule with invalid type
	t.Run("ValidateSecurityRuleWithInvalidType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "invalid",
			Pattern:     "/etc/passwd",
			Action:      "alert",
			Enabled:     true,
		}

		err := monitor.ValidateSecurityRule(rule)

		// Validate security rule validation fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security rule type")
	})

	// Test case 7: Validate security rule with invalid action
	t.Run("ValidateSecurityRuleWithInvalidAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		rule := SecurityRule{
			Name:        "test-rule",
			Description: "Test security rule",
			Type:        "file-access",
			Pattern:     "/etc/passwd",
			Action:      "invalid",
			Enabled:     true,
		}

		err := monitor.ValidateSecurityRule(rule)

		// Validate security rule validation fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security rule action")
	})
}

func TestSecurityMonitor_ValidateSecurityEvent(t *testing.T) {
	// Test case 1: Validate valid security event
	t.Run("ValidateValidSecurityEvent", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.ValidateSecurityEvent(event)

		// Validate security event is valid
		require.NoError(t, err)
	})

	// Test case 2: Validate security event with empty container ID
	t.Run("ValidateSecurityEventWithEmptyContainerID", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.ValidateSecurityEvent(event)

		// Validate security event validation fails
		require.Error(t, err)
		assert.Equal(t, "security event container ID cannot be empty", err.Error())
	})

	// Test case 3: Validate security event with empty type
	t.Run("ValidateSecurityEventWithEmptyType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.ValidateSecurityEvent(event)

		// Validate security event validation fails
		require.Error(t, err)
		assert.Equal(t, "security event type cannot be empty", err.Error())
	})

	// Test case 4: Validate security event with empty message
	t.Run("ValidateSecurityEventWithEmptyMessage", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.ValidateSecurityEvent(event)

		// Validate security event validation fails
		require.Error(t, err)
		assert.Equal(t, "security event message cannot be empty", err.Error())
	})

	// Test case 5: Validate security event with empty timestamp
	t.Run("ValidateSecurityEventWithEmptyTimestamp", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "",
			Severity:    "high",
		}

		err := monitor.ValidateSecurityEvent(event)

		// Validate security event validation fails
		require.Error(t, err)
		assert.Equal(t, "security event timestamp cannot be empty", err.Error())
	})

	// Test case 6: Validate security event with empty severity
	t.Run("ValidateSecurityEventWithEmptySeverity", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "",
		}

		err := monitor.ValidateSecurityEvent(event)

		// Validate security event validation fails
		require.Error(t, err)
		assert.Equal(t, "security event severity cannot be empty", err.Error())
	})

	// Test case 7: Validate security event with invalid type
	t.Run("ValidateSecurityEventWithInvalidType", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "invalid",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
		}

		err := monitor.ValidateSecurityEvent(event)

		// Validate security event validation fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security event type")
	})

	// Test case 8: Validate security event with invalid severity
	t.Run("ValidateSecurityEventWithInvalidSeverity", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		event := SecurityEvent{
			ContainerID: "test-container-id",
			Type:        "file-access",
			Message:     "Access to /etc/passwd detected",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "invalid",
		}

		err := monitor.ValidateSecurityEvent(event)

		// Validate security event validation fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security event severity")
	})
}

func TestSecurityMonitor_ValidateSecurityAlert(t *testing.T) {
	// Test case 1: Validate valid security alert
	t.Run("ValidateValidSecurityAlert", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert is valid
		require.NoError(t, err)
	})

	// Test case 2: Validate security alert with empty container ID
	t.Run("ValidateSecurityAlertWithEmptyContainerID", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert validation fails
		require.Error(t, err)
		assert.Equal(t, "security alert container ID cannot be empty", err.Error())
	})

	// Test case 3: Validate security alert with empty rule name
	t.Run("ValidateSecurityAlertWithEmptyRuleName", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert validation fails
		require.Error(t, err)
		assert.Equal(t, "security alert rule name cannot be empty", err.Error())
	})

	// Test case 4: Validate security alert with empty message
	t.Run("ValidateSecurityAlertWithEmptyMessage", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert validation fails
		require.Error(t, err)
		assert.Equal(t, "security alert message cannot be empty", err.Error())
	})

	// Test case 5: Validate security alert with empty timestamp
	t.Run("ValidateSecurityAlertWithEmptyTimestamp", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "",
			Severity:    "high",
			Action:      "alert",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert validation fails
		require.Error(t, err)
		assert.Equal(t, "security alert timestamp cannot be empty", err.Error())
	})

	// Test case 6: Validate security alert with empty severity
	t.Run("ValidateSecurityAlertWithEmptySeverity", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "",
			Action:      "alert",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert validation fails
		require.Error(t, err)
		assert.Equal(t, "security alert severity cannot be empty", err.Error())
	})

	// Test case 7: Validate security alert with empty action
	t.Run("ValidateSecurityAlertWithEmptyAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert validation fails
		require.Error(t, err)
		assert.Equal(t, "security alert action cannot be empty", err.Error())
	})

	// Test case 8: Validate security alert with invalid severity
	t.Run("ValidateSecurityAlertWithInvalidSeverity", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "invalid",
			Action:      "alert",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert validation fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security alert severity")
	})

	// Test case 9: Validate security alert with invalid action
	t.Run("ValidateSecurityAlertWithInvalidAction", func(t *testing.T) {
		monitor := NewSecurityMonitor()

		alert := SecurityAlert{
			ContainerID: "test-container-id",
			RuleName:    "test-rule",
			Message:     "Security rule triggered",
			Timestamp:   "2023-01-01T00:00:00Z",
			Severity:    "high",
			Action:      "invalid",
		}

		err := monitor.ValidateSecurityAlert(alert)

		// Validate security alert validation fails
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid security alert action")
	})
}