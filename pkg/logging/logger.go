// Package logging provides a structured logging system for the MCP Docker Sandbox Server.
// It supports multiple output formats (JSON and text), configurable log levels, and log rotation.
// The system is built on top of logrus and lumberjack libraries for enterprise-grade logging.
package logging

import (
	"io" // Import for I/O operations
	"os" // Import for OS-level operations
	"path/filepath" // Import for file path manipulation
	"time" // Import for time-related operations

	"github.com/sirupsen/logrus" // Import for logrus logging library
	"gopkg.in/natefinch/lumberjack.v2" // Import for log rotation functionality
)

// LogLevel represents the severity level for logging
// It defines the verbosity of logs that should be captured by the logger
type LogLevel string

// Define constants for all supported log levels
// These levels follow the standard logrus severity hierarchy
const (
	// DebugLevel for detailed diagnostic information
	DebugLevel LogLevel = "debug"
	// InfoLevel for general informational messages
	InfoLevel  LogLevel = "info"
	// WarnLevel for potentially harmful situations
	WarnLevel  LogLevel = "warn"
	// ErrorLevel for error events that might still allow the application to continue running
	ErrorLevel LogLevel = "error"
	// FatalLevel for very severe error events that will presumably lead the application to abort
	FatalLevel LogLevel = "fatal"
)

// Logger represents a configurable logger instance
// It embeds the logrus.Logger and provides additional functionality
type Logger struct {
	// TODO: Implement custom logger fields for session tracking
	*logrus.Logger // Embedding the logrus.Logger for core functionality
}

// LoggerConfig holds configuration for the logger
// It defines all parameters that can be customized for the logger
type LoggerConfig struct {
	// TODO: Add support for environment-specific configuration overrides
	Level      LogLevel // Log level determines verbosity of logs
	Format     string // "json" or "text" format for log output
	Output     string // "stdout", "stderr", or file path for log destination
	MaxSize    int    // in MB, maximum size before log rotation
	MaxBackups int // Maximum number of old log files to retain
	MaxAge     int    // in days, maximum age of log files before deletion
	Compress   bool // Whether to compress rotated log files
}

// NewLogger creates a new logger instance with the specified configuration
// This is a simplified constructor that only requires the log level
func NewLogger(level LogLevel) *Logger {
	// Convert string level to logrus level
	logrusLevel, err := logrus.ParseLevel(string(level))
	// TODO: Add custom error handling for invalid log levels
	if err != nil {
		// Default to InfoLevel if parsing fails
		logrusLevel = logrus.InfoLevel
	}

	// Create base logger
	baseLogger := logrus.New()
	// TODO: Add support for custom logger hooks for event processing
	baseLogger.SetLevel(logrusLevel)
	
	// Create our logger wrapper
	logger := &Logger{
		Logger: baseLogger,
	}

	// Configure formatter based on format type
	logger.setFormatter("json")

	// Set output to stdout by default
	logger.SetOutput(os.Stdout)

	return logger
}

// Configure applies the given configuration to the logger
// This method allows runtime reconfiguration of the logger
func (l *Logger) Configure(config *LoggerConfig) {
	// Set log level
	if level, err := logrus.ParseLevel(string(config.Level)); err == nil {
		// TODO: Add validation for custom log levels
		l.SetLevel(level)
	}

	// Set formatter
	l.setFormatter(config.Format)

	// Set output
	l.setOutput(config)
}

// setFormatter configures the log formatter based on the format type
// This private method handles the specifics of formatter configuration
func (l *Logger) setFormatter(formatType string) {
	switch formatType {
	case "json":
		// TODO: Add support for custom JSON field mappings
		l.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
			},
		})
	case "text":
		// TODO: Add support for custom text formatting options
		l.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
			DisableColors:   false,
			ForceColors:     true,
		})
	default:
		// Default to JSON formatter for unrecognized formats
		l.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	}
}

// setOutput configures the log output destination
// This private method handles the specifics of output configuration
func (l *Logger) setOutput(config *LoggerConfig) {
	var output io.Writer
	// TODO: Add support for multiple output destinations

	switch config.Output {
	case "stdout":
		output = os.Stdout
	case "stderr":
		output = os.Stderr
	default:
		// Treat as file path and set up log rotation
		// TODO: Add validation for file path accessibility
		output = &lumberjack.Logger{
			Filename:   config.Output,
			MaxSize:    config.MaxSize,
			MaxBackups: config.MaxBackups,
			MaxAge:     config.MaxAge,
			Compress:   config.Compress,
		}
	}

	l.SetOutput(output)
}

// WithField adds a single field to the log entry
// This method enables structured logging with key-value pairs
func (l *Logger) WithField(key string, value interface{}) *logrus.Entry {
	// TODO: Add validation for field keys and values
	return l.Logger.WithField(key, value)
}

// WithFields adds multiple fields to the log entry
// This method enables structured logging with multiple key-value pairs
func (l *Logger) WithFields(fields logrus.Fields) *logrus.Entry {
	// TODO: Add validation for field map
	return l.Logger.WithFields(fields)
}

// WithError adds an error field to the log entry
// This method provides a convenient way to log errors with stack traces
func (l *Logger) WithError(err error) *logrus.Entry {
	// TODO: Add custom error formatting options
	return l.Logger.WithError(err)
}

// Debug logs a message at DebugLevel
// This method is for detailed diagnostic information
func (l *Logger) Debug(args ...interface{}) {
	// TODO: Add conditional debug logging based on context
	l.Logger.Debug(args...)
}

// Debugf logs a formatted message at DebugLevel
// This method is for formatted detailed diagnostic information
func (l *Logger) Debugf(format string, args ...interface{}) {
	// TODO: Add validation for format string
	l.Logger.Debugf(format, args...)
}

// Info logs a message at InfoLevel
// This method is for general informational messages
func (l *Logger) Info(args ...interface{}) {
	// TODO: Add structured field support for info messages
	l.Logger.Info(args...)
}

// Infof logs a formatted message at InfoLevel
// This method is for formatted general informational messages
func (l *Logger) Infof(format string, args ...interface{}) {
	// TODO: Add performance metrics for info logging
	l.Logger.Infof(format, args...)
}

// Warn logs a message at WarnLevel
// This method is for potentially harmful situations
func (l *Logger) Warn(args ...interface{}) {
	// TODO: Add alerting mechanism for warning messages
	l.Logger.Warn(args...)
}

// Warnf logs a formatted message at WarnLevel
// This method is for formatted potentially harmful situations
func (l *Logger) Warnf(format string, args ...interface{}) {
	// TODO: Add rate limiting for warning messages
	l.Logger.Warnf(format, args...)
}

// Error logs a message at ErrorLevel
// This method is for error events that might still allow the application to continue
func (l *Logger) Error(args ...interface{}) {
	// TODO: Add error tracking and aggregation
	l.Logger.Error(args...)
}

// Errorf logs a formatted message at ErrorLevel
// This method is for formatted error events that might still allow the application to continue
func (l *Logger) Errorf(format string, args ...interface{}) {
	// TODO: Add error context enrichment
	l.Logger.Errorf(format, args...)
}

// Fatal logs a message at FatalLevel and then calls os.Exit(1)
// This method is for very severe error events that will presumably lead the application to abort
func (l *Logger) Fatal(args ...interface{}) {
	// TODO: Add cleanup before exit
	l.Logger.Fatal(args...)
}

// Fatalf logs a formatted message at FatalLevel and then calls os.Exit(1)
// This method is for formatted very severe error events that will presumably lead the application to abort
func (l *Logger) Fatalf(format string, args ...interface{}) {
	// TODO: Add state preservation before exit
	l.Logger.Fatalf(format, args...)
}

// Panic logs a message at PanicLevel and then panics
// This method is for situations that require immediate attention and recovery
func (l *Logger) Panic(args ...interface{}) {
	// TODO: Add panic recovery mechanism
	l.Logger.Panic(args...)
}

// Panicf logs a formatted message at PanicLevel and then panics
// This method is for formatted situations that require immediate attention and recovery
func (l *Logger) Panicf(format string, args ...interface{}) {
	// TODO: Add structured panic information
	l.Logger.Panicf(format, args...)
}

// GetLogLevel returns the current log level as a string
// This method enables introspection of the logger's current configuration
func (l *Logger) GetLogLevel() string {
	// TODO: Add support for custom log level names
	return l.Logger.GetLevel().String()
}

// SetLogLevel sets the log level
// This method allows dynamic adjustment of logging verbosity
func (l *Logger) SetLogLevel(level LogLevel) error {
	// TODO: Add validation for custom log levels
	logrusLevel, err := logrus.ParseLevel(string(level))
	if err != nil {
		return err
	}
	// TODO: Add event notification for log level changes
	l.Logger.SetLevel(logrusLevel)
	return nil
}

// Ensure directory exists for log file
// This private helper function creates the directory for log files if it doesn't exist
func ensureLogDirExists(filePath string) error {
	// Skip directory creation for stdout/stderr
	if filePath == "stdout" || filePath == "stderr" {
		return nil
	}
	
	// Extract directory path from file path
	dir := filepath.Dir(filePath)
	// Skip if directory is empty (current directory)
	if dir == "" {
		return nil
	}
	
	// TODO: Add permission validation for directory creation
	return os.MkdirAll(dir, 0755)
}

// NewLoggerFromConfig creates a new logger with full configuration
// This is the comprehensive constructor that uses all configuration options
func NewLoggerFromConfig(config *LoggerConfig) (*Logger, error) {
	// Ensure log directory exists if writing to file
	if err := ensureLogDirExists(config.Output); err != nil {
		return nil, err
	}

	// Convert string level to logrus level
	logrusLevel, err := logrus.ParseLevel(string(config.Level))
	// TODO: Add custom error handling for invalid log levels
	if err != nil {
		logrusLevel = logrus.InfoLevel
	}

	// Create base logger
	baseLogger := logrus.New()
	// TODO: Add support for custom logger initialization options
	baseLogger.SetLevel(logrusLevel)
	
	// Create our logger wrapper
	logger := &Logger{
		Logger: baseLogger,
	}

	// Apply configuration
	logger.Configure(config)

	return logger, nil
}