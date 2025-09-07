package languages

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLanguageConfigLoader(t *testing.T) {
	// Test case 1: Create new language config loader
	t.Run("NewLanguageConfigLoader", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Verify loader is created
		require.NotNil(t, loader)
		assert.NotNil(t, loader.configs)
		assert.NotNil(t, loader.mutex)
		assert.NotNil(t, loader.logger)
	})
}

func TestLanguageConfigLoader_LoadConfig(t *testing.T) {
	// Test case 1: Load config successfully
	t.Run("LoadConfigSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create a temporary config file
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dockerfile:  "FROM ubuntu:latest\nRUN apt-get update",
			BuildArgs: map[string]string{
				"ARG1": "value1",
				"ARG2": "value2",
			},
			EnvVars: map[string]string{
				"ENV1": "value1",
				"ENV2": "value2",
			},
			Commands: map[string]string{
				"compile": "gcc -o main main.c",
				"run":     "./main",
			},
			FileExtensions: []string{".c", ".h"},
			Dependencies: []string{
				{
					Name:    "dependency1",
					Version: "1.0.0",
					Type:    "apt",
				},
			},
			ResourceLimits: &ResourceLimits{
				CPU:     2.0,
				Memory:  2048,
				Storage: 1024,
			},
		}

		configJSON, err := json.Marshal(config)
		require.NoError(t, err)

		// Create temporary directory and file
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "config.json")

		err = os.WriteFile(configPath, configJSON, 0644)
		require.NoError(t, err)

		// Load config
		loadedConfig, err := loader.LoadConfig(configPath)

		// Verify config is loaded
		require.NoError(t, err)
		require.NotNil(t, loadedConfig)
		assert.Equal(t, config.Name, loadedConfig.Name)
		assert.Equal(t, config.Version, loadedConfig.Version)
		assert.Equal(t, config.Description, loadedConfig.Description)
		assert.Equal(t, config.Dockerfile, loadedConfig.Dockerfile)
		assert.Equal(t, config.BuildArgs, loadedConfig.BuildArgs)
		assert.Equal(t, config.EnvVars, loadedConfig.EnvVars)
		assert.Equal(t, config.Commands, loadedConfig.Commands)
		assert.Equal(t, config.FileExtensions, loadedConfig.FileExtensions)
		assert.Equal(t, config.Dependencies, loadedConfig.Dependencies)
		assert.Equal(t, config.ResourceLimits.CPU, loadedConfig.ResourceLimits.CPU)
		assert.Equal(t, config.ResourceLimits.Memory, loadedConfig.ResourceLimits.Memory)
		assert.Equal(t, config.ResourceLimits.Storage, loadedConfig.ResourceLimits.Storage)
	})

	// Test case 2: Load config with non-existent file
	t.Run("LoadConfigWithNonExistentFile", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		configPath := "/path/to/non/existent/config.json"

		loadedConfig, err := loader.LoadConfig(configPath)

		// Verify config loading fails
		require.Error(t, err)
		assert.Nil(t, loadedConfig)
		assert.True(t, os.IsNotExist(err))
	})

	// Test case 3: Load config with invalid JSON
	t.Run("LoadConfigWithInvalidJSON", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create temporary directory and file with invalid JSON
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "config.json")

		err := os.WriteFile(configPath, []byte("{ invalid json }"), 0644)
		require.NoError(t, err)

		// Load config
		loadedConfig, err := loader.LoadConfig(configPath)

		// Verify config loading fails
		require.Error(t, err)
		assert.Nil(t, loadedConfig)
		assert.IsType(t, &json.SyntaxError{}, err)
	})

	// Test case 4: Load config with missing required fields
	t.Run("LoadConfigWithMissingRequiredFields", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create a config with missing required fields
		config := map[string]interface{}{
			"description": "Test language configuration",
			// Missing 'name' field
		}

		configJSON, err := json.Marshal(config)
		require.NoError(t, err)

		// Create temporary directory and file
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "config.json")

		err = os.WriteFile(configPath, configJSON, 0644)
		require.NoError(t, err)

		// Load config
		loadedConfig, err := loader.LoadConfig(configPath)

		// Verify config loading fails
		require.Error(t, err)
		assert.Nil(t, loadedConfig)
		assert.Contains(t, err.Error(), "missing required field")
	})
}

func TestLanguageConfigLoader_LoadConfigFromReader(t *testing.T) {
	// Test case 1: Load config from reader successfully
	t.Run("LoadConfigFromReaderSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create a config
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dockerfile:  "FROM ubuntu:latest\nRUN apt-get update",
		}

		configJSON, err := json.Marshal(config)
		require.NoError(t, err)

		reader := bytes.NewReader(configJSON)

		// Load config from reader
		loadedConfig, err := loader.LoadConfigFromReader(reader)

		// Verify config is loaded
		require.NoError(t, err)
		require.NotNil(t, loadedConfig)
		assert.Equal(t, config.Name, loadedConfig.Name)
		assert.Equal(t, config.Version, loadedConfig.Version)
		assert.Equal(t, config.Description, loadedConfig.Description)
		assert.Equal(t, config.Dockerfile, loadedConfig.Dockerfile)
	})

	// Test case 2: Load config from reader with invalid JSON
	t.Run("LoadConfigFromReaderWithInvalidJSON", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		reader := bytes.NewReader([]byte("{ invalid json }"))

		// Load config from reader
		loadedConfig, err := loader.LoadConfigFromReader(reader)

		// Verify config loading fails
		require.Error(t, err)
		assert.Nil(t, loadedConfig)
		assert.IsType(t, &json.SyntaxError{}, err)
	})
}

func TestLanguageConfigLoader_LoadAllConfigs(t *testing.T) {
	// Test case 1: Load all configs successfully
	t.Run("LoadAllConfigsSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create temporary directory
		tempDir := t.TempDir()

		// Create config files
		config1 := &LanguageConfig{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First language configuration",
		}

		config2 := &LanguageConfig{
			Name:        "language2",
			Version:     "2.0.0",
			Description: "Second language configuration",
		}

		config1JSON, err := json.Marshal(config1)
		require.NoError(t, err)

		config2JSON, err := json.Marshal(config2)
		require.NoError(t, err)

		configPath1 := filepath.Join(tempDir, "language1.json")
		configPath2 := filepath.Join(tempDir, "language2.json")

		err = os.WriteFile(configPath1, config1JSON, 0644)
		require.NoError(t, err)

		err = os.WriteFile(configPath2, config2JSON, 0644)
		require.NoError(t, err)

		// Create a non-JSON file that should be ignored
		err = os.WriteFile(filepath.Join(tempDir, "readme.txt"), []byte("This is not a config file"), 0644)
		require.NoError(t, err)

		// Load all configs
		configs, err := loader.LoadAllConfigs(tempDir)

		// Verify configs are loaded
		require.NoError(t, err)
		require.Len(t, configs, 2)

		// Verify configs are loaded correctly
		assert.Contains(t, configs, "language1")
		assert.Contains(t, configs, "language2")
		assert.Equal(t, config1.Name, configs["language1"].Name)
		assert.Equal(t, config2.Name, configs["language2"].Name)
	})

	// Test case 2: Load all configs with non-existent directory
	t.Run("LoadAllConfigsWithNonExistentDirectory", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		configDir := "/path/to/non/existent/directory"

		configs, err := loader.LoadAllConfigs(configDir)

		// Verify config loading fails
		require.Error(t, err)
		assert.Nil(t, configs)
		assert.True(t, os.IsNotExist(err))
	})

	// Test case 3: Load all configs with empty directory
	t.Run("LoadAllConfigsWithEmptyDirectory", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create temporary directory
		tempDir := t.TempDir()

		// Load all configs
		configs, err := loader.LoadAllConfigs(tempDir)

		// Verify configs are loaded (empty)
		require.NoError(t, err)
		assert.Empty(t, configs)
	})

	// Test case 4: Load all configs with some invalid files
	t.Run("LoadAllConfigsWithSomeInvalidFiles", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create temporary directory
		tempDir := t.TempDir()

		// Create a valid config file
		config1 := &LanguageConfig{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First language configuration",
		}

		config1JSON, err := json.Marshal(config1)
		require.NoError(t, err)

		configPath1 := filepath.Join(tempDir, "language1.json")

		err = os.WriteFile(configPath1, config1JSON, 0644)
		require.NoError(t, err)

		// Create an invalid config file
		configPath2 := filepath.Join(tempDir, "language2.json")
		err = os.WriteFile(configPath2, []byte("{ invalid json }"), 0644)
		require.NoError(t, err)

		// Load all configs
		configs, err := loader.LoadAllConfigs(tempDir)

		// Verify configs are loaded with errors
		require.Error(t, err)
		require.Len(t, configs, 1)

		// Verify valid config is loaded
		assert.Contains(t, configs, "language1")
		assert.Equal(t, config1.Name, configs["language1"].Name)

		// Verify error contains information about the invalid file
		assert.Contains(t, err.Error(), "language2.json")
	})
}

func TestLanguageConfigLoader_GetConfig(t *testing.T) {
	// Test case 1: Get config successfully
	t.Run("GetConfigSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create a config
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		// Add config to loader
		loader.configs["test-language"] = config

		// Get config
		retrievedConfig, err := loader.GetConfig("test-language")

		// Verify config is retrieved
		require.NoError(t, err)
		require.NotNil(t, retrievedConfig)
		assert.Equal(t, config, retrievedConfig)
	})

	// Test case 2: Get non-existent config
	t.Run("GetNonExistentConfig", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Get config
		retrievedConfig, err := loader.GetConfig("non-existent-language")

		// Verify config retrieval fails
		require.Error(t, err)
		assert.Nil(t, retrievedConfig)
		assert.Equal(t, "language config not found: non-existent-language", err.Error())
	})
}

func TestLanguageConfigLoader_GetAllConfigs(t *testing.T) {
	// Test case 1: Get all configs successfully
	t.Run("GetAllConfigsSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create configs
		config1 := &LanguageConfig{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First language configuration",
		}

		config2 := &LanguageConfig{
			Name:        "language2",
			Version:     "2.0.0",
			Description: "Second language configuration",
		}

		// Add configs to loader
		loader.configs["language1"] = config1
		loader.configs["language2"] = config2

		// Get all configs
		configs := loader.GetAllConfigs()

		// Verify configs are retrieved
		require.Len(t, configs, 2)
		assert.Equal(t, config1, configs["language1"])
		assert.Equal(t, config2, configs["language2"])
	})

	// Test case 2: Get all configs with empty configs
	t.Run("GetAllConfigsWithEmptyConfigs", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Get all configs
		configs := loader.GetAllConfigs()

		// Verify configs are empty
		assert.Empty(t, configs)
	})
}

func TestLanguageConfigLoader_AddConfig(t *testing.T) {
	// Test case 1: Add config successfully
	t.Run("AddConfigSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create a config
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		// Add config
		err := loader.AddConfig(config)

		// Verify config is added
		require.NoError(t, err)
		assert.Contains(t, loader.configs, "test-language")
		assert.Equal(t, config, loader.configs["test-language"])
	})

	// Test case 2: Add config with existing name
	t.Run("AddConfigWithExistingName", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create configs
		config1 := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "First language configuration",
		}

		config2 := &LanguageConfig{
			Name:        "test-language",
			Version:     "2.0.0",
			Description: "Second language configuration",
		}

		// Add first config
		err1 := loader.AddConfig(config1)
		require.NoError(t, err1)

		// Try to add second config with same name
		err2 := loader.AddConfig(config2)

		// Verify second config addition fails
		require.Error(t, err2)
		assert.Equal(t, "language config already exists: test-language", err2.Error())

		// Verify original config is preserved
		assert.Equal(t, config1, loader.configs["test-language"])
	})
}

func TestLanguageConfigLoader_RemoveConfig(t *testing.T) {
	// Test case 1: Remove config successfully
	t.Run("RemoveConfigSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create a config
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		// Add config to loader
		loader.configs["test-language"] = config

		// Remove config
		err := loader.RemoveConfig("test-language")

		// Verify config is removed
		require.NoError(t, err)
		assert.NotContains(t, loader.configs, "test-language")
	})

	// Test case 2: Remove non-existent config
	t.Run("RemoveNonExistentConfig", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Remove config
		err := loader.RemoveConfig("non-existent-language")

		// Verify config removal fails
		require.Error(t, err)
		assert.Equal(t, "language config not found: non-existent-language", err.Error())
	})
}

func TestLanguageConfigLoader_HasConfig(t *testing.T) {
	// Test case 1: Has config successfully
	t.Run("HasConfigSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create a config
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		// Add config to loader
		loader.configs["test-language"] = config

		// Check if config exists
		hasConfig := loader.HasConfig("test-language")

		// Verify config exists
		assert.True(t, hasConfig)
	})

	// Test case 2: Has non-existent config
	t.Run("HasNonExistentConfig", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Check if config exists
		hasConfig := loader.HasConfig("non-existent-language")

		// Verify config does not exist
		assert.False(t, hasConfig)
	})
}

func TestLanguageConfigLoader_GetConfigNames(t *testing.T) {
	// Test case 1: Get config names successfully
	t.Run("GetConfigNamesSuccessfully", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Create configs
		config1 := &LanguageConfig{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First language configuration",
		}

		config2 := &LanguageConfig{
			Name:        "language2",
			Version:     "2.0.0",
			Description: "Second language configuration",
		}

		// Add configs to loader
		loader.configs["language1"] = config1
		loader.configs["language2"] = config2

		// Get config names
		names := loader.GetConfigNames()

		// Verify config names are retrieved
		require.Len(t, names, 2)
		assert.Contains(t, names, "language1")
		assert.Contains(t, names, "language2")
	})

	// Test case 2: Get config names with empty configs
	t.Run("GetConfigNamesWithEmptyConfigs", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		// Get config names
		names := loader.GetConfigNames()

		// Verify config names are empty
		assert.Empty(t, names)
	})
}

func TestLanguageConfigLoader_ValidateConfig(t *testing.T) {
	// Test case 1: Validate valid config
	t.Run("ValidateValidConfig", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dockerfile:  "FROM ubuntu:latest\nRUN apt-get update",
			BuildArgs: map[string]string{
				"ARG1": "value1",
			},
			EnvVars: map[string]string{
				"ENV1": "value1",
			},
			Commands: map[string]string{
				"run": "./main",
			},
			FileExtensions: []string{".c", ".h"},
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is valid
		require.NoError(t, err)
	})

	// Test case 2: Validate config with missing name
	t.Run("ValidateConfigWithMissingName", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			// Missing Name
			Version:     "1.0.0",
			Description: "Test language configuration",
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is invalid
		require.Error(t, err)
		assert.Equal(t, "missing required field: Name", err.Error())
	})

	// Test case 3: Validate config with missing version
	t.Run("ValidateConfigWithMissingVersion", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			Name:        "test-language",
			// Missing Version
			Description: "Test language configuration",
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is invalid
		require.Error(t, err)
		assert.Equal(t, "missing required field: Version", err.Error())
	})

	// Test case 4: Validate config with missing description
	t.Run("ValidateConfigWithMissingDescription", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			Name:    "test-language",
			Version: "1.0.0",
			// Missing Description
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is invalid
		require.Error(t, err)
		assert.Equal(t, "missing required field: Description", err.Error())
	})

	// Test case 5: Validate config with missing dockerfile
	t.Run("ValidateConfigWithMissingDockerfile", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			// Missing Dockerfile
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is invalid
		require.Error(t, err)
		assert.Equal(t, "missing required field: Dockerfile", err.Error())
	})

	// Test case 6: Validate config with empty name
	t.Run("ValidateConfigWithEmptyName", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			Name:        "",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dockerfile:  "FROM ubuntu:latest\nRUN apt-get update",
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is invalid
		require.Error(t, err)
		assert.Equal(t, "Name cannot be empty", err.Error())
	})

	// Test case 7: Validate config with empty version
	t.Run("ValidateConfigWithEmptyVersion", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "",
			Description: "Test language configuration",
			Dockerfile:  "FROM ubuntu:latest\nRUN apt-get update",
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is invalid
		require.Error(t, err)
		assert.Equal(t, "Version cannot be empty", err.Error())
	})

	// Test case 8: Validate config with empty description
	t.Run("ValidateConfigWithEmptyDescription", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "",
			Dockerfile:  "FROM ubuntu:latest\nRUN apt-get update",
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is invalid
		require.Error(t, err)
		assert.Equal(t, "Description cannot be empty", err.Error())
	})

	// Test case 9: Validate config with empty dockerfile
	t.Run("ValidateConfigWithEmptyDockerfile", func(t *testing.T) {
		loader := NewLanguageConfigLoader()

		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dockerfile:  "",
		}

		// Validate config
		err := loader.ValidateConfig(config)

		// Verify config is invalid
		require.Error(t, err)
		assert.Equal(t, "Dockerfile cannot be empty", err.Error())
	})
}

func TestLanguageConfigString(t *testing.T) {
	// Test case 1: Get string representation of language config
	t.Run("GetStringRepresentationOfLanguageConfig", func(t *testing.T) {
		config := &LanguageConfig{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language configuration",
			Dockerfile:  "FROM ubuntu:latest\nRUN apt-get update",
			FileExtensions: []string{".c", ".h"},
		}

		str := config.String()

		// Verify string representation
		assert.Contains(t, str, "test-language")
		assert.Contains(t, str, "1.0.0")
		assert.Contains(t, str, "Test language configuration")
		assert.Contains(t, str, ".c, .h")
	})
}

func TestDependencyString(t *testing.T) {
	// Test case 1: Get string representation of dependency
	t.Run("GetStringRepresentationOfDependency", func(t *testing.T) {
		dependency := Dependency{
			Name:    "test-dependency",
			Version: "1.0.0",
			Type:    "apt",
		}

		str := dependency.String()

		// Verify string representation
		assert.Equal(t, "test-dependency@1.0.0 (apt)", str)
	})
}

func TestResourceLimitsString(t *testing.T) {
	// Test case 1: Get string representation of resource limits
	t.Run("GetStringRepresentationOfResourceLimits", func(t *testing.T) {
		limits := &ResourceLimits{
			CPU:     2.0,
			Memory:  2048,
			Storage: 1024,
		}

		str := limits.String()

		// Verify string representation
		assert.Equal(t, "CPU: 2.000000, Memory: 2048, Storage: 1024", str)
	})
}