# MCP Network Architecture

This document describes the new network-based architecture where MCP server runs as a separate service with HTTP endpoints.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│  XiaoZhi Server (Main Server)                               │
│                                                             │
│  HTTP Request                                               │
│  POST http://xiaozhi-mcp-server-sse-proxy:8081/mcp/call     │
└─────────────────────────────────────────────────────────────┘
                          │
                          │ HTTP
                          ▼
┌─────────────────────────────────────────────────────────────┐
│  SSE Proxy Service                                           │
│  (xiaozhi-mcp-server-sse-proxy:8081)                        │
│                                                             │
│  HTTP Endpoints:                                            │
│  - POST /mcp/initialize                                     │
│  - GET /mcp/tools                                           │
│  - POST /mcp/call                                           │
│  - GET /mcp/events (SSE)                                    │
│  - GET /health                                              │
└─────────────────────────────────────────────────────────────┘
                          │
                          │ HTTP
                          ▼
┌─────────────────────────────────────────────────────────────┐
│  MCP Server Service                                          │
│  (xiaozhi-mcp-server:8080)                                  │
│                                                             │
│  HTTP Endpoints:                                            │
│  - POST /mcp/initialize                                     │
│  - GET /mcp/tools                                           │
│  - POST /mcp/call                                           │
│  - GET /health                                              │
│                                                             │
│  Runs as standalone service (not subprocess)                │
└─────────────────────────────────────────────────────────────┘
```

## Key Changes

### 1. MCP Server Now Runs as HTTP Service

**Before**: MCP server was spawned as a subprocess via stdio  
**After**: MCP server runs as a standalone HTTP service

**Configuration**:
- Set `MCP_SERVER_HTTP_ADDR` environment variable to enable HTTP mode
- Default: stdio mode (backward compatible)
- HTTP mode: `MCP_SERVER_HTTP_ADDR=:8080`

### 2. SSE Proxy Connects via HTTP

**Before**: SSE proxy spawned `./mcp-server` as subprocess  
**After**: SSE proxy connects to MCP server via HTTP

**Configuration**:
- Set `MCP_SERVER_URL` environment variable
- Example: `MCP_SERVER_URL=http://xiaozhi-mcp-server:8080`

### 3. Separate Kubernetes Services

- **MCP Server**: `xiaozhi-mcp-server` service on port 8080
- **SSE Proxy**: `xiaozhi-mcp-server-sse-proxy` service on port 8081

## Deployment Configuration

### MCP Server Deployment

```yaml
env:
  - name: MCP_SERVER_HTTP_ADDR
    value: ":8080"
ports:
  - name: http
    containerPort: 8080
```

### SSE Proxy Deployment

```yaml
env:
  - name: MCP_PROXY_ADDR
    value: ":8081"
  - name: MCP_SERVER_URL
    value: "http://xiaozhi-mcp-server:8080"
```

## Benefits

1. **True Service Separation**: MCP server runs independently
2. **Scalability**: Can scale MCP server separately from proxy
3. **Monitoring**: Standard HTTP endpoints for health checks
4. **Network Access**: MCP server accessible via network
5. **No Subprocess Overhead**: No need to spawn/manage subprocesses

## Migration from Subprocess to Network

### Old Architecture (Subprocess)
```
SSE Proxy Container
  ├── SSE Proxy Process
  └── MCP Server Process (subprocess via stdio)
```

### New Architecture (Network)
```
SSE Proxy Container
  └── SSE Proxy Process
        │
        │ HTTP
        ▼
MCP Server Container
  └── MCP Server Process (HTTP service)
```

## Configuration Examples

### Kubernetes Service Discovery

The SSE proxy connects to the MCP server using Kubernetes service DNS:

```yaml
env:
  - name: MCP_SERVER_URL
    value: "http://xiaozhi-mcp-server:8080"
```

This resolves to: `http://xiaozhi-mcp-server.xiaozhi.svc.cluster.local:8080`

### Direct URL

You can also use a direct URL:

```yaml
env:
  - name: MCP_SERVER_URL
    value: "http://mcp-server.example.com:8080"
```

## Health Checks

Both services now have HTTP health endpoints:

- **MCP Server**: `http://xiaozhi-mcp-server:8080/health`
- **SSE Proxy**: `http://xiaozhi-mcp-server-sse-proxy:8081/health`

## Backward Compatibility

The MCP server still supports stdio mode for backward compatibility:

- **Without `MCP_SERVER_HTTP_ADDR`**: Runs in stdio mode (default)
- **With `MCP_SERVER_HTTP_ADDR`**: Runs in HTTP mode

This allows existing deployments to continue working while new deployments use HTTP mode.

## Troubleshooting

### Check MCP Server is Running

```bash
kubectl get pods -n xiaozhi -l app=xiaozhi-mcp-server
kubectl logs -n xiaozhi -l app=xiaozhi-mcp-server
```

### Check SSE Proxy Connection

```bash
# From SSE proxy pod
curl http://xiaozhi-mcp-server:8080/health
```

### Verify Service DNS

```bash
# From SSE proxy pod
nslookup xiaozhi-mcp-server
```

### Test Tool Call

```bash
# Direct to MCP server
curl -X POST http://xiaozhi-mcp-server:8080/mcp/call \
  -H "Content-Type: application/json" \
  -d '{"name":"get_gold_price_vietnam","arguments":{}}'

# Via SSE proxy
curl -X POST http://xiaozhi-mcp-server-sse-proxy:8081/mcp/call \
  -H "Content-Type: application/json" \
  -d '{"name":"get_gold_price_vietnam","arguments":{}}'
```

## Summary

- ✅ MCP server runs as standalone HTTP service
- ✅ SSE proxy connects via HTTP (not subprocess)
- ✅ Both services are independently scalable
- ✅ Standard HTTP health checks
- ✅ Network-accessible MCP server
- ✅ Backward compatible with stdio mode

