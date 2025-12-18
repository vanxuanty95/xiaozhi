# K3s Deployment Guide

This guide explains how to deploy the xiaozhi-server-go application to a K3s cluster using GitHub Actions.

> **📍 Homelab Users with Cloudflare Tunnel:**  
> If your K3s cluster is behind Cloudflare Tunnel, use the [Self-Hosted Runner Setup](SELF_HOSTED_RUNNER.md) instead. This guide is for publicly accessible K3s clusters.

## Prerequisites

1. **Ubuntu server with K3s installed**
   - Install K3s: `curl -sfL https://get.k3s.io | sh -`
   - Verify installation: `sudo k3s kubectl get nodes`

2. **Publicly accessible K3s API** (port 6443) OR **Self-hosted runner** (recommended for homelabs)

3. **GitHub repository secrets configured**

4. **Domain name (optional)** for ingress access

## Setup Instructions

### 1. Configure K3s Server

On your Ubuntu server with K3s:

```bash
# Get the K3s token
sudo cat /var/lib/rancher/k3s/server/node-token

# Get the K3s CA certificate (base64 encoded)
sudo cat /etc/rancher/k3s/k3s.yaml | grep certificate-authority-data | awk '{print $2}'

# Get your server IP or hostname
hostname -I | awk '{print $1}'
```

### 2. Configure GitHub Secrets

Go to your GitHub repository → Settings → Secrets and variables → Actions, and add these secrets:

| Secret Name | Description | How to Get |
|-------------|-------------|------------|
| `K3S_HOST` | Your K3s server IP or hostname | `hostname -I` or your server's public IP |
| `K3S_TOKEN` | K3s authentication token | Content from `/var/lib/rancher/k3s/server/node-token` |
| `K3S_CA_CERT` | K3s CA certificate (base64) | From `/etc/rancher/k3s/k3s.yaml` |
| `GHCR_PAT` | **REQUIRED for private repos** - GitHub PAT with `read:packages` scope | See instructions below |

**⚠️ IMPORTANT: For Private Repositories**

You MUST create a `GHCR_PAT` secret with a Personal Access Token:

1. Go to: https://github.com/settings/tokens
2. Click "Generate new token" → "Generate new token (classic)"
3. Name it (e.g., "GHCR-k3s-pull")
4. Select scope: **`read:packages`**
5. Generate and copy the token
6. Add it as `GHCR_PAT` in your repository secrets

**Why?** `GITHUB_TOKEN` doesn't have sufficient permissions to pull private packages from GHCR. Without `GHCR_PAT`, pods will fail to pull images after restarts.

**Example:**
```bash
# K3S_HOST
192.168.1.100

# K3S_TOKEN
K10a1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcd::server:1234567890abcdef

# K3S_CA_CERT (already base64 encoded from k3s.yaml)
LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t...
```

### 3. Initial K3s Deployment

Before the first automated deployment, set up the Kubernetes resources:

```bash
# Connect to your K3s server
ssh user@your-server

# Apply all Kubernetes manifests
sudo k3s kubectl apply -f k8s/namespace.yaml
sudo k3s kubectl apply -f k8s/pvc.yaml
sudo k3s kubectl apply -f k8s/configmap.yaml
sudo k3s kubectl apply -f k8s/deployment.yaml
sudo k3s kubectl apply -f k8s/service.yaml
sudo k3s kubectl apply -f k8s/ingress.yaml
```

Or apply all at once:
```bash
sudo k3s kubectl apply -f k8s/
```

### 4. Configure Your Application

Update the ConfigMap with your application configuration:

```bash
# Option 1: Edit the configmap.yaml file and reapply
sudo k3s kubectl apply -f k8s/configmap.yaml

# Option 2: Create from your local config.yaml
sudo k3s kubectl create configmap xiaozhi-config \
  --from-file=config.yaml=./config.yaml \
  -n xiaozhi \
  --dry-run=client -o yaml | sudo k3s kubectl apply -f -
```

### 5. Configure Ingress (Optional)

If you want to access your application via a domain:

1. Update `k8s/ingress.yaml` with your domain:
   ```yaml
   spec:
     rules:
     - host: xiaozhi.yourdomain.com
   ```

2. Point your domain DNS to your K3s server IP

3. Apply the ingress:
   ```bash
   sudo k3s kubectl apply -f k8s/ingress.yaml
   ```

### 6. Deploy via GitHub Actions

The deployment is now automated! Just create and push a tag:

```bash
# Create a new tag following the pattern vX.Y.Z
git tag v1.0.0

# Push the tag to trigger deployment
git push origin v1.0.0
```

The GitHub Action will:
1. ✅ Build your Go application
2. ✅ Create a Docker image
3. ✅ Push to GitHub Container Registry (ghcr.io)
4. ✅ Deploy to your K3s cluster
5. ✅ Wait for rollout to complete

## Monitoring Deployment

### Check Deployment Status

```bash
# Watch deployment progress
sudo k3s kubectl get pods -n xiaozhi -w

# Check deployment status
sudo k3s kubectl rollout status deployment/xiaozhi-server -n xiaozhi

# View logs
sudo k3s kubectl logs -f deployment/xiaozhi-server -n xiaozhi

# Describe pod for troubleshooting
sudo k3s kubectl describe pod -l app=xiaozhi-server -n xiaozhi
```

### Check Service Status

```bash
# List services
sudo k3s kubectl get svc -n xiaozhi

# Get service details
sudo k3s kubectl describe svc xiaozhi-server -n xiaozhi
```

### Check Ingress

```bash
# List ingresses
sudo k3s kubectl get ingress -n xiaozhi

# Test locally
curl http://localhost:8080/health
```

## Troubleshooting

### Pod Not Starting

```bash
# Check pod events
sudo k3s kubectl describe pod -l app=xiaozhi-server -n xiaozhi

# Check logs
sudo k3s kubectl logs -l app=xiaozhi-server -n xiaozhi --tail=100
```

### Image Pull Errors

If you get "ImagePullBackOff" errors, your K3s cluster needs access to GitHub Container Registry:

**⚠️ For Private Repositories:** You MUST use a GitHub PAT with `read:packages` scope, NOT `GITHUB_TOKEN`!

```bash
# Use the helper script (recommended)
cd k8s
./create-ghcr-secret.sh

# Or manually create the secret (use your PAT, not GITHUB_TOKEN)
sudo k3s kubectl create secret docker-registry ghcr-secret \
  --docker-server=ghcr.io \
  --docker-username=YOUR_GITHUB_USERNAME \
  --docker-password=YOUR_GITHUB_PAT \
  -n xiaozhi \
  --dry-run=client -o yaml | sudo k3s kubectl apply -f -
```

**Note:** All deployments already have `imagePullSecrets` configured. The secret just needs to exist and be valid.

### Persistent Volume Issues

```bash
# Check PVC status
sudo k3s kubectl get pvc -n xiaozhi

# Check PV
sudo k3s kubectl get pv

# If PVC is stuck, check storage class
sudo k3s kubectl get storageclass
```

### Rollback Deployment

```bash
# View rollout history
sudo k3s kubectl rollout history deployment/xiaozhi-server -n xiaozhi

# Rollback to previous version
sudo k3s kubectl rollout undo deployment/xiaozhi-server -n xiaozhi

# Rollback to specific revision
sudo k3s kubectl rollout undo deployment/xiaozhi-server -n xiaozhi --to-revision=2
```

## Updating Configuration

### Update ConfigMap

```bash
# Edit configmap
sudo k3s kubectl edit configmap xiaozhi-config -n xiaozhi

# Restart pods to pick up changes
sudo k3s kubectl rollout restart deployment/xiaozhi-server -n xiaozhi
```

### Update Secrets

```bash
# Create or update a secret
sudo k3s kubectl create secret generic xiaozhi-secrets \
  --from-literal=API_KEY=your-secret-key \
  -n xiaozhi \
  --dry-run=client -o yaml | sudo k3s kubectl apply -f -
```

## Scaling

```bash
# Scale up
sudo k3s kubectl scale deployment/xiaozhi-server --replicas=3 -n xiaozhi

# Scale down
sudo k3s kubectl scale deployment/xiaozhi-server --replicas=1 -n xiaozhi

# Auto-scaling (optional)
sudo k3s kubectl autoscale deployment/xiaozhi-server \
  --cpu-percent=80 \
  --min=1 \
  --max=5 \
  -n xiaozhi
```

## Resource Management

### Check Resource Usage

```bash
# Pod resource usage
sudo k3s kubectl top pod -n xiaozhi

# Node resource usage
sudo k3s kubectl top nodes
```

### Update Resource Limits

Edit `k8s/deployment.yaml` and adjust:
```yaml
resources:
  limits:
    cpu: "1000m"      # 1 CPU core
    memory: "1Gi"     # 1 GB RAM
  requests:
    cpu: "200m"       # 0.2 CPU cores
    memory: "256Mi"   # 256 MB RAM
```

Then reapply:
```bash
sudo k3s kubectl apply -f k8s/deployment.yaml
```

## Backup and Restore

### Backup SQLite Database

```bash
# Copy database from pod
sudo k3s kubectl cp xiaozhi/$(sudo k3s kubectl get pod -n xiaozhi -l app=xiaozhi-server -o jsonpath='{.items[0].metadata.name}'):/app/config.db ./backup-$(date +%Y%m%d).db
```

### Restore Database

```bash
# Copy database to pod
sudo k3s kubectl cp ./backup.db xiaozhi/$(sudo k3s kubectl get pod -n xiaozhi -l app=xiaozhi-server -o jsonpath='{.items[0].metadata.name}'):/app/config.db

# Restart pod
sudo k3s kubectl rollout restart deployment/xiaozhi-server -n xiaozhi
```

## SSL/TLS with Cert-Manager (Optional)

### Install Cert-Manager

```bash
sudo k3s kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.0/cert-manager.yaml
```

### Create ClusterIssuer

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: your-email@example.com
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
    - http01:
        ingress:
          class: traefik
```

### Update Ingress for HTTPS

Uncomment the TLS section in `k8s/ingress.yaml` and the cert-manager annotation.

## Clean Up

### Remove Deployment

```bash
# Delete all resources
sudo k3s kubectl delete namespace xiaozhi

# Or delete individually
sudo k3s kubectl delete -f k8s/
```

### Remove K3s

```bash
# Uninstall K3s
sudo /usr/local/bin/k3s-uninstall.sh
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        GitHub Actions                        │
│  1. Build Go App  →  2. Build Image  →  3. Push to GHCR    │
│                    4. Deploy to K3s                          │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                      K3s Cluster (Ubuntu)                    │
│                                                              │
│  ┌─────────────┐      ┌─────────────┐      ┌────────────┐ │
│  │   Ingress   │──────▶│   Service   │──────▶│    Pod     │ │
│  │  (Traefik)  │      │ xiaozhi-srv │      │  xiaozhi   │ │
│  └─────────────┘      └─────────────┘      └──────┬─────┘ │
│                                                     │        │
│                                              ┌──────▼─────┐ │
│                                              │    PVC     │ │
│                                              │  (Storage) │ │
│                                              └────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

## Version Tags Format

The GitHub Action triggers on semantic version tags:

- ✅ `v1.0.0` - Will trigger deployment
- ✅ `v2.1.3` - Will trigger deployment
- ✅ `v0.0.1` - Will trigger deployment
- ❌ `v1.0` - Won't trigger (missing patch version)
- ❌ `1.0.0` - Won't trigger (missing 'v' prefix)
- ❌ `release-1.0.0` - Won't trigger

## Support

For issues:
1. Check pod logs: `sudo k3s kubectl logs -l app=xiaozhi-server -n xiaozhi`
2. Check GitHub Actions logs in your repository
3. Verify secrets are correctly set in GitHub
4. Ensure K3s server is accessible from GitHub Actions

## Security Best Practices

1. **Use secrets for sensitive data** - Never commit tokens or passwords
2. **Enable RBAC** - Create service accounts with minimal permissions
3. **Use network policies** - Restrict pod-to-pod communication
4. **Keep K3s updated** - Regularly update K3s: `curl -sfL https://get.k3s.io | sh -`
5. **Enable HTTPS** - Use cert-manager for automatic SSL certificates
6. **Scan images** - Use GitHub security features to scan container images

## Next Steps

- [ ] Configure health check endpoints in your application
- [ ] Set up monitoring (Prometheus/Grafana)
- [ ] Configure log aggregation
- [ ] Set up automated backups
- [ ] Configure alerts for deployment failures

