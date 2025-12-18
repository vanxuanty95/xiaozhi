FROM alpine:latest

# Install minimal runtime dependencies
# Binary is fully static, so we only need ca-certificates and yt-dlp for HTTPS/YouTube requests
# Install Python and pip for yt-dlp (required for YouTube audio resolution)
# The standalone binary from GitHub is a Python wrapper, so we need Python3 + pip
RUN apk add --no-cache \
    ca-certificates \
    python3 \
    py3-pip && \
    pip3 install --no-cache-dir --break-system-packages yt-dlp && \
    yt-dlp --version

WORKDIR /app

# Copy the pre-built binary
COPY mcp-server /app/mcp-server

# Create necessary directories
RUN mkdir -p /app/logs && \
    chmod +x /app/mcp-server && \
    chmod 755 /app/logs

# Expose HTTP port (default: stdio mode, set MCP_SERVER_HTTP_ADDR for HTTP mode)
EXPOSE 8080

# Default to stdio mode, but can be overridden with MCP_SERVER_HTTP_ADDR env var
CMD ["./mcp-server"]
