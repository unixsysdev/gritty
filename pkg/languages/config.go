// Package languages provides comprehensive language configuration management for the MCP sandbox.
// This package implements loading, validation, and management of programming language configurations
// used for creating Docker-based sandbox environments. It includes support for language detection,
// configuration validation, default value assignment, and query operations for language features.
package languages

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/logging"
)

// LanguageConfig represents comprehensive configuration for a programming language.
// This struct stores all necessary information for creating and managing Docker-based
// sandbox environments for a specific programming language. It includes Docker
// configuration, execution parameters, resource limits, and metadata about the language.
//
// TODO: Add support for language toolchains and build systems configuration
type LanguageConfig struct {
	Name            string            `json:"name"`            // Human-readable name of the programming language
	Version         string            `json:"version"`         // Version of the language runtime or compiler
	Dockerfile      string            `json:"dockerfile"`      // Path to the Dockerfile for building the sandbox image
	Image           string            `json:"image"`           // Name of the Docker image to use for the sandbox
	BuildArgs       map[string]string `json:"buildArgs"`       // Build arguments for Docker image construction
	Environment     map[string]string `json:"environment"`     // Environment variables to set in the container
	Commands        []string          `json:"commands"`        // Default commands for executing code in the language
	FileExtensions  []string          `json:"fileExtensions"`  // File extensions associated with the language
	Dependencies    []string          `json:"dependencies"`    // Required dependencies or packages for the language
	ResourceLimits  ResourceLimits    `json:"resourceLimits"`  // Resource limits for containers running the language
	Timeout         int               `json:"timeout"`         // Default timeout for code execution in seconds
	Enabled         bool              `json:"enabled"`         // Whether the language is enabled and available for use
	Description     string            `json:"description"`     // Human-readable description of the language
	Tags            []string          `json:"tags"`            // Tags for categorizing and searching languages
	Author          string            `json:"author"`          // Author or maintainer of the language configuration
	Homepage        string            `json:"homepage"`        // Homepage URL for the language or project
	Documentation   string            `json:"documentation"`   // URL to the language documentation
	Examples        []Example         `json:"examples"`        // Code examples demonstrating language usage
}

// ResourceLimits represents configurable resource limits for a programming language.
// This struct defines the resource boundaries that containers running a specific
// programming language must operate within. These limits are enforced by the
// Docker daemon and help ensure fair resource allocation across containers.
//
// TODO: Add support for GPU limits and custom resource constraints
type ResourceLimits struct {
	CPUShares      int64   `json:"cpuShares"`      // CPU shares (relative weight, 0-1024)
	Memory         int64   `json:"memory"`         // Memory limit in bytes
	MemorySwap     int64   `json:"memorySwap"`     // Memory + swap limit in bytes (-1 for unlimited)
	CPUQuota       int64   `json:"cpuQuota"`       // CPU quota in microseconds
	CPUPeriod      int64   `json:"cpuPeriod"`      // CPU period in microseconds
	BlkioWeight    uint16  `json:"blkioWeight"`    // Block I/O weight (10-1000)
	PIDsLimit      int64   `json:"pidsLimit"`      // Maximum number of processes
	MaxCPUUsage    float64 `json:"maxCPUUsage"`    // Maximum CPU usage percentage for alerting (0-100)
	MaxMemoryUsage float64 `json:"maxMemoryUsage"` // Maximum memory usage percentage for alerting (0-100)
	MaxPIDs        int64   `json:"maxPIDs"`        // Maximum number of processes for alerting
}

// Example represents a code example for a programming language.
// This struct stores sample code that demonstrates how to use a specific
// programming language in the sandbox environment. Examples can be used
// for testing, documentation, and as templates for users.
//
// TODO: Add support for example input/output pairs and expected results
type Example struct {
	Name        string   `json:"name"`        // Name or title of the example
	Description string   `json:"description"` // Description of what the example demonstrates
	Code        string   `json:"code"`        // Source code for the example
	Command     string   `json:"command"`     // Command to execute the example code
	Tags        []string `json:"tags"`        // Tags for categorizing and searching examples
}

// LanguageConfigLoader handles loading and managing language configurations.
// This struct provides methods for loading language configurations from the
// sandboxes directory, validating them, and querying language information.
// It maintains a thread-safe cache of loaded configurations for efficient access.
//
// TODO: Add support for hot-reload and configuration change notifications
type LanguageConfigLoader struct {
	config      *config.SandboxConfig  // Sandbox configuration settings
	logger      *logging.Logger       // Logger for configuration operations
	configs     map[string]*LanguageConfig // Cache of loaded language configurations
	mutex       sync.RWMutex          // Mutex for thread-safe configuration access
}

// NewLanguageConfigLoader creates and initializes a new LanguageConfigLoader instance.
// This function sets up a LanguageConfigLoader with the provided configuration and
// logger, then attempts to load all language configurations from the sandboxes
// directory. The loader maintains a cache of configurations for efficient access.
//
// Parameters:
//   - cfg: Sandbox configuration containing paths and settings
//   - logger: Logger for recording configuration operations and errors
//
// Returns:
//   - *LanguageConfigLoader: Initialized language configuration loader instance
func NewLanguageConfigLoader(cfg *config.SandboxConfig, logger *logging.Logger) *LanguageConfigLoader {
	// Initialize language configuration loader with dependencies
	// TODO: Add support for custom configuration directories and search paths
	lcl := &LanguageConfigLoader{
		config:  cfg,
		logger:  logger,
		configs: make(map[string]*LanguageConfig),
	}

	// Attempt to load all language configurations from sandboxes directory
	// TODO: Add support for graceful degradation on partial load failures
	if err := lcl.LoadConfigs(); err != nil {
		logger.Errorf("Failed to load language configurations: %v", err)
	} else {
		logger.Infof("Loaded %d language configurations", len(lcl.configs))
	}

	return lcl
}

// LoadConfigs loads all language configurations from the sandboxes directory.
// This method scans the sandboxes directory for language subdirectories and
// attempts to load the configuration file (config.json) from each one.
// It handles errors gracefully by logging warnings for individual failures.
//
// Returns:
//   - error: Error if the sandboxes directory cannot be accessed
func (lcl *LanguageConfigLoader) LoadConfigs() error {
	lcl.logger.Infof("Loading language configurations from %s", lcl.config.SandboxesPath)

	// Verify that the sandboxes directory exists and is accessible
	// TODO: Add support for automatic directory creation with default configurations
	if _, err := os.Stat(lcl.config.SandboxesPath); os.IsNotExist(err) {
		return fmt.Errorf("sandboxes directory does not exist: %s", lcl.config.SandboxesPath)
	}

	// Read all entries in the sandboxes directory
	// TODO: Add support for recursive directory scanning and nested configurations
	entries, err := ioutil.ReadDir(lcl.config.SandboxesPath)
	if err != nil {
		return fmt.Errorf("failed to read sandboxes directory: %w", err)
	}

	// Process each directory and attempt to load its configuration
	// TODO: Add support for concurrent configuration loading with goroutine pool
	for _, entry := range entries {
		if entry.IsDir() {
			languageName := entry.Name()
			if err := lcl.LoadConfig(languageName); err != nil {
				lcl.logger.Warnf("Failed to load config for language %s: %v", languageName, err)
			}
		}
	}

	lcl.logger.Infof("Loaded %d language configurations", len(lcl.configs))
	return nil
}

// LoadConfig loads and validates configuration for a specific language.
// This method reads the configuration file for a specific language from the
// sandboxes directory, parses it as JSON, validates it, sets default values,
// and stores it in the configuration cache.
//
// Parameters:
//   - languageName: Name of the language to load configuration for
//
// Returns:
//   - error: Error if loading or validating the configuration fails
func (lcl *LanguageConfigLoader) LoadConfig(languageName string) error {
	lcl.logger.Debugf("Loading configuration for language: %s", languageName)

	// Construct the full path to the language's configuration file
	// TODO: Add support for custom configuration file names and paths
	configPath := filepath.Join(lcl.config.SandboxesPath, languageName, "config.json")

	// Verify that the configuration file exists
	// TODO: Add support for configuration file generation from templates
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("config file does not exist: %s", configPath)
	}

	// Read the entire configuration file into memory
	// TODO: Add support for streaming JSON parsing for large configuration files
	data, err := ioutil.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse the JSON data into a LanguageConfig struct
	// TODO: Add support for schema validation and detailed error reporting
	var config LanguageConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate the parsed configuration for required fields and valid values
	// TODO: Add support for custom validation rules per language type
	if err := lcl.validateConfig(&config); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Apply default values for any missing or zero-value configuration fields
	// TODO: Add support for language-specific default value overrides
	lcl.setDefaults(&config, languageName)

	// Store the validated configuration in the thread-safe cache
	// TODO: Add support for configuration versioning and change tracking
	lcl.mutex.Lock()
	lcl.configs[languageName] = &config
	lcl.mutex.Unlock()

	lcl.logger.Debugf("Loaded configuration for language: %s", languageName)
	return nil
}

// ReloadConfig reloads and updates configuration for a specific language.
// This method provides a convenient way to refresh a language configuration
// without having to restart the application. It uses the existing LoadConfig
// method to read and validate the updated configuration file.
//
// Parameters:
//   - languageName: Name of the language to reload configuration for
//
// Returns:
//   - error: Error if reloading the configuration fails
func (lcl *LanguageConfigLoader) ReloadConfig(languageName string) error {
	lcl.logger.Debugf("Reloading configuration for language: %s", languageName)

	// Load and validate the updated configuration file
	// TODO: Add support for comparing old and new configurations
	if err := lcl.LoadConfig(languageName); err != nil {
		return err
	}

	lcl.logger.Debugf("Reloaded configuration for language: %s", languageName)
	return nil
}

// GetConfig retrieves the configuration for a specific language.
// This method provides thread-safe access to cached language configurations.
// It uses a read lock to allow concurrent access without blocking other readers.
//
// Parameters:
//   - languageName: Name of the language to get configuration for
//
// Returns:
//   - *LanguageConfig: Language configuration if found
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetConfig(languageName string) (*LanguageConfig, error) {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for configuration caching with TTL
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Retrieve configuration from cache
	// TODO: Add support for automatic configuration loading on cache miss
	config, exists := lcl.configs[languageName]
	if !exists {
		return nil, fmt.Errorf("configuration not found for language: %s", languageName)
	}

	return config, nil
}

// GetAllConfigs returns a copy of all loaded language configurations.
// This method provides thread-safe access to all cached language configurations
// by creating a copy of the internal configuration map. This prevents
// external modifications to the internal cache.
//
// Returns:
//   - map[string]*LanguageConfig: Copy of all language configurations
func (lcl *LanguageConfigLoader) GetAllConfigs() map[string]*LanguageConfig {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for filtered and sorted configuration lists
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Create a copy of the configuration map to prevent external modifications
	// TODO: Add support for deep copying to prevent configuration mutation
	configs := make(map[string]*LanguageConfig)
	for k, v := range lcl.configs {
		configs[k] = v
	}

	return configs
}

// GetEnabledConfigs returns a copy of all enabled language configurations.
// This method provides thread-safe access to only the language configurations
// that have the Enabled flag set to true. It creates a copy of the filtered
// configurations to prevent external modifications to the internal cache.
//
// Returns:
//   - map[string]*LanguageConfig: Copy of enabled language configurations
func (lcl *LanguageConfigLoader) GetEnabledConfigs() map[string]*LanguageConfig {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for filtered configurations by additional criteria
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Create a copy of only enabled configurations
	// TODO: Add support for deep copying to prevent configuration mutation
	configs := make(map[string]*LanguageConfig)
	for k, v := range lcl.configs {
		if v.Enabled {
			configs[k] = v
		}
	}

	return configs
}

// GetConfigsByTag returns configurations for languages that have a specific tag.
// This method searches through all language configurations and returns those that
// contain the specified tag in their Tags list. It provides a way to categorize
// and filter languages by their associated tags.
//
// Parameters:
//   - tag: Tag to search for in language configurations
//
// Returns:
//   - map[string]*LanguageConfig: Language configurations that have the specified tag
func (lcl *LanguageConfigLoader) GetConfigsByTag(tag string) map[string]*LanguageConfig {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for multi-tag filtering with logical operators
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Find configurations that contain the specified tag
	// TODO: Add support for case-insensitive tag matching
	configs := make(map[string]*LanguageConfig)
	for k, v := range lcl.configs {
		for _, t := range v.Tags {
			if t == tag {
				configs[k] = v
				break
			}
		}
	}

	return configs
}

// GetConfigsByExtension returns configurations for languages that support a specific file extension.
// This method searches through all language configurations and returns those that include
// the specified file extension in their FileExtensions list. This is useful for determining
// which languages can handle files with a particular extension.
//
// Parameters:
//   - extension: File extension to search for in language configurations
//
// Returns:
//   - map[string]*LanguageConfig: Language configurations that support the specified extension
func (lcl *LanguageConfigLoader) GetConfigsByExtension(extension string) map[string]*LanguageConfig {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for multiple extension matching with logical operators
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Find configurations that support the specified file extension
	// TODO: Add support for case-insensitive extension matching
	configs := make(map[string]*LanguageConfig)
	for k, v := range lcl.configs {
		for _, ext := range v.FileExtensions {
			if ext == extension {
				configs[k] = v
				break
			}
		}
	}

	return configs
}

// DetectLanguage determines the appropriate programming language based on a file's extension.
// This method extracts the file extension from the given filename and searches for a
// language configuration that supports this extension. It's commonly used to automatically
// select the correct language environment for executing code.
//
// Parameters:
//   - filename: Name of the file to detect the language for
//
// Returns:
//   - string: Name of the detected language if found
//   - error: Error if no language supports the file's extension or no extension is found
func (lcl *LanguageConfigLoader) DetectLanguage(filename string) (string, error) {
	// Extract the file extension from the filename
	// TODO: Add support for complex filename patterns and multiple extensions
	ext := filepath.Ext(filename)
	if ext == "" {
		return "", fmt.Errorf("no file extension found")
	}

	// Remove the leading dot from the extension for comparison
	// TODO: Add support for extension normalization and aliasing
	ext = strings.TrimPrefix(ext, ".")

	// Search for a language configuration that supports this extension
	// TODO: Add support for extension priority and conflict resolution
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	for languageName, config := range lcl.configs {
		for _, configExt := range config.FileExtensions {
			if configExt == ext {
				return languageName, nil
			}
		}
	}

	return "", fmt.Errorf("no language found for extension: %s", ext)
}

// IsConfigExists checks if a configuration exists for a specific language.
// This method provides thread-safe access to check whether a configuration
// has been loaded for the specified language. It's useful for validating
// language names before attempting to retrieve or use configurations.
//
// Parameters:
//   - languageName: Name of the language to check for configuration existence
//
// Returns:
//   - bool: True if configuration exists, false otherwise
func (lcl *LanguageConfigLoader) IsConfigExists(languageName string) bool {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for configuration validation in addition to existence check
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Check if configuration exists in the cache
	// TODO: Add support for automatic configuration loading on miss
	_, exists := lcl.configs[languageName]
	return exists
}

// IsLanguageEnabled checks if a language is enabled and available for use.
// This method verifies both the existence of a language configuration and
// its enabled status. It's commonly used to determine whether a language
// can be used for creating sandbox environments.
//
// Parameters:
//   - languageName: Name of the language to check enabled status for
//
// Returns:
//   - bool: True if language exists and is enabled, false otherwise
func (lcl *LanguageConfigLoader) IsLanguageEnabled(languageName string) bool {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for permission-based language access control
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Check if configuration exists and is enabled
	// TODO: Add support for conditional language enabling based on system resources
	config, exists := lcl.configs[languageName]
	if !exists {
		return false
	}

	return config.Enabled
}

// EnableLanguage enables a language configuration for use in sandbox environments.
// This method sets the Enabled flag of a language configuration to true, making
// the language available for creating Docker-based sandbox environments. It requires
// an existing configuration for the specified language.
//
// Parameters:
//   - languageName: Name of the language to enable
//
// Returns:
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) EnableLanguage(languageName string) error {
	// Acquire write lock for thread-safe configuration modification
	// TODO: Add support for event notifications when languages are enabled
	lcl.mutex.Lock()
	defer lcl.mutex.Unlock()

	// Verify that configuration exists for the specified language
	// TODO: Add support for automatic configuration loading if not present
	config, exists := lcl.configs[languageName]
	if !exists {
		return fmt.Errorf("configuration not found for language: %s", languageName)
	}

	// Enable the language configuration
	// TODO: Add support for validation before enabling (e.g., Docker image availability)
	config.Enabled = true
	lcl.logger.Infof("Enabled language: %s", languageName)
	return nil
}

// DisableLanguage disables a language configuration, making it unavailable for use.
// This method sets the Enabled flag of a language configuration to false, preventing
// the language from being used for creating Docker-based sandbox environments. It
// requires an existing configuration for the specified language.
//
// Parameters:
//   - languageName: Name of the language to disable
//
// Returns:
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) DisableLanguage(languageName string) error {
	// Acquire write lock for thread-safe configuration modification
	// TODO: Add support for graceful language shutdown when disabling
	lcl.mutex.Lock()
	defer lcl.mutex.Unlock()

	// Verify that configuration exists for the specified language
	// TODO: Add support for validation before disabling (e.g., active session check)
	config, exists := lcl.configs[languageName]
	if !exists {
		return fmt.Errorf("configuration not found for language: %s", languageName)
	}

	// Disable the language configuration
	// TODO: Add support for cleanup operations when disabling languages
	config.Enabled = false
	lcl.logger.Infof("Disabled language: %s", languageName)
	return nil
}

// validateConfig performs comprehensive validation of a language configuration.
// This method checks all required fields in a LanguageConfig struct to ensure they
// contain valid values. It validates the presence and format of essential fields
// like name, version, dockerfile path, image name, commands, and file extensions.
//
// Parameters:
//   - config: Language configuration to validate
//
// Returns:
//   - error: Error describing the validation failure, or nil if configuration is valid
func (lcl *LanguageConfigLoader) validateConfig(config *LanguageConfig) error {
	// Validate that language name is provided and non-empty
	// TODO: Add support for name format validation and reserved name checking
	if config.Name == "" {
		return fmt.Errorf("language name is required")
	}

	// Validate that language version is provided and non-empty
	// TODO: Add support for semantic versioning format validation
	if config.Version == "" {
		return fmt.Errorf("language version is required")
	}

	// Validate that Dockerfile path is provided and non-empty
	// TODO: Add support for Dockerfile path existence checking
	if config.Dockerfile == "" {
		return fmt.Errorf("dockerfile path is required")
	}

	// Validate that Docker image name is provided and non-empty
	// TODO: Add support for image name format validation and remote registry checking
	if config.Image == "" {
		return fmt.Errorf("image name is required")
	}

	// Validate that at least one command is provided for code execution
	// TODO: Add support for command format validation and template checking
	if len(config.Commands) == 0 {
		return fmt.Errorf("at least one command is required")
	}

	// Validate that at least one file extension is provided
	// TODO: Add support for extension format validation and conflict checking
	if len(config.FileExtensions) == 0 {
		return fmt.Errorf("at least one file extension is required")
	}

	// Validate that timeout is a positive value
	// TODO: Add support for timeout range validation based on system capabilities
	if config.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	return nil
}

// setDefaults applies sensible default values to a language configuration.
// This method sets default values for all fields in a LanguageConfig struct that
// are not already populated. It ensures that every configuration has valid
// values for all required fields, making the system more robust and user-friendly.
//
// Parameters:
//   - config: Language configuration to apply defaults to
//   - languageName: Name of the language, used as default name if not set
func (lcl *LanguageConfigLoader) setDefaults(config *LanguageConfig, languageName string) {
	// Set default language name from the parameter if not already provided
	// TODO: Add support for name normalization and case conversion
	if config.Name == "" {
		config.Name = languageName
	}

	// Set default version if not already provided
	// TODO: Add support for version detection from Dockerfile or image metadata
	if config.Version == "" {
		config.Version = "1.0.0"
	}

	// Initialize build arguments map if not provided
	// TODO: Add support for language-specific default build arguments
	if config.BuildArgs == nil {
		config.BuildArgs = make(map[string]string)
	}

	// Initialize environment variables map if not provided
	// TODO: Add support for language-specific default environment variables
	if config.Environment == nil {
		config.Environment = make(map[string]string)
	}

	// Initialize dependencies slice if not provided
	// TODO: Add support for automatic dependency detection and injection
	if config.Dependencies == nil {
		config.Dependencies = make([]string, 0)
	}

	// Set default resource limits if not already provided
	// TODO: Add support for system resource-aware default limits
	if config.ResourceLimits.CPUShares == 0 {
		config.ResourceLimits.CPUShares = 1024
	}
	if config.ResourceLimits.Memory == 0 {
		config.ResourceLimits.Memory = 512 * 1024 * 1024 // 512MB
	}
	if config.ResourceLimits.MemorySwap == 0 {
		config.ResourceLimits.MemorySwap = -1 // Unlimited
	}
	if config.ResourceLimits.CPUQuota == 0 {
		config.ResourceLimits.CPUQuota = 100000 // 100ms
	}
	if config.ResourceLimits.CPUPeriod == 0 {
		config.ResourceLimits.CPUPeriod = 100000 // 100ms
	}
	if config.ResourceLimits.BlkioWeight == 0 {
		config.ResourceLimits.BlkioWeight = 500
	}
	if config.ResourceLimits.PIDsLimit == 0 {
		config.ResourceLimits.PIDsLimit = 100
	}
	if config.ResourceLimits.MaxCPUUsage == 0 {
		config.ResourceLimits.MaxCPUUsage = 80.0 // 80%
	}
	if config.ResourceLimits.MaxMemoryUsage == 0 {
		config.ResourceLimits.MaxMemoryUsage = 90.0 // 90%
	}
	if config.ResourceLimits.MaxPIDs == 0 {
		config.ResourceLimits.MaxPIDs = 80
	}

	// Set default timeout if not already provided
	// TODO: Add support for dynamic timeout based on resource limits
	if config.Timeout == 0 {
		config.Timeout = 300 // 5 minutes
	}

	// Set language as enabled by default
	// TODO: Add support for conditional default enabling based on system capabilities
	config.Enabled = true

	// Initialize tags slice if not provided
	// TODO: Add support for automatic tag generation based on language characteristics
	if config.Tags == nil {
		config.Tags = make([]string, 0)
	}

	// Initialize examples slice if not provided
	// TODO: Add support for automatic example generation from language templates
	if config.Examples == nil {
		config.Examples = make([]Example, 0)
	}
}

// GetLanguageCount returns the total number of loaded language configurations.
// This method provides thread-safe access to count all language configurations
// that have been successfully loaded into the cache. It includes both enabled
// and disabled configurations in the count.
//
// Returns:
//   - int: Total number of loaded language configurations
func (lcl *LanguageConfigLoader) GetLanguageCount() int {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for filtered counting by various criteria
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Return the count of all loaded configurations
	// TODO: Add support for efficient counting without loading all configurations
	return len(lcl.configs)
}

// GetEnabledLanguageCount returns the number of enabled language configurations.
// This method provides thread-safe access to count only those language configurations
// that have the Enabled flag set to true. It's useful for determining how many
// languages are currently available for creating sandbox environments.
//
// Returns:
//   - int: Number of enabled language configurations
func (lcl *LanguageConfigLoader) GetEnabledLanguageCount() int {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for efficient counting without iterating all configurations
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Count only enabled configurations
	// TODO: Add support for counting by additional criteria (e.g., tags, resource requirements)
	count := 0
	for _, config := range lcl.configs {
		if config.Enabled {
			count++
		}
	}

	return count
}

// GetLanguageNames returns a list of all loaded language names.
// This method provides thread-safe access to retrieve the names of all language
// configurations that have been loaded into the cache. It includes both enabled
// and disabled language names in the returned list.
//
// Returns:
//   - []string: Slice containing all language names
func (lcl *LanguageConfigLoader) GetLanguageNames() []string {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for sorted and filtered name lists
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Collect all language names from the configuration cache
	// TODO: Add support for name normalization and case conversion
	names := make([]string, 0, len(lcl.configs))
	for name := range lcl.configs {
		names = append(names, name)
	}

	return names
}

// GetEnabledLanguageNames returns a list of enabled language names.
// This method provides thread-safe access to retrieve only the names of language
// configurations that have the Enabled flag set to true. It's useful for displaying
// available languages to users or for validation purposes.
//
// Returns:
//   - []string: Slice containing enabled language names
func (lcl *LanguageConfigLoader) GetEnabledLanguageNames() []string {
	// Acquire read lock for thread-safe configuration access
	// TODO: Add support for sorted and filtered name lists by various criteria
	lcl.mutex.RLock()
	defer lcl.mutex.RUnlock()

	// Collect only enabled language names from the configuration cache
	// TODO: Add support for name normalization and case conversion
	names := make([]string, 0, len(lcl.configs))
	for name, config := range lcl.configs {
		if config.Enabled {
			names = append(names, name)
		}
	}

	return names
}

// GetLanguageDescription retrieves the description of a specific language.
// This method uses the GetConfig method to retrieve the language configuration
// and then returns the Description field. It's useful for displaying human-readable
// descriptions of languages to users or for documentation purposes.
//
// Parameters:
//   - languageName: Name of the language to get description for
//
// Returns:
//   - string: Description of the specified language
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetLanguageDescription(languageName string) (string, error) {
	// Retrieve the language configuration
	// TODO: Add support for description caching and localization
	config, err := lcl.GetConfig(languageName)
	if err != nil {
		return "", err
	}

	// Return the description field from the configuration
	// TODO: Add support for default descriptions when not specified
	return config.Description, nil
}

// GetLanguageTags retrieves the tags associated with a specific language.
// This method uses the GetConfig method to retrieve the language configuration
// and then returns the Tags field. Tags are useful for categorizing, searching,
// and filtering languages based on characteristics like type, paradigm, or use case.
//
// Parameters:
//   - languageName: Name of the language to get tags for
//
// Returns:
//   - []string: Tags associated with the specified language
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetLanguageTags(languageName string) ([]string, error) {
	// Retrieve the language configuration
	// TODO: Add support for tag normalization and deduplication
	config, err := lcl.GetConfig(languageName)
	if err != nil {
		return nil, err
	}

	// Return the tags field from the configuration
	// TODO: Add support for automatic tag generation based on language characteristics
	return config.Tags, nil
}

// GetLanguageExamples retrieves the code examples for a specific language.
// This method uses the GetConfig method to retrieve the language configuration
// and then returns the Examples field. Examples demonstrate how to use the
// language in the sandbox environment and can be used for testing, documentation,
// or as templates for users.
//
// Parameters:
//   - languageName: Name of the language to get examples for
//
// Returns:
//   - []Example: Code examples for the specified language
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetLanguageExamples(languageName string) ([]Example, error) {
	// Retrieve the language configuration
	// TODO: Add support for example filtering by tags and complexity
	config, err := lcl.GetConfig(languageName)
	if err != nil {
		return nil, err
	}

	// Return the examples field from the configuration
	// TODO: Add support for example validation and execution testing
	return config.Examples, nil
}

// GetLanguageFileExtensions retrieves the file extensions associated with a specific language.
// This method uses the GetConfig method to retrieve the language configuration
// and then returns the FileExtensions field. File extensions are used to identify
// which language should be used for executing code based on file types.
//
// Parameters:
//   - languageName: Name of the language to get file extensions for
//
// Returns:
//   - []string: File extensions associated with the specified language
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetLanguageFileExtensions(languageName string) ([]string, error) {
	// Retrieve the language configuration
	// TODO: Add support for extension normalization and case conversion
	config, err := lcl.GetConfig(languageName)
	if err != nil {
		return nil, err
	}

	// Return the file extensions field from the configuration
	// TODO: Add support for extension validation and conflict detection
	return config.FileExtensions, nil
}

// GetLanguageCommands retrieves the execution commands for a specific language.
// This method uses the GetConfig method to retrieve the language configuration
// and then returns the Commands field. These commands are used to execute code
// in the sandbox environment for the specified language.
//
// Parameters:
//   - languageName: Name of the language to get commands for
//
// Returns:
//   - []string: Execution commands for the specified language
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetLanguageCommands(languageName string) ([]string, error) {
	// Retrieve the language configuration
	// TODO: Add support for command template processing and parameter substitution
	config, err := lcl.GetConfig(languageName)
	if err != nil {
		return nil, err
	}

	// Return the commands field from the configuration
	// TODO: Add support for command validation and syntax checking
	return config.Commands, nil
}

// GetLanguageEnvironment retrieves the environment variables for a specific language.
// This method uses the GetConfig method to retrieve the language configuration
// and then returns the Environment field. These environment variables are set
// in the sandbox container when executing code for the specified language.
//
// Parameters:
//   - languageName: Name of the language to get environment variables for
//
// Returns:
//   - map[string]string: Environment variables for the specified language
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetLanguageEnvironment(languageName string) (map[string]string, error) {
	// Retrieve the language configuration
	// TODO: Add support for environment variable validation and expansion
	config, err := lcl.GetConfig(languageName)
	if err != nil {
		return nil, err
	}

	// Return the environment field from the configuration
	// TODO: Add support for environment variable inheritance and overriding
	return config.Environment, nil
}

// GetLanguageResourceLimits retrieves the resource limits for a specific language.
// This method uses the GetConfig method to retrieve the language configuration
// and then returns the ResourceLimits field. These limits define the resource
// boundaries for containers running code in the specified language.
//
// Parameters:
//   - languageName: Name of the language to get resource limits for
//
// Returns:
//   - ResourceLimits: Resource limits for the specified language
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetLanguageResourceLimits(languageName string) (ResourceLimits, error) {
	// Retrieve the language configuration
	// TODO: Add support for dynamic resource limit adjustment based on system capabilities
	config, err := lcl.GetConfig(languageName)
	if err != nil {
		return ResourceLimits{}, err
	}

	// Return the resource limits field from the configuration
	// TODO: Add support for resource limit validation and system compatibility checking
	return config.ResourceLimits, nil
}

// GetLanguageTimeout retrieves the execution timeout for a specific language.
// This method uses the GetConfig method to retrieve the language configuration
// and then returns the Timeout field. This timeout defines the maximum execution
// time for code running in the sandbox environment for the specified language.
//
// Parameters:
//   - languageName: Name of the language to get timeout for
//
// Returns:
//   - int: Timeout in seconds for the specified language
//   - error: Error if no configuration exists for the specified language
func (lcl *LanguageConfigLoader) GetLanguageTimeout(languageName string) (int, error) {
	// Retrieve the language configuration
	// TODO: Add support for dynamic timeout adjustment based on code complexity
	config, err := lcl.GetConfig(languageName)
	if err != nil {
		return 0, err
	}

	// Return the timeout field from the configuration
	// TODO: Add support for timeout validation and range checking
	return config.Timeout, nil
}