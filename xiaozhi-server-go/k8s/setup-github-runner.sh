#!/bin/bash

# GitHub Actions Self-Hosted Runner Setup Script
# This script installs and configures a GitHub Actions runner on your homelab server

set -e

echo "🚀 GitHub Actions Self-Hosted Runner Setup"
echo "==========================================="
echo ""

# Check if running on Ubuntu/Debian
if [ ! -f /etc/os-release ]; then
    echo "❌ Cannot detect OS. This script is designed for Ubuntu/Debian."
    exit 1
fi

# Check for sudo privileges
if [ "$EUID" -ne 0 ]; then 
    echo "⚠️  This script should be run with sudo or as root"
    echo "   Usage: sudo bash setup-github-runner.sh"
    exit 1
fi

# Install dependencies
echo "📦 Installing dependencies..."
apt-get update -qq
apt-get install -y curl jq tar wget git docker.io

# Create runner user (if not exists)
if ! id -u "runner" > /dev/null 2>&1; then
    echo "👤 Creating runner user..."
    useradd -m -s /bin/bash runner
    usermod -aG docker runner
    usermod -aG sudo runner
    # Allow runner to execute sudo commands without password (needed for CI/CD tasks)
    echo "runner ALL=(ALL) NOPASSWD: ALL" >> /etc/sudoers.d/runner
    chmod 0440 /etc/sudoers.d/runner
else
    # Update existing runner user's sudo permissions if needed
    echo "runner ALL=(ALL) NOPASSWD: ALL" > /etc/sudoers.d/runner
    chmod 0440 /etc/sudoers.d/runner
fi

# Create runner directory
RUNNER_HOME="/home/runner/actions-runner"
mkdir -p "$RUNNER_HOME"
cd "$RUNNER_HOME"

# Detect system architecture
ARCH=$(uname -m)
echo "🔍 Detected architecture: $ARCH"

# Map architecture to GitHub runner naming
case $ARCH in
    x86_64|amd64)
        RUNNER_ARCH="x64"
        ;;
    aarch64|arm64)
        RUNNER_ARCH="arm64"
        ;;
    armv7l)
        RUNNER_ARCH="arm"
        ;;
    *)
        echo "❌ Unsupported architecture: $ARCH"
        echo "   Supported: x86_64, amd64, aarch64, arm64, armv7l"
        exit 1
        ;;
esac

echo "   Using runner architecture: $RUNNER_ARCH"

# Get latest runner version
echo "🔍 Getting latest GitHub Actions runner version..."
RUNNER_VERSION=$(curl -s https://api.github.com/repos/actions/runner/releases/latest | jq -r '.tag_name' | sed 's/v//')
echo "   Latest version: $RUNNER_VERSION"

# Download and extract runner
if [ ! -f "$RUNNER_HOME/config.sh" ]; then
    echo "⬇️  Downloading GitHub Actions runner..."
    RUNNER_FILE="actions-runner-linux-${RUNNER_ARCH}-${RUNNER_VERSION}.tar.gz"
    DOWNLOAD_URL="https://github.com/actions/runner/releases/download/v${RUNNER_VERSION}/${RUNNER_FILE}"
    
    echo "   Downloading from: $DOWNLOAD_URL"
    curl -o "$RUNNER_FILE" -L "$DOWNLOAD_URL"
    
    echo "📦 Extracting runner..."
    tar xzf "$RUNNER_FILE"
    rm "$RUNNER_FILE"
else
    echo "✅ Runner already downloaded"
fi

# Set ownership
chown -R runner:runner "$RUNNER_HOME"

echo ""
echo "✅ GitHub Actions runner installed!"
echo ""
echo "📋 Next Steps:"
echo ""
echo "1. Get your runner registration token from GitHub:"
echo "   Go to: https://github.com/vanxuanty95/xiaozhi-server-go/settings/actions/runners/new"
echo ""
echo "2. Configure the runner (as runner user):"
echo "   sudo su - runner"
echo "   cd ~/actions-runner"
echo "   ./config.sh --url https://github.com/vanxuanty95/xiaozhi-server-go --token YOUR_REGISTRATION_TOKEN"
echo ""
echo "3. Install and start the runner service:"
echo "   cd /home/runner/actions-runner"
echo "   sudo ./svc.sh install runner"
echo "   sudo ./svc.sh start"
echo ""
echo "4. Check runner status:"
echo "   sudo ./svc.sh status"
echo ""
echo "5. View runner logs:"
echo "   journalctl -u actions.runner.* -f"
echo ""
echo "💡 Tips:"
echo "   - The runner will have access to k3s via: sudo k3s kubectl"
echo "   - Docker is available for building images"
echo "   - Runner will auto-update itself"
echo ""
echo "🔗 Runner directory: $RUNNER_HOME"
echo ""

