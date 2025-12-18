# XiaoZhi MCP Server

A standalone Model Context Protocol (MCP) server that provides extensible tools for the XiaoZhi server, including gold prices, email, weather, RSS news, and Home Assistant integration.

## Architecture

The MCP server uses a plugin-based architecture that makes it easy to add new features:

```
mcp-server/
├── cmd/server/          # Main entry point
├── internal/
│   ├── server/          # MCP server setup
│   ├── handlers/        # Tool handlers (plugins)
│   └── config/          # Configuration management
└── pkg/                 # Shared packages (API clients, etc.)
```

## Features

### Implemented
- **Gold Price Service**: Get current gold prices in Vietnam from SJC (fully implemented)

### Stubs (Ready for Implementation)
- **Email Service**: Check and send emails (requires IMAP/SMTP configuration)
- **Weather Service**: Get weather information (requires weather API key)
- **RSS News Service**: Read news from RSS feeds (requires RSS parser library)
- **Home Assistant Service**: Control Home Assistant devices (requires API token)

## Setup

### Prerequisites
- Go 1.24 or later
- Access to the main XiaoZhi server

### Building

```bash
cd mcp-server
go mod tidy
go build -o mcp-server ./cmd/server
```

### Running

The MCP server communicates via stdio and is typically started by the main server:

```bash
./mcp-server
```

## Configuration

The MCP server reads configuration from environment variables:

### Email Service
- `EMAIL_IMAP_SERVER`: IMAP server address
- `EMAIL_IMAP_PORT`: IMAP server port
- `EMAIL_SMTP_SERVER`: SMTP server address
- `EMAIL_SMTP_PORT`: SMTP server port
- `EMAIL_USERNAME`: Email username
- `EMAIL_PASSWORD`: Email password
- `EMAIL_USE_SSL`: Use SSL/TLS (true/false)

### Home Assistant Service
- `HOME_ASSISTANT_URL`: Home Assistant API URL
- `HOME_ASSISTANT_TOKEN`: Home Assistant long-lived access token

### Weather Service
- `WEATHER_API_KEY`: Weather API key (e.g., OpenWeatherMap)

## Integration with Main Server

Configure the MCP server in the main server's:

```json
{
  "mcpServers": {
    "xiaozhi-extensions": {
      "command": "./mcp-server/linux-amd64-mcp-server",
      "args": []
    }
  }
}
```

## Adding New Handlers

To add a new tool handler:

1. Create a new file in `internal/handlers/` (e.g., `stock_price.go`)
2. Implement the `Handler` interface
3. Register the handler in `cmd/server/main.go`

That's it! The handler will automatically be available to the main server.

## Development

### Building for Different Platforms

```bash
# Linux AMD64
GOOS=linux GOARCH=amd64 go build -o linux-amd64-mcp-server ./cmd/server

# Linux ARM64
GOOS=linux GOARCH=arm64 go build -o linux-arm64-mcp-server ./cmd/server

# Windows AMD64
GOOS=windows GOARCH=amd64 go build -o windows-amd64-mcp-server.exe ./cmd/server
```

## License

Same as the main XiaoZhi server project.
