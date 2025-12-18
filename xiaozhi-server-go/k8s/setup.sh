#!/bin/bash

# K3s Setup Script for xiaozhi-server
# This script helps you set up the initial deployment on K3s

set -e

echo "🚀 Setting up xiaozhi-server on K3s..."

# Check if kubectl is available
if ! command -v kubectl &> /dev/null; then
    if ! command -v k3s &> /dev/null; then
        echo "❌ Neither kubectl nor k3s found. Please install K3s first:"
        echo "   curl -sfL https://get.k3s.io | sh -"
        exit 1
    fi
    KUBECTL="k3s kubectl"
else
    KUBECTL="kubectl"
fi

# Create namespace
echo "📦 Creating namespace..."
$KUBECTL apply -f namespace.yaml

# Create PVC
echo "💾 Creating persistent volume claim..."
$KUBECTL apply -f pvc.yaml

# Create ConfigMap
echo "⚙️  Creating ConfigMap..."
if [ -f "../config.yaml" ]; then
    echo "   Using config.yaml from repository..."
    $KUBECTL create configmap xiaozhi-config \
        --from-file=config.yaml=../config.yaml \
        -n xiaozhi \
        --dry-run=client -o yaml | $KUBECTL apply -f -
else
    echo "   Using default ConfigMap..."
    $KUBECTL apply -f configmap.yaml
fi

# Create Deployment
echo "🔧 Creating deployment..."
$KUBECTL apply -f deployment.yaml

# Create Service
echo "🌐 Creating service..."
$KUBECTL apply -f service.yaml

# Create Ingress (optional)
if [ -f "ingress.yaml" ]; then
    echo "🔗 Creating ingress..."
    $KUBECTL apply -f ingress.yaml
fi

# Create GHCR secret (optional, but recommended)
echo ""
echo "🔐 GHCR Image Pull Secret:"
echo "   The deployments need authentication to pull images from ghcr.io"
echo "   You can create it now or later using:"
echo "   ./create-ghcr-secret.sh"
echo ""
read -p "Create GHCR secret now? (y/N): " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Yy]$ ]]; then
    if [ -f "create-ghcr-secret.sh" ]; then
        ./create-ghcr-secret.sh
    else
        echo "⚠️  create-ghcr-secret.sh not found, skipping..."
        echo "   You can create the secret manually later"
    fi
else
    echo "⏭️  Skipping GHCR secret creation"
    echo "   ⚠️  Pods may fail to start until the secret is created!"
    echo "   Run './create-ghcr-secret.sh' later to create it"
fi

echo ""
echo "✅ Setup complete!"
echo ""
echo "📊 Check deployment status:"
echo "   $KUBECTL get pods -n xiaozhi -w"
echo ""
echo "📝 View logs:"
echo "   $KUBECTL logs -f deployment/xiaozhi-server -n xiaozhi"
echo ""
echo "🔍 Check services:"
echo "   $KUBECTL get svc -n xiaozhi"
echo ""
echo "🚀 Next steps:"
echo "   1. Create GHCR secret if not done: ./create-ghcr-secret.sh"
echo "   2. Configure GitHub secrets (K3S_HOST, K3S_TOKEN, K3S_CA_CERT)"
echo "   3. Push a tag to deploy: git tag v1.0.0 && git push origin v1.0.0"
echo ""

