#!/bin/bash

# Script to create or update the ghcr-secret for pulling images from GitHub Container Registry
# This is needed for k3s to authenticate when pulling images from ghcr.io

set -e

echo "🔐 Creating/updating GHCR image pull secret..."

# Check if kubectl is available
if ! command -v kubectl &> /dev/null; then
    if ! command -v k3s &> /dev/null; then
        echo "❌ Neither kubectl nor k3s found. Please install K3s first:"
        echo "   curl -sfL https://get.k3s.io | sh -"
        exit 1
    fi
    KUBECTL="sudo k3s kubectl"
else
    KUBECTL="kubectl"
fi

# Check if namespace exists
if ! $KUBECTL get namespace xiaozhi &> /dev/null; then
    echo "❌ Namespace 'xiaozhi' does not exist. Please run setup.sh first."
    exit 1
fi

# Prompt for GitHub credentials
echo ""
echo "Please provide your GitHub credentials for GHCR authentication:"
echo ""
echo "⚠️  IMPORTANT: This is a PRIVATE repository!"
echo "  - You MUST use a Personal Access Token (PAT) with 'read:packages' scope"
echo "  - GITHUB_TOKEN will NOT work for private packages"
echo ""
echo "To create a PAT:"
echo "  1. Go to: https://github.com/settings/tokens"
echo "  2. Click 'Generate new token' → 'Generate new token (classic)'"
echo "  3. Name it (e.g., 'GHCR-k3s-pull')"
echo "  4. Select scope: 'read:packages'"
echo "  5. Generate and copy the token"
echo ""

read -p "GitHub Username: " GITHUB_USERNAME
read -sp "GitHub Token/Password: " GITHUB_PASSWORD
echo ""

if [ -z "$GITHUB_USERNAME" ] || [ -z "$GITHUB_PASSWORD" ]; then
    echo "❌ Username and password are required"
    exit 1
fi

# Create or update the secret
echo "📦 Creating/updating secret 'ghcr-secret' in namespace 'xiaozhi'..."
$KUBECTL create secret docker-registry ghcr-secret \
    --docker-server=ghcr.io \
    --docker-username="$GITHUB_USERNAME" \
    --docker-password="$GITHUB_PASSWORD" \
    -n xiaozhi \
    --dry-run=client -o yaml | $KUBECTL apply -f -

echo ""
echo "✅ Secret 'ghcr-secret' created/updated successfully!"
echo ""
echo "📝 Verify the secret exists:"
echo "   $KUBECTL get secret ghcr-secret -n xiaozhi"
echo ""
echo "🔄 If pods are failing to pull images, restart them:"
echo "   $KUBECTL rollout restart deployment/xiaozhi-server -n xiaozhi"
echo "   $KUBECTL rollout restart deployment/xiaozhi-mcp-server -n xiaozhi"
echo "   $KUBECTL rollout restart deployment/xiaozhi-mcp-server-sse-proxy -n xiaozhi"
echo ""

