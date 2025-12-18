package mcp

import (
	"context"

	"github.com/sashabaranov/go-openai"
)

type ToolInputSchema struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties,omitempty"`
	Required   []string       `json:"required,omitempty"`
}

// Tool Represents an MCP tool
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema ToolInputSchema `json:"inputSchema"`
}

// MCPClient Defines the MCP client interface
type MCPClient interface {
	// Start Starts the MCP client
	Start(ctx context.Context) error

	// Stop Stops the MCP client
	Stop()

	// HasTool Checks if a tool with the specified name exists
	HasTool(name string) bool

	// GetAvailableTools Gets all available tools
	GetAvailableTools() []openai.Tool

	// CallTool Calls the specified tool
	CallTool(ctx context.Context, name string, args map[string]interface{}) (interface{}, error)

	// IsReady Checks if the client is initialized and ready
	IsReady() bool

	// ResetConnection Resets connection state but retains client structure
	ResetConnection() error
}

// Ensure Client implements MCPClient interface
var _ MCPClient = (*Client)(nil)
