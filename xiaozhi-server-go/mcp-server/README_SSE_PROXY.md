# MCP Server SSE Proxy

The SSE (Server-Sent Events) proxy provides a network-based HTTP/SSE interface to the MCP server, allowing remote clients to connect via HTTP instead of requiring stdio access.

## Architecture

```
┌─────────────────┐         HTTP/SSE          ┌──────────────────┐
│  XiaoZhi Server │ ────────────────────────> │  SSE Proxy       │
│  (Network Client)│                          │  (Port 8081)     │
└─────────────────┘                            └────────┬─────────┘
                                                        │ stdio
                                                        │
                                                        ▼
                                               ┌──────────────────┐
                                               │  MCP Server      │
                                               │  (stdio only)    │
                                               └──────────────────┘
```

## Features

- **HTTP API**: RESTful endpoints for MCP operations
- **SSE Streaming**: Real-time event streaming via Server-Sent Events
- **Tool Calls**: Synchronous tool execution via HTTP POST
- **Tools List**: Fetch available tools via HTTP GET
- **Health Check**: Built-in health endpoint for Kubernetes

## Endpoints

### `POST /mcp/initialize`
Initialize the MCP connection. Returns server information.

### `GET /mcp/tools`
List all available MCP tools.

### `POST /mcp/call`
Call an MCP tool synchronously.

**Request Body:**
```json
{
  "name": "get_gold_price_vietnam",
  "arguments": {}
}
```

**Response:**
```json
{
  "content": [
    {
      "type": "text",
      "text": "The Buy Value price of SJC gold..."
    }
  ],
  "isError": false
}
```

### `GET /mcp/events`
Server-Sent Events stream for real-time tool results and notifications.

**Example:**
```javascript
const eventSource = new EventSource('http://localhost:8081/mcp/events');
eventSource.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Tool result:', data);
};
```

### `GET /health`
Health check endpoint for Kubernetes probes.

## Configuration

### Environment Variables

- `MCP_PROXY_ADDR`: HTTP server address (default: `:8081`)
- `MCP_SERVER_COMMAND`: Command to launch MCP server (default: `./mcp-server`)

### Example Configuration

```yaml
env:
  - name: MCP_PROXY_ADDR
    value: ":8081"
  - name: MCP_SERVER_COMMAND
    value: "./mcp-server"
```

## Deployment

### Option 1: Standalone Deployment

Deploy the SSE proxy as a separate service:

```bash
kubectl apply -f k8s/mcp-server-sse-proxy-deployment.yaml
```

### Option 2: Sidecar Pattern

Run both MCP server and SSE proxy in the same pod (not recommended, as SSE proxy already manages the MCP server as a subprocess).

## Client Configuration

In your XiaoZhi server MCP configuration (database or `.mcp_server_settings.json`):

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

Or using `server_address` and `server_port`:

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

## Building

The SSE proxy is built alongside the MCP server:

```bash
cd mcp-server
go build -o mcp-sse-proxy ./cmd/mcp-sse-proxy
```

## Docker Image

The SSE proxy is available as a separate Docker image:

```
ghcr.io/vanxuanty95/xiaozhi-server-go-mcp-server-sse-proxy:latest
```

This image includes both:
- `mcp-server`: The stdio MCP server binary
- `mcp-sse-proxy`: The HTTP/SSE proxy binary

## Benefits

1. **Network Access**: MCP tools accessible over HTTP without stdio access
2. **Scalability**: Can run as a separate service, independent of main server
3. **Monitoring**: Standard HTTP endpoints for health checks and monitoring
4. **Flexibility**: Can be deployed in different network topologies
5. **Real-time Events**: SSE support for streaming tool results

## Troubleshooting

### Check Proxy Logs

```bash
kubectl logs -n xiaozhi -l app=xiaozhi-mcp-server-sse-proxy
```

### Test Health Endpoint

```bash
curl http://xiaozhi-mcp-server-sse-proxy:8081/health
```

### Test Tool Call

```bash
curl -X POST http://xiaozhi-mcp-server-sse-proxy:8081/mcp/call \
  -H "Content-Type: application/json" \
  -d '{"name":"get_gold_price_vietnam","arguments":{}}'
```

### Verify MCP Server is Running

The SSE proxy automatically launches the MCP server as a subprocess. Check logs to ensure it initialized successfully.

