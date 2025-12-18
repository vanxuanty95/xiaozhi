# Docker Build Images

This directory contains Dockerfiles for building custom base images used in CI/CD pipelines.

## Base Image with Dependencies (`Dockerfile.build-base`)

A custom Go base image that includes:
- Go 1.24
- Pre-built and installed libopus (static library)
- All necessary build dependencies

### Benefits

- **Faster deployments**: No need to build libopus on every deployment
- **Consistent builds**: Same base image ensures consistent build environment
- **Reduced build time**: Saves ~2-5 minutes per deployment

### Building the Base Image

The base image is automatically built by the `build-base-image.yml` workflow, or you can build it manually:

```bash
docker build -f docker/Dockerfile.build-base -t ghcr.io/vanxuanty95/xiaozhi-server-go-build-base:go1.24 .
docker push ghcr.io/vanxuanty95/xiaozhi-server-go-build-base:go1.24
```

### Usage

The deployment workflow (`deploy.yml`) automatically uses this base image if available. If the image doesn't exist, it falls back to the standard `golang:1.24-alpine` image (which will be slower).

### Updating

The base image should be rebuilt when:
- Go version changes
- libopus version needs updating
- Build dependencies change

The workflow is configured to rebuild monthly via cron schedule to pick up security updates.
