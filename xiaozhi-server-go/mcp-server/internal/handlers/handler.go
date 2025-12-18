package handlers

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

// Handler defines the interface for MCP tool handlers
type Handler interface {
	// Name returns the tool name
	Name() string

	// Description returns the tool description
	Description() string

	// InputSchema returns the JSON schema for tool parameters
	InputSchema() mcp.ToolInputSchema

	// Handle executes the tool with the given arguments
	Handle(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error)
}
