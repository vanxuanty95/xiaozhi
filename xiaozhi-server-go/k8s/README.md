# Kubernetes Manifests for xiaozhi-server

This directory contains Kubernetes manifests for deploying xiaozhi-server to a K3s cluster.

## Quick Start

### 1. Setup K3s Server

```bash
# SSH to your Ubuntu server
ssh user@your-server

# Install K3s
curl -sfL https://get.k3s.io | sh -

# Check installation
sudo k3s kubectl get nodes
```

### 2. Deploy to K3s

```bash
# Clone the repository on your K3s server
git clone <your-repo-url>
cd xiaozhi-server-go/k8s

# Run setup script
sudo bash setup.sh
```

### 3. Configure GitHub Secrets (REQUIRED for Private Repos)

**⚠️ IMPORTANT: This is a private repository!**

You MUST create a GitHub Personal Access Token (PAT) with `read:packages` scope:

1. Go to: https://github.com/settings/tokens
2. Click "Generate new token" → "Generate new token (classic)"
3. Name it (e.g., "GHCR-k3s-pull")
4. Select scope: **`read:packages`**
5. Generate and copy the token
6. Go to your repository → Settings → Secrets and variables → Actions
7. Add a new secret named `GHCR_PAT` with your token value

**Why?** `GITHUB_TOKEN` doesn't have sufficient permissions for private packages. The workflows will use `GHCR_PAT` if available, otherwise they'll fall back to `GITHUB_TOKEN` (which may fail).

### 4. Setup GitHub Actions Runner

**For homelab servers with Cloudflare Tunnel**, use a self-hosted runner:

```bash
# Run the automated setup script
sudo bash setup-github-runner.sh

# Follow the instructions to configure the runner with GitHub
# Get token from: https://github.com/YOUR_USERNAME/xiaozhi-server-go/settings/actions/runners/new

sudo su - runner
cd ~/actions-runner
./config.sh --url https://github.com/YOUR_USERNAME/xiaozhi-server-go --token YOUR_TOKEN
exit

# Install and start service
cd /home/runner/actions-runner
sudo ./svc.sh install runner
sudo ./svc.sh start
```

📚 **Detailed guide:** See [Self-Hosted Runner Documentation](../docs/SELF_HOSTED_RUNNER.md)

### 4. Deploy with GitHub Actions

```bash
# Create and push a tag
git tag v1.0.0
git push origin v1.0.0
```

## Files

- **namespace.yaml** - Creates the `xiaozhi` namespace
- **deployment.yaml** - Main application deployment
- **service.yaml** - ClusterIP service for the application
- **pvc.yaml** - Persistent volume claim for data storage
- **configmap.yaml** - Application configuration
- **ingress.yaml** - Ingress configuration (optional)
- **setup.sh** - Automated setup script

## Manual Deployment

If you prefer to deploy manually:

```bash
# Apply all manifests
sudo k3s kubectl apply -f .

# Watch deployment
sudo k3s kubectl get pods -n xiaozhi -w
```

## Updating Configuration

### Update ConfigMap from local file

```bash
sudo k3s kubectl create configmap xiaozhi-config \
  --from-file=config.yaml=../config.yaml \
  -n xiaozhi \
  --dry-run=client -o yaml | sudo k3s kubectl apply -f -

# Restart pods to pick up changes
sudo k3s kubectl rollout restart deployment/xiaozhi-server -n xiaozhi
```

### Update Deployment Image

```bash
# Update to specific version
sudo k3s kubectl set image deployment/xiaozhi-server \
  xiaozhi-server=ghcr.io/your-username/xiaozhi-server-go:v1.0.0 \
  -n xiaozhi

# Check rollout status
sudo k3s kubectl rollout status deployment/xiaozhi-server -n xiaozhi
```

## Useful Commands

```bash
# View logs
sudo k3s kubectl logs -f deployment/xiaozhi-server -n xiaozhi

# Get pod status
sudo k3s kubectl get pods -n xiaozhi

# Describe pod (for troubleshooting)
sudo k3s kubectl describe pod -l app=xiaozhi-server -n xiaozhi

# Execute command in pod
sudo k3s kubectl exec -it deployment/xiaozhi-server -n xiaozhi -- /bin/sh

# Port forward for local testing
sudo k3s kubectl port-forward svc/xiaozhi-server 8080:8080 -n xiaozhi
```

## Troubleshooting

### Pod not starting

```bash
# Check events
sudo k3s kubectl get events -n xiaozhi --sort-by='.lastTimestamp'

# Check pod details
sudo k3s kubectl describe pod -l app=xiaozhi-server -n xiaozhi
```

### Image pull errors

If pods fail with `ImagePullBackOff` or `ErrImagePull` errors, the `ghcr-secret` is missing or invalid.

**Quick fix:**
```bash
# Use the helper script (recommended)
cd k8s
./create-ghcr-secret.sh
# ⚠️ IMPORTANT: Use a GitHub PAT with 'read:packages' scope, NOT GITHUB_TOKEN!

# Or manually create the secret (use your PAT, not GITHUB_TOKEN)
sudo k3s kubectl create secret docker-registry ghcr-secret \
  --docker-server=ghcr.io \
  --docker-username=YOUR_GITHUB_USERNAME \
  --docker-password=YOUR_GITHUB_PAT \
  -n xiaozhi \
  --dry-run=client -o yaml | sudo k3s kubectl apply -f -
```

**Why this happens:**
- The secret is created by workflows, but may not exist if:
  - Workflow hasn't run yet
  - Pods are manually restarted before workflow runs
  - GitHub token expires or lacks permissions
- All deployments already have `imagePullSecrets` configured, but the secret must exist

**Verify the secret exists:**
```bash
sudo k3s kubectl get secret ghcr-secret -n xiaozhi
```

**After creating/updating the secret, restart pods:**
```bash
sudo k3s kubectl rollout restart deployment/xiaozhi-server -n xiaozhi
sudo k3s kubectl rollout restart deployment/xiaozhi-mcp-server -n xiaozhi
sudo k3s kubectl rollout restart deployment/xiaozhi-mcp-server-sse-proxy -n xiaozhi
```

## Cleanup

```bash
# Delete all resources
sudo k3s kubectl delete namespace xiaozhi
```

## Documentation

For detailed deployment guide, see [K3S_DEPLOYMENT.md](../docs/K3S_DEPLOYMENT.md)

