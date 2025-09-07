package resources

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
	"github.com/go-sandbox-mcp/pkg/sessions"
)

// ResourceEnforcer manages resource limit enforcement for containers
type ResourceEnforcer struct {
	config           *config.SandboxConfig
	logger           *logging.Logger
	metrics          *metrics.MetricsCollector
	sessionMgr       *sessions.SessionManager
	dockerMgr        *docker.Manager
	stateMgr         *sessions.StateManager
	enforcementRules map[string]*EnforcementRule
	mutex            sync.RWMutex
	stopChan         chan struct{}
}

// EnforcementRule represents a resource enforcement rule
type EnforcementRule struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	Description        string            `json:"description"`
	ResourceType       ResourceType      `json:"resourceType"`
	Limit              ResourceLimit     `json:"limit"`
	Threshold          ResourceThreshold `json:"threshold"`
	Action             EnforcementAction  `json:"action"`
	Enabled            bool              `json:"enabled"`
	Priority           int               `json:"priority"`
	Sessions           []string          `json:"sessions"`
	ContainerFilters   []string          `json:"containerFilters"`
	CreationTime       time.Time         `json:"creationTime"`
	LastModified       time.Time         `json:"lastModified"`
	LastTriggered      time.Time         `json:"lastTriggered"`
	TriggerCount       int               `json:"triggerCount"`
	Metadata           map[string]string `json:"metadata"`
}

// ResourceType represents the type of resource being enforced
type ResourceType string

const (
	ResourceTypeCPU        ResourceType = "cpu"
	ResourceTypeMemory     ResourceType = "memory"
	ResourceTypeDisk       ResourceType = "disk"
	ResourceTypeNetwork    ResourceType = "network"
	ResourceTypeProcesses  ResourceType = "processes"
	ResourceTypeFileHandles ResourceType = "filehandles"
)

// ResourceLimit represents a resource limit
type ResourceLimit struct {
	Value    float64 `json:"value"`
	Unit     string  `json:"unit"`
	Duration int64   `json:"duration,omitempty"` // in seconds
}

// ResourceThreshold represents a resource threshold for enforcement
type ResourceThreshold struct {
	WarningLevel  float64 `json:"warningLevel"`  // percentage of limit
	CriticalLevel float64 `json:"criticalLevel"` // percentage of limit
}

// EnforcementAction represents the action to take when a limit is exceeded
type EnforcementAction string

const (
	EnforcementActionLog       EnforcementAction = "log"
	EnforcementActionThrottle  EnforcementAction = "throttle"
	EnforcementActionSuspend   EnforcementAction = "suspend"
	EnforcementActionTerminate EnforcementAction = "terminate"
)

// EnforcementState represents the state of resource enforcement
type EnforcementState struct {
	RuleID        string          `json:"ruleId"`
	SessionID     string          `json:"sessionId"`
	ContainerID   string          `json:"containerId"`
	ResourceType  ResourceType    `json:"resourceType"`
	CurrentValue  float64         `json:"currentValue"`
	CurrentUnit   string          `json:"currentUnit"`
	LimitValue    float64         `json:"limitValue"`
	LimitUnit     string          `json:"limitUnit"`
	Percentage    float64         `json:"percentage"`
	State         EnforcementLevel `json:"state"`
	LastUpdated   time.Time       `json:"lastUpdated"`
	Metadata      map[string]string `json:"metadata"`
}

// EnforcementLevel represents the level of enforcement
type EnforcementLevel string

const (
	EnforcementLevelNormal   EnforcementLevel = "normal"
	EnforcementLevelWarning  EnforcementLevel = "warning"
	EnforcementLevelCritical EnforcementLevel = "critical"
	EnforcementLevelExceeded EnforcementLevel = "exceeded"
)

// EnforcementRequest represents a resource enforcement request
type EnforcementRequest struct {
	SessionID     string                 `json:"sessionId"`
	ResourceType  ResourceType           `json:"resourceType"`
	Limit         ResourceLimit          `json:"limit"`
	Threshold     ResourceThreshold      `json:"threshold"`
	Action        EnforcementAction       `json:"action"`
	Priority      int                    `json:"priority"`
	ContainerFilters []string             `json:"containerFilters"`
	Metadata      map[string]string      `json:"metadata"`
}

// EnforcementResponse represents a resource enforcement response
type EnforcementResponse struct {
	Success    bool                   `json:"success"`
	RuleID     string                 `json:"ruleId"`
	SessionID  string                 `json:"sessionId"`
	Error      string                 `json:"error,omitempty"`
	Metadata   map[string]string      `json:"metadata,omitempty"`
}

// ResourceUsage represents resource usage data
type ResourceUsage struct {
	SessionID    string         `json:"sessionId"`
	ContainerID  string         `json:"containerId"`
	ResourceType ResourceType   `json:"resourceType"`
	Value        float64        `json:"value"`
	Unit         string         `json:"unit"`
	Timestamp    time.Time      `json:"timestamp"`
	Metadata     map[string]string `json:"metadata"`
}

// NewResourceEnforcer creates a new resource enforcer
func NewResourceEnforcer(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	dockerMgr *docker.Manager,
	stateMgr *sessions.StateManager,
) *ResourceEnforcer {
	re := &ResourceEnforcer{
		config:           cfg,
		logger:           logger,
		metrics:          metrics,
		sessionMgr:       sessionMgr,
		dockerMgr:        dockerMgr,
		stateMgr:         stateMgr,
		enforcementRules: make(map[string]*EnforcementRule),
		stopChan:         make(chan struct{}),
	}

	// Initialize default enforcement rules
	if err := re.initializeDefaultRules(); err != nil {
		logger.Errorf("Failed to initialize default enforcement rules: %v", err)
	}

	// Start enforcement monitor
	go re.startEnforcementMonitor()

	logger.Info("Resource enforcer initialized successfully")
	return re
}

// CreateEnforcementRule creates a new enforcement rule
func (re *ResourceEnforcer) CreateEnforcementRule(ctx context.Context, request *EnforcementRequest) (*EnforcementResponse, error) {
	re.logger.Debugf("Creating enforcement rule for session %s", request.SessionID)

	// Get session
	session, err := re.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate enforcement request
	if err := re.validateEnforcementRequest(request); err != nil {
		return nil, fmt.Errorf("invalid enforcement request: %w", err)
	}

	// Create enforcement rule
	ruleID := re.generateRuleID()
	rule := &EnforcementRule{
		ID:               ruleID,
		Name:             fmt.Sprintf("Rule-%s-%s", request.SessionID, request.ResourceType),
		Description:      fmt.Sprintf("Resource enforcement for %s", request.ResourceType),
		ResourceType:     request.ResourceType,
		Limit:            request.Limit,
		Threshold:        request.Threshold,
		Action:           request.Action,
		Enabled:          true,
		Priority:         request.Priority,
		Sessions:         []string{request.SessionID},
		ContainerFilters: request.ContainerFilters,
		CreationTime:     time.Now(),
		LastModified:     time.Now(),
		Metadata:         request.Metadata,
	}

	// Store enforcement rule
	re.mutex.Lock()
	re.enforcementRules[ruleID] = rule
	re.mutex.Unlock()

	// Record metrics
	re.metrics.RecordResourceEnforcementRuleCreate()

	re.logger.Debugf("Created enforcement rule %s for session %s", ruleID, request.SessionID)
	return &EnforcementResponse{
		Success:  true,
		RuleID:   ruleID,
		SessionID: request.SessionID,
		Metadata: request.Metadata,
	}, nil
}

// GetEnforcementRule gets an enforcement rule by ID
func (re *ResourceEnforcer) GetEnforcementRule(ruleID string) (*EnforcementRule, error) {
	re.mutex.RLock()
	defer re.mutex.RUnlock()

	rule, exists := re.enforcementRules[ruleID]
	if !exists {
		return nil, fmt.Errorf("enforcement rule not found: %s", ruleID)
	}

	return rule, nil
}

// GetEnforcementRulesBySession gets all enforcement rules for a session
func (re *ResourceEnforcer) GetEnforcementRulesBySession(sessionID string) map[string]*EnforcementRule {
	re.mutex.RLock()
	defer re.mutex.RUnlock()

	rules := make(map[string]*EnforcementRule)
	for id, rule := range re.enforcementRules {
		for _, sid := range rule.Sessions {
			if sid == sessionID {
				rules[id] = rule
				break
			}
		}
	}

	return rules
}

// UpdateEnforcementRule updates an enforcement rule
func (re *ResourceEnforcer) UpdateEnforcementRule(ctx context.Context, ruleID string, request *EnforcementRequest) (*EnforcementResponse, error) {
	re.logger.Debugf("Updating enforcement rule %s", ruleID)

	// Get enforcement rule
	rule, err := re.GetEnforcementRule(ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get enforcement rule: %w", err)
	}

	// Get session
	session, err := re.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate enforcement request
	if err := re.validateEnforcementRequest(request); err != nil {
		return nil, fmt.Errorf("invalid enforcement request: %w", err)
	}

	// Update enforcement rule
	re.mutex.Lock()
	rule.ResourceType = request.ResourceType
	rule.Limit = request.Limit
	rule.Threshold = request.Threshold
	rule.Action = request.Action
	rule.Priority = request.Priority
	rule.ContainerFilters = request.ContainerFilters
	rule.LastModified = time.Now()
	
	// Update metadata
	if request.Metadata != nil {
		if rule.Metadata == nil {
			rule.Metadata = make(map[string]string)
		}
		for k, v := range request.Metadata {
			rule.Metadata[k] = v
		}
	}
	
	// Add session to rule if not already present
	sessionExists := false
	for _, sid := range rule.Sessions {
		if sid == request.SessionID {
			sessionExists = true
			break
		}
	}
	if !sessionExists {
		rule.Sessions = append(rule.Sessions, request.SessionID)
	}
	
	re.mutex.Unlock()

	// Record metrics
	re.metrics.RecordResourceEnforcementRuleUpdate()

	re.logger.Debugf("Updated enforcement rule %s for session %s", ruleID, request.SessionID)
	return &EnforcementResponse{
		Success:  true,
		RuleID:   ruleID,
		SessionID: request.SessionID,
		Metadata: request.Metadata,
	}, nil
}

// DeleteEnforcementRule deletes an enforcement rule
func (re *ResourceEnforcer) DeleteEnforcementRule(ctx context.Context, ruleID string) (*EnforcementResponse, error) {
	re.logger.Debugf("Deleting enforcement rule %s", ruleID)

	// Get enforcement rule
	rule, err := re.GetEnforcementRule(ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get enforcement rule: %w", err)
	}

	// Delete enforcement rule
	re.mutex.Lock()
	delete(re.enforcementRules, ruleID)
	re.mutex.Unlock()

	// Record metrics
	re.metrics.RecordResourceEnforcementRuleDelete()

	re.logger.Debugf("Deleted enforcement rule %s", ruleID)
	return &EnforcementResponse{
		Success: true,
		RuleID:  ruleID,
	}, nil
}

// EnableEnforcementRule enables an enforcement rule
func (re *ResourceEnforcer) EnableEnforcementRule(ctx context.Context, ruleID string) (*EnforcementResponse, error) {
	re.logger.Debugf("Enabling enforcement rule %s", ruleID)

	// Get enforcement rule
	rule, err := re.GetEnforcementRule(ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get enforcement rule: %w", err)
	}

	// Enable enforcement rule
	re.mutex.Lock()
	rule.Enabled = true
	rule.LastModified = time.Now()
	re.mutex.Unlock()

	re.logger.Debugf("Enabled enforcement rule %s", ruleID)
	return &EnforcementResponse{
		Success: true,
		RuleID:  ruleID,
	}, nil
}

// DisableEnforcementRule disables an enforcement rule
func (re *ResourceEnforcer) DisableEnforcementRule(ctx context.Context, ruleID string) (*EnforcementResponse, error) {
	re.logger.Debugf("Disabling enforcement rule %s", ruleID)

	// Get enforcement rule
	rule, err := re.GetEnforcementRule(ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get enforcement rule: %w", err)
	}

	// Disable enforcement rule
	re.mutex.Lock()
	rule.Enabled = false
	rule.LastModified = time.Now()
	re.mutex.Unlock()

	re.logger.Debugf("Disabled enforcement rule %s", ruleID)
	return &EnforcementResponse{
		Success: true,
		RuleID:  ruleID,
	}, nil
}

// GetEnforcementState gets the current enforcement state for a session
func (re *ResourceEnforcer) GetEnforcementState(ctx context.Context, sessionID string) (map[string]*EnforcementState, error) {
	re.logger.Debugf("Getting enforcement state for session %s", sessionID)

	// Get session
	session, err := re.sessionMgr.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Get enforcement rules for session
	rules := re.GetEnforcementRulesBySession(sessionID)

	// Get enforcement state for each rule
	states := make(map[string]*EnforcementState)
	for ruleID, rule := range rules {
		if !rule.Enabled {
			continue
		}

		// Get current resource usage
		usage, err := re.getResourceUsage(ctx, session.ContainerID, rule.ResourceType)
		if err != nil {
			re.logger.Errorf("Failed to get resource usage for rule %s: %v", ruleID, err)
			continue
		}

		// Calculate percentage of limit
		percentage := re.calculatePercentage(usage.Value, usage.Unit, rule.Limit.Value, rule.Limit.Unit)

		// Determine enforcement level
		level := re.determineEnforcementLevel(percentage, rule.Threshold)

		// Create enforcement state
		state := &EnforcementState{
			RuleID:       ruleID,
			SessionID:    sessionID,
			ContainerID:  session.ContainerID,
			ResourceType: rule.ResourceType,
			CurrentValue: usage.Value,
			CurrentUnit:  usage.Unit,
			LimitValue:   rule.Limit.Value,
			LimitUnit:    rule.Limit.Unit,
			Percentage:   percentage,
			State:        level,
			LastUpdated:  time.Now(),
			Metadata:     make(map[string]string),
		}

		states[ruleID] = state
	}

	re.logger.Debugf("Got enforcement state for session %s: %d rules", sessionID, len(states))
	return states, nil
}

// EnforceResourceLimits enforces resource limits for a session
func (re *ResourceEnforcer) EnforceResourceLimits(ctx context.Context, sessionID string) error {
	re.logger.Debugf("Enforcing resource limits for session %s", sessionID)

	// Get session
	session, err := re.sessionMgr.GetSession(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Check if session is active
	if session.State != sessions.SessionStateActive {
		return fmt.Errorf("session is not active: %s", session.State)
	}

	// Get enforcement rules for session
	rules := re.GetEnforcementRulesBySession(sessionID)

	// Enforce each rule
	for ruleID, rule := range rules {
		if !rule.Enabled {
			continue
		}

		// Get current resource usage
		usage, err := re.getResourceUsage(ctx, session.ContainerID, rule.ResourceType)
		if err != nil {
			re.logger.Errorf("Failed to get resource usage for rule %s: %v", ruleID, err)
			continue
		}

		// Calculate percentage of limit
		percentage := re.calculatePercentage(usage.Value, usage.Unit, rule.Limit.Value, rule.Limit.Unit)

		// Check if limit is exceeded
		if percentage >= 100.0 {
			// Take enforcement action
			if err := re.takeEnforcementAction(ctx, ruleID, session.ContainerID, rule.Action); err != nil {
				re.logger.Errorf("Failed to take enforcement action for rule %s: %v", ruleID, err)
				continue
			}

			// Update rule statistics
			re.mutex.Lock()
			rule.LastTriggered = time.Now()
			rule.TriggerCount++
			re.mutex.Unlock()

			// Record metrics
			re.metrics.RecordResourceEnforcementAction(string(rule.Action), string(rule.ResourceType))

			re.logger.Infof("Enforcement action %s taken for rule %s, session %s", rule.Action, ruleID, sessionID)
		}
	}

	re.logger.Debugf("Enforced resource limits for session %s", sessionID)
	return nil
}

// startEnforcementMonitor starts the enforcement monitor
func (re *ResourceEnforcer) startEnforcementMonitor() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Get all active sessions
			sessions := re.sessionMgr.GetAllSessions()

			// Enforce resource limits for each session
			for _, session := range sessions {
				if session.State == sessions.SessionStateActive {
					if err := re.EnforceResourceLimits(context.Background(), session.ID); err != nil {
						re.logger.Errorf("Failed to enforce resource limits for session %s: %v", session.ID, err)
					}
				}
			}
		case <-re.stopChan:
			re.logger.Info("Enforcement monitor stopped")
			return
		}
	}
}

// Stop stops the resource enforcer
func (re *ResourceEnforcer) Stop() {
	close(re.stopChan)
}

// initializeDefaultRules initializes default enforcement rules
func (re *ResourceEnforcer) initializeDefaultRules() error {
	// Create default CPU rule
	cpuRule := &EnforcementRule{
		ID:          "default-cpu",
		Name:        "Default CPU Limit",
		Description: "Default CPU resource enforcement",
		ResourceType: ResourceTypeCPU,
		Limit: ResourceLimit{
			Value: 80.0,
			Unit:  "percent",
		},
		Threshold: ResourceThreshold{
			WarningLevel:  70.0,
			CriticalLevel: 90.0,
		},
		Action:     EnforcementActionThrottle,
		Enabled:    true,
		Priority:   1,
		Sessions:   []string{},
		CreationTime: time.Now(),
		LastModified: time.Now(),
		Metadata:   map[string]string{"type": "default"},
	}

	// Create default memory rule
	memoryRule := &EnforcementRule{
		ID:          "default-memory",
		Name:        "Default Memory Limit",
		Description: "Default memory resource enforcement",
		ResourceType: ResourceTypeMemory,
		Limit: ResourceLimit{
			Value: 512.0,
			Unit:  "MB",
		},
		Threshold: ResourceThreshold{
			WarningLevel:  70.0,
			CriticalLevel: 90.0,
		},
		Action:     EnforcementActionTerminate,
		Enabled:    true,
		Priority:   1,
		Sessions:   []string{},
		CreationTime: time.Now(),
		LastModified: time.Now(),
		Metadata:   map[string]string{"type": "default"},
	}

	// Store default rules
	re.mutex.Lock()
	re.enforcementRules[cpuRule.ID] = cpuRule
	re.enforcementRules[memoryRule.ID] = memoryRule
	re.mutex.Unlock()

	return nil
}

// validateEnforcementRequest validates an enforcement request
func (re *ResourceEnforcer) validateEnforcementRequest(request *EnforcementRequest) error {
	// Validate resource type
	switch request.ResourceType {
	case ResourceTypeCPU, ResourceTypeMemory, ResourceTypeDisk, ResourceTypeNetwork, ResourceTypeProcesses, ResourceTypeFileHandles:
		// Valid resource type
	default:
		return fmt.Errorf("invalid resource type: %s", request.ResourceType)
	}

	// Validate limit
	if request.Limit.Value <= 0 {
		return fmt.Errorf("invalid limit value: %f", request.Limit.Value)
	}

	// Validate threshold
	if request.Threshold.WarningLevel <= 0 || request.Threshold.WarningLevel > 100 {
		return fmt.Errorf("invalid warning threshold: %f", request.Threshold.WarningLevel)
	}
	if request.Threshold.CriticalLevel <= 0 || request.Threshold.CriticalLevel > 100 {
		return fmt.Errorf("invalid critical threshold: %f", request.Threshold.CriticalLevel)
	}
	if request.Threshold.WarningLevel >= request.Threshold.CriticalLevel {
		return fmt.Errorf("warning threshold must be less than critical threshold")
	}

	// Validate action
	switch request.Action {
	case EnforcementActionLog, EnforcementActionThrottle, EnforcementActionSuspend, EnforcementActionTerminate:
		// Valid action
	default:
		return fmt.Errorf("invalid enforcement action: %s", request.Action)
	}

	// Validate priority
	if request.Priority < 0 {
		return fmt.Errorf("invalid priority: %d", request.Priority)
	}

	return nil
}

// getResourceUsage gets the current resource usage for a container
func (re *ResourceEnforcer) getResourceUsage(ctx context.Context, containerID string, resourceType ResourceType) (*ResourceUsage, error) {
	// Get resource usage from Docker manager
	usage, err := re.dockerMgr.GetResourceUsage(ctx, containerID, string(resourceType))
	if err != nil {
		return nil, fmt.Errorf("failed to get resource usage: %w", err)
	}

	return &ResourceUsage{
		ContainerID:  containerID,
		ResourceType: resourceType,
		Value:        usage.Value,
		Unit:         usage.Unit,
		Timestamp:    time.Now(),
		Metadata:     usage.Metadata,
	}, nil
}

// calculatePercentage calculates the percentage of resource usage
func (re *ResourceEnforcer) calculatePercentage(currentValue float64, currentUnit string, limitValue float64, limitUnit string) float64 {
	// Convert current value to limit unit if necessary
	convertedValue := re.convertUnit(currentValue, currentUnit, limitUnit)

	// Calculate percentage
	percentage := (convertedValue / limitValue) * 100.0

	return percentage
}

// convertUnit converts a value from one unit to another
func (re *ResourceEnforcer) convertUnit(value float64, fromUnit, toUnit string) float64 {
	// Simple unit conversion
	// In a real implementation, you would have more sophisticated conversion logic

	switch fromUnit {
	case "KB":
		switch toUnit {
		case "MB":
			return value / 1024.0
		case "GB":
			return value / (1024.0 * 1024.0)
		}
	case "MB":
		switch toUnit {
		case "KB":
			return value * 1024.0
		case "GB":
			return value / 1024.0
		}
	case "GB":
		switch toUnit {
		case "KB":
			return value * (1024.0 * 1024.0)
		case "MB":
			return value * 1024.0
		}
	case "percent":
		return value
	}

	return value
}

// determineEnforcementLevel determines the enforcement level based on percentage
func (re *ResourceEnforcer) determineEnforcementLevel(percentage float64, threshold ResourceThreshold) EnforcementLevel {
	if percentage >= 100.0 {
		return EnforcementLevelExceeded
	} else if percentage >= threshold.CriticalLevel {
		return EnforcementLevelCritical
	} else if percentage >= threshold.WarningLevel {
		return EnforcementLevelWarning
	} else {
		return EnforcementLevelNormal
	}
}

// takeEnforcementAction takes an enforcement action
func (re *ResourceEnforcer) takeEnforcementAction(ctx context.Context, ruleID, containerID string, action EnforcementAction) error {
	switch action {
	case EnforcementActionLog:
		re.logger.Infof("Resource limit exceeded for rule %s, container %s", ruleID, containerID)
		return nil
	case EnforcementActionThrottle:
		return re.dockerMgr.ThrottleContainer(ctx, containerID)
	case EnforcementActionSuspend:
		return re.dockerMgr.SuspendContainer(ctx, containerID)
	case EnforcementActionTerminate:
		return re.dockerMgr.TerminateContainer(ctx, containerID)
	default:
		return fmt.Errorf("unknown enforcement action: %s", action)
	}
}

// generateRuleID generates a unique rule ID
func (re *ResourceEnforcer) generateRuleID() string {
	return fmt.Sprintf("rule-%d", time.Now().UnixNano())
}

// GetEnforcementStats gets statistics about enforcement rules
func (re *ResourceEnforcer) GetEnforcementStats() map[string]interface{} {
	stats := make(map[string]interface{})

	// Total rule count
	re.mutex.RLock()
	stats["total"] = len(re.enforcementRules)
	
	// Rule count by type
	statsByType := make(map[string]int)
	for _, rule := range re.enforcementRules {
		statsByType[string(rule.ResourceType)]++
	}
	stats["byType"] = statsByType
	
	// Rule count by action
	statsByAction := make(map[string]int)
	for _, rule := range re.enforcementRules {
		statsByAction[string(rule.Action)]++
	}
	stats["byAction"] = statsByAction
	
	// Rule count by state
	enabledCount := 0
	disabledCount := 0
	for _, rule := range re.enforcementRules {
		if rule.Enabled {
			enabledCount++
		} else {
			disabledCount++
		}
	}
	stats["enabled"] = enabledCount
	stats["disabled"] = disabledCount
	
	// Total trigger count
	totalTriggers := 0
	for _, rule := range re.enforcementRules {
		totalTriggers += rule.TriggerCount
	}
	stats["totalTriggers"] = totalTriggers
	
	re.mutex.RUnlock()

	return stats
}