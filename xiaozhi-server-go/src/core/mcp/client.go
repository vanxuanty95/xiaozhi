package mcp

import (
	"context"
	"fmt"
	"sync"
	"time"
	"xiaozhi-server-go/src/core/types"
	"xiaozhi-server-go/src/core/utils"

	mcpclient "github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/sashabaranov/go-openai"
)

// Config defines MCP client configuration
type Config struct {
	Enabled       bool     `yaml:"enabled"`
	ServerAddress string   `yaml:"server_address"`
	ServerPort    int      `yaml:"server_port"`
	Namespace     string   `yaml:"namespace"`
	NodeID        string   `yaml:"node_id"`
	ResourceTypes []string `yaml:"resource_types"`
	Command       string   `yaml:"command,omitempty"` // Command line connection method
	Args          []string `yaml:"args,omitempty"`    // Command line arguments
	Env           []string `yaml:"env,omitempty"`     // Environment variables
	URL           string   `yaml:"url,omitempty"`     // SSE connection URL
}

// Client encapsulates MCP client functionality
type Client struct {
	client           *mcpclient.Client
	stdioClient      *mcpclient.Client
	networkClient    *NetworkClient
	config           *Config
	name             string
	tools            []Tool
	ready            bool
	mu               sync.RWMutex
	useStdioClient   bool
	useNetworkClient bool
	logger           *utils.Logger
}

// NewClient creates a new MCP client instance
func NewClient(config *Config, logger *utils.Logger) (*Client, error) {
	if !config.Enabled {
		return nil, fmt.Errorf("MCP client is disabled in config")
	}

	c := &Client{
		config: config,
		tools:  make([]Tool, 0),
		ready:  false,
		logger: logger,
	}

	// Select appropriate client type based on configuration
	if config.Command != "" {
		// Connect using command line method (stdio)
		stdioClient, err := mcpclient.NewStdioMCPClient(
			config.Command,
			config.Env,
			config.Args...,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create stdio MCP client: %w", err)
		}
		c.stdioClient = stdioClient
		c.useStdioClient = true
	} else if config.URL != "" {
		// Connect using network/SSE method
		baseURL := config.URL
		// If URL doesn't have scheme, add http://
		if !(len(baseURL) > 7 && (baseURL[:7] == "http://" || baseURL[:8] == "https://")) {
			baseURL = "http://" + baseURL
		}
		c.networkClient = NewNetworkClient(baseURL, logger)
		c.useNetworkClient = true
		logger.Info("Created network MCP client for URL: %s", baseURL)
	} else if config.ServerAddress != "" {
		// Connect using server_address and port
		port := config.ServerPort
		if port == 0 {
			port = 8081 // Default port for SSE proxy
		}
		baseURL := fmt.Sprintf("http://%s:%d", config.ServerAddress, port)
		c.networkClient = NewNetworkClient(baseURL, logger)
		c.useNetworkClient = true
		logger.Info("Created network MCP client for server: %s:%d", config.ServerAddress, port)
	} else {
		return nil, fmt.Errorf("MCP client configuration must specify either 'command' (stdio), 'url' (SSE), or 'server_address' (network)")
	}

	return c, nil
}

// Start starts the MCP client and listens for resource updates
func (c *Client) Start(ctx context.Context) error {
	if c.useStdioClient {
		// c.logger.Info("Starting MCP stdio client with command: %s", c.config.Command)

		// Create initialization request
		initRequest := mcp.InitializeRequest{}
		initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
		initRequest.Params.ClientInfo = mcp.Implementation{
			Name:    "zhi-server",
			Version: "1.0.0",
		}

		// Set timeout context
		initCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		// Initialize client
		initResult, err := c.stdioClient.Initialize(initCtx, initRequest)
		if err != nil {
			return fmt.Errorf("failed to initialize stdio MCP client: %w", err)
		}
		c.name = initResult.ServerInfo.Name
		c.logger.Info("Initialized server: %s %s with conmmand: %s",
			initResult.ServerInfo.Name,
			initResult.ServerInfo.Version,
			c.config.Command)

		// Fetch tool list
		err = c.fetchTools(ctx)
		if err != nil {
			return fmt.Errorf("failed to fetch tools: %w", err)
		}
	} else if c.useNetworkClient {
		// Start network client
		if err := c.networkClient.Start(ctx); err != nil {
			return fmt.Errorf("failed to start network MCP client: %w", err)
		}
		// Copy tools from network client
		c.mu.Lock()
		c.tools = c.networkClient.tools
		c.name = c.networkClient.name
		c.mu.Unlock()
	}

	c.mu.Lock()
	c.ready = true
	c.mu.Unlock()

	return nil
}

// fetchTools fetches the list of available tools
func (c *Client) fetchTools(ctx context.Context) error {
	if c.useStdioClient {
		// Use protocol method to fetch tool list
		toolsRequest := mcp.ListToolsRequest{}
		tools, err := c.stdioClient.ListTools(ctx, toolsRequest)
		if err != nil {
			return fmt.Errorf("failed to list tools: %w", err)
		}

		c.mu.Lock()
		defer c.mu.Unlock()

		// Clear current tool list
		c.tools = make([]Tool, 0, len(tools.Tools))

		// Add fetched tools
		toolNames := ""
		for _, tool := range tools.Tools {
			required := tool.InputSchema.Required
			if required == nil {
				required = make([]string, 0)
			}
			c.tools = append(c.tools, Tool{
				Name:        tool.Name,
				Description: tool.Description,
				InputSchema: ToolInputSchema{
					Type:       tool.InputSchema.Type,
					Properties: tool.InputSchema.Properties,
					Required:   required,
				},
			})
			toolNames += fmt.Sprintf("%s, ", tool.Name)
			// log.Printf("Added tool: %s - %s %v; %v; %v", tool.Name, tool.Description, tool.InputSchema, tool.RawInputSchema, tool.Annotations)
		}
		c.logger.Info("Fetching %s available tools %s", c.name, toolNames)
		return nil
	} else {
		// Keep original implementation unchanged
		// Here you can get tool information through resource types
		return nil
	}
}

// Stop stops the MCP client
func (c *Client) Stop() {
	if c.useStdioClient {
		if c.stdioClient != nil {
			c.logger.Info("Stopping MCP stdio client")
			c.stdioClient.Close()
		}
	} else if c.useNetworkClient {
		if c.networkClient != nil {
			c.logger.Info("Stopping MCP network client")
			c.networkClient.Stop()
		}
	} else {
		if c.client != nil {
			c.logger.Info("Stopping MCP client")
			c.client.Close()
		}
	}

	c.mu.Lock()
	c.ready = false
	c.mu.Unlock()
}

// HasTool checks if there is a tool with the specified name
func (c *Client) HasTool(name string) bool {
	if c.useNetworkClient && c.networkClient != nil {
		return c.networkClient.HasTool(name)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()
	// If it has mcp_ prefix, remove the prefix
	if len(name) > 4 && name[:4] == "mcp_" {
		name = name[4:]
	}

	for _, tool := range c.tools {
		if tool.Name == name {
			return true
		}
	}
	return false
}

// GetAvailableTools gets all available tools
func (c *Client) GetAvailableTools() []openai.Tool {
	if c.useNetworkClient && c.networkClient != nil {
		return c.networkClient.GetAvailableTools()
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]openai.Tool, 0, len(c.tools))
	for _, tool := range c.tools {
		openaiTool := openai.Tool{
			Type: "function",
			Function: &openai.FunctionDefinition{
				Name:        fmt.Sprintf("mcp_%s", tool.Name),
				Description: tool.Description,
				Parameters: map[string]interface{}{
					"type":       tool.InputSchema.Type,
					"properties": tool.InputSchema.Properties,
					"required":   tool.InputSchema.Required,
				},
			},
		}

		result = append(result, openaiTool)
	}
	return result
}

// CallTool calls the specified tool
func (c *Client) CallTool(
	ctx context.Context,
	name string,
	args map[string]any,
) (interface{}, error) {
	// If it has mcp_ prefix, remove the prefix
	if len(name) > 4 && name[:4] == "mcp_" {
		name = name[4:]
	}
	// Check if tool exists
	if !c.HasTool(name) {
		return nil, fmt.Errorf("tool %s not found", name)
	}

	if c.useStdioClient {
		callRequest := mcp.CallToolRequest{}
		callRequest.Params.Name = name
		callRequest.Params.Arguments = args

		result, err := c.stdioClient.CallTool(ctx, callRequest)
		if err != nil {
			return nil, fmt.Errorf("failed to call tool %s: %w", name, err)
		}

		// Process return result
		if result == nil || len(result.Content) == 0 {
			return nil, nil
		}

		// Return the first content item, or the entire content list
		if len(result.Content) == 1 {
			// If it's text content, return the text directly
			if textContent, ok := result.Content[0].(mcp.TextContent); ok {
				return textContent.Text, nil
			}
			ret := types.ActionResponse{
				Action: types.ActionTypeReqLLM,
				Result: result.Content[0],
			}
			return ret, nil
		}

		// Handle the case of multiple content items
		processedContent := make([]interface{}, 0, len(result.Content))
		for _, content := range result.Content {
			if textContent, ok := content.(mcp.TextContent); ok {
				processedContent = append(processedContent, textContent.Text)
			} else {
				processedContent = append(processedContent, content)
			}
		}
		ret := types.ActionResponse{
			Action: types.ActionTypeReqLLM,
			Result: processedContent,
		}
		return ret, nil
	} else if c.useNetworkClient {
		// Call tool via network client
		return c.networkClient.CallTool(ctx, name, args)
	}

	return nil, fmt.Errorf("no MCP client configured")
}

// IsReady checks if the client has been initialized and is ready
func (c *Client) IsReady() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ready
}

// ResetConnection resets the connection state
func (c *Client) ResetConnection() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Keep tool information, only reset connection state
	c.ready = false

	// Gracefully close if there's an active connection
	if c.useStdioClient && c.stdioClient != nil {
		// Don't fully close, just mark as not ready
		// Connection will be re-established on next Start
	} else if c.useNetworkClient && c.networkClient != nil {
		c.networkClient.ResetConnection()
	}

	return nil
}
