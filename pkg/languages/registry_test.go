package languages

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLanguageRegistry(t *testing.T) {
	// Test case 1: Create new language registry
	t.Run("NewLanguageRegistry", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Verify registry is created
		require.NotNil(t, registry)
		assert.NotNil(t, registry.languages)
		assert.NotNil(t, registry.mutex)
		assert.NotNil(t, registry.logger)
	})
}

func TestLanguageRegistry_RegisterLanguage(t *testing.T) {
	// Test case 1: Register language successfully
	t.Run("RegisterLanguageSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create a language
		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language",
			Extensions:  []string{".c", ".h"},
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register language
		err := registry.RegisterLanguage(language)

		// Verify language is registered
		require.NoError(t, err)
		assert.Contains(t, registry.languages, "test-language")
		assert.Equal(t, language, registry.languages["test-language"])
	})

	// Test case 2: Register already registered language
	t.Run("RegisterAlreadyRegisteredLanguage", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create languages
		language1 := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "First test language",
		}

		language2 := &Language{
			Name:        "test-language",
			Version:     "2.0.0",
			Description: "Second test language",
		}

		// Register first language
		err1 := registry.RegisterLanguage(language1)
		require.NoError(t, err1)

		// Try to register second language with same name
		err2 := registry.RegisterLanguage(language2)

		// Verify second registration fails
		require.Error(t, err2)
		assert.Equal(t, "language already registered: test-language", err2.Error())

		// Verify original language is preserved
		assert.Equal(t, language1, registry.languages["test-language"])
	})

	// Test case 3: Register language with nil operations
	t.Run("RegisterLanguageWithNilOperations", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create a language with nil operations
		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language",
			Operations:  nil, // Nil operations
		}

		// Register language
		err := registry.RegisterLanguage(language)

		// Verify language registration fails
		require.Error(t, err)
		assert.Equal(t, "language operations cannot be nil", err.Error())
		assert.NotContains(t, registry.languages, "test-language")
	})
}

func TestLanguageRegistry_UnregisterLanguage(t *testing.T) {
	// Test case 1: Unregister language successfully
	t.Run("UnregisterLanguageSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create a language
		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register language
		err := registry.RegisterLanguage(language)
		require.NoError(t, err)

		// Unregister language
		err = registry.UnregisterLanguage("test-language")

		// Verify language is unregistered
		require.NoError(t, err)
		assert.NotContains(t, registry.languages, "test-language")
	})

	// Test case 2: Unregister non-existent language
	t.Run("UnregisterNonExistentLanguage", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Unregister language
		err := registry.UnregisterLanguage("non-existent-language")

		// Verify language unregistration fails
		require.Error(t, err)
		assert.Equal(t, "language not registered: non-existent-language", err.Error())
	})
}

func TestLanguageRegistry_GetLanguage(t *testing.T) {
	// Test case 1: Get language successfully
	t.Run("GetLanguageSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create a language
		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register language
		err := registry.RegisterLanguage(language)
		require.NoError(t, err)

		// Get language
		retrievedLanguage, err := registry.GetLanguage("test-language")

		// Verify language is retrieved
		require.NoError(t, err)
		require.NotNil(t, retrievedLanguage)
		assert.Equal(t, language, retrievedLanguage)
	})

	// Test case 2: Get non-existent language
	t.Run("GetNonExistentLanguage", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Get language
		retrievedLanguage, err := registry.GetLanguage("non-existent-language")

		// Verify language retrieval fails
		require.Error(t, err)
		assert.Nil(t, retrievedLanguage)
		assert.Equal(t, "language not registered: non-existent-language", err.Error())
	})
}

func TestLanguageRegistry_GetAllLanguages(t *testing.T) {
	// Test case 1: Get all languages successfully
	t.Run("GetAllLanguagesSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create languages
		language1 := &Language{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		language2 := &Language{
			Name:        "language2",
			Version:     "2.0.0",
			Description: "Second test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register languages
		err1 := registry.RegisterLanguage(language1)
		require.NoError(t, err1)

		err2 := registry.RegisterLanguage(language2)
		require.NoError(t, err2)

		// Get all languages
		languages := registry.GetAllLanguages()

		// Verify languages are retrieved
		require.Len(t, languages, 2)
		assert.Equal(t, language1, languages["language1"])
		assert.Equal(t, language2, languages["language2"])
	})

	// Test case 2: Get all languages with empty registry
	t.Run("GetAllLanguagesWithEmptyRegistry", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Get all languages
		languages := registry.GetAllLanguages()

		// Verify languages are empty
		assert.Empty(t, languages)
	})
}

func TestLanguageRegistry_HasLanguage(t *testing.T) {
	// Test case 1: Has language successfully
	t.Run("HasLanguageSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create a language
		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register language
		err := registry.RegisterLanguage(language)
		require.NoError(t, err)

		// Check if language exists
		hasLanguage := registry.HasLanguage("test-language")

		// Verify language exists
		assert.True(t, hasLanguage)
	})

	// Test case 2: Has non-existent language
	t.Run("HasNonExistentLanguage", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Check if language exists
		hasLanguage := registry.HasLanguage("non-existent-language")

		// Verify language does not exist
		assert.False(t, hasLanguage)
	})
}

func TestLanguageRegistry_GetLanguageNames(t *testing.T) {
	// Test case 1: Get language names successfully
	t.Run("GetLanguageNamesSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create languages
		language1 := &Language{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		language2 := &Language{
			Name:        "language2",
			Version:     "2.0.0",
			Description: "Second test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register languages
		err1 := registry.RegisterLanguage(language1)
		require.NoError(t, err1)

		err2 := registry.RegisterLanguage(language2)
		require.NoError(t, err2)

		// Get language names
		names := registry.GetLanguageNames()

		// Verify language names are retrieved
		require.Len(t, names, 2)
		assert.Contains(t, names, "language1")
		assert.Contains(t, names, "language2")
	})

	// Test case 2: Get language names with empty registry
	t.Run("GetLanguageNamesWithEmptyRegistry", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Get language names
		names := registry.GetLanguageNames()

		// Verify language names are empty
		assert.Empty(t, names)
	})
}

func TestLanguageRegistry_GetLanguageByExtension(t *testing.T) {
	// Test case 1: Get language by extension successfully
	t.Run("GetLanguageByExtensionSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create languages
		language1 := &Language{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First test language",
			Extensions:  []string{".c", ".h"},
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		language2 := &Language{
			Name:        "language2",
			Version:     "2.0.0",
			Description: "Second test language",
			Extensions:  []string{".py", ".pyc"},
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register languages
		err1 := registry.RegisterLanguage(language1)
		require.NoError(t, err1)

		err2 := registry.RegisterLanguage(language2)
		require.NoError(t, err2)

		// Get language by extension
		language, err := registry.GetLanguageByExtension(".c")

		// Verify language is retrieved
		require.NoError(t, err)
		require.NotNil(t, language)
		assert.Equal(t, language1, language)
	})

	// Test case 2: Get language by non-existent extension
	t.Run("GetLanguageByNonExistentExtension", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Get language by extension
		language, err := registry.GetLanguageByExtension(".nonexistent")

		// Verify language retrieval fails
		require.Error(t, err)
		assert.Nil(t, language)
		assert.Equal(t, "no language found for extension: .nonexistent", err.Error())
	})

	// Test case 3: Get language by extension with empty registry
	t.Run("GetLanguageByExtensionWithEmptyRegistry", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Get language by extension
		language, err := registry.GetLanguageByExtension(".c")

		// Verify language retrieval fails
		require.Error(t, err)
		assert.Nil(t, language)
		assert.Equal(t, "no language found for extension: .c", err.Error())
	})
}

func TestLanguageRegistry_GetLanguageNamesByExtensions(t *testing.T) {
	// Test case 1: Get language names by extensions successfully
	t.Run("GetLanguageNamesByExtensionsSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create languages
		language1 := &Language{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First test language",
			Extensions:  []string{".c", ".h"},
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		language2 := &Language{
			Name:        "language2",
			Version:     "2.0.0",
			Description: "Second test language",
			Extensions:  []string{".py", ".pyc"},
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		language3 := &Language{
			Name:        "language3",
			Version:     "3.0.0",
			Description: "Third test language",
			Extensions:  []string{".js", ".ts"},
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register languages
		err1 := registry.RegisterLanguage(language1)
		require.NoError(t, err1)

		err2 := registry.RegisterLanguage(language2)
		require.NoError(t, err2)

		err3 := registry.RegisterLanguage(language3)
		require.NoError(t, err3)

		// Get language names by extensions
		extensions := []string{".c", ".py", ".unknown"}
		languages := registry.GetLanguageNamesByExtensions(extensions)

		// Verify language names are retrieved
		require.Len(t, languages, 2)
		assert.Equal(t, "language1", languages[".c"])
		assert.Equal(t, "language2", languages[".py"])
		assert.NotContains(t, languages, ".unknown")
	})

	// Test case 2: Get language names by extensions with empty registry
	t.Run("GetLanguageNamesByExtensionsWithEmptyRegistry", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Get language names by extensions
		extensions := []string{".c", ".py"}
		languages := registry.GetLanguageNamesByExtensions(extensions)

		// Verify language names are empty
		assert.Empty(t, languages)
	})

	// Test case 3: Get language names by extensions with empty extensions
	t.Run("GetLanguageNamesByExtensionsWithEmptyExtensions", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create a language
		language := &Language{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "Test language",
			Extensions:  []string{".c", ".h"},
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Register language
		err := registry.RegisterLanguage(language)
		require.NoError(t, err)

		// Get language names by extensions
		extensions := []string{}
		languages := registry.GetLanguageNamesByExtensions(extensions)

		// Verify language names are empty
		assert.Empty(t, languages)
	})
}

func TestLanguageRegistry_LoadLanguagesFromConfigs(t *testing.T) {
	// Test case 1: Load languages from configs successfully
	t.Run("LoadLanguagesFromConfigsSuccessfully", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create configs
		config1 := &LanguageConfig{
			Name:        "language1",
			Version:     "1.0.0",
			Description: "First language configuration",
			Dockerfile:  "FROM ubuntu:latest\nRUN apt-get update",
			FileExtensions: []string{".c", ".h"},
		}

		config2 := &LanguageConfig{
			Name:        "language2",
			Version:     "2.0.0",
			Description: "Second language configuration",
			Dockerfile:  "FROM python:latest\nRUN pip install numpy",
			FileExtensions: []string{".py", ".pyc"},
		}

		configs := map[string]*LanguageConfig{
			"language1": config1,
			"language2": config2,
		}

		// Load languages from configs
		err := registry.LoadLanguagesFromConfigs(configs)

		// Verify languages are loaded
		require.NoError(t, err)
		assert.Len(t, registry.languages, 2)
		assert.Contains(t, registry.languages, "language1")
		assert.Contains(t, registry.languages, "language2")
		assert.Equal(t, config1.Name, registry.languages["language1"].Name)
		assert.Equal(t, config2.Name, registry.languages["language2"].Name)
	})

	// Test case 2: Load languages from configs with empty configs
	t.Run("LoadLanguagesFromConfigsWithEmptyConfigs", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Create empty configs
		configs := map[string]*LanguageConfig{}

		// Load languages from configs
		err := registry.LoadLanguagesFromConfigs(configs)

		// Verify no languages are loaded
		require.NoError(t, err)
		assert.Empty(t, registry.languages)
	})

	// Test case 3: Load languages from configs with nil configs
	t.Run("LoadLanguagesFromConfigsWithNilConfigs", func(t *testing.T) {
		registry := NewLanguageRegistry()

		// Load languages from configs
		err := registry.LoadLanguagesFromConfigs(nil)

		// Verify loading fails
		require.Error(t, err)
		assert.Equal(t, "configs cannot be nil", err.Error())
		assert.Empty(t, registry.languages)
	})
}

func TestLanguageRegistry_ValidateLanguage(t *testing.T) {
	// Test case 1: Validate valid language
	t.Run("ValidateValidLanguage", func(t *testing.T) {
		registry := NewLanguageRegistry()

		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language",
			Extensions:  []string{".c", ".h"},
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Validate language
		err := registry.ValidateLanguage(language)

		// Verify language is valid
		require.NoError(t, err)
	})

	// Test case 2: Validate language with missing name
	t.Run("ValidateLanguageWithMissingName", func(t *testing.T) {
		registry := NewLanguageRegistry()

		language := &Language{
			// Missing Name
			Version:     "1.0.0",
			Description: "Test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Validate language
		err := registry.ValidateLanguage(language)

		// Verify language is invalid
		require.Error(t, err)
		assert.Equal(t, "missing required field: Name", err.Error())
	})

	// Test case 3: Validate language with missing version
	t.Run("ValidateLanguageWithMissingVersion", func(t *testing.T) {
		registry := NewLanguageRegistry()

		language := &Language{
			Name:        "test-language",
			// Missing Version
			Description: "Test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Validate language
		err := registry.ValidateLanguage(language)

		// Verify language is invalid
		require.Error(t, err)
		assert.Equal(t, "missing required field: Version", err.Error())
	})

	// Test case 4: Validate language with missing description
	t.Run("ValidateLanguageWithMissingDescription", func(t *testing.T) {
		registry := NewLanguageRegistry()

		language := &Language{
			Name:    "test-language",
			Version: "1.0.0",
			// Missing Description
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Validate language
		err := registry.ValidateLanguage(language)

		// Verify language is invalid
		require.Error(t, err)
		assert.Equal(t, "missing required field: Description", err.Error())
	})

	// Test case 5: Validate language with missing operations
	t.Run("ValidateLanguageWithMissingOperations", func(t *testing.T) {
		registry := NewLanguageRegistry()

		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language",
			// Missing Operations
		}

		// Validate language
		err := registry.ValidateLanguage(language)

		// Verify language is invalid
		require.Error(t, err)
		assert.Equal(t, "language operations cannot be nil", err.Error())
	})

	// Test case 6: Validate language with empty name
	t.Run("ValidateLanguageWithEmptyName", func(t *testing.T) {
		registry := NewLanguageRegistry()

		language := &Language{
			Name:        "",
			Version:     "1.0.0",
			Description: "Test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Validate language
		err := registry.ValidateLanguage(language)

		// Verify language is invalid
		require.Error(t, err)
		assert.Equal(t, "Name cannot be empty", err.Error())
	})

	// Test case 7: Validate language with empty version
	t.Run("ValidateLanguageWithEmptyVersion", func(t *testing.T) {
		registry := NewLanguageRegistry()

		language := &Language{
			Name:        "test-language",
			Version:     "",
			Description: "Test language",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Validate language
		err := registry.ValidateLanguage(language)

		// Verify language is invalid
		require.Error(t, err)
		assert.Equal(t, "Version cannot be empty", err.Error())
	})

	// Test case 8: Validate language with empty description
	t.Run("ValidateLanguageWithEmptyDescription", func(t *testing.T) {
		registry := NewLanguageRegistry()

		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "",
			Operations: &LanguageOperations{
				Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "compiled", nil
				},
				Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
					return "ran", nil
				},
			},
		}

		// Validate language
		err := registry.ValidateLanguage(language)

		// Verify language is invalid
		require.Error(t, err)
		assert.Equal(t, "Description cannot be empty", err.Error())
	})
}

func TestLanguageString(t *testing.T) {
	// Test case 1: Get string representation of language
	t.Run("GetStringRepresentationOfLanguage", func(t *testing.T) {
		language := &Language{
			Name:        "test-language",
			Version:     "1.0.0",
			Description: "Test language",
			Extensions:  []string{".c", ".h"},
		}

		str := language.String()

		// Verify string representation
		assert.Contains(t, str, "test-language")
		assert.Contains(t, str, "1.0.0")
		assert.Contains(t, str, "Test language")
		assert.Contains(t, str, ".c, .h")
	})
}

func TestLanguageOperationsString(t *testing.T) {
	// Test case 1: Get string representation of language operations
	t.Run("GetStringRepresentationOfLanguageOperations", func(t *testing.T) {
		operations := &LanguageOperations{
			Compile: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
				return "compiled", nil
			},
			Run: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
				return "ran", nil
			},
			Test: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
				return "tested", nil
			},
			Format: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
				return "formatted", nil
			},
			Lint: func(ctx context.Context, code string, options map[string]interface{}) (string, error) {
				return "linted", nil
			},
		}

		str := operations.String()

		// Verify string representation
		assert.Contains(t, str, "Compile: func")
		assert.Contains(t, str, "Run: func")
		assert.Contains(t, str, "Test: func")
		assert.Contains(t, str, "Format: func")
		assert.Contains(t, str, "Lint: func")
	})
}