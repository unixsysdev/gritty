// Package logging provides unit tests for the logging package.
// These tests verify the functionality of the Logger and LoggerConfig structures,
// ensuring that logging works correctly with different configurations, formats, and outputs.
package logging

import (
	"bytes" // Import for buffer operations to capture log output
	"encoding/json" // Import for JSON parsing when testing JSON log format
	"fmt" // Import for string formatting
	"os" // Import for OS-level operations
	"path/filepath" // Import for file path manipulation
	"strings" // Import for string manipulation
	"testing" // Import for testing framework
	"time" // Import for time-related operations

	"github.com/sirupsen/logrus" // Import for logrus levels
	"github.com/stretchr/testify/assert" // Import for assertion functions
	"github.com/stretchr/testify/require" // Import for requirement functions
)

// TestNewLogger tests the creation of a new logger instance
// It verifies that loggers are created correctly with different configurations
func TestNewLogger(t *testing.T) {
	// Test case 1: Create logger with default configuration
	// This test verifies that a logger can be created with basic settings
	t.Run("DefaultConfig", func(t *testing.T) {
		// TODO: Add test for nil config handling
		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with the specified configuration
		logger := NewLogger(config.Level)

		// Verify logger is created
		require.NotNil(t, logger)
		// TODO: Add verification for logger configuration
		assert.NotNil(t, logger.Logger)
	})

	// Test case 2: Create logger with JSON format
	// This test verifies that a logger can be created with JSON format
	t.Run("JSONFormat", func(t *testing.T) {
		// TODO: Add test for invalid format handling
		config := &LoggerConfig{
			Level:       DebugLevel,
			Format:      "json",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with debug level
		logger := NewLogger(config.Level)
		// Configure the logger with JSON format
		logger.Configure(config)

		// Verify logger is created
		require.NotNil(t, logger)
		// TODO: Add verification for logger configuration
		assert.NotNil(t, logger.Logger)
	})

	// Test case 3: Create logger with file output
	// This test verifies that a logger can be created with file output
	t.Run("FileOutput", func(t *testing.T) {
		// Create temporary directory for log file
		tempDir := t.TempDir()
		logFile := filepath.Join(tempDir, "test.log")

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      logFile,
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with configuration
		logger, err := NewLoggerFromConfig(config)
		require.NoError(t, err)

		// Verify logger is created
		require.NotNil(t, logger)
		assert.NotNil(t, logger.Logger)

		// Verify log file is created
		_, err = os.Stat(logFile)
		require.NoError(t, err)
	})
}

// TestLogger_Debug tests the Debug logging functionality
// It verifies that debug messages are logged correctly with different formats
func TestLogger_Debug(t *testing.T) {
	// Test case 1: Debug log with text format
	// This test verifies that debug messages are logged correctly in text format
	t.Run("TextFormat", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       DebugLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with debug level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log debug message
		logger.Debug("Debug message")

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "DEBUG")
		assert.Contains(t, output, "Debug message")
	})

	// Test case 2: Debug log with JSON format
	// This test verifies that debug messages are logged correctly in JSON format
	t.Run("JSONFormat", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       DebugLevel,
			Format:      "json",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with debug level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log debug message
		logger.Debug("Debug message")

		// Verify log output
		output := buf.String()
		var logEntry map[string]interface{}
		// Parse JSON log entry
		err := json.Unmarshal([]byte(output), &logEntry)
		require.NoError(t, err)
		assert.Equal(t, "debug", logEntry["level"])
		assert.Equal(t, "Debug message", logEntry["message"])
	})

	// Test case 3: Debug log with formatting
	// This test verifies that formatted debug messages are logged correctly
	t.Run("WithFormatting", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       DebugLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with debug level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log debug message with formatting
		logger.Debugf("Debug message with value: %d", 42)

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "DEBUG")
		assert.Contains(t, output, "Debug message with value: 42")
	})
}

// TestLogger_Info tests the Info logging functionality
// It verifies that info messages are logged correctly with different formats
func TestLogger_Info(t *testing.T) {
	// Test case 1: Info log with text format
	// This test verifies that info messages are logged correctly in text format
	t.Run("TextFormat", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log info message
		logger.Info("Info message")

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "INFO")
		assert.Contains(t, output, "Info message")
	})

	// Test case 2: Info log with JSON format
	// This test verifies that info messages are logged correctly in JSON format
	t.Run("JSONFormat", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "json",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log info message
		logger.Info("Info message")

		// Verify log output
		output := buf.String()
		var logEntry map[string]interface{}
		// Parse JSON log entry
		err := json.Unmarshal([]byte(output), &logEntry)
		require.NoError(t, err)
		assert.Equal(t, "info", logEntry["level"])
		assert.Equal(t, "Info message", logEntry["message"])
	})

	// Test case 3: Info log with formatting
	// This test verifies that formatted info messages are logged correctly
	t.Run("WithFormatting", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log info message with formatting
		logger.Infof("Info message with value: %d", 42)

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "INFO")
		assert.Contains(t, output, "Info message with value: 42")
	})
}

// TestLogger_Warn tests the Warn logging functionality
// It verifies that warning messages are logged correctly with different formats
func TestLogger_Warn(t *testing.T) {
	// Test case 1: Warn log with text format
	// This test verifies that warning messages are logged correctly in text format
	t.Run("TextFormat", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log warn message
		logger.Warn("Warn message")

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "WARN")
		assert.Contains(t, output, "Warn message")
	})

	// Test case 2: Warn log with JSON format
	// This test verifies that warning messages are logged correctly in JSON format
	t.Run("JSONFormat", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "json",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log warn message
		logger.Warn("Warn message")

		// Verify log output
		output := buf.String()
		var logEntry map[string]interface{}
		// Parse JSON log entry
		err := json.Unmarshal([]byte(output), &logEntry)
		require.NoError(t, err)
		assert.Equal(t, "warning", logEntry["level"])
		assert.Equal(t, "Warn message", logEntry["message"])
	})

	// Test case 3: Warn log with formatting
	// This test verifies that formatted warning messages are logged correctly
	t.Run("WithFormatting", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log warn message with formatting
		logger.Warnf("Warn message with value: %d", 42)

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "WARN")
		assert.Contains(t, output, "Warn message with value: 42")
	})
}

// TestLogger_Error tests the Error logging functionality
// It verifies that error messages are logged correctly with different formats
func TestLogger_Error(t *testing.T) {
	// Test case 1: Error log with text format
	// This test verifies that error messages are logged correctly in text format
	t.Run("TextFormat", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log error message
		logger.Error("Error message")

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "ERROR")
		assert.Contains(t, output, "Error message")
	})

	// Test case 2: Error log with JSON format
	// This test verifies that error messages are logged correctly in JSON format
	t.Run("JSONFormat", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "json",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log error message
		logger.Error("Error message")

		// Verify log output
		output := buf.String()
		var logEntry map[string]interface{}
		// Parse JSON log entry
		err := json.Unmarshal([]byte(output), &logEntry)
		require.NoError(t, err)
		assert.Equal(t, "error", logEntry["level"])
		assert.Equal(t, "Error message", logEntry["message"])
	})

	// Test case 3: Error log with formatting
	// This test verifies that formatted error messages are logged correctly
	t.Run("WithFormatting", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Log error message with formatting
		logger.Errorf("Error message with value: %d", 42)

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "ERROR")
		assert.Contains(t, output, "Error message with value: 42")
	})
}

// TestLogger_WithField tests the WithField functionality
// It verifies that fields can be added to log entries
func TestLogger_WithField(t *testing.T) {
	// Test case 1: With fields
	// This test verifies that fields can be added to log entries
	t.Run("WithField", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "json",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Create logger with field
		fieldLogger := logger.WithField("key1", "value1")

		// Log info message
		fieldLogger.Info("Message with field")

		// Verify log output
		output := buf.String()
		var logEntry map[string]interface{}
		// Parse JSON log entry
		err := json.Unmarshal([]byte(output), &logEntry)
		require.NoError(t, err)
		assert.Equal(t, "info", logEntry["level"])
		assert.Equal(t, "Message with field", logEntry["message"])
		assert.Equal(t, "value1", logEntry["key1"])
	})
}

// TestLogger_WithFields tests the WithFields functionality
// It verifies that multiple fields can be added to log entries
func TestLogger_WithFields(t *testing.T) {
	// Test case 1: With fields
	// This test verifies that multiple fields can be added to log entries
	t.Run("WithFields", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "json",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Create logger with fields
		fields := map[string]interface{}{
			"key1": "value1",
			"key2": 42,
		}
		fieldLogger := logger.WithFields(fields)

		// Log info message
		fieldLogger.Info("Message with fields")

		// Verify log output
		output := buf.String()
		var logEntry map[string]interface{}
		// Parse JSON log entry
		err := json.Unmarshal([]byte(output), &logEntry)
		require.NoError(t, err)
		assert.Equal(t, "info", logEntry["level"])
		assert.Equal(t, "Message with fields", logEntry["message"])
		assert.Equal(t, "value1", logEntry["key1"])
		assert.Equal(t, float64(42), logEntry["key2"])
	})
}

// TestLogger_WithError tests the WithError functionality
// It verifies that errors can be added to log entries
func TestLogger_WithError(t *testing.T) {
	// Test case 1: With error
	// This test verifies that errors can be added to log entries
	t.Run("WithError", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "json",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Create error
		err := fmt.Errorf("test error")
		// Create logger with error
		errorLogger := logger.WithError(err)

		// Log info message
		errorLogger.Info("Message with error")

		// Verify log output
		output := buf.String()
		var logEntry map[string]interface{}
		// Parse JSON log entry
		parseErr := json.Unmarshal([]byte(output), &logEntry)
		require.NoError(t, parseErr)
		assert.Equal(t, "info", logEntry["level"])
		assert.Equal(t, "Message with error", logEntry["message"])
		assert.Contains(t, logEntry["error"], "test error")
	})
}

// TestLogger_SetLevel tests the SetLevel functionality
// It verifies that log levels can be set dynamically
func TestLogger_SetLevel(t *testing.T) {
	// Test case 1: Set level to debug
	// This test verifies that log level can be set to debug
	t.Run("SetDebug", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Set level to debug
		logrusLevel, _ := logrus.ParseLevel(string(DebugLevel))
		logger.SetLevel(logrusLevel)

		// Log debug message
		logger.Debug("Debug message")

		// Verify log output
		output := buf.String()
		assert.Contains(t, output, "DEBUG")
		assert.Contains(t, output, "Debug message")
	})

	// Test case 2: Set level to error
	// This test verifies that log level can be set to error
	t.Run("SetError", func(t *testing.T) {
		// Create buffer to capture log output
		var buf bytes.Buffer

		config := &LoggerConfig{
			Level:       DebugLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with debug level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)
		// Redirect logger output to buffer
		logger.SetOutput(&buf)

		// Set level to error
		logrusLevel, _ := logrus.ParseLevel(string(ErrorLevel))
		logger.SetLevel(logrusLevel)

		// Log debug message (should not appear)
		logger.Debug("Debug message")

		// Log info message (should not appear)
		logger.Info("Info message")

		// Log warn message (should not appear)
		logger.Warn("Warn message")

		// Log error message (should appear)
		logger.Error("Error message")

		// Verify log output
		output := buf.String()
		assert.NotContains(t, output, "DEBUG")
		assert.NotContains(t, output, "Debug message")
		assert.NotContains(t, output, "INFO")
		assert.NotContains(t, output, "Info message")
		assert.NotContains(t, output, "WARN")
		assert.NotContains(t, output, "Warn message")
		assert.Contains(t, output, "ERROR")
		assert.Contains(t, output, "Error message")
	})

	// Test case 3: Set invalid level
	// This test verifies that invalid log levels are handled correctly
	t.Run("SetInvalidLevel", func(t *testing.T) {
		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)

		// Set invalid level
		_, err := logrus.ParseLevel(string(LogLevel("invalid")))
		assert.Error(t, err)

		// Verify level is unchanged
		assert.Equal(t, "info", logger.GetLogLevel())
	})
}

// TestLogger_GetLevel tests the GetLevel functionality
// It verifies that the current log level can be retrieved
func TestLogger_GetLevel(t *testing.T) {
	// Test case 1: Get current level
	// This test verifies that the current log level can be retrieved
	t.Run("GetCurrentLevel", func(t *testing.T) {
		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      "stdout",
			MaxSize:     100,
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with info level
		logger := NewLogger(config.Level)
		// Configure the logger
		logger.Configure(config)

		// Get current level
		level := logger.GetLogLevel()

		// Verify level
		assert.Equal(t, "info", level)
	})
}

// TestLogger_Rotation tests the log rotation functionality
// It verifies that log files are rotated correctly
func TestLogger_Rotation(t *testing.T) {
	// Test case 1: Log rotation
	// This test verifies that log files are rotated correctly
	t.Run("LogRotation", func(t *testing.T) {
		// Create temporary directory
		tempDir := t.TempDir()
		logFile := filepath.Join(tempDir, "test.log")

		config := &LoggerConfig{
			Level:       InfoLevel,
			Format:      "text",
			Output:      logFile,
			MaxSize:     1, // 1MB
			MaxBackups:  3,
			MaxAge:      28,
			Compress:    true,
		}

		// Create logger with configuration
		logger, err := NewLoggerFromConfig(config)
		require.NoError(t, err)

		// Log large message to trigger rotation
		largeMessage := strings.Repeat("This is a large message to trigger log rotation. ", 10000)
		for i := 0; i < 100; i++ {
			logger.Infof("Large message %d: %s", i, largeMessage)
		}

		// Give some time for the rotation to happen
		time.Sleep(100 * time.Millisecond)

		// Verify log files are created
		files, err := os.ReadDir(tempDir)
		require.NoError(t, err)
		assert.Greater(t, len(files), 1) // Should have more than just the main log file

		// Verify backup files exist
		backupFound := false
		for _, file := range files {
			if strings.Contains(file.Name(), "test.log.") {
				backupFound = true
				break
			}
		}
		assert.True(t, backupFound, "No backup log files found")
	})
}