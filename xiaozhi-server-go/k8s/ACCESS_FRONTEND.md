# How to Access the Frontend After Deployment

## Access Methods

### 1. Via Ingress (Recommended - Production)

The frontend is accessible through the Ingress configured in `k8s/ingress.yaml`:

**URL**: `http://xiaozhi.vanxuanty.com`

**To use your own domain:**
1. Update the host in `k8s/ingress.yaml`:
   ```yaml
   spec:
     rules:
     - host: your-domain.com  # Change this
   ```

2. Apply the updated ingress:
   ```bash
   kubectl apply -f k8s/ingress.yaml
   ```

3. Ensure your DNS points to your K3S node's IP address

### 2. Via Port Forwarding (Development/Testing)

If you want to access the service directly without Ingress:

```bash
# Forward port 8080 to your local machine
kubectl port-forward -n xiaozhi service/xiaozhi-server 8080:8080
```

Then access at: `http://localhost:8080`

### 3. Via NodePort (Alternative)

If you want to expose the service directly on a node port:

1. Change the service type in `k8s/service.yaml`:
   ```yaml
   spec:
     type: NodePort  # Change from ClusterIP
   ```

2. Apply the service:
   ```bash
   kubectl apply -f k8s/service.yaml
   ```

3. Get the NodePort:
   ```bash
   kubectl get svc -n xiaozhi xiaozhi-server
   ```

4. Access via: `http://<your-k3s-node-ip>:<nodeport>`

## Frontend Routes

Once accessed, the frontend provides these routes:

- `/` - Dashboard
- `/login` - Login page
- `/agents` - Agent management
- `/devices` - Device management
- `/users` - User profile
- `/settings` - System settings (admin only)

## Default Login

You'll need to log in using credentials configured in your system. The login endpoint is:
- `POST /api/user/login`
- Body: `{ "username": "your-username", "password": "your-password" }`

## Troubleshooting

### Check if the service is running:
```bash
kubectl get pods -n xiaozhi
kubectl get svc -n xiaozhi
kubectl get ingress -n xiaozhi
```

### Check pod logs:
```bash
kubectl logs -n xiaozhi -l app=xiaozhi-server --tail=50
```

### Verify frontend files are in the container:
```bash
kubectl exec -n xiaozhi -it deployment/xiaozhi-server -- ls -la /app/web
```

### Test the service directly:
```bash
kubectl port-forward -n xiaozhi service/xiaozhi-server 8080:8080
curl http://localhost:8080
```

## HTTPS Setup (Optional)

To enable HTTPS:

1. Uncomment the TLS section in `k8s/ingress.yaml`
2. Set up cert-manager or provide your own TLS certificate
3. Update annotations for HTTPS redirect if needed

