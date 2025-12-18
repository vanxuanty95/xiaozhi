# MCP SSE Proxy Configuration

This document explains how the SSE proxy connects to the MCP server and what configuration is needed.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  SSE Proxy Container                                        │
│  (xiaozhi-mcp-server-sse-proxy)                            │
│                                                             │
│  ┌──────────────────────────────────────┐                  │
│  │  SSE Proxy Process                   │                  │
│  │  - HTTP Server (Port 8081)           │                  │
│  │  - Receives HTTP requests             │                  │
│  └──────────────┬───────────────────────┘                  │
│                 │                                           │
│                 │ Spawns subprocess via stdio               │
│                 │ (uses mcp-go client library)              │
│                 ▼                                           │
│  ┌──────────────────────────────────────┐                  │
│  │  MCP Server Process                   │                  │
│  │  - ./mcp-server binary                │                  │
│  │  - Communicates via stdin/stdout      │                  │
│  │  - JSON-RPC protocol                 │                  │
│  └──────────────────────────────────────┘                  │
└─────────────────────────────────────────────────────────────┘
```

## How It Works

### 1. Process Spawning

The SSE proxy uses the `mcp-go` client library to spawn the MCP server as a **subprocess**:

```go
// In mcp-sse-proxy/main.go:initMCP()
cmd := os.Getenv("MCP_SERVER_COMMAND")  // Default: "./mcp-server"
stdioClient, err := mcpclient.NewStdioMCPClient(cmd, os.Environ(), nil...)
```

This creates a stdio-based MCP client that:
- Spawns `./mcp-server` as a child process
- Connects to it via stdin/stdout
- Uses JSON-RPC protocol for communication

### 2. Communication Flow

```
HTTP Request → SSE Proxy → MCP Client → MCP Server (subprocess)
                ↓            ↓              ↓
              HTTP        stdio         JSON-RPC
              (8081)      (pipe)        (stdio)
```

### 3. Initialization

When the SSE proxy starts or receives the first request:

1. **Lazy Initialization**: MCP server is spawned on first request (not at startup)
2. **Initialize Request**: SSE proxy sends MCP `initialize` request via stdio
3. **Tools List**: SSE proxy fetches available tools via `tools/list`
4. **Ready**: SSE proxy is ready to handle tool calls

## Configuration

### Environment Variables

The SSE proxy uses these environment variables:

#### `MCP_SERVER_COMMAND` (Required)

**Default**: `./mcp-server`

**Description**: Command to spawn the MCP server binary.

**Examples**:
```bash
# Default (same directory)
MCP_SERVER_COMMAND=./mcp-server

# Absolute path
MCP_SERVER_COMMAND=/app/mcp-server

# With arguments (if needed)
MCP_SERVER_COMMAND=/app/mcp-server --config /app/config.yaml
```

**Note**: The command must be executable and in the container's PATH or use an absolute path.

#### `MCP_PROXY_ADDR` (Optional)

**Default**: `:8081`

**Description**: HTTP server address for the SSE proxy.

**Examples**:
```bash
# Default (all interfaces, port 8081)
MCP_PROXY_ADDR=:8081

# Specific interface
MCP_PROXY_ADDR=0.0.0.0:8081

# Different port
MCP_PROXY_ADDR=:9090
```

### Kubernetes Deployment Configuration

In `k8s/mcp-server-sse-proxy-deployment.yaml`:

```yaml
env:
  - name: MCP_PROXY_ADDR
    value: ":8081"
  - name: MCP_SERVER_COMMAND
    value: "./mcp-server"
```

### Dockerfile Configuration

In `mcp-server/Dockerfile.sse-proxy`:

```dockerfile
# Copy both binaries (SSE proxy needs mcp-server as subprocess)
COPY mcp-server /app/mcp-server
COPY mcp-sse-proxy /app/mcp-sse-proxy

# Environment variables
ENV MCP_PROXY_ADDR=:8081
ENV MCP_SERVER_COMMAND=./mcp-server
```

## Requirements

### 1. Binary Location

The MCP server binary must be:
- **In the same container** as the SSE proxy
- **Executable** (chmod +x)
- **Accessible** via the `MCP_SERVER_COMMAND` path

### 2. Working Directory

Both binaries should be in the same directory (`/app` in the Docker image):

```
/app/
├── mcp-server          # MCP server binary
└── mcp-sse-proxy      # SSE proxy binary
```

### 3. Permissions

The binaries must be executable:

```dockerfile
RUN chmod +x /app/mcp-server /app/mcp-sse-proxy
```

## How the Connection Works

### Step-by-Step Process

1. **SSE Proxy Starts**
   - HTTP server starts on port 8081
   - MCP server is **NOT** spawned yet (lazy initialization)

2. **First Request Arrives**
   - Client calls `POST /mcp/initialize` or `POST /mcp/call`
   - SSE proxy calls `initMCP()`

3. **MCP Server Spawned**
   ```go
   stdioClient, err := mcpclient.NewStdioMCPClient("./mcp-server", os.Environ(), nil...)
   ```
   - Spawns `./mcp-server` as subprocess
   - Connects via stdin/stdout pipes

4. **MCP Initialization**
   ```go
   initReq := mcp.InitializeRequest{...}
   stdioClient.Initialize(ctx, initReq)
   ```
   - Sends JSON-RPC `initialize` request via stdout
   - Receives response via stdin

5. **Tools List**
   ```go
   tools, err := stdioClient.ListTools(ctx, toolsReq)
   ```
   - Fetches available tools
   - Stores for later use

6. **Tool Calls**
   ```go
   result, err := stdioClient.CallTool(ctx, callReq)
   ```
   - Sends `tools/call` request via stdout
   - Receives result via stdin
   - Returns to HTTP client

## Troubleshooting

### MCP Server Not Starting

**Symptoms**: SSE proxy logs show "failed to initialize MCP server"

**Check**:
1. Binary exists: `ls -la /app/mcp-server`
2. Binary is executable: `chmod +x /app/mcp-server`
3. Command path is correct: Check `MCP_SERVER_COMMAND` env var
4. Working directory: Both binaries in same directory

**Debug**:
```bash
# In SSE proxy container
./mcp-server  # Should start and wait for stdio input
```

### Permission Denied

**Error**: `exec: "./mcp-server": permission denied`

**Fix**:
```dockerfile
RUN chmod +x /app/mcp-server
```

### Binary Not Found

**Error**: `exec: "./mcp-server": stat ./mcp-server: no such file or directory`

**Fix**:
- Ensure binary is copied in Dockerfile
- Check `MCP_SERVER_COMMAND` path is correct
- Use absolute path: `/app/mcp-server`

### MCP Server Crashes

**Symptoms**: Tool calls fail, no response

**Check**:
- MCP server logs (if available)
- SSE proxy logs for initialization errors
- Verify MCP server binary is correct architecture (ARM64 for Raspberry Pi)

## Advanced Configuration

### Custom Command with Arguments

If you need to pass arguments to the MCP server:

```yaml
env:
  - name: MCP_SERVER_COMMAND
    value: "/app/mcp-server --verbose --config /app/config.yaml"
```

**Note**: The `mcp-go` library's `NewStdioMCPClient` accepts command and args separately, but the current implementation uses a single command string. You may need to modify the code to support arguments.

### Environment Variables for MCP Server

The MCP server inherits environment variables from the SSE proxy:

```yaml
env:
  - name: MCP_SERVER_COMMAND
    value: "./mcp-server"
  - name: WEATHER_API_KEY
    valueFrom:
      secretKeyRef:
        name: xiaozhi-mcp-secrets
        key: weather-api-key
        optional: true
```

The MCP server will have access to `WEATHER_API_KEY` via `os.Getenv()`.

## Summary

- **Connection Method**: stdio (subprocess)
- **Protocol**: JSON-RPC over stdin/stdout
- **Configuration**: `MCP_SERVER_COMMAND` environment variable
- **Binary Location**: Same container, same directory
- **Initialization**: Lazy (on first request)
- **Communication**: Bidirectional via pipes

The SSE proxy acts as a bridge between HTTP and stdio, allowing network clients to use MCP tools without direct stdio access.

