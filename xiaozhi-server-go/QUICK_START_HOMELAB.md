# 🏠 Quick Start - Homelab with Cloudflare Tunnel

This is a quick reference for deploying xiaozhi-server-go to your homelab K3s cluster using GitHub Actions.

## 🚀 One-Time Setup (15 minutes)

### Step 1: Install K3s

```bash
# On your homelab server
curl -sfL https://get.k3s.io | sh -
sudo k3s kubectl get nodes
```

### Step 2: Setup GitHub Actions Runner

```bash
# Download and setup
cd /path/to/xiaozhi-server-go/k8s
sudo bash setup-github-runner.sh
```

### Step 3: Configure Runner

1. Get token from GitHub:
   ```
   https://github.com/vanxuanty95/xiaozhi-server-go/settings/actions/runners/new
   ```

2. Configure runner:
   ```bash
   sudo su - runner
   cd ~/actions-runner
   ./config.sh --url https://github.com/vanxuanty95/xiaozhi-server-go --token ADYIU2CHOWGGRE72MEHWYKTJG4AHQ
   exit
   ```

3. Start service:
   ```bash
   cd /home/runner/actions-runner
   sudo ./svc.sh install runner
   sudo ./svc.sh start
   sudo ./svc.sh status
   ```

### Step 4: Deploy K3s Resources

```bash
cd k8s
sudo bash setup.sh
```

### Step 5: Verify Runner

Check in GitHub:
```
Repository → Settings → Actions → Runners
```

You should see your runner with a green dot (Idle).

## 🎯 Deploy New Version

Every time you want to deploy:

```bash
# Create and push a tag
git tag v1.0.0
git push origin v1.0.0

# Watch the deployment
sudo journalctl -u actions.runner.* -f
```

The GitHub Action will:
1. ✅ Build your Go app
2. ✅ Create Docker image
3. ✅ Push to GitHub Container Registry
4. ✅ Deploy to your K3s cluster
5. ✅ Verify deployment

## 📊 Monitor Deployment

```bash
# Watch pods
sudo k3s kubectl get pods -n xiaozhi -w

# View logs
sudo k3s kubectl logs -f deployment/xiaozhi-server -n xiaozhi

# Check deployment status
sudo k3s kubectl rollout status deployment/xiaozhi-server -n xiaozhi
```

## 🔍 Check Runner Status

```bash
# Service status
sudo systemctl status actions.runner.*

# View logs
sudo journalctl -u actions.runner.* -f

# Test runner can access K3s
sudo su - runner
sudo k3s kubectl get nodes
```

## 🛠️ Troubleshooting

| Issue | Solution |
|-------|----------|
| Runner offline | `sudo systemctl restart actions.runner.*` |
| Docker permission denied | `sudo usermod -aG docker runner && sudo systemctl restart actions.runner.*` |
| K3s access denied | Check `/etc/sudoers.d/runner` file |
| Workflow stuck | Check runner is online in GitHub settings |

## 📚 Documentation

- [Self-Hosted Runner Guide](docs/SELF_HOSTED_RUNNER.md) - Complete runner setup
- [K3s Deployment Guide](docs/K3S_DEPLOYMENT.md) - Kubernetes details
- [K8s README](k8s/README.md) - Manifest reference

## 🎉 That's it!

Your homelab now has automated deployments! Just push tags and watch the magic happen. 🚀

