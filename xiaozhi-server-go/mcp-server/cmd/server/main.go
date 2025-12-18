package main

import (
	"fmt"
	"log"
	"os"

	"xiaozhi-mcp-server/internal/handlers"
	"xiaozhi-mcp-server/internal/server"
)

func main() {
	// Load configuration from environment
	//cfg := config.LoadConfig()
	//_ = cfg // Configuration will be used by handlers when implemented

	// Create MCP server
	log.Println("Starting MCP server...")
	mcpServer, err := server.NewMCPServer()
	if err != nil {
		log.Fatalf("Failed to create MCP server: %v", err)
	}

	// Register all handlers
	log.Println("Registering MCP tool handlers...")
	if err := registerHandlers(mcpServer); err != nil {
		log.Fatalf("Failed to register handlers: %v", err)
	}

	log.Println("✅ MCP server started successfully with all tools registered.")

	// Check if we should use HTTP mode
	httpAddr := os.Getenv("MCP_SERVER_HTTP_ADDR")
	if httpAddr != "" {
		log.Printf("Starting MCP server in HTTP mode on %s", httpAddr)
		if err := mcpServer.ServeHTTP(httpAddr); err != nil {
			fmt.Fprintf(os.Stderr, "HTTP server error: %v\n", err)
			os.Exit(1)
		}
	} else {
		log.Println("Starting MCP server in stdio mode")
		// Start the server in stdio mode
		if err := mcpServer.Serve(); err != nil {
			fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
			os.Exit(1)
		}
	}
}

// registerHandlers registers all available handlers
func registerHandlers(mcpServer *server.MCPServer) error {
	// Register gold price handler (full implementation)
	log.Println("  → Registering gold price handler...")
	if err := mcpServer.RegisterHandler(handlers.NewGoldPriceHandler()); err != nil {
		return fmt.Errorf("failed to register gold price handler: %w", err)
	}

	// Register email handlers (stubs)
	log.Println("  → Registering email handlers...")
	if err := mcpServer.RegisterHandler(handlers.NewCheckEmailHandler()); err != nil {
		return fmt.Errorf("failed to register check email handler: %w", err)
	}
	if err := mcpServer.RegisterHandler(handlers.NewSendEmailHandler()); err != nil {
		return fmt.Errorf("failed to register send email handler: %w", err)
	}

	// Register schedule handler (Google Calendar)
	log.Println("  → Registering schedule handler...")
	if err := mcpServer.RegisterHandler(handlers.NewScheduleHandler()); err != nil {
		return fmt.Errorf("failed to register schedule handler: %w", err)
	}
	log.Println("  → Registering add schedule handler...")
	if err := mcpServer.RegisterHandler(handlers.NewAddScheduleHandler()); err != nil {
		return fmt.Errorf("failed to register add schedule handler: %w", err)
	}

	// Register home assistant handler (stub)
	log.Println("  → Registering home assistant handler...")
	if err := mcpServer.RegisterHandler(handlers.NewHomeAssistantHandler()); err != nil {
		return fmt.Errorf("failed to register home assistant handler: %w", err)
	}

	// Register weather handler (stub)
	log.Println("  → Registering weather handler...")
	if err := mcpServer.RegisterHandler(handlers.NewWeatherHandler()); err != nil {
		return fmt.Errorf("failed to register weather handler: %w", err)
	}

	// Register RSS news handler (stub)
	log.Println("  → Registering RSS news handler...")
	if err := mcpServer.RegisterHandler(handlers.NewRSSNewsHandler()); err != nil {
		return fmt.Errorf("failed to register RSS news handler: %w", err)
	}

	log.Println("✅ All handlers registered successfully")
	return nil
}
