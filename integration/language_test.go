package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLanguageIntegration(t *testing.T) {
	// Test case 1: Python language operations
	t.Run("PythonLanguageOperations", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull a Python image
		err := client.PullImage("python:3.9-slim")
		require.NoError(t, err)

		// Create a container for Python execution
		containerID, err := client.CreateContainerWithVolumes(
			"python:3.9-slim",
			"python-test-container",
			[]string{"python", "/tmp/test.py"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Create a Python script file
		pythonScript := `print("Hello, world!")
print("This is a Python script")
for i in range(5):
    print(f"Count: {i}")`
		err = client.CreateFile("/tmp/test.py", pythonScript)
		require.NoError(t, err)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello, world!")
		assert.Contains(t, logs, "This is a Python script")
		assert.Contains(t, logs, "Count: 0")
		assert.Contains(t, logs, "Count: 4")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the Python script file
		err = client.RemoveFile("/tmp/test.py")
		require.NoError(t, err)
	})

	// Test case 2: JavaScript language operations
	t.Run("JavaScriptLanguageOperations", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull a Node.js image
		err := client.PullImage("node:16-slim")
		require.NoError(t, err)

		// Create a container for JavaScript execution
		containerID, err := client.CreateContainerWithVolumes(
			"node:16-slim",
			"javascript-test-container",
			[]string{"node", "/tmp/test.js"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Create a JavaScript script file
		javascriptScript := `console.log("Hello, world!");
console.log("This is a JavaScript script");
for (let i = 0; i < 5; i++) {
    console.log("Count: " + i);
}`
		err = client.CreateFile("/tmp/test.js", javascriptScript)
		require.NoError(t, err)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello, world!")
		assert.Contains(t, logs, "This is a JavaScript script")
		assert.Contains(t, logs, "Count: 0")
		assert.Contains(t, logs, "Count: 4")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the JavaScript script file
		err = client.RemoveFile("/tmp/test.js")
		require.NoError(t, err)
	})

	// Test case 3: Go language operations
	t.Run("GoLanguageOperations", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull a Go image
		err := client.PullImage("golang:1.17-alpine")
		require.NoError(t, err)

		// Create a container for Go execution
		containerID, err := client.CreateContainerWithVolumes(
			"golang:1.17-alpine",
			"go-test-container",
			[]string{"go", "run", "/tmp/test.go"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Create a Go program file
		goProgram := `package main

import "fmt"

func main() {
	fmt.Println("Hello, world!")
	fmt.Println("This is a Go program")
	for i := 0; i < 5; i++ {
		fmt.Printf("Count: %d\n", i)
	}
}`
		err = client.CreateFile("/tmp/test.go", goProgram)
		require.NoError(t, err)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello, world!")
		assert.Contains(t, logs, "This is a Go program")
		assert.Contains(t, logs, "Count: 0")
		assert.Contains(t, logs, "Count: 4")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the Go program file
		err = client.RemoveFile("/tmp/test.go")
		require.NoError(t, err)
	})

	// Test case 4: Java language operations
	t.Run("JavaLanguageOperations", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull a Java image
		err := client.PullImage("openjdk:11-slim")
		require.NoError(t, err)

		// Create a container for Java execution
		containerID, err := client.CreateContainerWithVolumes(
			"openjdk:11-slim",
			"java-test-container",
			[]string{"java", "/tmp/Test.java"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Create a Java program file
		javaProgram := `public class Test {
    public static void main(String[] args) {
        System.out.println("Hello, world!");
        System.out.println("This is a Java program");
        for (int i = 0; i < 5; i++) {
            System.out.println("Count: " + i);
        }
    }
}`
		err = client.CreateFile("/tmp/Test.java", javaProgram)
		require.NoError(t, err)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello, world!")
		assert.Contains(t, logs, "This is a Java program")
		assert.Contains(t, logs, "Count: 0")
		assert.Contains(t, logs, "Count: 4")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the Java program file
		err = client.RemoveFile("/tmp/Test.java")
		require.NoError(t, err)
	})

	// Test case 5: Ruby language operations
	t.Run("RubyLanguageOperations", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull a Ruby image
		err := client.PullImage("ruby:3.0-slim")
		require.NoError(t, err)

		// Create a container for Ruby execution
		containerID, err := client.CreateContainerWithVolumes(
			"ruby:3.0-slim",
			"ruby-test-container",
			[]string{"ruby", "/tmp/test.rb"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Create a Ruby script file
		rubyScript := `puts "Hello, world!"
puts "This is a Ruby script"
(0..4).each do |i|
  puts "Count: #{i}"
end`
		err = client.CreateFile("/tmp/test.rb", rubyScript)
		require.NoError(t, err)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello, world!")
		assert.Contains(t, logs, "This is a Ruby script")
		assert.Contains(t, logs, "Count: 0")
		assert.Contains(t, logs, "Count: 4")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the Ruby script file
		err = client.RemoveFile("/tmp/test.rb")
		require.NoError(t, err)
	})

	// Test case 6: PHP language operations
	t.Run("PHPLanguageOperations", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull a PHP image
		err := client.PullImage("php:8.0-cli")
		require.NoError(t, err)

		// Create a container for PHP execution
		containerID, err := client.CreateContainerWithVolumes(
			"php:8.0-cli",
			"php-test-container",
			[]string{"php", "/tmp/test.php"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Create a PHP script file
		phpScript := `<?php
echo "Hello, world!\n";
echo "This is a PHP script\n";
for ($i = 0; $i < 5; $i++) {
    echo "Count: $i\n";
}
?>`
		err = client.CreateFile("/tmp/test.php", phpScript)
		require.NoError(t, err)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello, world!")
		assert.Contains(t, logs, "This is a PHP script")
		assert.Contains(t, logs, "Count: 0")
		assert.Contains(t, logs, "Count: 4")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the PHP script file
		err = client.RemoveFile("/tmp/test.php")
		require.NoError(t, err)
	})
}

func TestLanguageFileOperations(t *testing.T) {
	// Test case 1: Language file operations with Python
	t.Run("LanguageFileOperationsWithPython", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull a Python image
		err := client.PullImage("python:3.9-slim")
		require.NoError(t, err)

		// Create a container for Python execution
		containerID, err := client.CreateContainerWithVolumes(
			"python:3.9-slim",
			"python-file-test-container",
			[]string{"python", "/tmp/file_operations.py"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Create a Python script file that performs file operations
		pythonScript := `import os

# Create a directory
os.makedirs("/tmp/test_dir", exist_ok=True)

# Create a file and write to it
with open("/tmp/test_dir/test_file.txt", "w") as f:
    f.write("Hello, world!")

# Read the file
with open("/tmp/test_dir/test_file.txt", "r") as f:
    content = f.read()
    print(content)

# List files in the directory
files = os.listdir("/tmp/test_dir")
print("Files in directory:", files)

# Remove the file
os.remove("/tmp/test_dir/test_file.txt")

# Remove the directory
os.rmdir("/tmp/test_dir")

print("File operations completed successfully")`
		err = client.CreateFile("/tmp/file_operations.py", pythonScript)
		require.NoError(t, err)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello, world!")
		assert.Contains(t, logs, "Files in directory: ['test_file.txt']")
		assert.Contains(t, logs, "File operations completed successfully")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the Python script file
		err = client.RemoveFile("/tmp/file_operations.py")
		require.NoError(t, err)
	})

	// Test case 2: Language file operations with JavaScript
	t.Run("LanguageFileOperationsWithJavaScript", func(t *testing.T) {
		// Create a new test server
		server := NewTestServer()
		require.NotNil(t, server)
		defer server.Close()

		// Create a Docker client
		client := NewDockerTestClient()
		require.NotNil(t, client)

		// Pull a Node.js image
		err := client.PullImage("node:16-slim")
		require.NoError(t, err)

		// Create a container for JavaScript execution
		containerID, err := client.CreateContainerWithVolumes(
			"node:16-slim",
			"javascript-file-test-container",
			[]string{"node", "/tmp/file_operations.js"},
			map[string]string{"/tmp": "/tmp"},
		)
		require.NoError(t, err)
		assert.NotEmpty(t, containerID)

		// Create a JavaScript script file that performs file operations
		javascriptScript := `const fs = require('fs');
const path = require('path');

// Create a directory
const dirPath = '/tmp/test_dir';
if (!fs.existsSync(dirPath)) {
    fs.mkdirSync(dirPath);
}

// Create a file and write to it
const filePath = path.join(dirPath, 'test_file.txt');
fs.writeFileSync(filePath, 'Hello, world!');

// Read the file
const content = fs.readFileSync(filePath, 'utf8');
console.log(content);

// List files in the directory
const files = fs.readdirSync(dirPath);
console.log('Files in directory:', files);

// Remove the file
fs.unlinkSync(filePath);

// Remove the directory
fs.rmdirSync(dirPath);

console.log('File operations completed successfully');`
		err = client.CreateFile("/tmp/file_operations.js", javascriptScript)
		require.NoError(t, err)

		// Start the container
		err = client.StartContainer(containerID)
		require.NoError(t, err)

		// Wait for the container to finish
		err = client.WaitContainer(containerID)
		require.NoError(t, err)

		// Get the container logs
		logs, err := client.GetContainerLogs(containerID)
		require.NoError(t, err)
		assert.Contains(t, logs, "Hello, world!")
		assert.Contains(t, logs, "Files in directory: [ 'test_file.txt' ]")
		assert.Contains(t, logs, "File operations completed successfully")

		// Stop the container
		err = client.StopContainer(containerID)
		require.NoError(t, err)

		// Remove the container
		err = client.RemoveContainer(containerID)
		require.NoError(t, err)

		// Remove the JavaScript script file
		err = client.RemoveFile("/tmp/file_operations.js")
		require.NoError(t, err)
	})
}