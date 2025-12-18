package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"xiaozhi-mcp-server/internal/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// MCPServer wraps the MCP server and handler registry
type MCPServer struct {
	server       *server.MCPServer
	registry     *handlers.Registry
	tools        []mcp.Tool // Store tools for HTTP endpoint
	toolHandlers map[string]func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// NewMCPServer creates a new MCP server instance
func NewMCPServer() (*MCPServer, error) {
	// Create MCP server with metadata
	s := server.NewMCPServer(
		"XiaoZhi Extensions",
		"1.0.0",
		server.WithToolCapabilities(false),
	)

	// Create handler registry
	registry := handlers.NewRegistry()

	return &MCPServer{
		server:       s,
		registry:     registry,
		tools:        make([]mcp.Tool, 0),
		toolHandlers: make(map[string]func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error)),
	}, nil
}

// RegisterHandler registers a handler and adds its tool to the MCP server
func (m *MCPServer) RegisterHandler(handler handlers.Handler) error {
	toolName := handler.Name()

	// Register in our registry
	if err := m.registry.Register(handler); err != nil {
		return fmt.Errorf("failed to register handler: %w", err)
	}

	log.Printf("[MCP] 📝 Registering tool: %s - %s", toolName, handler.Description())

	// Convert handler to MCP tool
	tool := m.handlerToTool(handler)

	// Store tool for HTTP endpoint
	m.tools = append(m.tools, tool)

	// Create handler wrapper function
	handlerFunc := func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		toolName := handler.Name()
		startTime := time.Now()

		// Convert request arguments to map
		args := make(map[string]interface{})
		if request.Params.Arguments != nil {
			if argsMap, ok := request.Params.Arguments.(map[string]interface{}); ok {
				args = argsMap
			}
		}

		// Create sanitized args for logging (remove sensitive data)
		sanitizedArgs := make(map[string]interface{})
		for k, v := range args {
			// Filter out sensitive fields
			if k == "_credentials" || k == "password" || k == "token" || k == "api_key" || k == "secret" {
				sanitizedArgs[k] = "[REDACTED]"
			} else {
				sanitizedArgs[k] = v
			}
		}

		// Log tool call with arguments
		log.Printf("[MCP] 🔧 Calling tool: %s", toolName)
		if len(sanitizedArgs) > 0 {
			log.Printf("[MCP] 📥 Tool arguments: %+v", sanitizedArgs)
		} else {
			log.Printf("[MCP] 📥 Tool arguments: (none)")
		}

		// Call handler
		result, err := handler.Handle(ctx, args)

		// Log result
		duration := time.Since(startTime)
		if err != nil {
			log.Printf("[MCP] ❌ Tool %s failed after %v: %v", toolName, duration, err)
		} else if result != nil {
			// Log successful completion with duration
			log.Printf("[MCP] ✅ Tool %s completed successfully in %v", toolName, duration)
		} else {
			log.Printf("[MCP] ✅ Tool %s completed successfully in %v (no result)", toolName, duration)
		}

		return result, err
	}

	// Store handler for HTTP endpoint
	m.toolHandlers[toolName] = handlerFunc

	// Add tool to MCP server with handler wrapper
	m.server.AddTool(tool, handlerFunc)

	return nil
}

// handlerToTool converts a handler to an MCP tool
// Builds tool using mcp.NewTool with all parameters
func (m *MCPServer) handlerToTool(handler handlers.Handler) mcp.Tool {
	schema := handler.InputSchema()

	// Build parameters list
	params := []interface{}{
		mcp.WithDescription(handler.Description()),
	}

	// Add parameters from input schema
	if schema.Properties != nil {
		for propName, propDef := range schema.Properties {
			if propMap, ok := propDef.(map[string]interface{}); ok {
				paramType, _ := propMap["type"].(string)
				description, _ := propMap["description"].(string)
				isRequired := contains(schema.Required, propName)

				// Build parameter based on type
				switch paramType {
				case "string":
					if isRequired {
						params = append(params, mcp.WithString(propName, mcp.Required(), mcp.Description(description)))
					} else {
						params = append(params, mcp.WithString(propName, mcp.Description(description)))
					}
				case "number":
					if isRequired {
						params = append(params, mcp.WithNumber(propName, mcp.Required(), mcp.Description(description)))
					} else {
						params = append(params, mcp.WithNumber(propName, mcp.Description(description)))
					}
				case "object":
					if isRequired {
						params = append(params, mcp.WithObject(propName, mcp.Required(), mcp.Description(description)))
					} else {
						params = append(params, mcp.WithObject(propName, mcp.Description(description)))
					}
				}
			}
		}
	}

	// Create tool with name and all parameters
	// mcp.NewTool takes: name (string), then variadic ToolOption parameters
	// Convert params to []mcp.ToolOption
	toolOptions := make([]mcp.ToolOption, 0, len(params))
	for _, param := range params {
		if opt, ok := param.(mcp.ToolOption); ok {
			toolOptions = append(toolOptions, opt)
		}
	}

	return mcp.NewTool(handler.Name(), toolOptions...)
}

// contains checks if a string slice contains a value
func contains(slice []string, value string) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

// Serve starts the MCP server using stdio transport
func (m *MCPServer) Serve() error {
	return server.ServeStdio(m.server)
}

// ServeHTTP starts the MCP server using HTTP transport
func (m *MCPServer) ServeHTTP(addr string) error {
	mux := http.NewServeMux()

	// Initialize endpoint
	mux.HandleFunc("/mcp/initialize", m.handleInitialize)

	// Tools list endpoint
	mux.HandleFunc("/mcp/tools", m.handleToolsList)

	// Tool call endpoint
	mux.HandleFunc("/mcp/call", m.handleCall)

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Printf("[MCP] HTTP server starting on %s", addr)
	return http.ListenAndServe(addr, mux)
}

// handleInitialize handles MCP initialize requests
func (m *MCPServer) handleInitialize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := map[string]interface{}{
		"protocolVersion": mcp.LATEST_PROTOCOL_VERSION,
		"serverInfo": map[string]interface{}{
			"name":    "XiaoZhi Extensions",
			"version": "1.0.0",
		},
		"capabilities": map[string]interface{}{},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleToolsList handles MCP tools/list requests
func (m *MCPServer) handleToolsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get tools from stored list
	toolsList := make([]map[string]interface{}, 0, len(m.tools))
	for _, tool := range m.tools {
		toolMap := map[string]interface{}{
			"name":        tool.Name,
			"description": tool.Description,
			"inputSchema": map[string]interface{}{
				"type":       tool.InputSchema.Type,
				"properties": tool.InputSchema.Properties,
				"required":   tool.InputSchema.Required,
			},
		}
		toolsList = append(toolsList, toolMap)
	}

	response := map[string]interface{}{
		"tools": toolsList,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleCall handles MCP tools/call requests
func (m *MCPServer) handleCall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name      string                 `json:"name"`
		Arguments map[string]interface{} `json:"arguments"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "missing tool name", http.StatusBadRequest)
		return
	}

	if req.Arguments == nil {
		req.Arguments = make(map[string]interface{})
	}

	// Sanitize arguments for logging to avoid leaking secrets (refresh tokens, passwords, etc.)
	sanitizedArgs := make(map[string]interface{}, len(req.Arguments))
	for k, v := range req.Arguments {
		if k == "_credentials" || k == "password" || k == "token" || k == "api_key" || k == "secret" || strings.Contains(strings.ToLower(k), "token") {
			sanitizedArgs[k] = "[REDACTED]"
		} else {
			sanitizedArgs[k] = v
		}
	}
	log.Printf("[MCP] 🔧 HTTP: Calling tool %s with args: %+v", req.Name, sanitizedArgs)

	// Create MCP call request
	callReq := mcp.CallToolRequest{}
	callReq.Params.Name = req.Name
	callReq.Params.Arguments = req.Arguments

	// Find and call the tool handler
	ctx := r.Context()
	handler, exists := m.toolHandlers[req.Name]
	if !exists {
		log.Printf("[MCP] ❌ HTTP: Tool %s not found", req.Name)
		http.Error(w, fmt.Sprintf("tool %s not found", req.Name), http.StatusNotFound)
		return
	}

	result, err := handler(ctx, callReq)
	if err != nil {
		log.Printf("[MCP] ❌ HTTP: Tool %s failed: %v", req.Name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if result == nil {
		result = &mcp.CallToolResult{
			Content: []mcp.Content{},
		}
	}

	log.Printf("[MCP] ✅ HTTP: Tool %s completed successfully", req.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
