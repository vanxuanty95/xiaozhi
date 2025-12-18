# Self-Hosted GitHub Actions Runner Setup

This guide shows you how to set up a GitHub Actions self-hosted runner on your homelab server for automated deployments with Cloudflare Tunnel.

## Why Self-Hosted Runner?

Since your K3s cluster is in a homelab behind Cloudflare Tunnel:
- ✅ **Secure**: No need to expose K3s API to the internet
- ✅ **Fast**: Direct local network access to your cluster
- ✅ **Simple**: Works with standard Kubernetes commands
- ✅ **Free**: No additional costs for GitHub Actions
- ✅ **Flexible**: Full control over the build environment

## Prerequisites

- Ubuntu/Debian server with K3s installed
- Docker installed on the server
- GitHub repository access
- At least 2GB RAM and 10GB disk space for the runner

## Quick Setup

### Option 1: Automated Setup (Recommended)

```bash
# SSH to your homelab server
ssh user@your-server

# Download and run the setup script
cd /path/to/xiaozhi-server-go/k8s
sudo bash setup-github-runner.sh
```

The script will:
- Install required dependencies (curl, jq, docker, etc.)
- Create a dedicated `runner` user
- Download the latest GitHub Actions runner
- Set up proper permissions for K3s access

### Option 2: Manual Setup

If you prefer to set up manually, follow these steps:

#### 1. Install Dependencies

```bash
sudo apt-get update
sudo apt-get install -y curl jq tar wget git docker.io
```

#### 2. Create Runner User

```bash
# Create user
sudo useradd -m -s /bin/bash runner
sudo usermod -aG docker runner

# Allow runner to use k3s without password
echo "runner ALL=(ALL) NOPASSWD: /usr/local/bin/k3s" | sudo tee /etc/sudoers.d/runner
sudo chmod 0440 /etc/sudoers.d/runner
```

#### 3. Download GitHub Actions Runner

```bash
# Create runner directory
sudo mkdir -p /home/runner/actions-runner
cd /home/runner/actions-runner

# Detect architecture
ARCH=$(uname -m)
case $ARCH in
    x86_64|amd64) RUNNER_ARCH="x64" ;;
    aarch64|arm64) RUNNER_ARCH="arm64" ;;
    armv7l) RUNNER_ARCH="arm" ;;
    *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

echo "Detected architecture: $RUNNER_ARCH"

# Get latest version
RUNNER_VERSION=$(curl -s https://api.github.com/repos/actions/runner/releases/latest | jq -r '.tag_name' | sed 's/v//')

# Download
curl -o actions-runner-linux-${RUNNER_ARCH}-${RUNNER_VERSION}.tar.gz -L \
  https://github.com/actions/runner/releases/download/v${RUNNER_VERSION}/actions-runner-linux-${RUNNER_ARCH}-${RUNNER_VERSION}.tar.gz

# Extract
tar xzf actions-runner-linux-${RUNNER_ARCH}-${RUNNER_VERSION}.tar.gz

# Set ownership
sudo chown -R runner:runner /home/runner/actions-runner
```

## Configure the Runner

### 1. Get Registration Token

Go to your GitHub repository:

```
https://github.com/YOUR_USERNAME/xiaozhi-server-go/settings/actions/runners/new
```

You'll see a page with:
- Registration token
- Configuration command

### 2. Configure Runner

```bash
# Switch to runner user
sudo su - runner
cd ~/actions-runner

# Configure (replace YOUR_TOKEN with the token from GitHub)
./config.sh \
  --url https://github.com/YOUR_USERNAME/xiaozhi-server-go \
  --token YOUR_REGISTRATION_TOKEN \
  --name homelab-runner \
  --work _work \
  --labels self-hosted,Linux,X64,homelab

# Exit back to your regular user
exit
```

### 3. Install as Service

```bash
# Install service (run as root or with sudo)
cd /home/runner/actions-runner
sudo ./svc.sh install runner

# Start the service
sudo ./svc.sh start

# Check status
sudo ./svc.sh status
```

## Verify Installation

### Check Runner Status

1. **In GitHub:**
   - Go to: Repository → Settings → Actions → Runners
   - You should see your runner with a green dot (Idle)

2. **On Server:**
   ```bash
   # Check service status
   sudo systemctl status actions.runner.*
   
   # View logs
   sudo journalctl -u actions.runner.* -f
   ```

### Test Deployment

```bash
# Create a test tag to trigger deployment
git tag v0.0.1-test
git push origin v0.0.1-test

# Watch the runner logs
sudo journalctl -u actions.runner.* -f
```

## Runner Management

### Start/Stop/Restart Runner

```bash
# Start
sudo systemctl start actions.runner.*

# Stop
sudo systemctl stop actions.runner.*

# Restart
sudo systemctl restart actions.runner.*

# Check status
sudo systemctl status actions.runner.*
```

### View Logs

```bash
# Follow logs in real-time
sudo journalctl -u actions.runner.* -f

# View last 100 lines
sudo journalctl -u actions.runner.* -n 100

# View logs from today
sudo journalctl -u actions.runner.* --since today
```

### Update Runner

The runner auto-updates itself, but you can manually update:

```bash
sudo systemctl stop actions.runner.*
sudo su - runner
cd ~/actions-runner

# Detect architecture
ARCH=$(uname -m)
case $ARCH in
    x86_64|amd64) RUNNER_ARCH="x64" ;;
    aarch64|arm64) RUNNER_ARCH="arm64" ;;
    armv7l) RUNNER_ARCH="arm" ;;
esac

# Download latest version
RUNNER_VERSION=$(curl -s https://api.github.com/repos/actions/runner/releases/latest | jq -r '.tag_name' | sed 's/v//')
curl -o actions-runner-linux-${RUNNER_ARCH}-${RUNNER_VERSION}.tar.gz -L \
  https://github.com/actions/runner/releases/download/v${RUNNER_VERSION}/actions-runner-linux-${RUNNER_ARCH}-${RUNNER_VERSION}.tar.gz

# Extract (this will update the binaries)
tar xzf actions-runner-linux-${RUNNER_ARCH}-${RUNNER_VERSION}.tar.gz

exit
sudo systemctl start actions.runner.*
```

### Remove Runner

```bash
# Stop service
sudo systemctl stop actions.runner.*

# Remove runner
sudo su - runner
cd ~/actions-runner
./config.sh remove --token YOUR_REMOVAL_TOKEN

# Uninstall service
exit
sudo ./svc.sh uninstall

# Remove runner user (optional)
sudo userdel -r runner
```

## Troubleshooting

### Runner Not Starting

**Check service status:**
```bash
sudo systemctl status actions.runner.*
```

**Check logs for errors:**
```bash
sudo journalctl -u actions.runner.* -n 100 --no-pager
```

**Common issues:**
- **Docker permission denied**: Make sure runner user is in docker group
  ```bash
  sudo usermod -aG docker runner
  sudo systemctl restart actions.runner.*
  ```

- **K3s access denied**: Check sudoers file
  ```bash
  sudo cat /etc/sudoers.d/runner
  # Should contain: runner ALL=(ALL) NOPASSWD: /usr/local/bin/k3s
  ```

### Job Fails to Start

**Issue**: Workflow shows "Waiting for a runner to pick up this job"

**Solution**: 
1. Check runner is online in GitHub settings
2. Check labels match (should be `self-hosted`)
3. Restart runner service

### Docker Build Fails

**Issue**: "Cannot connect to Docker daemon"

**Solution**:
```bash
# Make sure Docker is running
sudo systemctl status docker

# Add runner to docker group
sudo usermod -aG docker runner

# Restart runner
sudo systemctl restart actions.runner.*
```

### K3s Commands Fail

**Issue**: "k3s: command not found" or permission denied

**Solution**:
```bash
# Check k3s is installed
which k3s

# Check sudoers file
sudo cat /etc/sudoers.d/runner

# Test as runner user
sudo su - runner
sudo k3s kubectl get nodes
```

### Disk Space Issues

**Check disk usage:**
```bash
df -h /home/runner

# Clean up old Docker images
docker system prune -a --volumes
```

## Security Best Practices

### 1. Isolate Runner User

The runner user should have minimal permissions:
- ✅ Can run k3s commands via sudo
- ✅ Can use Docker
- ❌ Should not have general sudo access
- ❌ Should not have access to sensitive files

### 2. Use GitHub Secrets

Never hardcode sensitive data in workflows. Use GitHub Secrets:

```yaml
env:
  API_KEY: ${{ secrets.API_KEY }}
```

### 3. Limit Network Access

Consider using firewall rules to limit the runner's network access:

```bash
# Allow only necessary outbound connections
sudo ufw allow out to any port 443 proto tcp  # HTTPS
sudo ufw allow out to any port 80 proto tcp   # HTTP
```

### 4. Regular Updates

Keep the system updated:

```bash
sudo apt-get update && sudo apt-get upgrade -y
```

### 5. Monitor Runner Activity

Regularly check runner logs for suspicious activity:

```bash
sudo journalctl -u actions.runner.* --since "1 hour ago"
```

## Performance Tuning

### Optimize Docker Builds

Add to `/etc/docker/daemon.json`:

```json
{
  "max-concurrent-downloads": 10,
  "max-concurrent-uploads": 10,
  "storage-driver": "overlay2"
}
```

Restart Docker:
```bash
sudo systemctl restart docker
```

### Multiple Runners

If you have multiple cores, run multiple runners:

```bash
# Create additional runner directories
sudo mkdir -p /home/runner/actions-runner-{2,3}

# Configure each with the same token but different names
# Then install as separate services
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                          GitHub                              │
│                      (github.com)                           │
└──────────────────────────┬──────────────────────────────────┘
                           │ Cloudflare Tunnel
                           │ (for web UI only)
                           ▼
┌─────────────────────────────────────────────────────────────┐
│                      Homelab Server                          │
│                                                              │
│  ┌────────────────┐         ┌─────────────────┐            │
│  │ GitHub Actions │────────▶│  K3s Cluster    │            │
│  │  Self-Hosted   │  Local  │                 │            │
│  │    Runner      │  Access │  xiaozhi-server │            │
│  └────────────────┘         └─────────────────┘            │
│         │                                                    │
│         │                    ┌─────────────────┐            │
│         └───────────────────▶│     Docker      │            │
│                              │  (Build Images) │            │
│                              └─────────────────┘            │
└─────────────────────────────────────────────────────────────┘
```

## FAQ

**Q: Can I use the same runner for multiple repositories?**
A: Yes, but it's recommended to have separate runners for security and isolation.

**Q: How much disk space does the runner need?**
A: Minimum 10GB, but 20GB+ recommended for Docker images and build artifacts.

**Q: Can the runner run on the same machine as K3s?**
A: Yes! This is actually ideal for homelab setups. The runner can directly access K3s.

**Q: What happens if the runner goes offline during a deployment?**
A: The GitHub Action will fail and you'll be notified. You can re-run the workflow once the runner is back online.

**Q: Does the runner auto-update?**
A: Yes, the runner automatically updates itself before each job.

**Q: Can I run Windows or macOS runners?**
A: Yes, but this guide focuses on Linux. The process is similar for other OS.

## Next Steps

After setting up the runner:

1. ✅ Deploy initial K3s resources: `cd k8s && sudo bash setup.sh`
2. ✅ Configure GitHub secrets (if any custom ones needed)
3. ✅ Test deployment: `git tag v1.0.0 && git push origin v1.0.0`
4. ✅ Monitor deployment in GitHub Actions tab
5. ✅ Check logs: `sudo journalctl -u actions.runner.* -f`

## Support

For issues:
- Check runner logs: `sudo journalctl -u actions.runner.* -f`
- Check GitHub Actions logs in the repository
- Verify runner status in GitHub Settings → Actions → Runners

## Related Documentation

- [K3s Deployment Guide](K3S_DEPLOYMENT.md)
- [GitHub Actions Documentation](https://docs.github.com/en/actions/hosting-your-own-runners)
- [K3s Documentation](https://docs.k3s.io/)

