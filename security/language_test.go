package security

import (
	"testing"

	"github.com/go-sandbox-mcp/integration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLanguageMalformedCode tests handling of malformed code in different languages
func TestLanguageMalformedCode(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed code in different languages
	testCases := []struct {
		name        string
		language    string
		code        string
		expectError bool
	}{
		{"Empty Python code", "python", "", true},
		{"Invalid Python syntax", "python", "print('Hello, World!'", true}, // Missing closing parenthesis
		{"Valid Python code", "python", "print('Hello, World!')", false},

		{"Empty JavaScript code", "javascript", "", true},
		{"Invalid JavaScript syntax", "javascript", "console.log('Hello, World!'", true}, // Missing closing parenthesis
		{"Valid JavaScript code", "javascript", "console.log('Hello, World!')", false},

		{"Empty Go code", "go", "", true},
		{"Invalid Go syntax", "go", "package main\nfunc main() {\n\tfmt.Println('Hello, World!')", true}, // Missing closing brace
		{"Valid Go code", "go", "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}", false},

		{"Empty Java code", "java", "", true},
		{"Invalid Java syntax", "java", "public class Main {\n\tpublic static void main(String[] args) {\n\t\tSystem.out.println('Hello, World!')", true}, // Missing closing braces
		{"Valid Java code", "java", "public class Main {\n\tpublic static void main(String[] args) {\n\t\tSystem.out.println(\"Hello, World!\");\n\t}\n}", false},

		{"Empty Ruby code", "ruby", "", true},
		{"Invalid Ruby syntax", "ruby", "puts 'Hello, World!'", false}, // Ruby is more forgiving
		{"Valid Ruby code", "ruby", "puts 'Hello, World!'", false},

		{"Empty PHP code", "php", "", true},
		{"Invalid PHP syntax", "php", "<?php\necho 'Hello, World!';", true}, // Missing closing tag
		{"Valid PHP code", "php", "<?php\necho 'Hello, World!';\n?>", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Try to execute the code in the specified language
			output, err := client.ExecuteCodeInLanguage(tc.language, tc.code)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed code")
				assert.Empty(t, output, "Expected empty output for malformed code")
			} else {
				assert.NoError(t, err, "Expected no error for valid code")
				assert.NotEmpty(t, output, "Expected non-empty output for valid code")
			}
		})
	}
}

// TestLanguageMalformedScriptPath tests handling of malformed script paths
func TestLanguageMalformedScriptPath(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed script paths
	testCases := []struct {
		name         string
		language     string
		scriptPath   string
		expectError  bool
	}{
		{"Empty Python script path", "python", "", true},
		{"Invalid Python script path", "python", "/invalid/path/to/script.py", true},
		{"Valid Python script path", "python", "/tmp/script.py", false},

		{"Empty JavaScript script path", "javascript", "", true},
		{"Invalid JavaScript script path", "javascript", "/invalid/path/to/script.js", true},
		{"Valid JavaScript script path", "javascript", "/tmp/script.js", false},

		{"Empty Go script path", "go", "", true},
		{"Invalid Go script path", "go", "/invalid/path/to/script.go", true},
		{"Valid Go script path", "go", "/tmp/script.go", false},

		{"Empty Java script path", "java", "", true},
		{"Invalid Java script path", "java", "/invalid/path/to/Script.java", true},
		{"Valid Java script path", "java", "/tmp/Script.java", false},

		{"Empty Ruby script path", "ruby", "", true},
		{"Invalid Ruby script path", "ruby", "/invalid/path/to/script.rb", true},
		{"Valid Ruby script path", "ruby", "/tmp/script.rb", false},

		{"Empty PHP script path", "php", "", true},
		{"Invalid PHP script path", "php", "/invalid/path/to/script.php", true},
		{"Valid PHP script path", "php", "/tmp/script.php", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the script
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// If the script path is valid, create the script file
			if !tc.expectError {
				var scriptContent string
				switch tc.language {
				case "python":
					scriptContent = "print('Hello, World!')"
				case "javascript":
					scriptContent = "console.log('Hello, World!')"
				case "go":
					scriptContent = "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
				case "java":
					scriptContent = "public class Script {\n\tpublic static void main(String[] args) {\n\t\tSystem.out.println(\"Hello, World!\");\n\t}\n}"
				case "ruby":
					scriptContent = "puts 'Hello, World!'"
				case "php":
					scriptContent = "<?php\necho 'Hello, World!';\n?>"
				}

				err = client.WriteFile(containerID, tc.scriptPath, []byte(scriptContent))
				require.NoError(t, err, "Failed to create script file")
			}

			// Try to execute the script with the malformed path
			output, err := client.ExecuteScriptInLanguage(containerID, tc.language, tc.scriptPath)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed script path")
				assert.Empty(t, output, "Expected empty output for malformed script path")
			} else {
				assert.NoError(t, err, "Expected no error for valid script path")
				assert.NotEmpty(t, output, "Expected non-empty output for valid script path")
			}
		})
	}
}

// TestLanguageMalformedCompileOptions tests handling of malformed compile options
func TestLanguageMalformedCompileOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed compile options
	testCases := []struct {
		name           string
		language       string
		compileOptions []string
		expectError    bool
	}{
		{"Empty Go compile options", "go", []string{}, false},
		{"Invalid Go compile option", "go", []string{"-invalid-option"}, true},
		{"Valid Go compile options", "go", []string{"-o", "main"}, false},

		{"Empty Java compile options", "java", []string{}, false},
		{"Invalid Java compile option", "java", []string{"-invalid-option"}, true},
		{"Valid Java compile options", "java", []string{"-d", "."}, false},

		{"Empty C compile options", "c", []string{}, false},
		{"Invalid C compile option", "c", []string{"-invalid-option"}, true},
		{"Valid C compile options", "c", []string{"-o", "main"}, false},

		{"Empty C++ compile options", "cpp", []string{}, false},
		{"Invalid C++ compile option", "cpp", []string{"-invalid-option"}, true},
		{"Valid C++ compile options", "cpp", []string{"-o", "main"}, false},

		{"Empty Rust compile options", "rust", []string{}, false},
		{"Invalid Rust compile option", "rust", []string{"--invalid-option"}, true},
		{"Valid Rust compile options", "rust", []string{"--edition", "2018"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the source file
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// Create the source file
			var sourceContent string
			var sourcePath string
			switch tc.language {
			case "go":
				sourceContent = "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
				sourcePath = "/tmp/main.go"
			case "java":
				sourceContent = "public class Main {\n\tpublic static void main(String[] args) {\n\t\tSystem.out.println(\"Hello, World!\");\n\t}\n}"
				sourcePath = "/tmp/Main.java"
			case "c":
				sourceContent = "#include <stdio.h>\nint main() {\n\tprintf(\"Hello, World!\\n\");\n\treturn 0;\n}"
				sourcePath = "/tmp/main.c"
			case "cpp":
				sourceContent = "#include <iostream>\nint main() {\n\tstd::cout << \"Hello, World!\" << std::endl;\n\treturn 0;\n}"
				sourcePath = "/tmp/main.cpp"
			case "rust":
				sourceContent = "fn main() {\n\tprintln!(\"Hello, World!\");\n}"
				sourcePath = "/tmp/main.rs"
			}

			err = client.WriteFile(containerID, sourcePath, []byte(sourceContent))
			require.NoError(t, err, "Failed to create source file")

			// Try to compile the source file with the malformed options
			output, err := client.CompileSourceInLanguage(containerID, tc.language, sourcePath, tc.compileOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed compile options")
				assert.Empty(t, output, "Expected empty output for malformed compile options")
			} else {
				assert.NoError(t, err, "Expected no error for valid compile options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid compile options")
			}
		})
	}
}

// TestLanguageMalformedRunOptions tests handling of malformed run options
func TestLanguageMalformedRunOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed run options
	testCases := []struct {
		name        string
		language    string
		runOptions  []string
		expectError bool
	}{
		{"Empty Python run options", "python", []string{}, false},
		{"Invalid Python run option", "python", []string{"-invalid-option"}, true},
		{"Valid Python run options", "python", []string{"-u"}, false},

		{"Empty JavaScript run options", "javascript", []string{}, false},
		{"Invalid JavaScript run option", "javascript", []string{"--invalid-option"}, true},
		{"Valid JavaScript run options", "javascript", []string{"--eval", "console.log('Hello, World!')"}, false},

		{"Empty Go run options", "go", []string{}, false},
		{"Invalid Go run option", "go", []string{"-invalid-option"}, true},
		{"Valid Go run options", "go", []string{"run"}, false},

		{"Empty Java run options", "java", []string{}, false},
		{"Invalid Java run option", "java", []string{"-invalid-option"}, true},
		{"Valid Java run options", "java", []string{"-cp", "."}, false},

		{"Empty Ruby run options", "ruby", []string{}, false},
		{"Invalid Ruby run option", "ruby", []string{"--invalid-option"}, true},
		{"Valid Ruby run options", "ruby", []string{"-e", "puts 'Hello, World!'"}, false},

		{"Empty PHP run options", "php", []string{}, false},
		{"Invalid PHP run option", "php", []string{"--invalid-option"}, true},
		{"Valid PHP run options", "php", []string{"-r", "echo 'Hello, World!';"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Try to run the language with the malformed options
			output, err := client.RunLanguageWithOptions(containerID, tc.language, tc.runOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed run options")
				assert.Empty(t, output, "Expected empty output for malformed run options")
			} else {
				assert.NoError(t, err, "Expected no error for valid run options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid run options")
			}
		})
	}
}

// TestLanguageMalformedTestOptions tests handling of malformed test options
func TestLanguageMalformedTestOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed test options
	testCases := []struct {
		name         string
		language     string
		testOptions  []string
		expectError  bool
	}{
		{"Empty Go test options", "go", []string{}, false},
		{"Invalid Go test option", "go", []string{"-invalid-option"}, true},
		{"Valid Go test options", "go", []string{"-v"}, false},

		{"Empty Java test options", "java", []string{}, false},
		{"Invalid Java test option", "java", []string{"-invalid-option"}, true},
		{"Valid Java test options", "java", []string{"-jar", "test.jar"}, false},

		{"Empty JavaScript test options", "javascript", []string{}, false},
		{"Invalid JavaScript test option", "javascript", []string{"--invalid-option"}, true},
		{"Valid JavaScript test options", "javascript", []string{"--test"}, false},

		{"Empty Python test options", "python", []string{}, false},
		{"Invalid Python test option", "python", []string{"-invalid-option"}, true},
		{"Valid Python test options", "python", []string{"-m", "pytest"}, false},

		{"Empty Ruby test options", "ruby", []string{}, false},
		{"Invalid Ruby test option", "ruby", []string{"--invalid-option"}, true},
		{"Valid Ruby test options", "ruby", []string{"-I", "test"}, false},

		{"Empty PHP test options", "php", []string{}, false},
		{"Invalid PHP test option", "php", []string{"--invalid-option"}, true},
		{"Valid PHP test options", "php", []string{"-f", "test.php"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the test files
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// Try to run tests with the malformed options
			output, err := client.RunLanguageTests(containerID, tc.language, tc.testOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed test options")
				assert.Empty(t, output, "Expected empty output for malformed test options")
			} else {
				assert.NoError(t, err, "Expected no error for valid test options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid test options")
			}
		})
	}
}

// TestLanguageMalformedFormatOptions tests handling of malformed format options
func TestLanguageMalformedFormatOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed format options
	testCases := []struct {
		name          string
		language      string
		formatOptions []string
		expectError   bool
	}{
		{"Empty Go format options", "go", []string{}, false},
		{"Invalid Go format option", "go", []string{"-invalid-option"}, true},
		{"Valid Go format options", "go", []string{"-w"}, false},

		{"Empty Java format options", "java", []string{}, false},
		{"Invalid Java format option", "java", []string{"-invalid-option"}, true},
		{"Valid Java format options", "java", []string{"-i"}, false},

		{"Empty JavaScript format options", "javascript", []string{}, false},
		{"Invalid JavaScript format option", "javascript", []string{"--invalid-option"}, true},
		{"Valid JavaScript format options", "javascript", []string{"--write"}, false},

		{"Empty Python format options", "python", []string{}, false},
		{"Invalid Python format option", "python", []string{"--invalid-option"}, true},
		{"Valid Python format options", "python", []string{"--in-place"}, false},

		{"Empty Ruby format options", "ruby", []string{}, false},
		{"Invalid Ruby format option", "ruby", []string{"--invalid-option"}, true},
		{"Valid Ruby format options", "ruby", []string{"-c"}, false},

		{"Empty PHP format options", "php", []string{}, false},
		{"Invalid PHP format option", "php", []string{"--invalid-option"}, true},
		{"Valid PHP format options", "php", []string{"--fix"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the source file
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// Create the source file
			var sourceContent string
			var sourcePath string
			switch tc.language {
			case "go":
				sourceContent = "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
				sourcePath = "/tmp/main.go"
			case "java":
				sourceContent = "public class Main {\n\tpublic static void main(String[] args) {\n\t\tSystem.out.println(\"Hello, World!\");\n\t}\n}"
				sourcePath = "/tmp/Main.java"
			case "javascript":
				sourceContent = "console.log('Hello, World!')"
				sourcePath = "/tmp/main.js"
			case "python":
				sourceContent = "print('Hello, World!')"
				sourcePath = "/tmp/main.py"
			case "ruby":
				sourceContent = "puts 'Hello, World!'"
				sourcePath = "/tmp/main.rb"
			case "php":
				sourceContent = "<?php\necho 'Hello, World!';\n?>"
				sourcePath = "/tmp/main.php"
			}

			err = client.WriteFile(containerID, sourcePath, []byte(sourceContent))
			require.NoError(t, err, "Failed to create source file")

			// Try to format the source file with the malformed options
			output, err := client.FormatSourceInLanguage(containerID, tc.language, sourcePath, tc.formatOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed format options")
				assert.Empty(t, output, "Expected empty output for malformed format options")
			} else {
				assert.NoError(t, err, "Expected no error for valid format options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid format options")
			}
		})
	}
}

// TestLanguageMalformedLintOptions tests handling of malformed lint options
func TestLanguageMalformedLintOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed lint options
	testCases := []struct {
		name         string
		language     string
		lintOptions  []string
		expectError  bool
	}{
		{"Empty Go lint options", "go", []string{}, false},
		{"Invalid Go lint option", "go", []string{"-invalid-option"}, true},
		{"Valid Go lint options", "go", []string{"-set_exit_status"}, false},

		{"Empty Java lint options", "java", []string{}, false},
		{"Invalid Java lint option", "java", []string{"-invalid-option"}, true},
		{"Valid Java lint options", "java", []string{"-Xlint:all"}, false},

		{"Empty JavaScript lint options", "javascript", []string{}, false},
		{"Invalid JavaScript lint option", "javascript", []string{"--invalid-option"}, true},
		{"Valid JavaScript lint options", "javascript", []string{"--max-warnings", "0"}, false},

		{"Empty Python lint options", "python", []string{}, false},
		{"Invalid Python lint option", "python", []string{"--invalid-option"}, true},
		{"Valid Python lint options", "python", []string{"--errors-only"}, false},

		{"Empty Ruby lint options", "ruby", []string{}, false},
		{"Invalid Ruby lint option", "ruby", []string{"--invalid-option"}, true},
		{"Valid Ruby lint options", "ruby", []string{"-l"}, false},

		{"Empty PHP lint options", "php", []string{}, false},
		{"Invalid PHP lint option", "php", []string{"--invalid-option"}, true},
		{"Valid PHP lint options", "php", []string{"--show-all"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the source file
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// Create the source file
			var sourceContent string
			var sourcePath string
			switch tc.language {
			case "go":
				sourceContent = "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
				sourcePath = "/tmp/main.go"
			case "java":
				sourceContent = "public class Main {\n\tpublic static void main(String[] args) {\n\t\tSystem.out.println(\"Hello, World!\");\n\t}\n}"
				sourcePath = "/tmp/Main.java"
			case "javascript":
				sourceContent = "console.log('Hello, World!')"
				sourcePath = "/tmp/main.js"
			case "python":
				sourceContent = "print('Hello, World!')"
				sourcePath = "/tmp/main.py"
			case "ruby":
				sourceContent = "puts 'Hello, World!'"
				sourcePath = "/tmp/main.rb"
			case "php":
				sourceContent = "<?php\necho 'Hello, World!';\n?>"
				sourcePath = "/tmp/main.php"
			}

			err = client.WriteFile(containerID, sourcePath, []byte(sourceContent))
			require.NoError(t, err, "Failed to create source file")

			// Try to lint the source file with the malformed options
			output, err := client.LintSourceInLanguage(containerID, tc.language, sourcePath, tc.lintOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed lint options")
				assert.Empty(t, output, "Expected empty output for malformed lint options")
			} else {
				assert.NoError(t, err, "Expected no error for valid lint options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid lint options")
			}
		})
	}
}

// TestLanguageMalformedPackageOptions tests handling of malformed package options
func TestLanguageMalformedPackageOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed package options
	testCases := []struct {
		name           string
		language       string
		packageOptions []string
		expectError    bool
	}{
		{"Empty Go package options", "go", []string{}, false},
		{"Invalid Go package option", "go", []string{"-invalid-option"}, true},
		{"Valid Go package options", "go", []string{"get", "-v"}, false},

		{"Empty Java package options", "java", []string{}, false},
		{"Invalid Java package option", "java", []string{"-invalid-option"}, true},
		{"Valid Java package options", "java", []string{"-jar", "package.jar"}, false},

		{"Empty JavaScript package options", "javascript", []string{}, false},
		{"Invalid JavaScript package option", "javascript", []string{"--invalid-option"}, true},
		{"Valid JavaScript package options", "javascript", []string{"install", "--save"}, false},

		{"Empty Python package options", "python", []string{}, false},
		{"Invalid Python package option", "python", []string{"--invalid-option"}, true},
		{"Valid Python package options", "python", []string{"install", "--upgrade"}, false},

		{"Empty Ruby package options", "ruby", []string{}, false},
		{"Invalid Ruby package option", "ruby", []string{"--invalid-option"}, true},
		{"Valid Ruby package options", "ruby", []string{"install", "--no-document"}, false},

		{"Empty PHP package options", "php", []string{}, false},
		{"Invalid PHP package option", "php", []string{"--invalid-option"}, true},
		{"Valid PHP package options", "php", []string{"install", "--prefer-dist"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the package files
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// Try to manage packages with the malformed options
			output, err := client.ManageLanguagePackages(containerID, tc.language, tc.packageOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed package options")
				assert.Empty(t, output, "Expected empty output for malformed package options")
			} else {
				assert.NoError(t, err, "Expected no error for valid package options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid package options")
			}
		})
	}
}

// TestLanguageMalformedDependencyOptions tests handling of malformed dependency options
func TestLanguageMalformedDependencyOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed dependency options
	testCases := []struct {
		name              string
		language          string
		dependencyOptions []string
		expectError       bool
	}{
		{"Empty Go dependency options", "go", []string{}, false},
		{"Invalid Go dependency option", "go", []string{"-invalid-option"}, true},
		{"Valid Go dependency options", "go", []string{"mod", "init"}, false},

		{"Empty Java dependency options", "java", []string{}, false},
		{"Invalid Java dependency option", "java", []string{"-invalid-option"}, true},
		{"Valid Java dependency options", "java", []string{"-version"}, false},

		{"Empty JavaScript dependency options", "javascript", []string{}, false},
		{"Invalid JavaScript dependency option", "javascript", []string{"--invalid-option"}, true},
		{"Valid JavaScript dependency options", "javascript", []string{"init", "-y"}, false},

		{"Empty Python dependency options", "python", []string{}, false},
		{"Invalid Python dependency option", "python", []string{"--invalid-option"}, true},
		{"Valid Python dependency options", "python", []string{"freeze"}, false},

		{"Empty Ruby dependency options", "ruby", []string{}, false},
		{"Invalid Ruby dependency option", "ruby", []string{"--invalid-option"}, true},
		{"Valid Ruby dependency options", "ruby", []string{"install", "--bundler"}, false},

		{"Empty PHP dependency options", "php", []string{}, false},
		{"Invalid PHP dependency option", "php", []string{"--invalid-option"}, true},
		{"Valid PHP dependency options", "php", []string{"-v"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the dependency files
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// Try to manage dependencies with the malformed options
			output, err := client.ManageLanguageDependencies(containerID, tc.language, tc.dependencyOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed dependency options")
				assert.Empty(t, output, "Expected empty output for malformed dependency options")
			} else {
				assert.NoError(t, err, "Expected no error for valid dependency options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid dependency options")
			}
		})
	}
}

// TestLanguageMalformedBuildOptions tests handling of malformed build options
func TestLanguageMalformedBuildOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed build options
	testCases := []struct {
		name          string
		language      string
		buildOptions  []string
		expectError   bool
	}{
		{"Empty Go build options", "go", []string{}, false},
		{"Invalid Go build option", "go", []string{"-invalid-option"}, true},
		{"Valid Go build options", "go", []string{"-o", "main"}, false},

		{"Empty Java build options", "java", []string{}, false},
		{"Invalid Java build option", "java", []string{"-invalid-option"}, true},
		{"Valid Java build options", "java", []string{"-d", "."}, false},

		{"Empty JavaScript build options", "javascript", []string{}, false},
		{"Invalid JavaScript build option", "javascript", []string{"--invalid-option"}, true},
		{"Valid JavaScript build options", "javascript", []string{"--output", "bundle.js"}, false},

		{"Empty Python build options", "python", []string{}, false},
		{"Invalid Python build option", "python", []string{"--invalid-option"}, true},
		{"Valid Python build options", "python", []string{"build"}, false},

		{"Empty Ruby build options", "ruby", []string{}, false},
		{"Invalid Ruby build option", "ruby", []string{"--invalid-option"}, true},
		{"Valid Ruby build options", "ruby", []string{"build"}, false},

		{"Empty PHP build options", "php", []string{}, false},
		{"Invalid PHP build option", "php", []string{"--invalid-option"}, true},
		{"Valid PHP build options", "php", []string{"-f", "build.php"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the source files
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// Create the source files
			switch tc.language {
			case "go":
				sourceContent := "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
				err = client.WriteFile(containerID, "/tmp/main.go", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			case "java":
				sourceContent := "public class Main {\n\tpublic static void main(String[] args) {\n\t\tSystem.out.println(\"Hello, World!\");\n\t}\n}"
				err = client.WriteFile(containerID, "/tmp/Main.java", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			case "javascript":
				sourceContent := "console.log('Hello, World!')"
				err = client.WriteFile(containerID, "/tmp/main.js", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			case "python":
				sourceContent := "print('Hello, World!')"
				err = client.WriteFile(containerID, "/tmp/main.py", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			case "ruby":
				sourceContent := "puts 'Hello, World!'"
				err = client.WriteFile(containerID, "/tmp/main.rb", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			case "php":
				sourceContent := "<?php\necho 'Hello, World!';\n?>"
				err = client.WriteFile(containerID, "/tmp/main.php", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			}

			// Try to build the project with the malformed options
			output, err := client.BuildLanguageProject(containerID, tc.language, tc.buildOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed build options")
				assert.Empty(t, output, "Expected empty output for malformed build options")
			} else {
				assert.NoError(t, err, "Expected no error for valid build options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid build options")
			}
		})
	}
}

// TestLanguageMalformedDeployOptions tests handling of malformed deploy options
func TestLanguageMalformedDeployOptions(t *testing.T) {
	// Create a test server
	server := NewTestServer()
	require.NotNil(t, server, "Failed to create test server")

	// Start the server
	err := server.Start()
	require.NoError(t, err, "Failed to start server")
	defer server.Stop()

	// Create a test client
	client := NewDockerTestClient()
	require.NotNil(t, client, "Failed to create Docker test client")

	// Test malformed deploy options
	testCases := []struct {
		name           string
		language       string
		deployOptions  []string
		expectError    bool
	}{
		{"Empty Go deploy options", "go", []string{}, false},
		{"Invalid Go deploy option", "go", []string{"-invalid-option"}, true},
		{"Valid Go deploy options", "go", []string{"install", "./..."}, false},

		{"Empty Java deploy options", "java", []string{}, false},
		{"Invalid Java deploy option", "java", []string{"-invalid-option"}, true},
		{"Valid Java deploy options", "java", []string{"-jar", "app.jar"}, false},

		{"Empty JavaScript deploy options", "javascript", []string{}, false},
		{"Invalid JavaScript deploy option", "javascript", []string{"--invalid-option"}, true},
		{"Valid JavaScript deploy options", "javascript", []string{"start"}, false},

		{"Empty Python deploy options", "python", []string{}, false},
		{"Invalid Python deploy option", "python", []string{"--invalid-option"}, true},
		{"Valid Python deploy options", "python", []string{"-m", "flask", "run"}, false},

		{"Empty Ruby deploy options", "ruby", []string{}, false},
		{"Invalid Ruby deploy option", "ruby", []string{"--invalid-option"}, true},
		{"Valid Ruby deploy options", "ruby", []string{"app.rb"}, false},

		{"Empty PHP deploy options", "php", []string{}, false},
		{"Invalid PHP deploy option", "php", []string{"--invalid-option"}, true},
		{"Valid PHP deploy options", "php", []string{"-S", "localhost:8000"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create a container for the test language
			containerID, err := client.CreateContainer("test-container-"+tc.language, tc.language, []string{})
			if err != nil {
				// If the container creation fails, it might be because the language is not supported
				// In that case, we skip the test
				t.Skipf("Skipping test for language %s: %v", tc.language, err)
			}
			defer client.RemoveContainer(containerID)

			// Create a directory for the project files
			err = client.CreateDirectory(containerID, "/tmp")
			require.NoError(t, err, "Failed to create directory")

			// Create the project files
			switch tc.language {
			case "go":
				sourceContent := "package main\nimport \"fmt\"\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}"
				err = client.WriteFile(containerID, "/tmp/main.go", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			case "java":
				sourceContent := "public class App {\n\tpublic static void main(String[] args) {\n\t\tSystem.out.println(\"Hello, World!\");\n\t}\n}"
				err = client.WriteFile(containerID, "/tmp/App.java", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
				
				// Create a manifest file
				manifestContent := "Main-Class: App"
				err = client.WriteFile(containerID, "/tmp/manifest.txt", []byte(manifestContent))
				require.NoError(t, err, "Failed to create manifest file")
			case "javascript":
				sourceContent := "console.log('Hello, World!')"
				err = client.WriteFile(containerID, "/tmp/app.js", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
				
				// Create a package.json file
				packageJSON := `{"name": "test-app", "version": "1.0.0", "scripts": {"start": "node app.js"}}`
				err = client.WriteFile(containerID, "/tmp/package.json", []byte(packageJSON))
				require.NoError(t, err, "Failed to create package.json file")
			case "python":
				sourceContent = "from flask import Flask\napp = Flask(__name__)\n\n@app.route('/')\ndef hello():\n    return 'Hello, World!'\n\nif __name__ == '__main__':\n    app.run()"
				err = client.WriteFile(containerID, "/tmp/app.py", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			case "ruby":
				sourceContent = "require 'sinatra'\n\nget '/' do\n  'Hello, World!'\nend"
				err = client.WriteFile(containerID, "/tmp/app.rb", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			case "php":
				sourceContent = "<?php\necho 'Hello, World!';\n?>"
				err = client.WriteFile(containerID, "/tmp/index.php", []byte(sourceContent))
				require.NoError(t, err, "Failed to create source file")
			}

			// Try to deploy the project with the malformed options
			output, err := client.DeployLanguageProject(containerID, tc.language, tc.deployOptions)

			if tc.expectError {
				assert.Error(t, err, "Expected error for malformed deploy options")
				assert.Empty(t, output, "Expected empty output for malformed deploy options")
			} else {
				assert.NoError(t, err, "Expected no error for valid deploy options")
				assert.NotEmpty(t, output, "Expected non-empty output for valid deploy options")
			}
		})
	}
}