// Package languages provides runtime management for programming language environments.
// This package implements the LanguageRegistry, which manages the lifecycle of language
// environments including Docker image management, container tracking, and runtime statistics.
// It works in conjunction with the config package to provide a complete language management system.
package languages

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-sandbox-mcp/pkg/config"
	"github.com/go-sandbox-mcp/pkg/docker"
	"github.com/go-sandbox-mcp/pkg/logging"
	"github.com/go-sandbox-mcp/pkg/metrics"
)

// Language represents a programming language with its configuration and runtime state.
// This struct maintains the dynamic state of a language environment including its
// configuration, Docker image ID, usage statistics, and active containers. It provides
// thread-safe access to language-specific runtime information.
//
// TODO: Add support for language health checks and status monitoring
type Language struct {
	Name           string                     // Name of the programming language
	Config         *LanguageConfig           // Configuration for the language environment
	ImageID        string                     // Docker image ID for the language environment
	LastUsed       time.Time                  // Timestamp of the last usage of this language
	UsageCount     int                        // Number of times this language has been used
	Containers     map[string]bool           // Map tracking active containers for this language
	Mutex          sync.RWMutex              // Mutex for thread-safe access to language state
}

// LanguageRegistry manages all supported programming languages and their runtime state.
// This struct provides a centralized registry for managing language environments,
// including initialization of Docker images, tracking container usage, and maintaining
// language statistics. It serves as the primary interface for language operations in the MCP sandbox.
//
// TODO: Add support for dynamic language discovery and plugin system
type LanguageRegistry struct {
	configLoader  *LanguageConfigLoader      // Configuration loader for language settings
	dockerClient  *docker.DockerClient      // Docker client for container operations
	imageManager  *docker.ImageManager      // Image manager for Docker image operations
	config        *config.SandboxConfig     // Sandbox configuration settings
	logger        *logging.Logger           // Logger for registry operations
	metrics       *metrics.MetricsCollector // Metrics collector for language statistics
	languages     map[string]*Language      // Cache of initialized language environments
	mutex         sync.RWMutex              // Mutex for thread-safe access to the registry
}

// NewLanguageRegistry creates and initializes a new LanguageRegistry instance.
// This function sets up a LanguageRegistry with all required dependencies and
// initializes all enabled language environments. It creates the registry,
// initializes language configurations, and builds or pulls Docker images for each language.
//
// Parameters:
//   - configLoader: Language configuration loader for retrieving language settings
//   - dockerClient: Docker client for container operations
//   - imageManager: Image manager for Docker image operations
//   - cfg: Sandbox configuration containing paths and settings
//   - logger: Logger for recording registry operations and errors
//   - metrics: Metrics collector for tracking language usage statistics
//
// Returns:
//   - *LanguageRegistry: Initialized language registry instance
func NewLanguageRegistry(
	configLoader *LanguageConfigLoader,
	dockerClient *docker.DockerClient,
	imageManager *docker.ImageManager,
	cfg *config.SandboxConfig,
	logger *logging.Logger,
	metrics *metrics.MetricsCollector,
) *LanguageRegistry {
	// Initialize language registry with all required dependencies
	// TODO: Add support for registry configuration options and customization
	lr := &LanguageRegistry{
		configLoader: configLoader,
		dockerClient: dockerClient,
		imageManager: imageManager,
		config:       cfg,
		logger:       logger,
		metrics:      metrics,
		languages:    make(map[string]*Language),
	}

	// Initialize all enabled language environments
	// TODO: Add support for graceful degradation on partial initialization failures
	if err := lr.InitializeLanguages(); err != nil {
		logger.Errorf("Failed to initialize languages: %v", err)
	} else {
		logger.Infof("Initialized %d languages", len(lr.languages))
	}

	return lr
}

// InitializeLanguages initializes all enabled language environments from configuration.
// This method retrieves all enabled language configurations and initializes each one
// by creating Docker images and setting up runtime state. It handles initialization
// failures gracefully by logging warnings for individual languages that fail to initialize.
//
// Returns:
//   - error: Error if critical initialization steps fail (individual language failures are logged as warnings)
func (lr *LanguageRegistry) InitializeLanguages() error {
	lr.logger.Info("Initializing languages")

	// Retrieve all enabled language configurations from the configuration loader
	// TODO: Add support for selective initialization based on system resources
	configs := lr.configLoader.GetEnabledConfigs()

	// Initialize each language environment individually
	// TODO: Add support for concurrent language initialization with goroutine pool
	for name, config := range configs {
		if err := lr.InitializeLanguage(name, config); err != nil {
			lr.logger.Warnf("Failed to initialize language %s: %v", name, err)
		}
	}

	lr.logger.Infof("Initialized %d languages", len(lr.languages))
	return nil
}

// InitializeLanguage initializes a specific language environment.
// This method creates a new Language instance with the provided configuration,
// builds or pulls the required Docker image, and adds the language to the registry.
// It sets up the initial runtime state for the language environment.
//
// Parameters:
//   - name: Name of the language to initialize
//   - config: Language configuration containing settings for the environment
//
// Returns:
//   - error: Error if language initialization fails (e.g., Docker image build failure)
func (lr *LanguageRegistry) InitializeLanguage(name string, config *LanguageConfig) error {
	lr.logger.Debugf("Initializing language: %s", name)

	// Create a new Language instance with the provided configuration
	// TODO: Add support for custom language initialization options
	language := &Language{
		Name:       name,
		Config:     config,
		Containers: make(map[string]bool),
		LastUsed:   time.Now(),
	}

	// Build or pull the Docker image for this language environment
	// TODO: Add support for image caching and version management
	imageID, err := lr.initializeLanguageImage(name, config)
	if err != nil {
		return fmt.Errorf("failed to initialize language image: %w", err)
	}

	language.ImageID = imageID

	// Store the initialized language in the registry
	// TODO: Add support for language initialization event notifications
	lr.mutex.Lock()
	lr.languages[name] = language
	lr.mutex.Unlock()

	lr.logger.Debugf("Initialized language: %s with image: %s", name, imageID)
	return nil
}

// initializeLanguageImage builds or pulls the Docker image for a language environment.
// This method checks if an image already exists for the language and uses it if available.
// If no image exists, it builds a new one using the Dockerfile from the language's
// sandbox directory. The image is tagged with the language name and version.
//
// Parameters:
//   - name: Name of the language to build the image for
//   - config: Language configuration containing Dockerfile and version information
//
// Returns:
//   - string: ID of the built or existing Docker image
//   - error: Error if image building or retrieval fails
func (lr *LanguageRegistry) initializeLanguageImage(name string, config *LanguageConfig) (string, error) {
	ctx := context.Background()

	// Check if a suitable image already exists for this language
	// TODO: Add support for image version compatibility checking
	if lr.imageManager.IsImageExistsForLanguage(name) {
		image, err := lr.imageManager.GetImageByLanguage(name)
		if err == nil {
			lr.logger.Debugf("Using existing image %s for language %s", image.ID, name)
			return image.ID, nil
		}
	}

	// Prepare image tags for the new Docker image
	// TODO: Add support for custom tagging strategies and registry pushing
	tags := []string{fmt.Sprintf("%s:%s", name, config.Version)}
	
	// Construct the build context path from the sandbox configuration
	// TODO: Add support for custom build contexts and remote Dockerfile sources
	contextPath := fmt.Sprintf("%s/%s", lr.config.SandboxesPath, name)
	
	// Prepare labels for the Docker image for identification and management
	// TODO: Add support for custom labels and metadata injection
	labels := map[string]string{
		"sandbox.language": name,
		"sandbox.version":  config.Version,
		"sandbox.managed":  "true",
	}

	// Build the Docker image using the image manager
	// TODO: Add support for build argument injection and build-time customization
	result, err := lr.imageManager.BuildImage(ctx, name, contextPath, config.Dockerfile, tags, labels, nil)
	if err != nil {
		return "", fmt.Errorf("failed to build image: %w", err)
	}

	// Check if the image build was successful
	// TODO: Add support for build failure recovery and alternative image sources
	if !result.Success {
		return "", fmt.Errorf("image build failed: %s", result.Error)
	}

	lr.logger.Infof("Built image %s for language %s", result.ImageID, name)
	return result.ImageID, nil
}

// GetLanguage retrieves a specific language environment by name.
// This method provides thread-safe access to language environments stored in the registry.
// It uses a read lock to allow concurrent access without blocking other readers.
//
// Parameters:
//   - name: Name of the language to retrieve
//
// Returns:
//   - *Language: Language environment if found
//   - error: Error if no language exists with the specified name
func (lr *LanguageRegistry) GetLanguage(name string) (*Language, error) {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for language caching with TTL
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Retrieve the language environment from the registry
	// TODO: Add support for automatic language loading on cache miss
	language, exists := lr.languages[name]
	if !exists {
		return nil, fmt.Errorf("language not found: %s", name)
	}

	return language, nil
}

// GetAllLanguages returns a copy of all language environments in the registry.
// This method provides thread-safe access to all language environments by creating
// a copy of the internal language map. This prevents external modifications to
// the internal registry state.
//
// Returns:
//   - map[string]*Language: Copy of all language environments in the registry
func (lr *LanguageRegistry) GetAllLanguages() map[string]*Language {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for filtered and sorted language lists
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Create a copy of the language map to prevent external modifications
	// TODO: Add support for deep copying to prevent language state mutation
	languages := make(map[string]*Language)
	for k, v := range lr.languages {
		languages[k] = v
	}

	return languages
}

// GetEnabledLanguages returns a copy of all enabled language environments.
// This method provides thread-safe access to only those language environments
// that have the Enabled flag set to true in their configuration. It creates a copy
// of the filtered language map to prevent external modifications to the registry.
//
// Returns:
//   - map[string]*Language: Copy of enabled language environments in the registry
func (lr *LanguageRegistry) GetEnabledLanguages() map[string]*Language {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for filtered languages by additional criteria
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Create a copy of only enabled language environments
	// TODO: Add support for deep copying to prevent language state mutation
	languages := make(map[string]*Language)
	for k, v := range lr.languages {
		if v.Config.Enabled {
			languages[k] = v
		}
	}

	return languages
}

// GetLanguagesByTag returns languages that have a specific tag in their configuration.
// This method provides thread-safe access to language environments filtered by tags.
// It searches through all language configurations and returns those that contain
// the specified tag. Tags are used to categorize languages by characteristics
// like "scripting", "compiled", "web", etc.
//
// Parameters:
//   - tag: Tag to search for in language configurations
//
// Returns:
//   - map[string]*Language: Copy of language environments with the specified tag
func (lr *LanguageRegistry) GetLanguagesByTag(tag string) map[string]*Language {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for case-insensitive tag matching and tag aliases
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Create a filtered map of languages with the specified tag
	// TODO: Add support for multi-tag filtering with AND/OR logic
	languages := make(map[string]*Language)
	for k, v := range lr.languages {
		for _, t := range v.Config.Tags {
			if t == tag {
				languages[k] = v
				break
			}
		}
	}

	return languages
}

// GetLanguagesByExtension returns languages that support a specific file extension.
// This method provides thread-safe access to language environments filtered by file extensions.
// It searches through all language configurations and returns those that support
// the specified file extension. File extensions are used to associate files with
// language environments for execution and analysis.
//
// Parameters:
//   - extension: File extension to search for (e.g., "go", "py", "js")
//
// Returns:
//   - map[string]*Language: Copy of language environments that support the specified extension
func (lr *LanguageRegistry) GetLanguagesByExtension(extension string) map[string]*Language {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for extension normalization (e.g., ".py" vs "py")
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Create a filtered map of languages with the specified extension
	// TODO: Add support for extension priority ranking when multiple languages support the same extension
	languages := make(map[string]*Language)
	for k, v := range lr.languages {
		for _, ext := range v.Config.FileExtensions {
			if ext == extension {
				languages[k] = v
				break
			}
		}
	}

	return languages
}

// DetectLanguage detects the programming language based on a filename's extension.
// This method delegates to the configuration loader's detection functionality,
// which analyzes the file extension and determines the most appropriate language.
// This is useful for automatically selecting the correct language environment
// when working with user-provided files.
//
// Parameters:
//   - filename: Name of the file to analyze for language detection
//
// Returns:
//   - string: Name of the detected language
//   - error: Error if no language is found for the file extension
func (lr *LanguageRegistry) DetectLanguage(filename string) (string, error) {
	// Delegate language detection to the configuration loader
	// TODO: Add support for content-based language detection in addition to extension-based detection
	return lr.configLoader.DetectLanguage(filename)
}

// RegisterContainer registers a Docker container with a language environment.
// This method associates a container with a language environment, updating the
// language's usage statistics and container tracking. It also increments the
// Docker image's reference count to prevent premature image removal.
//
// Parameters:
//   - languageName: Name of the language environment to associate with the container
//   - containerID: ID of the Docker container to register
//
// Returns:
//   - error: Error if the language is not found or container registration fails
func (lr *LanguageRegistry) RegisterContainer(languageName, containerID string) error {
	// Acquire write lock for thread-safe registry access
	// TODO: Add support for container metadata and custom registration options
	lr.mutex.Lock()
	defer lr.mutex.Unlock()

	// Retrieve the language environment from the registry
	// TODO: Add support for automatic language loading on cache miss
	language, exists := lr.languages[languageName]
	if !exists {
		return fmt.Errorf("language not found: %s", languageName)
	}

	// Update language state with container information and usage statistics
	// TODO: Add support for container initialization parameters and environment variables
	language.Mutex.Lock()
	language.Containers[containerID] = true
	language.UsageCount++
	language.LastUsed = time.Now()
	language.Mutex.Unlock()

	// Increment image reference count to prevent premature image removal
	// TODO: Add support for image reference counting with custom expiration policies
	if err := lr.imageManager.IncrementRefCount(language.ImageID); err != nil {
		lr.logger.Warnf("Failed to increment ref count for image %s: %v", language.ImageID, err)
	}

	lr.logger.Debugf("Registered container %s with language %s", containerID, languageName)
	return nil
}

// UnregisterContainer unregisters a Docker container from a language environment.
// This method removes the association between a container and a language environment,
// updating the language's container tracking. It also decrements the Docker image's
// reference count, potentially allowing for image removal if no longer referenced.
//
// Parameters:
//   - languageName: Name of the language environment to disassociate from the container
//   - containerID: ID of the Docker container to unregister
//
// Returns:
//   - error: Error if the language is not found or container unregistration fails
func (lr *LanguageRegistry) UnregisterContainer(languageName, containerID string) error {
	// Acquire write lock for thread-safe registry access
	// TODO: Add support for container cleanup and resource reclamation
	lr.mutex.Lock()
	defer lr.mutex.Unlock()

	// Retrieve the language environment from the registry
	// TODO: Add support for handling non-existent containers gracefully
	language, exists := lr.languages[languageName]
	if !exists {
		return fmt.Errorf("language not found: %s", languageName)
	}

	// Remove container from language tracking
	// TODO: Add support for container state validation before unregistration
	language.Mutex.Lock()
	if _, exists := language.Containers[containerID]; exists {
		delete(language.Containers, containerID)
	}
	language.Mutex.Unlock()

	// Decrement image reference count to potentially allow image removal
	// TODO: Add support for image reference counting with custom expiration policies
	if err := lr.imageManager.DecrementRefCount(language.ImageID); err != nil {
		lr.logger.Warnf("Failed to decrement ref count for image %s: %v", language.ImageID, err)
	}

	lr.logger.Debugf("Unregistered container %s from language %s", containerID, languageName)
	return nil
}

// GetLanguageContainers returns all Docker containers associated with a language environment.
// This method provides thread-safe access to the list of containers that are currently
// registered with the specified language environment. It returns a slice of container IDs
// that can be used for further container operations.
//
// Parameters:
//   - languageName: Name of the language environment to query for containers
//
// Returns:
//   - []string: Slice of container IDs associated with the language environment
//   - error: Error if the language is not found
func (lr *LanguageRegistry) GetLanguageContainers(languageName string) ([]string, error) {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for container filtering by status and other attributes
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Retrieve the language environment from the registry
	// TODO: Add support for automatic language loading on cache miss
	language, exists := lr.languages[languageName]
	if !exists {
		return nil, fmt.Errorf("language not found: %s", languageName)
	}

	// Extract container IDs from the language's container tracking map
	// TODO: Add support for container metadata and detailed container information
	language.Mutex.RLock()
	defer language.Mutex.RUnlock()

	containers := make([]string, 0, len(language.Containers))
	for containerID := range language.Containers {
		containers = append(containers, containerID)
	}

	return containers, nil
}

// GetLanguageStats returns comprehensive statistics for a specific language environment.
// This method provides thread-safe access to detailed information about a language's
// runtime state, including usage statistics, container information, and configuration
// details. The statistics are returned as a generic map for easy serialization
// and presentation.
//
// Parameters:
//   - languageName: Name of the language environment to query for statistics
//
// Returns:
//   - map[string]interface{}: Map containing language statistics and configuration
//   - error: Error if the language is not found
func (lr *LanguageRegistry) GetLanguageStats(languageName string) (map[string]interface{}, error) {
	// Retrieve the language environment using the existing GetLanguage method
	// TODO: Add support for custom statistics collection and filtering
	language, err := lr.GetLanguage(languageName)
	if err != nil {
		return nil, err
	}

	// Acquire read lock for thread-safe access to language state
	// TODO: Add support for atomic statistics updates to avoid lock contention
	language.Mutex.RLock()
	defer language.Mutex.RUnlock()

	// Compile comprehensive statistics from language state and configuration
	// TODO: Add support for additional metrics like resource usage and performance data
	stats := map[string]interface{}{
		"name":         language.Name,
		"version":      language.Config.Version,
		"imageId":      language.ImageID,
		"usageCount":   language.UsageCount,
		"lastUsed":     language.LastUsed,
		"containerCount": len(language.Containers),
		"enabled":      language.Config.Enabled,
		"fileExtensions": language.Config.FileExtensions,
		"tags":         language.Config.Tags,
	}

	return stats, nil
}

// GetAllLanguageStats returns comprehensive statistics for all language environments.
// This method provides thread-safe access to detailed information about all language
// environments in the registry. It compiles statistics for each language including
// usage statistics, container information, and configuration details. The statistics
// are returned as a nested map for easy serialization and presentation.
//
// Returns:
//   - map[string]map[string]interface{}: Nested map containing statistics for all languages
func (lr *LanguageRegistry) GetAllLanguageStats() map[string]map[string]interface{} {
	// Retrieve all language environments using the existing GetAllLanguages method
	// TODO: Add support for filtering languages by criteria like enabled status or usage
	languages := lr.GetAllLanguages()
	stats := make(map[string]map[string]interface{})

	// Compile comprehensive statistics for each language environment
	// TODO: Add support for batch statistics collection to reduce lock overhead
	for name, language := range languages {
		// Acquire read lock for thread-safe access to language state
		// TODO: Add support for atomic statistics updates to avoid lock contention
		language.Mutex.RLock()
		stats[name] = map[string]interface{}{
			"name":         language.Name,
			"version":      language.Config.Version,
			"imageId":      language.ImageID,
			"usageCount":   language.UsageCount,
			"lastUsed":     language.LastUsed,
			"containerCount": len(language.Containers),
			"enabled":      language.Config.Enabled,
			"fileExtensions": language.Config.FileExtensions,
			"tags":         language.Config.Tags,
		}
		language.Mutex.RUnlock()
	}

	return stats
}

// IsLanguageExists checks if a language environment exists in the registry.
// This method provides thread-safe access to verify the presence of a language
// environment by name. It is useful for validation and conditional operations
// that depend on the existence of a specific language environment.
//
// Parameters:
//   - name: Name of the language environment to check for existence
//
// Returns:
//   - bool: True if the language environment exists, false otherwise
func (lr *LanguageRegistry) IsLanguageExists(name string) bool {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for case-insensitive language name matching
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Check if the language exists in the registry
	// TODO: Add support for language existence caching with TTL for performance
	_, exists := lr.languages[name]
	return exists
}

// IsLanguageEnabled checks if a language environment is enabled for use.
// This method provides thread-safe access to verify that a language environment
// exists and has the Enabled flag set to true in its configuration. Enabled
// languages are available for use in creating containers and executing code.
//
// Parameters:
//   - name: Name of the language environment to check for enabled status
//
// Returns:
//   - bool: True if the language environment exists and is enabled, false otherwise
func (lr *LanguageRegistry) IsLanguageEnabled(name string) bool {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for case-insensitive language name matching
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Retrieve the language environment from the registry
	// TODO: Add support for automatic language loading on cache miss
	language, exists := lr.languages[name]
	if !exists {
		return false
	}

	// Return the enabled status from the language configuration
	// TODO: Add support for dynamic enable/disable based on system resources
	return language.Config.Enabled
}

// EnableLanguage enables a language environment for use in the sandbox.
// This method updates both the configuration loader and the registry to mark
// a language as enabled. Enabled languages are available for creating containers
// and executing code. The change is persisted through the configuration loader.
//
// Parameters:
//   - name: Name of the language environment to enable
//
// Returns:
//   - error: Error if the language cannot be enabled in the configuration loader
func (lr *LanguageRegistry) EnableLanguage(name string) error {
	// Enable the language in the configuration loader for persistence
	// TODO: Add support for validation before enabling a language
	if err := lr.configLoader.EnableLanguage(name); err != nil {
		return err
	}

	// Enable the language in the runtime registry
	// TODO: Add support for language initialization on enable if not already initialized
	lr.mutex.Lock()
	defer lr.mutex.Unlock()

	if language, exists := lr.languages[name]; exists {
		language.Config.Enabled = true
	}

	lr.logger.Infof("Enabled language: %s", name)
	return nil
}

// DisableLanguage disables a language environment from use in the sandbox.
// This method updates both the configuration loader and the registry to mark
// a language as disabled. Disabled languages are not available for creating
// containers or executing code, but existing containers continue to run.
// The change is persisted through the configuration loader.
//
// Parameters:
//   - name: Name of the language environment to disable
//
// Returns:
//   - error: Error if the language cannot be disabled in the configuration loader
func (lr *LanguageRegistry) DisableLanguage(name string) error {
	// Disable the language in the configuration loader for persistence
	// TODO: Add support for graceful shutdown of active containers when disabling
	if err := lr.configLoader.DisableLanguage(name); err != nil {
		return err
	}

	// Disable the language in the runtime registry
	// TODO: Add support for cleanup of resources when disabling a language
	lr.mutex.Lock()
	defer lr.mutex.Unlock()

	if language, exists := lr.languages[name]; exists {
		language.Config.Enabled = false
	}

	lr.logger.Infof("Disabled language: %s", name)
	return nil
}

// ReloadLanguage reloads the configuration for a specific language environment.
// This method refreshes the configuration of a language from its source file,
// allowing for runtime updates to language settings without restarting the server.
// It updates both the configuration loader and the runtime registry.
//
// Parameters:
//   - name: Name of the language environment to reload
//
// Returns:
//   - error: Error if the configuration cannot be reloaded or retrieved
func (lr *LanguageRegistry) ReloadLanguage(name string) error {
	lr.logger.Debugf("Reloading language: %s", name)

	// Reload the configuration from the source file
	// TODO: Add support for configuration validation before applying changes
	if err := lr.configLoader.ReloadConfig(name); err != nil {
		return fmt.Errorf("failed to reload config: %w", err)
	}

	// Retrieve the updated configuration
	// TODO: Add support for configuration migration when format changes
	config, err := lr.configLoader.GetConfig(name)
	if err != nil {
		return fmt.Errorf("failed to get config: %w", err)
	}

	// Update the language configuration in the runtime registry
	// TODO: Add support for graceful handling of configuration changes that require image rebuild
	lr.mutex.Lock()
	if language, exists := lr.languages[name]; exists {
		language.Config = config
	}
	lr.mutex.Unlock()

	lr.logger.Debugf("Reloaded language: %s", name)
	return nil
}

// ReloadAllLanguages reloads configurations for all language environments.
// This method refreshes all language configurations from their source files,
// allowing for runtime updates to language settings without restarting the server.
// It reloads all configurations through the configuration loader and then
// reinitializes the language registry with the updated configurations.
//
// Returns:
//   - error: Error if configurations cannot be reloaded or languages cannot be reinitialized
func (lr *LanguageRegistry) ReloadAllLanguages() error {
	lr.logger.Info("Reloading all languages")

	// Reload all configurations from their source files
	// TODO: Add support for partial reload when only some configurations change
	if err := lr.configLoader.LoadConfigs(); err != nil {
		return fmt.Errorf("failed to reload configs: %w", err)
	}

	// Reinitialize all language environments with updated configurations
	// TODO: Add support for graceful migration when configurations change significantly
	if err := lr.InitializeLanguages(); err != nil {
		return fmt.Errorf("failed to initialize languages: %w", err)
	}

	lr.logger.Info("Reloaded all languages")
	return nil
}

// GetLanguageCount returns the total number of languages
func (lr *LanguageRegistry) GetLanguageCount() int {
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	return len(lr.languages)
}

// GetEnabledLanguageCount returns the number of enabled languages
func (lr *LanguageRegistry) GetEnabledLanguageCount() int {
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	count := 0
	for _, language := range lr.languages {
		if language.Config.Enabled {
			count++
		}
	}

	return count
}

// GetMostUsedLanguages returns the most used languages
func (lr *LanguageRegistry) GetMostUsedLanguages(limit int) []string {
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Create slice of languages
	type languageUsage struct {
		name  string
		count int
	}

	usages := make([]languageUsage, 0, len(lr.languages))
	for name, language := range lr.languages {
		usages = append(usages, languageUsage{
			name:  name,
			count: language.UsageCount,
		})
	}

	// Sort by usage count (descending)
	for i := 0; i < len(usages)-1; i++ {
		for j := i + 1; j < len(usages); j++ {
			if usages[i].count < usages[j].count {
				usages[i], usages[j] = usages[j], usages[i]
			}
		}
	}

	// Get top languages
	result := make([]string, 0, limit)
	for i, usage := range usages {
		if i >= limit {
			break
		}
		result = append(result, usage.name)
	}

	return result
}

// GetRecentlyUsedLanguages returns the most recently used language environments.
// This method provides thread-safe access to a ranked list of languages based on
// their last usage timestamp. It returns the names of the top N most recently
// used languages, sorted in descending order by last used time. This is useful
// for displaying recently accessed languages or for optimizing cache management.
//
// Parameters:
//   - limit: Maximum number of languages to return in the ranked list
//
// Returns:
//   - []string: Slice of language names sorted by last used time (descending)
func (lr *LanguageRegistry) GetRecentlyUsedLanguages(limit int) []string {
	// Acquire read lock for thread-safe registry access
	// TODO: Add support for caching of ranked lists with TTL for performance
	lr.mutex.RLock()
	defer lr.mutex.RUnlock()

	// Create a slice of language usage information for sorting
	// TODO: Add support for additional ranking criteria beyond last used time
	type languageUsage struct {
		name     string
		lastUsed time.Time
	}

	usages := make([]languageUsage, 0, len(lr.languages))
	for name, language := range lr.languages {
		usages = append(usages, languageUsage{
			name:     name,
			lastUsed: language.LastUsed,
		})
	}

	// Sort languages by last used time in descending order
	// TODO: Add support for more efficient sorting algorithms for large language sets
	for i := 0; i < len(usages)-1; i++ {
		for j := i + 1; j < len(usages); j++ {
			if usages[i].lastUsed.Before(usages[j].lastUsed) {
				usages[i], usages[j] = usages[j], usages[i]
			}
		}
	}

	// Extract the top N language names from the sorted list
	// TODO: Add support for tie-breaking when languages have equal last used times
	result := make([]string, 0, limit)
	for i, usage := range usages {
		if i >= limit {
			break
		}
		result = append(result, usage.name)
	}

	return result
}

// GetLanguageDescription returns the description of a language environment.
// This method delegates to the configuration loader to retrieve the descriptive
// text that explains the purpose, features, and characteristics of a language.
// The description is useful for displaying information about languages to users.
//
// Parameters:
//   - name: Name of the language environment to retrieve the description for
//
// Returns:
//   - string: Description of the language environment
//   - error: Error if the language configuration cannot be accessed
func (lr *LanguageRegistry) GetLanguageDescription(name string) (string, error) {
	// Delegate to the configuration loader for language description retrieval
	// TODO: Add support for localized descriptions based on user preferences
	return lr.configLoader.GetLanguageDescription(name)
}

// GetLanguageTags returns the tags associated with a language environment.
// This method delegates to the configuration loader to retrieve the list of tags
// that categorize the language. Tags are used to group languages by characteristics
// like "scripting", "compiled", "web", etc., and are useful for filtering and
// organizing language environments.
//
// Parameters:
//   - name: Name of the language environment to retrieve tags for
//
// Returns:
//   - []string: Slice of tags associated with the language environment
//   - error: Error if the language configuration cannot be accessed
func (lr *LanguageRegistry) GetLanguageTags(name string) ([]string, error) {
	// Delegate to the configuration loader for language tags retrieval
	// TODO: Add support for tag hierarchy and relationships
	return lr.configLoader.GetLanguageTags(name)
}

// GetLanguageExamples returns the example code snippets for a language environment.
// This method delegates to the configuration loader to retrieve example code
// snippets that demonstrate how to use the language. These examples are useful
// for documentation, testing, and providing users with starting points for
// their own code.
//
// Parameters:
//   - name: Name of the language environment to retrieve examples for
//
// Returns:
//   - []Example: Slice of example code snippets for the language environment
//   - error: Error if the language configuration cannot be accessed
func (lr *LanguageRegistry) GetLanguageExamples(name string) ([]Example, error) {
	// Delegate to the configuration loader for language examples retrieval
	// TODO: Add support for example execution and validation
	return lr.configLoader.GetLanguageExamples(name)
}

// GetLanguageFileExtensions returns the file extensions supported by a language environment.
// This method delegates to the configuration loader to retrieve the list of file
// extensions that are associated with the language. These extensions are used for
// language detection, file type recognition, and determining which language
// environment to use for executing code.
//
// Parameters:
//   - name: Name of the language environment to retrieve file extensions for
//
// Returns:
//   - []string: Slice of file extensions supported by the language environment
//   - error: Error if the language configuration cannot be accessed
func (lr *LanguageRegistry) GetLanguageFileExtensions(name string) ([]string, error) {
	// Delegate to the configuration loader for file extensions retrieval
	// TODO: Add support for extension priority and conflict resolution
	return lr.configLoader.GetLanguageFileExtensions(name)
}

// GetLanguageCommands returns the available commands for a language environment.
// This method delegates to the configuration loader to retrieve the list of
// commands that can be executed within the language environment. These commands
// include build tools, test runners, package managers, and other language-specific
// utilities that are available within the sandbox.
//
// Parameters:
//   - name: Name of the language environment to retrieve commands for
//
// Returns:
//   - []string: Slice of commands available in the language environment
//   - error: Error if the language configuration cannot be accessed
func (lr *LanguageRegistry) GetLanguageCommands(name string) ([]string, error) {
	// Delegate to the configuration loader for language commands retrieval
	// TODO: Add support for command help documentation and usage examples
	return lr.configLoader.GetLanguageCommands(name)
}

// GetLanguageEnvironment returns the environment variables for a language environment.
// This method delegates to the configuration loader to retrieve the map of
// environment variables that are set within the language environment. These
// variables configure the runtime behavior of the language, including paths,
// tool configurations, and other settings that affect code execution.
//
// Parameters:
//   - name: Name of the language environment to retrieve environment variables for
//
// Returns:
//   - map[string]string: Map of environment variable names to their values
//   - error: Error if the language configuration cannot be accessed
func (lr *LanguageRegistry) GetLanguageEnvironment(name string) (map[string]string, error) {
	// Delegate to the configuration loader for environment variables retrieval
	// TODO: Add support for dynamic environment variable injection
	return lr.configLoader.GetLanguageEnvironment(name)
}

// GetLanguageResourceLimits returns the resource limits for a language environment.
// This method delegates to the configuration loader to retrieve the resource
// limits that are applied to containers created for the language. These limits
// include CPU, memory, disk, and network constraints that prevent resource
// exhaustion and ensure fair resource usage across all language environments.
//
// Parameters:
//   - name: Name of the language environment to retrieve resource limits for
//
// Returns:
//   - ResourceLimits: Resource limits configuration for the language environment
//   - error: Error if the language configuration cannot be accessed
func (lr *LanguageRegistry) GetLanguageResourceLimits(name string) (ResourceLimits, error) {
	// Delegate to the configuration loader for resource limits retrieval
	// TODO: Add support for dynamic resource limit adjustment based on system load
	return lr.configLoader.GetLanguageResourceLimits(name)
}

// GetLanguageTimeout returns the execution timeout for a language environment.
// This method delegates to the configuration loader to retrieve the timeout
// value that is applied to commands executed within the language environment.
// The timeout prevents runaway processes and ensures that all commands complete
// within a reasonable time frame.
//
// Parameters:
//   - name: Name of the language environment to retrieve timeout for
//
// Returns:
//   - int: Timeout value in seconds for command execution
//   - error: Error if the language configuration cannot be accessed
func (lr *LanguageRegistry) GetLanguageTimeout(name string) (int, error) {
	// Delegate to the configuration loader for timeout value retrieval
	// TODO: Add support for dynamic timeout adjustment based on command complexity
	return lr.configLoader.GetLanguageTimeout(name)
}