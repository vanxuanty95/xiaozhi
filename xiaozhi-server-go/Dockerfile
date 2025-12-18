FROM alpine:latest

# Install minimal runtime dependencies
# Binary is fully static, so we only need ca-certificates and SQLite
# Install Python and pip for yt-dlp (required for YouTube audio resolution)
# The standalone binary from GitHub is a Python wrapper, so we need Python3 + pip
RUN apk add --no-cache \
    ca-certificates \
    sqlite-libs \
    ffmpeg \
    python3 \
    py3-pip && \
    pip3 install --no-cache-dir --break-system-packages yt-dlp && \
    yt-dlp --version

WORKDIR /app

# Copy the pre-built binary
COPY xiaozhi-server /app/xiaozhi-server

# Copy web assets (built frontend)
COPY web /app/web

# Create necessary directories
RUN mkdir -p /app/logs /app/data /app/uploads && \
    chmod +x /app/xiaozhi-server && \
    chmod 755 /app/logs /app/data /app/uploads

CMD ["./xiaozhi-server"]
