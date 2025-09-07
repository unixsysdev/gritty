package security

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
	"github.com/go-sandbox-mcp/pkg/sessions"
)

// SecurityMonitor monitors containers for security issues
type SecurityMonitor struct {
	config             *config.SandboxConfig
	logger             *logging.Logger
	metrics            *metrics.MetricsCollector
	sessionMgr         *sessions.SessionManager
	dockerMgr          *docker.Manager
	stateMgr           *sessions.StateManager
	securityRules      map[string]*SecurityRule
	alerts             map[string]*SecurityAlert
	eventChan          chan *SecurityEvent
	stopChan           chan struct{}
	mutex              sync.RWMutex
}

// SecurityRule represents a security monitoring rule
type SecurityRule struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	Description        string            `json:"description"`
	Category           SecurityCategory  `json:"category"`
	Severity           SecuritySeverity  `json:"severity"`
	Pattern            string            `json:"pattern"`
	Type               SecurityRuleType  `json:"type"`
	Action             SecurityAction    `json:"action"`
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

// SecurityCategory represents the category of a security rule
type SecurityCategory string

const (
	SecurityCategoryFileAccess    SecurityCategory = "file-access"
	SecurityCategoryNetwork       SecurityCategory = "network"
	SecurityCategoryProcess       SecurityCategory = "process"
	SecurityCategorySystem        SecurityCategory = "system"
	SecurityCategoryCommand       SecurityCategory = "command"
	SecurityCategoryResource      SecurityCategory = "resource"
	SecurityCategoryPrivilege     SecurityCategory = "privilege"
)

// SecuritySeverity represents the severity of a security rule
type SecuritySeverity string

const (
	SecuritySeverityLow      SecuritySeverity = "low"
	SecuritySeverityMedium   SecuritySeverity = "medium"
	SecuritySeverityHigh     SecuritySeverity = "high"
	SecuritySeverityCritical SecuritySeverity = "critical"
)

// SecurityRuleType represents the type of a security rule
type SecurityRuleType string

const (
	SecurityRuleTypeRegex     SecurityRuleType = "regex"
	SecurityRuleTypeContains  SecurityRuleType = "contains"
	SecurityRuleTypePath      SecurityRuleType = "path"
	SecurityRuleTypeCommand   SecurityRuleType = "command"
	SecurityRuleTypeNetwork   SecurityRuleType = "network"
	SecurityRuleTypeResource  SecurityRuleType = "resource"
)

// SecurityAction represents the action to take when a security rule is triggered
type SecurityAction string

const (
	SecurityActionLog       SecurityAction = "log"
	SecurityActionAlert     SecurityAction = "alert"
	SecurityActionBlock     SecurityAction = "block"
	SecurityActionThrottle  SecurityAction = "throttle"
	SecurityActionSuspend   SecurityAction = "suspend"
	SecurityActionTerminate SecurityAction = "terminate"
)

// SecurityEvent represents a security event
type SecurityEvent struct {
	ID          string            `json:"id"`
	SessionID   string            `json:"sessionId"`
	ContainerID string            `json:"containerId"`
	RuleID      string            `json:"ruleId"`
	Category    SecurityCategory  `json:"category"`
	Severity    SecuritySeverity  `json:"severity"`
	Type        SecurityRuleType  `json:"type"`
	Message     string            `json:"message"`
	Details     map[string]string `json:"details"`
	Timestamp   time.Time         `json:"timestamp"`
	Processed   bool              `json:"processed"`
	ActionTaken SecurityAction    `json:"actionTaken"`
	Metadata    map[string]string `json:"metadata"`
}

// SecurityAlert represents a security alert
type SecurityAlert struct {
	ID          string            `json:"id"`
	SessionID   string            `json:"sessionId"`
	ContainerID string            `json:"containerId"`
	RuleID      string            `json:"ruleId"`
	Category    SecurityCategory  `json:"category"`
	Severity    SecuritySeverity  `json:"severity"`
	Message     string            `json:"message"`
	Details     map[string]string `json:"details"`
	Timestamp   time.Time         `json:"timestamp"`
	Status      AlertStatus       `json:"status"`
	ActionTaken SecurityAction    `json:"actionTaken"`
	Metadata    map[string]string `json:"metadata"`
}

// AlertStatus represents the status of a security alert
type AlertStatus string

const (
	AlertStatusOpen     AlertStatus = "open"
	AlertStatusResolved AlertStatus = "resolved"
	AlertStatusIgnored  AlertStatus = "ignored"
)

// SecurityRequest represents a security rule request
type SecurityRequest struct {
	SessionID     string            `json:"sessionId"`
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	Category      SecurityCategory  `json:"category"`
	Severity      SecuritySeverity  `json:"severity"`
	Pattern       string            `json:"pattern"`
	Type          SecurityRuleType  `json:"type"`
	Action        SecurityAction    `json:"action"`
	Priority      int               `json:"priority"`
	ContainerFilters []string        `json:"containerFilters"`
	Metadata      map[string]string `json:"metadata"`
}

// SecurityResponse represents a security rule response
type SecurityResponse struct {
	Success    bool                   `json:"success"`
	RuleID     string                 `json:"ruleId"`
	SessionID  string                 `json:"sessionId"`
	Error      string                 `json:"error,omitempty"`
	Metadata   map[string]string      `json:"metadata,omitempty"`
}

// NewSecurityMonitor creates a new security monitor
func NewSecurityMonitor(
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
	sessionMgr *sessions.SessionManager,
	dockerMgr *docker.Manager,
	stateMgr *sessions.StateManager,
) *SecurityMonitor {
	sm := &SecurityMonitor{
		config:        cfg,
		logger:        logger,
		metrics:       metrics,
		sessionMgr:    sessionMgr,
		dockerMgr:     dockerMgr,
		stateMgr:      stateMgr,
		securityRules: make(map[string]*SecurityRule),
		alerts:        make(map[string]*SecurityAlert),
		eventChan:     make(chan *SecurityEvent, 100),
		stopChan:      make(chan struct{}),
	}

	// Initialize default security rules
	if err := sm.initializeDefaultRules(); err != nil {
		logger.Errorf("Failed to initialize default security rules: %v", err)
	}

	// Start event processor
	go sm.startEventProcessor()

	// Start alert monitor
	go sm.startAlertMonitor()

	logger.Info("Security monitor initialized successfully")
	return sm
}

// CreateSecurityRule creates a new security rule
func (sm *SecurityMonitor) CreateSecurityRule(ctx context.Context, request *SecurityRequest) (*SecurityResponse, error) {
	sm.logger.Debugf("Creating security rule for session %s", request.SessionID)

	// Get session
	session, err := sm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate security request
	if err := sm.validateSecurityRequest(request); err != nil {
		return nil, fmt.Errorf("invalid security request: %w", err)
	}

	// Create security rule
	ruleID := sm.generateRuleID()
	rule := &SecurityRule{
		ID:               ruleID,
		Name:             request.Name,
		Description:      request.Description,
		Category:         request.Category,
		Severity:         request.Severity,
		Pattern:          request.Pattern,
		Type:             request.Type,
		Action:           request.Action,
		Enabled:          true,
		Priority:         request.Priority,
		Sessions:         []string{request.SessionID},
		ContainerFilters: request.ContainerFilters,
		CreationTime:     time.Now(),
		LastModified:     time.Now(),
		Metadata:         request.Metadata,
	}

	// Store security rule
	sm.mutex.Lock()
	sm.securityRules[ruleID] = rule
	sm.mutex.Unlock()

	// Record metrics
	sm.metrics.RecordSecurityRuleCreate()

	sm.logger.Debugf("Created security rule %s for session %s", ruleID, request.SessionID)
	return &SecurityResponse{
		Success:  true,
		RuleID:   ruleID,
		SessionID: request.SessionID,
		Metadata: request.Metadata,
	}, nil
}

// GetSecurityRule gets a security rule by ID
func (sm *SecurityMonitor) GetSecurityRule(ruleID string) (*SecurityRule, error) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	rule, exists := sm.securityRules[ruleID]
	if !exists {
		return nil, fmt.Errorf("security rule not found: %s", ruleID)
	}

	return rule, nil
}

// GetSecurityRulesBySession gets all security rules for a session
func (sm *SecurityMonitor) GetSecurityRulesBySession(sessionID string) map[string]*SecurityRule {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	rules := make(map[string]*SecurityRule)
	for id, rule := range sm.securityRules {
		for _, sid := range rule.Sessions {
			if sid == sessionID {
				rules[id] = rule
				break
			}
		}
	}

	return rules
}

// UpdateSecurityRule updates a security rule
func (sm *SecurityMonitor) UpdateSecurityRule(ctx context.Context, ruleID string, request *SecurityRequest) (*SecurityResponse, error) {
	sm.logger.Debugf("Updating security rule %s", ruleID)

	// Get security rule
	rule, err := sm.GetSecurityRule(ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get security rule: %w", err)
	}

	// Get session
	session, err := sm.sessionMgr.GetSession(request.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Check if session is active
	if session.State != sessions.SessionStateActive {
		return nil, fmt.Errorf("session is not active: %s", session.State)
	}

	// Validate security request
	if err := sm.validateSecurityRequest(request); err != nil {
		return nil, fmt.Errorf("invalid security request: %w", err)
	}

	// Update security rule
	sm.mutex.Lock()
	rule.Name = request.Name
	rule.Description = request.Description
	rule.Category = request.Category
	rule.Severity = request.Severity
	rule.Pattern = request.Pattern
	rule.Type = request.Type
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
	
	sm.mutex.Unlock()

	// Record metrics
	sm.metrics.RecordSecurityRuleUpdate()

	sm.logger.Debugf("Updated security rule %s for session %s", ruleID, request.SessionID)
	return &SecurityResponse{
		Success:  true,
		RuleID:   ruleID,
		SessionID: request.SessionID,
		Metadata: request.Metadata,
	}, nil
}

// DeleteSecurityRule deletes a security rule
func (sm *SecurityMonitor) DeleteSecurityRule(ctx context.Context, ruleID string) (*SecurityResponse, error) {
	sm.logger.Debugf("Deleting security rule %s", ruleID)

	// Get security rule
	rule, err := sm.GetSecurityRule(ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get security rule: %w", err)
	}

	// Delete security rule
	sm.mutex.Lock()
	delete(sm.securityRules, ruleID)
	sm.mutex.Unlock()

	// Record metrics
	sm.metrics.RecordSecurityRuleDelete()

	sm.logger.Debugf("Deleted security rule %s", ruleID)
	return &SecurityResponse{
		Success: true,
		RuleID:  ruleID,
	}, nil
}

// EnableSecurityRule enables a security rule
func (sm *SecurityMonitor) EnableSecurityRule(ctx context.Context, ruleID string) (*SecurityResponse, error) {
	sm.logger.Debugf("Enabling security rule %s", ruleID)

	// Get security rule
	rule, err := sm.GetSecurityRule(ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get security rule: %w", err)
	}

	// Enable security rule
	sm.mutex.Lock()
	rule.Enabled = true
	rule.LastModified = time.Now()
	sm.mutex.Unlock()

	sm.logger.Debugf("Enabled security rule %s", ruleID)
	return &SecurityResponse{
		Success: true,
		RuleID:  ruleID,
	}, nil
}

// DisableSecurityRule disables a security rule
func (sm *SecurityMonitor) DisableSecurityRule(ctx context.Context, ruleID string) (*SecurityResponse, error) {
	sm.logger.Debugf("Disabling security rule %s", ruleID)

	// Get security rule
	rule, err := sm.GetSecurityRule(ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get security rule: %w", err)
	}

	// Disable security rule
	sm.mutex.Lock()
	rule.Enabled = false
	rule.LastModified = time.Now()
	sm.mutex.Unlock()

	sm.logger.Debugf("Disabled security rule %s", ruleID)
	return &SecurityResponse{
		Success: true,
		RuleID:  ruleID,
	}, nil
}

// ProcessSecurityEvent processes a security event
func (sm *SecurityMonitor) ProcessSecurityEvent(ctx context.Context, event *SecurityEvent) error {
	sm.logger.Debugf("Processing security event for session %s, rule %s", event.SessionID, event.RuleID)

	// Validate event
	if err := sm.validateSecurityEvent(event); err != nil {
		return fmt.Errorf("invalid security event: %w", err)
	}

	// Send event to event channel
	sm.eventChan <- event

	sm.logger.Debugf("Processed security event for session %s, rule %s", event.SessionID, event.RuleID)
	return nil
}

// GetSecurityAlerts gets all security alerts
func (sm *SecurityMonitor) GetSecurityAlerts() map[string]*SecurityAlert {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	alerts := make(map[string]*SecurityAlert)
	for id, alert := range sm.alerts {
		alerts[id] = alert
	}

	return alerts
}

// GetSecurityAlertsBySession gets all security alerts for a session
func (sm *SecurityMonitor) GetSecurityAlertsBySession(sessionID string) map[string]*SecurityAlert {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	alerts := make(map[string]*SecurityAlert)
	for id, alert := range sm.alerts {
		if alert.SessionID == sessionID {
			alerts[id] = alert
		}
	}

	return alerts
}

// GetSecurityAlertsByStatus gets all security alerts by status
func (sm *SecurityMonitor) GetSecurityAlertsByStatus(status AlertStatus) map[string]*SecurityAlert {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	alerts := make(map[string]*SecurityAlert)
	for id, alert := range sm.alerts {
		if alert.Status == status {
			alerts[id] = alert
		}
	}

	return alerts
}

// ResolveSecurityAlert resolves a security alert
func (sm *SecurityMonitor) ResolveSecurityAlert(ctx context.Context, alertID string) error {
	sm.logger.Debugf("Resolving security alert %s", alertID)

	// Get security alert
	sm.mutex.Lock()
	alert, exists := sm.alerts[alertID]
	if !exists {
		sm.mutex.Unlock()
		return fmt.Errorf("security alert not found: %s", alertID)
	}

	// Resolve alert
	alert.Status = AlertStatusResolved
	sm.mutex.Unlock()

	// Record metrics
	sm.metrics.RecordSecurityAlertResolve()

	sm.logger.Debugf("Resolved security alert %s", alertID)
	return nil
}

// IgnoreSecurityAlert ignores a security alert
func (sm *SecurityMonitor) IgnoreSecurityAlert(ctx context.Context, alertID string) error {
	sm.logger.Debugf("Ignoring security alert %s", alertID)

	// Get security alert
	sm.mutex.Lock()
	alert, exists := sm.alerts[alertID]
	if !exists {
		sm.mutex.Unlock()
		return fmt.Errorf("security alert not found: %s", alertID)
	}

	// Ignore alert
	alert.Status = AlertStatusIgnored
	sm.mutex.Unlock()

	sm.logger.Debugf("Ignored security alert %s", alertID)
	return nil
}

// startEventProcessor starts the security event processor
func (sm *SecurityMonitor) startEventProcessor() {
	for {
		select {
		case event := <-sm.eventChan:
			// Process event
			if err := sm.processEvent(event); err != nil {
				sm.logger.Errorf("Failed to process security event: %v", err)
			}
		case <-sm.stopChan:
			sm.logger.Info("Security event processor stopped")
			return
		}
	}
}

// startAlertMonitor starts the alert monitor
func (sm *SecurityMonitor) startAlertMonitor() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Check for alerts that need attention
			sm.checkAlerts()
		case <-sm.stopChan:
			sm.logger.Info("Security alert monitor stopped")
			return
		}
	}
}

// Stop stops the security monitor
func (sm *SecurityMonitor) Stop() {
	close(sm.stopChan)
}

// processEvent processes a security event
func (sm *SecurityMonitor) processEvent(event *SecurityEvent) error {
	// Get security rule
	rule, err := sm.GetSecurityRule(event.RuleID)
	if err != nil {
		return fmt.Errorf("failed to get security rule: %w", err)
	}

	// Check if rule is enabled
	if !rule.Enabled {
		return nil
	}

	// Check if event matches rule pattern
	if !sm.matchesPattern(event, rule) {
		return nil
	}

	// Create security alert
	alertID := sm.generateAlertID()
	alert := &SecurityAlert{
		ID:         alertID,
		SessionID:  event.SessionID,
		ContainerID: event.ContainerID,
		RuleID:     event.RuleID,
		Category:   event.Category,
		Severity:   event.Severity,
		Message:    event.Message,
		Details:    event.Details,
		Timestamp:  time.Now(),
		Status:     AlertStatusOpen,
		ActionTaken: SecurityActionLog,
		Metadata:   event.Metadata,
	}

	// Store alert
	sm.mutex.Lock()
	sm.alerts[alertID] = alert
	sm.mutex.Unlock()

	// Take security action
	actionTaken, err := sm.takeSecurityAction(event, rule)
	if err != nil {
		sm.logger.Errorf("Failed to take security action for rule %s: %v", rule.ID, err)
	} else {
		// Update alert with action taken
		sm.mutex.Lock()
		alert.ActionTaken = actionTaken
		sm.mutex.Unlock()
	}

	// Update rule statistics
	sm.mutex.Lock()
	rule.LastTriggered = time.Now()
	rule.TriggerCount++
	sm.mutex.Unlock()

	// Record metrics
	sm.metrics.RecordSecurityEvent(string(rule.Category), string(rule.Severity))
	sm.metrics.RecordSecurityAlertCreate()

	sm.logger.Infof("Security alert created: %s for session %s, rule %s, action taken: %s", 
		alertID, event.SessionID, rule.ID, actionTaken)

	return nil
}

// checkAlerts checks for alerts that need attention
func (sm *SecurityMonitor) checkAlerts() {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	now := time.Now()
	
	for _, alert := range sm.alerts {
		// Only check open alerts
		if alert.Status != AlertStatusOpen {
			continue
		}
		
		// Check if alert is older than 24 hours
		if now.Sub(alert.Timestamp) > 24*time.Hour {
			sm.logger.Infof("Alert %s has been open for more than 24 hours", alert.ID)
		}
		
		// Check for critical alerts
		if alert.Severity == SecuritySeverityCritical {
			sm.logger.Infof("Critical alert %s requires immediate attention", alert.ID)
		}
	}
}

// initializeDefaultRules initializes default security rules
func (sm *SecurityMonitor) initializeDefaultRules() error {
	// Create default file access rule
	fileAccessRule := &SecurityRule{
		ID:          "default-file-access",
		Name:        "Default File Access",
		Description: "Default file access security rule",
		Category:    SecurityCategoryFileAccess,
		Severity:    SecuritySeverityMedium,
		Pattern:     "^/etc/passwd$|^/etc/shadow$|^/root/",
		Type:        SecurityRuleTypeRegex,
		Action:      SecurityActionAlert,
		Enabled:     true,
		Priority:    1,
		Sessions:    []string{},
		CreationTime: time.Now(),
		LastModified: time.Now(),
		Metadata:    map[string]string{"type": "default"},
	}

	// Create default network rule
	networkRule := &SecurityRule{
		ID:          "default-network",
		Name:        "Default Network",
		Description: "Default network security rule",
		Category:    SecurityCategoryNetwork,
		Severity:    SecuritySeverityMedium,
		Pattern:     "^(10\\.0\\.|192\\.168\\.|172\\.(1[6-9]|2[0-9]|3[01])\\.)",
		Type:        SecurityRuleTypeRegex,
		Action:      SecurityActionAlert,
		Enabled:     true,
		Priority:    1,
		Sessions:    []string{},
		CreationTime: time.Now(),
		LastModified: time.Now(),
		Metadata:    map[string]string{"type": "default"},
	}

	// Create default command rule
	commandRule := &SecurityRule{
		ID:          "default-command",
		Name:        "Default Command",
		Description: "Default command security rule",
		Category:    SecurityCategoryCommand,
		Severity:    SecuritySeverityHigh,
		Pattern:     "^(rm -rf /|chmod 777|chown root:root)",
		Type:        SecurityRuleTypeRegex,
		Action:      SecurityActionBlock,
		Enabled:     true,
		Priority:    1,
		Sessions:    []string{},
		CreationTime: time.Now(),
		LastModified: time.Now(),
		Metadata:    map[string]string{"type": "default"},
	}

	// Store default rules
	sm.mutex.Lock()
	sm.securityRules[fileAccessRule.ID] = fileAccessRule
	sm.securityRules[networkRule.ID] = networkRule
	sm.securityRules[commandRule.ID] = commandRule
	sm.mutex.Unlock()

	return nil
}

// validateSecurityRequest validates a security request
func (sm *SecurityMonitor) validateSecurityRequest(request *SecurityRequest) error {
	// Validate name
	if request.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}

	// Validate description
	if request.Description == "" {
		return fmt.Errorf("description cannot be empty")
	}

	// Validate category
	switch request.Category {
	case SecurityCategoryFileAccess, SecurityCategoryNetwork, SecurityCategoryProcess, SecurityCategorySystem, SecurityCategoryCommand, SecurityCategoryResource, SecurityCategoryPrivilege:
		// Valid category
	default:
		return fmt.Errorf("invalid security category: %s", request.Category)
	}

	// Validate severity
	switch request.Severity {
	case SecuritySeverityLow, SecuritySeverityMedium, SecuritySeverityHigh, SecuritySeverityCritical:
		// Valid severity
	default:
		return fmt.Errorf("invalid security severity: %s", request.Severity)
	}

	// Validate pattern
	if request.Pattern == "" {
		return fmt.Errorf("pattern cannot be empty")
	}

	// Validate type
	switch request.Type {
	case SecurityRuleTypeRegex, SecurityRuleTypeContains, SecurityRuleTypePath, SecurityRuleTypeCommand, SecurityRuleTypeNetwork, SecurityRuleTypeResource:
		// Valid type
	default:
		return fmt.Errorf("invalid security rule type: %s", request.Type)
	}

	// Validate action
	switch request.Action {
	case SecurityActionLog, SecurityActionAlert, SecurityActionBlock, SecurityActionThrottle, SecurityActionSuspend, SecurityActionTerminate:
		// Valid action
	default:
		return fmt.Errorf("invalid security action: %s", request.Action)
	}

	// Validate priority
	if request.Priority < 0 {
		return fmt.Errorf("invalid priority: %d", request.Priority)
	}

	// Validate regex pattern if type is regex
	if request.Type == SecurityRuleTypeRegex {
		if _, err := regexp.Compile(request.Pattern); err != nil {
			return fmt.Errorf("invalid regex pattern: %w", err)
		}
	}

	return nil
}

// validateSecurityEvent validates a security event
func (sm *SecurityMonitor) validateSecurityEvent(event *SecurityEvent) error {
	// Validate ID
	if event.ID == "" {
		return fmt.Errorf("event ID cannot be empty")
	}

	// Validate session ID
	if event.SessionID == "" {
		return fmt.Errorf("session ID cannot be empty")
	}

	// Validate container ID
	if event.ContainerID == "" {
		return fmt.Errorf("container ID cannot be empty")
	}

	// Validate rule ID
	if event.RuleID == "" {
		return fmt.Errorf("rule ID cannot be empty")
	}

	// Validate category
	switch event.Category {
	case SecurityCategoryFileAccess, SecurityCategoryNetwork, SecurityCategoryProcess, SecurityCategorySystem, SecurityCategoryCommand, SecurityCategoryResource, SecurityCategoryPrivilege:
		// Valid category
	default:
		return fmt.Errorf("invalid security category: %s", event.Category)
	}

	// Validate severity
	switch event.Severity {
	case SecuritySeverityLow, SecuritySeverityMedium, SecuritySeverityHigh, SecuritySeverityCritical:
		// Valid severity
	default:
		return fmt.Errorf("invalid security severity: %s", event.Severity)
	}

	// Validate message
	if event.Message == "" {
		return fmt.Errorf("message cannot be empty")
	}

	return nil
}

// matchesPattern checks if an event matches a rule pattern
func (sm *SecurityMonitor) matchesPattern(event *SecurityEvent, rule *SecurityRule) bool {
	switch rule.Type {
	case SecurityRuleTypeRegex:
		// Compile regex pattern
		re, err := regexp.Compile(rule.Pattern)
		if err != nil {
			sm.logger.Errorf("Failed to compile regex pattern for rule %s: %v", rule.ID, err)
			return false
		}
		
		// Check if pattern matches event message
		return re.MatchString(event.Message)
		
	case SecurityRuleTypeContains:
		// Check if pattern is contained in event message
		return strings.Contains(event.Message, rule.Pattern)
		
	case SecurityRuleTypePath:
		// Check if event message contains the path pattern
		return strings.Contains(event.Message, rule.Pattern)
		
	case SecurityRuleTypeCommand:
		// Check if event message contains the command pattern
		return strings.Contains(event.Message, rule.Pattern)
		
	default:
		return false
	}
}

// takeSecurityAction takes a security action
func (sm *SecurityMonitor) takeSecurityAction(event *SecurityEvent, rule *SecurityRule) (SecurityAction, error) {
	switch rule.Action {
	case SecurityActionLog:
		sm.logger.Infof("Security event logged: %s for session %s, rule %s", event.ID, event.SessionID, rule.ID)
		return SecurityActionLog, nil
		
	case SecurityActionAlert:
		// Alert is already created by the caller
		return SecurityActionAlert, nil
		
	case SecurityActionBlock:
		// Block the operation
		if err := sm.dockerMgr.BlockContainerOperation(context.Background(), event.ContainerID, event.Details["operation"]); err != nil {
			return SecurityActionLog, fmt.Errorf("failed to block container operation: %w", err)
		}
		return SecurityActionBlock, nil
		
	case SecurityActionThrottle:
		// Throttle the container
		if err := sm.dockerMgr.ThrottleContainer(context.Background(), event.ContainerID); err != nil {
			return SecurityActionLog, fmt.Errorf("failed to throttle container: %w", err)
		}
		return SecurityActionThrottle, nil
		
	case SecurityActionSuspend:
		// Suspend the container
		if err := sm.dockerMgr.SuspendContainer(context.Background(), event.ContainerID); err != nil {
			return SecurityActionLog, fmt.Errorf("failed to suspend container: %w", err)
		}
		return SecurityActionSuspend, nil
		
	case SecurityActionTerminate:
		// Terminate the container
		if err := sm.dockerMgr.TerminateContainer(context.Background(), event.ContainerID); err != nil {
			return SecurityActionLog, fmt.Errorf("failed to terminate container: %w", err)
		}
		return SecurityActionTerminate, nil
		
	default:
		return SecurityActionLog, fmt.Errorf("unknown security action: %s", rule.Action)
	}
}

// generateRuleID generates a unique rule ID
func (sm *SecurityMonitor) generateRuleID() string {
	return fmt.Sprintf("rule-%d", time.Now().UnixNano())
}

// generateAlertID generates a unique alert ID
func (sm *SecurityMonitor) generateAlertID() string {
	return fmt.Sprintf("alert-%d", time.Now().UnixNano())
}

// GetSecurityStats gets statistics about security rules and alerts
func (sm *SecurityMonitor) GetSecurityStats() map[string]interface{} {
	stats := make(map[string]interface{})

	// Total rule count
	sm.mutex.RLock()
	stats["totalRules"] = len(sm.securityRules)
	
	// Rule count by category
	statsByCategory := make(map[string]int)
	for _, rule := range sm.securityRules {
		statsByCategory[string(rule.Category)]++
	}
	stats["rulesByCategory"] = statsByCategory
	
	// Rule count by severity
	statsBySeverity := make(map[string]int)
	for _, rule := range sm.securityRules {
		statsBySeverity[string(rule.Severity)]++
	}
	stats["rulesBySeverity"] = statsBySeverity
	
	// Rule count by action
	statsByAction := make(map[string]int)
	for _, rule := range sm.securityRules {
		statsByAction[string(rule.Action)]++
	}
	stats["rulesByAction"] = statsByAction
	
	// Rule count by state
	enabledCount := 0
	disabledCount := 0
	for _, rule := range sm.securityRules {
		if rule.Enabled {
			enabledCount++
		} else {
			disabledCount++
		}
	}
	stats["enabledRules"] = enabledCount
	stats["disabledRules"] = disabledCount
	
	// Total trigger count
	totalTriggers := 0
	for _, rule := range sm.securityRules {
		totalTriggers += rule.TriggerCount
	}
	stats["totalTriggers"] = totalTriggers
	
	// Total alert count
	stats["totalAlerts"] = len(sm.alerts)
	
	// Alert count by status
	alertsByStatus := make(map[string]int)
	for _, alert := range sm.alerts {
		alertsByStatus[string(alert.Status)]++
	}
	stats["alertsByStatus"] = alertsByStatus
	
	// Alert count by severity
	alertsBySeverity := make(map[string]int)
	for _, alert := range sm.alerts {
		alertsBySeverity[string(alert.Severity)]++
	}
	stats["alertsBySeverity"] = alertsBySeverity
	
	sm.mutex.RUnlock()

	return stats
}