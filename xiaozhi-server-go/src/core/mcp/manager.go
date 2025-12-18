package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/types"
	"xiaozhi-server-go/src/core/utils"

	go_openai "github.com/sashabaranov/go-openai"
)

// Conn is the connection-related interface for sending messages
type Conn interface {
	WriteMessage(messageType int, data []byte) error
}

// Manager MCP service manager
type Manager struct {
	logger                *utils.Logger
	conn                  Conn
	funcHandler           types.FunctionRegistryInterface
	configPath            string
	clients               map[string]MCPClient
	localClient           *LocalClient // Local MCP client
	tools                 []string
	XiaoZhiMCPClient      *XiaoZhiMCPClient // XiaoZhiMCPClient for handling Xiaozhi MCP related logic
	bRegisteredXiaoZhiMCP bool              // Whether Xiaozhi MCP tools have been registered
	isInitialized         bool              // Initialization status flag
	systemCfg             *configs.Config
	dbInterface           configs.ConfigDBInterface // Database interface for loading MCP config
	mu                    sync.RWMutex

	AutoReturnToPool bool // Whether to automatically return to the resource pool

	// User context for fetching credentials
	userID  uint // User ID for fetching user-specific credentials
	agentID uint // Agent ID (optional, for future use)

	// Device context (used for things like timezone inference)
	deviceID string
}

// NewManagerForPool creates an MCP manager for the resource pool
func NewManagerForPool(lg *utils.Logger, cfg *configs.Config) *Manager {
	lg.Info("Creating MCP Manager for resource pool")

	// Get database interface for loading MCP config
	dbInterface := database.GetServerConfigDB()

	mgr := &Manager{
		logger:                lg,
		funcHandler:           nil, // Will be set when binding connection
		conn:                  nil, // Will be set when binding connection
		configPath:            "",  // No longer used, config loaded from database
		clients:               make(map[string]MCPClient),
		tools:                 make([]string, 0),
		bRegisteredXiaoZhiMCP: false,
		systemCfg:             cfg,
		dbInterface:           dbInterface,
	}
	// Pre-initialize non-connection-related MCP servers
	if err := mgr.preInitializeServers(); err != nil {
		if err.Error() == "no valid MCP server configuration found" {
			lg.Warn("No valid MCP server configuration found, skipping pre-initialization. Please configure MCP servers in database to use external MCP features")
		} else {
			lg.Error("Failed to pre-initialize MCP servers: %v", err)
		}
	}

	return mgr
}

// preInitializeServers pre-initializes MCP servers that don't depend on connection
func (m *Manager) preInitializeServers() error {
	m.localClient, _ = NewLocalClient(m.logger, m.systemCfg)
	m.localClient.Start(context.Background())
	m.clients["local"] = m.localClient

	config := m.LoadConfig()
	if config == nil {
		// No MCP config file, skip external server initialization
		m.logger.Info("MCP server config file not found, skipping external MCP server initialization")
		m.isInitialized = true
		return nil
	}

	for name, srvConfig := range config {
		// Only initialize external MCP servers that don't require a connection
		srvConfigMap, ok := srvConfig.(map[string]interface{})

		if !ok {
			m.logger.Warn("Invalid configuration format for server %s", name)
			continue
		}

		// Create and start external MCP client
		clientConfig, err := convertConfig(srvConfigMap)
		if err != nil {
			m.logger.Error("Failed to convert config for server %s: %v", name, err)
			continue
		}

		if !clientConfig.Enabled {
			m.logger.Debug("MCP client %s is disabled", name)
			continue
		}

		client, err := NewClient(clientConfig, m.logger)
		if err != nil {
			m.logger.Error("Failed to create MCP client for server %s: %v", name, err)
			continue
		}

		if err := client.Start(context.Background()); err != nil {
			m.logger.Error("Failed to start MCP client %s: %v", name, err)
			continue
		}
		m.clients[name] = client
	}

	m.isInitialized = true
	return nil
}

func (m *Manager) GetAllToolsNames() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	names := make([]string, len(m.tools))
	copy(names, m.tools)
	return names
}

// GetLocalClient returns the local MCP client
func (m *Manager) GetLocalClient() *LocalClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.localClient
}

// GetAllAvailableTools returns all available tools from all MCP clients with descriptions
func (m *Manager) GetAllAvailableTools() []go_openai.Tool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var allTools []go_openai.Tool

	// Get tools from local client
	if m.localClient != nil {
		localTools := m.localClient.GetAvailableTools()
		allTools = append(allTools, localTools...)
	}

	// Get tools from external MCP clients
	for _, client := range m.clients {
		if client == m.localClient {
			continue // Already added
		}
		if client.IsReady() {
			tools := client.GetAvailableTools()
			allTools = append(allTools, tools...)
		}
	}

	// Get tools from XiaoZhi MCP client
	if m.XiaoZhiMCPClient != nil && m.XiaoZhiMCPClient.IsReady() {
		tools := m.XiaoZhiMCPClient.GetAvailableTools()
		allTools = append(allTools, tools...)
	}

	return allTools
}

// BindConnection binds connection to MCP Manager
func (m *Manager) BindConnection(
	conn Conn,
	fh types.FunctionRegistryInterface,
	params interface{},
) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.conn = conn
	m.funcHandler = fh
	paramsMap := params.(map[string]interface{})
	sessionID := paramsMap["session_id"].(string)
	visionURL := paramsMap["vision_url"].(string)
	deviceID := paramsMap["device_id"].(string)
	clientID := paramsMap["client_id"].(string)
	token := paramsMap["token"].(string)
	m.deviceID = deviceID

	// Extract user_id and agent_id if provided
	if userIDVal, ok := paramsMap["user_id"]; ok {
		if userID, ok := userIDVal.(uint); ok {
			m.userID = userID
		}
	}
	if agentIDVal, ok := paramsMap["agent_id"]; ok {
		if agentID, ok := agentIDVal.(uint); ok {
			m.agentID = agentID
		}
	}

	m.logger.Debug("Binding connection to MCP Manager, sessionID: %s, visionURL: %s, userID: %d", sessionID, visionURL, m.userID)
	if !m.isInitialized {
		m.logger.Info("BindConnection, MCP Manager not initialized, pre-initializing MCP servers")
		m.preInitializeServers()
	}

	// Optimization: Check if XiaoZhiMCPClient needs to be restarted
	if m.XiaoZhiMCPClient == nil {
		m.XiaoZhiMCPClient = NewXiaoZhiMCPClient(m.logger, conn, sessionID)
		m.XiaoZhiMCPClient.SetVisionURL(visionURL)
		m.XiaoZhiMCPClient.SetID(deviceID, clientID)
		m.XiaoZhiMCPClient.SetToken(token)

		if err := m.XiaoZhiMCPClient.Start(context.Background()); err != nil {
			return fmt.Errorf("failed to start XiaoZhi MCP client: %v", err)
		}
	} else {
		// Rebind connection instead of recreating
		m.XiaoZhiMCPClient.SetConnection(conn)
		m.XiaoZhiMCPClient.SetID(deviceID, clientID)
		m.XiaoZhiMCPClient.SetToken(token)
		if !m.XiaoZhiMCPClient.IsReady() {
			m.logger.Info("XiaoZhi MCP client not ready, restarting")
			if err := m.XiaoZhiMCPClient.Start(context.Background()); err != nil {
				return fmt.Errorf("failed to restart XiaoZhi MCP client: %v", err)
			}
		}
	}
	m.clients["xiaozhi"] = m.XiaoZhiMCPClient

	// Set device ID for local client if it exists
	if m.localClient != nil {
		m.localClient.SetDeviceID(deviceID)
	}

	// Re-register tools (only those not yet registered)
	m.registerAllToolsIfNeeded()
	return nil
}

// New method: Register tools only when needed
func (m *Manager) registerAllToolsIfNeeded() {
	if m.funcHandler == nil {
		return
	}

	// Check if already registered to avoid duplicate registration
	if m.XiaoZhiMCPClient != nil && m.XiaoZhiMCPClient.IsReady() {
		tools := m.XiaoZhiMCPClient.GetAvailableTools()
		for _, tool := range tools {
			toolName := tool.Function.Name
			m.funcHandler.RegisterFunction(toolName, tool)
		}
		m.bRegisteredXiaoZhiMCP = true
	}

	// Register other external MCP client tools
	for name, client := range m.clients {
		if name != "xiaozhi" && client.IsReady() {
			tools := client.GetAvailableTools()
			for _, tool := range tools {
				toolName := tool.Function.Name
				m.funcHandler.RegisterFunction(toolName, tool)
				if !m.isToolRegistered(toolName) {
					m.tools = append(m.tools, toolName)
					m.logger.Info("Registered external MCP tool: [%s] %s", toolName, tool.Function.Description)
				}
			}
		}
	}
}

// Helper method
func (m *Manager) isToolRegistered(toolName string) bool {
	for _, tool := range m.tools {
		if tool == toolName {
			return true
		}
	}
	return false
}

// Improved Reset method
func (m *Manager) Reset() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Reset connection-related state but keep reusable client structures
	m.conn = nil
	m.funcHandler = nil
	m.bRegisteredXiaoZhiMCP = false
	m.tools = make([]string, 0)

	// Reset xiaozhi client connection instead of fully destroying
	if m.XiaoZhiMCPClient != nil {
		m.XiaoZhiMCPClient.ResetConnection() // New method
	}

	// Reset external MCP client connections
	/*
		for name, client := range m.clients {
			if name != "xiaozhi" {
				if resetter, ok := client.(interface{ ResetConnection() error }); ok {
					resetter.ResetConnection()
				}
			}
		}
	*/

	return nil
}

// Cleanup implements the Cleanup method of the Provider interface
func (m *Manager) Cleanup() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	m.CleanupAll(ctx)
	return m.Reset()
}

// LoadConfig loads MCP service configuration from database
func (m *Manager) LoadConfig() map[string]interface{} {
	// Try to load from database first
	if m.dbInterface != nil {
		mcpConfigStr, err := m.dbInterface.LoadMCPConfig()
		if err != nil {
			m.logger.Warn("Error loading MCP config from database: %v", err)
		} else if mcpConfigStr != "" {
			var config struct {
				MCPServers map[string]interface{} `json:"mcpServers"`
			}

			if err := json.Unmarshal([]byte(mcpConfigStr), &config); err != nil {
				m.logger.Error("Error parsing MCP config from database: %v", err)
			} else {
				return config.MCPServers
			}
		}
	}

	// Fallback to file-based config (for backward compatibility)
	if m.configPath != "" {
		data, err := os.ReadFile(m.configPath)
		if err != nil {
			m.logger.Debug("MCP config file not found at %s: %v", m.configPath, err)
			return nil
		}

		var config struct {
			MCPServers map[string]interface{} `json:"mcpServers"`
		}

		if err := json.Unmarshal(data, &config); err != nil {
			m.logger.Error("Error parsing MCP config file: %v", err)
			return nil
		}

		return config.MCPServers
	}

	return nil
}

func (m *Manager) HandleXiaoZhiMCPMessage(msgMap map[string]interface{}) error {
	// Handle Xiaozhi MCP message
	if m.XiaoZhiMCPClient == nil {
		return fmt.Errorf("XiaoZhiMCPClient is not initialized")
	}
	err := m.XiaoZhiMCPClient.HandleMCPMessage(msgMap)
	if err != nil {
		m.logger.Error("Failed to handle Xiaozhi MCP message: %v", err)
		return err
	}
	if m.XiaoZhiMCPClient.IsReady() && !m.bRegisteredXiaoZhiMCP {
		// Register Xiaozhi MCP tools; interaction time is long, may not have been registered before
		m.registerTools(m.XiaoZhiMCPClient.GetAvailableTools())
		m.bRegisteredXiaoZhiMCP = true
	}
	return nil
}

// convertConfig converts map configuration to Config structure
func convertConfig(cfg map[string]interface{}) (*Config, error) {
	// Implement conversion from map to Config structure
	config := &Config{
		Enabled: true, // Enabled by default
	}

	// Server address (for network-based MCP connections via SSE proxy)
	if addr, ok := cfg["server_address"].(string); ok {
		config.ServerAddress = addr
	}

	// Server port (for network-based MCP connections via SSE proxy)
	if port, ok := cfg["server_port"].(float64); ok {
		config.ServerPort = int(port)
	}

	// Namespace (reserved for future use)
	if ns, ok := cfg["namespace"].(string); ok {
		config.Namespace = ns
	}

	// Node ID (reserved for future use)
	if nodeID, ok := cfg["node_id"].(string); ok {
		config.NodeID = nodeID
	}

	// Command line connection method
	if cmd, ok := cfg["command"].(string); ok {
		config.Command = cmd
	}

	// Command line arguments
	if args, ok := cfg["args"].([]interface{}); ok {
		for _, arg := range args {
			if argStr, ok := arg.(string); ok {
				config.Args = append(config.Args, argStr)
			}
		}
	}

	// enabled parameter
	if enabled, ok := cfg["enabled"].(bool); ok {
		config.Enabled = enabled
	}

	// Environment variables
	if env, ok := cfg["env"].(map[string]interface{}); ok {
		config.Env = make([]string, 0)
		for k, v := range env {
			if vStr, ok := v.(string); ok {
				config.Env = append(config.Env, fmt.Sprintf("%s=%s", k, vStr))
			}
		}
	}

	// SSE connection URL (for network-based MCP connections via SSE proxy)
	if url, ok := cfg["url"].(string); ok {
		config.URL = url
	}

	return config, nil
}

// registerTools registers tools
func (m *Manager) registerTools(tools []go_openai.Tool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, tool := range tools {
		toolName := tool.Function.Name

		// Check if tool is already registered
		if m.isToolRegistered(toolName) {
			continue // Skip already registered tools
		}

		m.tools = append(m.tools, toolName)
		if m.funcHandler != nil {
			if err := m.funcHandler.RegisterFunction(toolName, tool); err != nil {
				m.logger.Error("Failed to register tool: %s, error: %v", toolName, err)
				continue
			}
			// m.logger.Info("Registered tool: [%s] %s", toolName, tool.Function.Description)
		}
	}
}

// IsMCPTool checks if it's an MCP tool
func (m *Manager) IsMCPTool(toolName string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, tool := range m.tools {
		if tool == toolName {
			return true
		}
	}

	return false
}

// ExecuteTool executes a tool call
func (m *Manager) ExecuteTool(
	ctx context.Context,
	toolName string,
	arguments map[string]interface{},
) (interface{}, error) {
	m.logger.Info("Executing tool %s with arguments: %v", toolName, arguments)

	m.mu.RLock()
	userID := m.userID
	m.mu.RUnlock()

	// Fetch user credentials for services that need them
	// Pass credentials to MCP server via arguments (in a special _credentials field)
	if userID > 0 {
		credentials := m.fetchUserCredentials(userID, toolName)
		if len(credentials) > 0 {
			// Add credentials to arguments (MCP handlers will extract them)
			arguments["_credentials"] = credentials
		}
	}

	// Fetch trusted contacts for email sending (trusted-only policy enforced in MCP server)
	// Check both with and without mcp_ prefix.
	if toolName == "send_email" || toolName == "mcp_send_email" || strings.HasSuffix(toolName, "send_email") {
		if userID > 0 {
			trustedContacts := m.fetchTrustedContacts(userID)
			if len(trustedContacts) > 0 {
				arguments["_trusted_contacts"] = trustedContacts
			}
			// Also pass sender display name for signature/template rendering.
			if senderName := m.fetchSenderDisplayName(userID); senderName != "" {
				arguments["_sender_name"] = senderName
			}
		}
	}

	// Fetch trusted RSS URLs for RSS tool (system-level configuration)
	// Check both with and without mcp_ prefix
	if toolName == "read_news_from_rss" || toolName == "mcp_read_news_from_rss" || strings.HasSuffix(toolName, "read_news_from_rss") {
		trustedURLs := m.fetchTrustedRSSURLs()
		if len(trustedURLs) > 0 {
			arguments["_trusted_urls"] = trustedURLs
		}
	}

	// Inject timezone offset for schedule tool so the MCP server can interpret "today/next week"
	// in the user's local time (derived from device language).
	if toolName == "check_schedule" || toolName == "mcp_check_schedule" || strings.HasSuffix(toolName, "check_schedule") ||
		toolName == "add_schedule" || toolName == "mcp_add_schedule" || strings.HasSuffix(toolName, "add_schedule") {
		// Do not overwrite if caller already provided it.
		if _, ok := arguments["_timezone_offset_minutes"]; !ok {
			m.mu.RLock()
			deviceID := m.deviceID
			m.mu.RUnlock()

			if deviceID != "" {
				if device, err := database.FindDeviceByID(database.GetDB(), deviceID); err == nil && device != nil {
					if lang := strings.TrimSpace(device.Language); lang != "" {
						arguments["_timezone_offset_minutes"] = utils.GetTimezoneOffsetFromLanguage(lang)
						// Optional: also pass language for future use.
						arguments["_language"] = lang
					}
				}
			}
		}

		// Also inject server time (UTC) so MCP handlers can compute relative dates reliably.
		if _, ok := arguments["_server_now_utc_rfc3339"]; !ok {
			arguments["_server_now_utc_rfc3339"] = time.Now().UTC().Format(time.RFC3339)
		}
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, client := range m.clients {
		if client.HasTool(toolName) {
			return client.CallTool(ctx, toolName, arguments)
		}
	}

	clientNames := make([]string, 0, len(m.clients))
	for name := range m.clients {
		clientNames = append(clientNames, name)
	}

	return nil, fmt.Errorf("Tool %s not found in any MCP server, %v", toolName, clientNames)
}

// fetchUserCredentials fetches user-specific credentials for a tool
func (m *Manager) fetchUserCredentials(userID uint, toolName string) map[string]interface{} {
	// Map tool names to service IDs
	serviceIDMap := map[string]string{
		"check_email":                     "email",
		"mcp_check_email":                 "email",
		"send_email":                      "email",
		"mcp_send_email":                  "email",
		"check_schedule":                  "email",
		"mcp_check_schedule":              "email",
		"add_schedule":                    "email",
		"mcp_add_schedule":                "email",
		"send_home_assistant_command":     "home_assistant",
		"mcp_send_home_assistant_command": "home_assistant",
		"check_weather":                   "weather",
		"mcp_check_weather":               "weather",
	}

	serviceID, ok := serviceIDMap[toolName]
	if !ok {
		return nil // Tool doesn't need credentials
	}

	// Import database package to fetch credentials
	// Note: We need to import it at the top of the file
	db := database.GetDB()
	credential, err := database.GetServiceCredentialByUserAndService(db, userID, serviceID)
	if err != nil {
		m.logger.Debug("No credentials found for user %d, service %s: %v", userID, serviceID, err)
		return nil
	}

	// Parse credentials JSON
	var credsMap map[string]interface{}
	if err := json.Unmarshal([]byte(credential.Credentials), &credsMap); err != nil {
		m.logger.Error("Failed to parse credentials for user %d, service %s: %v", userID, serviceID, err)
		return nil
	}

	return credsMap
}

// fetchTrustedContacts fetches per-user trusted contacts from database.
// Returned value is a JSON-friendly slice of objects with fields: name, email, aliases.
func (m *Manager) fetchTrustedContacts(userID uint) []map[string]interface{} {
	db := database.GetDB()
	contacts, err := database.ListTrustedContactsByUser(db, userID)
	if err != nil {
		m.logger.Debug("Failed to load trusted contacts for user %d: %v", userID, err)
		return nil
	}
	out := make([]map[string]interface{}, 0, len(contacts))
	for _, c := range contacts {
		out = append(out, map[string]interface{}{
			"name":    c.Name,
			"email":   c.Email,
			"aliases": c.Aliases,
		})
	}
	return out
}

func (m *Manager) fetchSenderDisplayName(userID uint) string {
	db := database.GetDB()
	user, err := database.GetUserByID(db, userID)
	if err != nil || user == nil {
		return ""
	}
	if strings.TrimSpace(user.Nickname) != "" {
		return strings.TrimSpace(user.Nickname)
	}
	if strings.TrimSpace(user.Username) != "" {
		return strings.TrimSpace(user.Username)
	}
	return ""
}

// fetchTrustedRSSURLs fetches trusted RSS URLs from database configuration
func (m *Manager) fetchTrustedRSSURLs() []string {
	if m.dbInterface == nil {
		return nil
	}

	// Load MCP config from database
	mcpConfigStr, err := m.dbInterface.LoadMCPConfig()
	if err != nil || mcpConfigStr == "" {
		m.logger.Debug("No MCP config found or error loading: %v", err)
		return nil
	}

	// Parse MCP config JSON
	var mcpConfig map[string]interface{}
	if err := json.Unmarshal([]byte(mcpConfigStr), &mcpConfig); err != nil {
		m.logger.Debug("Failed to parse MCP config: %v", err)
		return nil
	}

	// Extract trusted RSS URLs from config
	// Expected structure: {"trustedRSSURLs": ["url1", "url2", ...]}
	if trustedURLsInterface, ok := mcpConfig["trustedRSSURLs"]; ok {
		if trustedURLsArray, ok := trustedURLsInterface.([]interface{}); ok {
			trustedURLs := make([]string, 0, len(trustedURLsArray))
			for _, urlInterface := range trustedURLsArray {
				if urlStr, ok := urlInterface.(string); ok && urlStr != "" {
					trustedURLs = append(trustedURLs, urlStr)
				}
			}
			if len(trustedURLs) > 0 {
				m.logger.Debug("Loaded %d trusted RSS URLs from database", len(trustedURLs))
				return trustedURLs
			}
		}
	}

	return nil
}

// CleanupAll closes all MCP clients in sequence
func (m *Manager) CleanupAll(ctx context.Context) {
	m.mu.Lock()
	clients := make(map[string]MCPClient, len(m.clients))
	for name, client := range m.clients {
		clients[name] = client
	}
	m.mu.Unlock()

	for name, client := range clients {
		func() {
			// Set a timeout context
			ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
			defer cancel()

			done := make(chan struct{})
			go func() {
				client.Stop()
				close(done)
			}()

			select {
			case <-done:
				m.logger.Info("MCP client closed: %s", name)
			case <-ctx.Done():
				m.logger.Error("Timeout closing MCP client %s", name)
			}
		}()

		m.mu.Lock()
		delete(m.clients, name)
		m.mu.Unlock()
	}
	m.isInitialized = false
}
