// Package main provides the entry point for the MCP Docker Sandbox Server application.
// This package is responsible for initializing and starting the server components,
// handling configuration, logging, and graceful shutdown.
package main

import (
	"context"        // For managing server lifecycle and cancellation
	"fmt"           // For formatted output
	"log"           // For basic logging
	"os"            // For operating system functionality
	"os/signal"     // For signal handling
	"syscall"       // For system call constants

	"github.com/go-sandbox-mcp/pkg/config"  // Configuration management package
	"github.com/go-sandbox-mcp/pkg/logging" // Logging system package
	"github.com/go-sandbox-mcp/pkg/mcp"     // MCP server implementation package
)

// main is the entry point for the MCP Docker Sandbox Server.
// It initializes all necessary components, starts the server, and handles graceful shutdown.
// The function follows a standard Go application pattern with proper error handling and resource cleanup.
func main() {
	// Create a context for the server lifecycle. This context will be used to
	// propagate cancellation signals throughout the application when shutting down.
	ctx, cancel := context.WithCancel(context.Background())
	// Ensure the cancel function is called when main exits to release resources
	defer cancel()

	// Set up signal handling for graceful shutdown. This allows the server to
	// respond properly to system signals like SIGINT (Ctrl+C) and SIGTERM.
	setupSignalHandling(cancel)

	// Initialize the server configuration by loading from environment variables
	// and configuration files. The configuration includes settings for logging,
	// server port, Docker settings, and other operational parameters.
	// The Load function reads configuration from multiple sources with environment variables taking precedence.
	// TODO: Load configuration from environment variables and config files
	cfg, err := config.Load()
	if err != nil {
		// If configuration loading fails, log the error and exit the application
		// This is a fatal error because the server cannot operate without proper configuration
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize the logger with the configured log level. The logger provides
	// structured logging capabilities with different severity levels (debug, info, warn, error).
	// The logger is used throughout the application for consistent logging.
	// TODO: Implement structured logging with proper log levels
	logger := logging.NewLogger(logging.LogLevel(cfg.Logging.Level))
	// Log the server startup message to indicate the application is starting
	logger.Info("Starting MCP Docker Sandbox Server...")

	// Create and start the MCP server with the loaded configuration and logger.
	// The server is responsible for handling MCP protocol requests, managing Docker containers,
	// and providing the sandbox environment for code execution.
	server := mcp.NewMCPServer(cfg, logger)
	// Start the server with the provided context. If starting fails, log the error and exit.
	if err := server.Start(ctx); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}

	// Log a success message indicating the server has started successfully
	logger.Info("Server started successfully")
	
	// Wait for shutdown signal by blocking on the context's Done channel.
	// This will unblock when the context is cancelled (e.g., when a signal is received).
	<-ctx.Done()
	// Log the shutdown message to indicate the server is shutting down
	logger.Info("Shutting down server...")

	// Gracefully shut down the server, allowing it to clean up resources
	// and complete any ongoing operations before terminating.
	if err := server.Stop(); err != nil {
		// If an error occurs during shutdown, log it but continue with the shutdown process
		logger.Errorf("Error during server shutdown: %v", err)
	}

	// Log a completion message indicating the server has shut down successfully
	logger.Info("Server shutdown completed")
}

// setupSignalHandling configures the application to respond to system signals
// for graceful shutdown. This function sets up a channel to receive signals
// and starts a goroutine to handle them when they occur.
//
// Parameters:
//   cancel: A context.CancelFunc that will be called when a shutdown signal is received
//
// The function handles SIGINT (interrupt signal, typically Ctrl+C) and SIGTERM (termination signal),
// which are the standard signals for graceful shutdown in Unix-like systems.
func setupSignalHandling(cancel context.CancelFunc) {
	// Create a buffered channel to receive signals. The buffer size of 1 ensures
	// that signals are not missed if they arrive before the channel is read.
	sigChan := make(chan os.Signal, 1)
	// Notify the channel when SIGINT or SIGTERM signals are received
	// This registers the channel with the signal package for these specific signals
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start a goroutine to handle signals asynchronously. This prevents blocking
	// the main function while waiting for signals.
	go func() {
		// Block until a signal is received on the channel
		sig := <-sigChan
		// Print the received signal for debugging and logging purposes
		fmt.Printf("Received signal: %v\n", sig)
		// Call the cancel function to cancel the context and initiate graceful shutdown
		cancel()
	}()
}