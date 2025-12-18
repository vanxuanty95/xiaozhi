# MCP Server Kubernetes Deployment

The MCP server can be deployed in two ways:

## Option 1: Separate Deployment (Recommended for Independent Scaling)

Deploy the MCP server as a standalone deployment:

```bash
# Apply the MCP server deployment
kubectl apply -f k8s/mcp-server-deployment.yaml

# Create secrets (copy from example and edit)
cp k8s/mcp-server-secret.yaml.example k8s/mcp-server-secret.yaml
# Edit k8s/mcp-server-secret.yaml with your credentials
kubectl apply -f k8s/mcp-server-secret.yaml
```

The main server will need to access the MCP server binary. You can:
- Copy the binary into the main server image
- Use a shared volume
- Download it at runtime

## Option 2: Sidecar Pattern (Recommended for Tight Integration)

Deploy the main server with MCP server as a sidecar container in the same pod:

```bash
# Apply the deployment with sidecar
kubectl apply -f k8s/deployment-with-mcp-sidecar.yaml

# Create secrets
cp k8s/mcp-server-secret.yaml.example k8s/mcp-server-secret.yaml
# Edit with your credentials
kubectl apply -f k8s/mcp-server-secret.yaml
```

With `shareProcessNamespace: true`, the main server can launch the MCP server as a subprocess using stdio.

## Configuration

### User-Specific Credentials (Database)

**Email, Home Assistant, and Weather credentials are user-specific** and stored in the database. Users configure them via the web UI in the Service Credentials page. The main server passes these credentials dynamically to the MCP server when launching it.

**No Kubernetes secrets needed for user-specific credentials.**

### System-Wide Secrets (Optional)

If you need system-wide defaults for Home Assistant or Weather API (shared across all users), you can create a Kubernetes secret:

```bash
kubectl create secret generic xiaozhi-mcp-secrets \
  --from-literal=home-assistant-url='http://ha.local:8123' \
  --from-literal=home-assistant-token='system-default-token' \
  --from-literal=weather-api-key='system-default-key' \
  -n xiaozhi
```

Or use the example file:

```bash
cp k8s/mcp-server-secret.yaml.example k8s/mcp-server-secret.yaml
# Edit the file with system-wide defaults (if needed)
kubectl apply -f k8s/mcp-server-secret.yaml
```

**Note:** Individual users can override system defaults with their own credentials configured in the web UI.

### Environment Variables

The MCP server receives credentials via environment variables:
- **User-specific credentials**: Passed dynamically by the main server from the database
- **System-wide defaults**: Set via Kubernetes secrets (optional)

## Deployment Workflow

The MCP server is deployed separately from the main server using GitHub Actions:

1. **Build and Release**: Tag with `mcp-server-v*` to trigger build workflow
2. **Deploy**: The `deploy-mcp-server.yml` workflow builds Docker image and deploys to K3s

```bash
# Create a tag to trigger deployment
git tag mcp-server-v1.0.0
git push origin mcp-server-v1.0.0
```

Or use workflow dispatch in GitHub Actions UI.

## Updating the Deployment

After deploying a new version, update the deployment:

```bash
# Update image version
kubectl set image deployment/xiaozhi-mcp-server \
  xiaozhi-mcp-server=ghcr.io/vanxuanty95/xiaozhi-server-go-mcp-server:v1.0.0 \
  -n xiaozhi

# Check rollout status
kubectl rollout status deployment/xiaozhi-mcp-server -n xiaozhi
```

## Troubleshooting

### Check MCP Server Logs

```bash
kubectl logs -n xiaozhi -l app=xiaozhi-mcp-server --tail=50
```

### Check Pod Status

```bash
kubectl get pods -n xiaozhi -l app=xiaozhi-mcp-server
```

### Verify Environment Variables

```bash
kubectl exec -n xiaozhi deployment/xiaozhi-mcp-server -- env | grep -E 'EMAIL|HOME_ASSISTANT|WEATHER'
```
