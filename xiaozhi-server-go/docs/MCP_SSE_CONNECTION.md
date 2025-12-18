# How XiaoZhi Server Connects to MCP SSE Proxy

This document explains the complete connection flow from the XiaoZhi server to the MCP SSE proxy.

## Connection Flow Diagram

```
┌─────────────────────────────────────────────────────────────┐
│  XiaoZhi Server (Main Server)                               │
│                                                             │
│  1. Load MCP Config from Database                           │
│     ↓                                                        │
│  2. MCP Manager.preInitializeServers()                      │
│     ↓                                                        │
│  3. convertConfig() extracts:                               │
│     - url: "http://xiaozhi-mcp-server-sse-proxy:8081"      │
│     OR                                                       │
│     - server_address: "xiaozhi-mcp-server-sse-proxy"       │
│     - server_port: 8081                                     │
│     ↓                                                        │
│  4. NewClient(config) detects network config               │
│     ↓                                                        │
│  5. Creates NetworkClient with baseURL                     │
│     ↓                                                        │
│  6. client.Start() initializes connection                  │
│     - POST /mcp/initialize                                  │
│     - GET /mcp/tools                                        │
└─────────────────────────────────────────────────────────────┘
                          │
                          │ HTTP Requests
                          ▼
┌─────────────────────────────────────────────────────────────┐
│  MCP SSE Proxy Service                                       │
│  (xiaozhi-mcp-server-sse-proxy:8081)                        │
│                                                             │
│  HTTP Endpoints:                                            │
│  - POST /mcp/initialize                                     │
│  - GET /mcp/tools                                           │
│  - POST /mcp/call                                           │
│  - GET /mcp/events (SSE)                                    │
│  - GET /health                                              │
│                                                             │
│  ┌──────────────────────────────────────┐                  │
│  │  NetworkClient (HTTP Client)         │                  │
│  │  - Manages HTTP connections          │                  │
│  │  - Handles JSON-RPC over HTTP        │                  │
│  └──────────────────────────────────────┘                  │
│                          │                                   │
│                          │ stdio (spawns subprocess)        │
│                          ▼                                   │
│  ┌──────────────────────────────────────┐                  │
│  │  MCP Server (stdio)                 │                  │
│  │  - ./mcp-server binary              │                  │
│  │  - Handles tool execution            │                  │
│  └──────────────────────────────────────┘                  │
└─────────────────────────────────────────────────────────────┘
```

## Step-by-Step Connection Process

### 1. Configuration Loading

The XiaoZhi server loads MCP configuration from the database (via `LoadMCPConfig()` in `src/core/mcp/manager.go`):

```go
// In manager.go:LoadConfig()
mcpConfigStr, err := m.dbInterface.LoadMCPConfig()
// Parses JSON like:
{
  "mcpServers": {
    "xiaozhi-extensions": {
      "enabled": true,
      "url": "http://xiaozhi-mcp-server-sse-proxy:8081"
    }
  }
}
```

### 2. Configuration Conversion

The `convertConfig()` function extracts the connection parameters:

```go
// In manager.go:convertConfig()
if url, ok := cfg["url"].(string); ok {
    config.URL = url  // "http://xiaozhi-mcp-server-sse-proxy:8081"
}

if addr, ok := cfg["server_address"].(string); ok {
    config.ServerAddress = addr  // "xiaozhi-mcp-server-sse-proxy"
}

if port, ok := cfg["server_port"].(float64); ok {
    config.ServerPort = int(port)  // 8081
}
```

### 3. Client Creation

In `preInitializeServers()`, the manager creates MCP clients:

```go
// In manager.go:preInitializeServers()
clientConfig, err := convertConfig(srvConfigMap)
client, err := NewClient(clientConfig, m.logger)
```

### 4. Network Client Detection

In `src/core/mcp/client.go:NewClient()`, the code detects network configuration:

```go
if config.URL != "" {
    // Use URL directly
    baseURL := config.URL
    if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
        baseURL = "http://" + baseURL
    }
    c.networkClient = NewNetworkClient(baseURL, logger)
    c.useNetworkClient = true
} else if config.ServerAddress != "" {
    // Build URL from server_address and port
    port := config.ServerPort
    if port == 0 {
        port = 8081  // Default port
    }
    baseURL := fmt.Sprintf("http://%s:%d", config.ServerAddress, port)
    c.networkClient = NewNetworkClient(baseURL, logger)
    c.useNetworkClient = true
}
```

### 5. Network Client Initialization

When `client.Start()` is called, it initializes the network client:

```go
// In client.go:Start()
if c.useNetworkClient {
    if err := c.networkClient.Start(ctx); err != nil {
        return fmt.Errorf("failed to start network MCP client: %w", err)
    }
    // Copy tools from network client
    c.tools = c.networkClient.tools
    c.name = c.networkClient.name
}
```

### 6. HTTP Connection Establishment

The `NetworkClient.Start()` method makes HTTP requests:

```go
// In network_client.go:Start()
// 1. Initialize MCP server
err := c.initialize(ctx)
// Makes: POST http://xiaozhi-mcp-server-sse-proxy:8081/mcp/initialize

// 2. Fetch tools list
err = c.fetchTools(ctx)
// Makes: GET http://xiaozhi-mcp-server-sse-proxy:8081/mcp/tools
```

### 7. Tool Execution

When a tool is called, the network client makes HTTP requests:

```go
// In network_client.go:CallTool()
url := fmt.Sprintf("%s/mcp/call", c.baseURL)
// POST http://xiaozhi-mcp-server-sse-proxy:8081/mcp/call
// Body: {"name": "get_gold_price_vietnam", "arguments": {}}
```

## Configuration Examples

### Option 1: Using `url` (Recommended)

```json
{
  "mcpServers": {
    "xiaozhi-extensions": {
      "enabled": true,
      "url": "http://xiaozhi-mcp-server-sse-proxy:8081"
    }
  }
}
```

### Option 2: Using `server_address` and `server_port`

```json
{
  "mcpServers": {
    "xiaozhi-extensions": {
      "enabled": true,
      "server_address": "xiaozhi-mcp-server-sse-proxy",
      "server_port": 8081
    }
  }
}
```

### Option 3: Using Service DNS (Kubernetes)

In Kubernetes, services are accessible via DNS:

```json
{
  "mcpServers": {
    "xiaozhi-extensions": {
      "enabled": true,
      "url": "http://xiaozhi-mcp-server-sse-proxy.xiaozhi.svc.cluster.local:8081"
    }
  }
}
```

Or simply (within the same namespace):

```json
{
  "mcpServers": {
    "xiaozhi-extensions": {
      "enabled": true,
      "server_address": "xiaozhi-mcp-server-sse-proxy",
      "server_port": 8081
    }
  }
}
```

## Network Flow Details

### HTTP Request Flow

1. **Initialize Request**
   ```
   POST /mcp/initialize HTTP/1.1
   Host: xiaozhi-mcp-server-sse-proxy:8081
   Content-Type: application/json
   ```

2. **Tools List Request**
   ```
   GET /mcp/tools HTTP/1.1
   Host: xiaozhi-mcp-server-sse-proxy:8081
   ```

3. **Tool Call Request**
   ```
   POST /mcp/call HTTP/1.1
   Host: xiaozhi-mcp-server-sse-proxy:8081
   Content-Type: application/json
   
   {
     "name": "get_gold_price_vietnam",
     "arguments": {}
   }
   ```

### SSE Proxy to MCP Server Flow

The SSE proxy internally:
1. Spawns `./mcp-server` as a subprocess
2. Communicates via stdio using JSON-RPC
3. Translates HTTP requests to stdio JSON-RPC
4. Translates stdio responses back to HTTP responses

## Code Locations

### Key Files

- **Configuration Loading**: `src/core/mcp/manager.go:LoadConfig()`
- **Config Conversion**: `src/core/mcp/manager.go:convertConfig()`
- **Client Creation**: `src/core/mcp/client.go:NewClient()`
- **Network Client**: `src/core/mcp/network_client.go`
- **Client Initialization**: `src/core/mcp/client.go:Start()`
- **Tool Execution**: `src/core/mcp/manager.go:ExecuteTool()`

## Troubleshooting

### Check if Network Client is Created

Look for logs like:
```
Created network MCP client for URL: http://xiaozhi-mcp-server-sse-proxy:8081
```

### Check Connection Status

```bash
# From XiaoZhi server pod
curl http://xiaozhi-mcp-server-sse-proxy:8081/health
```

### Verify DNS Resolution

```bash
# From XiaoZhi server pod
nslookup xiaozhi-mcp-server-sse-proxy
```

### Check Network Client Logs

Look for logs in XiaoZhi server:
```
Initialized network MCP server: XiaoZhi Extensions at http://...
Fetched X tools from network MCP server...
```

### Common Issues

1. **DNS Resolution Failure**
   - Ensure both services are in the same Kubernetes namespace
   - Use full service DNS: `xiaozhi-mcp-server-sse-proxy.xiaozhi.svc.cluster.local`

2. **Connection Refused**
   - Verify SSE proxy service is running: `kubectl get pods -n xiaozhi -l app=xiaozhi-mcp-server-sse-proxy`
   - Check service endpoint: `kubectl get svc -n xiaozhi xiaozhi-mcp-server-sse-proxy`

3. **Timeout Errors**
   - Check network policies
   - Verify service selector matches pod labels
   - Check if port 8081 is accessible

## Summary

The connection flow is:
1. **Config** → Loaded from database
2. **Detection** → `NewClient()` detects `url` or `server_address` config
3. **Creation** → Creates `NetworkClient` with HTTP client
4. **Initialization** → Makes HTTP requests to `/mcp/initialize` and `/mcp/tools`
5. **Execution** → Tool calls via HTTP POST to `/mcp/call`

The SSE proxy acts as a bridge, translating HTTP requests to stdio JSON-RPC for the MCP server.

