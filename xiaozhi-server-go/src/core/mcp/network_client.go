package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
	"xiaozhi-server-go/src/core/types"
	"xiaozhi-server-go/src/core/utils"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/sashabaranov/go-openai"
)

// NetworkClient handles MCP communication over HTTP/SSE
type NetworkClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *utils.Logger
	tools      []Tool
	ready      bool
	mu         sync.RWMutex
	name       string
}

// NewNetworkClient creates a new network-based MCP client
func NewNetworkClient(baseURL string, logger *utils.Logger) *NetworkClient {
	return &NetworkClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		logger: logger,
		tools:  make([]Tool, 0),
		ready:  false,
	}
}

// Start initializes the network MCP client and fetches available tools
func (c *NetworkClient) Start(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Initialize MCP server
	if err := c.initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize MCP server: %w", err)
	}

	// Fetch tools list
	if err := c.fetchTools(ctx); err != nil {
		return fmt.Errorf("failed to fetch tools: %w", err)
	}

	c.ready = true
	return nil
}

// initialize sends an initialize request to the MCP server
func (c *NetworkClient) initialize(ctx context.Context) error {
	url := fmt.Sprintf("%s/mcp/initialize", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send initialize request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("initialize failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode initialize response: %w", err)
	}

	if serverInfo, ok := result["serverInfo"].(map[string]interface{}); ok {
		if name, ok := serverInfo["name"].(string); ok {
			c.name = name
		}
	}

	c.logger.Info("Initialized network MCP server: %s at %s", c.name, c.baseURL)
	return nil
}

// fetchTools fetches the list of available tools from the MCP server
func (c *NetworkClient) fetchTools(ctx context.Context) error {
	url := fmt.Sprintf("%s/mcp/tools", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch tools: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("fetch tools failed with status %d: %s", resp.StatusCode, string(body))
	}

	var toolsResp struct {
		Tools []struct {
			Name        string                 `json:"name"`
			Description string                 `json:"description"`
			InputSchema map[string]interface{} `json:"inputSchema"`
		} `json:"tools"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&toolsResp); err != nil {
		return fmt.Errorf("failed to decode tools response: %w", err)
	}

	c.tools = make([]Tool, 0, len(toolsResp.Tools))
	toolNames := ""
	for _, tool := range toolsResp.Tools {
		required := []string{}
		if req, ok := tool.InputSchema["required"].([]interface{}); ok {
			for _, r := range req {
				if s, ok := r.(string); ok {
					required = append(required, s)
				}
			}
		}

		c.tools = append(c.tools, Tool{
			Name:        tool.Name,
			Description: tool.Description,
			InputSchema: ToolInputSchema{
				Type:       getString(tool.InputSchema, "type", "object"),
				Properties: getMap(tool.InputSchema, "properties"),
				Required:   required,
			},
		})
		toolNames += fmt.Sprintf("%s, ", tool.Name)
	}

	c.logger.Info("Fetched %d tools from network MCP server %s: %s", len(c.tools), c.name, toolNames)
	return nil
}

// getString safely extracts a string from a map
func getString(m map[string]interface{}, key, defaultValue string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultValue
}

// getMap safely extracts a map from a map
func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	return make(map[string]interface{})
}

// Stop stops the network client
func (c *NetworkClient) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ready = false
}

// HasTool checks if a tool with the specified name exists
func (c *NetworkClient) HasTool(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Remove mcp_ prefix if present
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

// GetAvailableTools returns all available tools
func (c *NetworkClient) GetAvailableTools() []openai.Tool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make([]openai.Tool, 0, len(c.tools))
	for _, tool := range c.tools {
		result = append(result, openai.Tool{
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
		})
	}
	return result
}

// CallTool calls a tool via HTTP
func (c *NetworkClient) CallTool(
	ctx context.Context,
	name string,
	args map[string]interface{},
) (interface{}, error) {
	// Remove mcp_ prefix if present
	if len(name) > 4 && name[:4] == "mcp_" {
		name = name[4:]
	}

	if !c.HasTool(name) {
		return nil, fmt.Errorf("tool %s not found", name)
	}

	url := fmt.Sprintf("%s/mcp/call", c.baseURL)

	requestBody := map[string]interface{}{
		"name":      name,
		"arguments": args,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	c.logger.Info("Calling network MCP tool %s at %s", name, url)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call tool: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tool call failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Log raw response for debugging
	c.logger.Debug("Network MCP tool response: %s", string(bodyBytes))

	// Parse response into a map first to handle Content field properly
	var resultMap map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &resultMap); err != nil {
		c.logger.Error("Failed to unmarshal response: %v, body: %s", err, string(bodyBytes))
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Reconstruct CallToolResult with proper Content types
	result := mcp.CallToolResult{}

	// Handle isError field
	if isError, ok := resultMap["isError"].(bool); ok {
		result.IsError = isError
	}

	// Handle Content field - convert to proper mcp.Content types
	if contentArray, ok := resultMap["content"].([]interface{}); ok {
		result.Content = make([]mcp.Content, 0, len(contentArray))
		for _, item := range contentArray {
			if itemMap, ok := item.(map[string]interface{}); ok {
				// Check content type
				if contentType, ok := itemMap["type"].(string); ok {
					switch contentType {
					case "text":
						if text, ok := itemMap["text"].(string); ok {
							result.Content = append(result.Content, mcp.TextContent{
								Type: "text",
								Text: text,
							})
						}
					case "image":
						// Handle image content if needed
						if imageURL, ok := itemMap["data"].(string); ok {
							result.Content = append(result.Content, mcp.ImageContent{
								Type: "image",
								Data: imageURL,
							})
						}
					default:
						// For unknown types, try to preserve as text content
						// Re-encode to JSON and decode as text content
						if text, ok := itemMap["text"].(string); ok {
							result.Content = append(result.Content, mcp.TextContent{
								Type: "text",
								Text: text,
							})
						} else {
							// Fallback: convert entire item to JSON string
							itemJSON, _ := json.Marshal(itemMap)
							result.Content = append(result.Content, mcp.TextContent{
								Type: "text",
								Text: string(itemJSON),
							})
						}
					}
				} else {
					// No type field, check for text field
					if text, ok := itemMap["text"].(string); ok {
						result.Content = append(result.Content, mcp.TextContent{
							Type: "text",
							Text: text,
						})
					} else {
						// Fallback: convert entire item to JSON string
						itemJSON, _ := json.Marshal(itemMap)
						result.Content = append(result.Content, mcp.TextContent{
							Type: "text",
							Text: string(itemJSON),
						})
					}
				}
			} else {
				// Item is not a map, try to convert to string
				itemStr := fmt.Sprintf("%v", item)
				result.Content = append(result.Content, mcp.TextContent{
					Type: "text",
					Text: itemStr,
				})
			}
		}
	}

	// Process return result similar to stdio client
	if len(result.Content) == 0 {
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
}

// IsReady checks if the client is ready
func (c *NetworkClient) IsReady() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ready
}

// ResetConnection resets the connection state
func (c *NetworkClient) ResetConnection() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ready = false
	return nil
}
