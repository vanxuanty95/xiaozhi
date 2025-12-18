# Frontend Deployment Guide

## Overview

The frontend is automatically built and deployed as part of the K3S deployment pipeline.

## Build Process

1. **Local Development**: 
   ```bash
   cd frontend
   npm install
   npm run dev
   ```

2. **Production Build**:
   ```bash
   cd frontend
   npm install
   npm run build
   ```
   This builds the frontend to the `../web` directory.

3. **Using Makefile**:
   ```bash
   make frontend-build  # Build frontend
   make frontend-clean  # Clean frontend build artifacts
   ```

## CI/CD Integration

The GitHub Actions workflow (`.github/workflows/deploy.yml`) automatically:

1. Sets up Node.js 18
2. Installs frontend dependencies
3. Builds the frontend (outputs to `web/` directory)
4. Verifies the build
5. Includes the built frontend in the Docker image
6. Deploys to K3S

## Docker Image

The Dockerfile copies the pre-built `web/` directory into the container:
```dockerfile
COPY web /app/web
```

## K3S Deployment

The frontend is served by the Go backend at the root path (`/`). The Go server serves static files from the `web` directory.

## Notes

- The `web/` directory contains the built frontend files and is generated during the build process
- The `web/` directory should NOT be committed to git (it's built during CI/CD)
- Frontend source code is in the `frontend/` directory
- The build output directory is configured in `frontend/vite.config.ts`

