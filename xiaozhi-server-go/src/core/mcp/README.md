# MCP Usage Guide

## ESP32 MCP
For ESP32 MCP, adding custom MCP tools requires modifications on the frontend. Four tools are supported by default (self.get_device_status, self.audio_speaker.set_volume, self.screen.set_brightness, self.screen.set_theme)

The service does not need to modify configuration and supports it directly.

After using the ESP32 client to connect to the service, the service log will print registration information for the above 4 tools. You can directly have a conversation and ask Xiaozhi to adjust the volume to test the effect.

## Server External MCP
The server supports external MCP calls by configuring the .mcp_server_settings.json file in the source code root directory / binary program (windows-amd64-server.exe or linux-amd64-server-upx) directory. The format is as follows:
```
{
  "mcpServers": {
    "amap-maps": {
      "command": "npx",
      "args": [
          "-y",
          "@amap/amap-maps-mcp-server"
      ],
      "env": {
          "AMAP_MAPS_API_KEY": "your amap api key"
      }
    },
    "filesystem": {
      "command": "npx",
      "args": [
        "-y",
        "@modelcontextprotocol/server-filesystem",
        "configure permission path"
      ]
    },
     "playwright": {
      "command": "npx",
      "args": ["-y", "@executeautomation/playwright-mcp-server"],
      "des" : "run 'npx playwright install' first"
    },
    "windows-cli": {
      "command": "npx",
      "args": ["-y", "@simonb97/server-win-cli"]
    }
  }
}
```
The server needs to install node to support npx format MCP, please try other formats of MCP by yourself

Currently only Stdio format MCP is supported. If you need to use SSE mode, you can consider using mcp-proxy mode, configured as follows:

```
{
  "mcpServers": {
    "zapier": {
      "command": "mcp-proxy",
      "args": [
        "https://actions.zapier.com/mcp/****/sse"
      ]
    }
  }
}
```

The service will automatically load MCP configuration when starting, pre-generate MCP resource pool, observe the log to confirm whether MCP is loaded successfully
