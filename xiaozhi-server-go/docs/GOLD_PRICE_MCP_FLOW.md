# Gold Price MCP Tool Flow

This document explains what happens when a user requests "Get the price gold" and how the MCP (Model Context Protocol) `get_gold_price_vietnam` tool works.

## Overview

When a user asks for gold prices, the system uses an MCP tool that fetches real-time gold prices from SJC (Saigon Jewelry Company) in Vietnam. The flow involves multiple components working together.

## Architecture Components

### 1. MCP Server (`mcp-server/`)
The MCP server is a standalone service that provides tools like gold price fetching:

- **Location**: `mcp-server/internal/handlers/gold_price.go`
- **Tool Name**: `get_gold_price_vietnam`
- **Description**: "Get current gold price in Vietnam from SJC. Returns the buy and sell price for SJC gold in Ho Chi Minh City."
- **Handler**: `GoldPriceHandler` - fetches data from SJC API

### 2. Main Server (`src/`)
The main XiaoZhi server integrates with the MCP server:

- **MCP Manager**: `src/core/mcp/manager.go` - manages MCP clients and tool registration
- **XiaoZhi MCP Client**: `src/core/mcp/xiaozhi_client.go` - handles communication with MCP server
- **Connection Handler**: `src/core/connection.go` - processes user messages and tool calls

## Complete Flow: "Get the price gold"

### Step 1: User Request
```
User: "Get the price gold"
```

The user's message is received via WebSocket connection and processed by `ConnectionHandler.processClientTextMessage()`.

### Step 2: Message Routing
- Message type is identified as `"chat"`
- Handled by `handleChatMessage()` in `connection_handlemsg.go`
- Text is sent to the LLM (Language Model) for processing

### Step 3: LLM Processing
The LLM receives:
- User's message: "Get the price gold"
- System prompt with available tools (including `get_gold_price_vietnam`)
- Tool descriptions and schemas

The LLM analyzes the request and decides to call the `get_gold_price_vietnam` tool.

### Step 4: Tool Registration (Initialization)
Before tools can be used, they must be registered:

1. **MCP Server Startup** (`mcp-server/cmd/server/main.go`):
   - MCP server starts and registers `GoldPriceHandler`
   - Tool is available as `get_gold_price_vietnam`

2. **Main Server Connection** (`src/core/mcp/manager.go`):
   - When a user connects, `BindConnection()` is called
   - `XiaoZhiMCPClient` connects to the MCP server
   - `registerAllToolsIfNeeded()` fetches available tools from MCP server
   - Tools are registered with the function registry

3. **Tool Availability**:
   - Tool `get_gold_price_vietnam` is now available to the LLM
   - LLM receives tool description in system prompt

### Step 5: LLM Tool Call Decision
The LLM (instructed by system prompt in `src/core/utils/system_prompt.go`):
- Recognizes the user wants gold price information
- Matches request to `get_gold_price_vietnam` tool
- Generates tool call in format:

```json
<tool_call>
{
    "name": "get_gold_price_vietnam",
    "arguments": {}
}
</tool_call>
```

Note: This tool requires no parameters (empty arguments object).

### Step 6: Tool Call Parsing
In `connection.go` (`genResponseByLLM()`):
- LLM response is streamed
- System detects `<tool_call>` tags
- Extracts tool name: `get_gold_price_vietnam`
- Parses arguments (empty in this case)

### Step 7: MCP Tool Execution
In `connection.go` (line ~1079-1098):

```go
if h.mcpManager.IsMCPTool(functionName) {
    result, err := h.mcpManager.ExecuteTool(ctx, functionName, arguments)
    // ... handle result
}
```

**Execution Flow** (`src/core/mcp/manager.go`):
1. `ExecuteTool()` is called with tool name and arguments
2. Manager finds the MCP client that has this tool
3. For XiaoZhi MCP tools, `XiaoZhiMCPClient.CallTool()` is invoked

### Step 8: MCP Client Communication
In `src/core/mcp/xiaozhi_client.go` (`CallTool()`):
- Creates a JSON-RPC 2.0 request
- Sends message via WebSocket to MCP server:
```json
{
    "type": "mcp",
    "session_id": "...",
    "payload": {
        "jsonrpc": "2.0",
        "id": 123,
        "method": "tools/call",
        "params": {
            "name": "get_gold_price_vietnam",
            "arguments": {}
        }
    }
}
```

### Step 9: MCP Server Processing
MCP server receives the request and:
1. Routes to `GoldPriceHandler.Handle()` (`mcp-server/internal/handlers/gold_price.go`)
2. Calls `goldprice.Client.GetGoldPrice()` (`mcp-server/pkg/goldprice/client.go`)
3. Fetches data from SJC API: `https://sjc.com.vn/GoldPrice/Services/PriceService.ashx`
4. Formats response:
   ```
   "The Buy Value price of SJC gold {TypeName} in {BranchName} on {latestDate} was {BuyValue}, Sell Value is {SellValue}"
   ```
5. Returns result to MCP client

### Step 10: Result Handling
Back in main server (`connection.go`):
- MCP tool result is received
- Result is added to dialogue history as a "tool" message
- LLM is called again with:
  - Original user message
  - Assistant's tool call
  - Tool result: "The Buy Value price of SJC gold..."

### Step 11: LLM Response Generation
LLM receives the tool result and:
- Understands the gold price data
- Generates a natural language response
- Example: "The current gold price for SJC gold in Ho Chi Minh City on [date] is [buy price] for buying and [sell price] for selling."

### Step 12: User Response
- LLM's response is converted to speech (TTS)
- Audio is sent to user's device
- User hears the gold price information

## Tool Details

### Tool Schema
```json
{
    "name": "get_gold_price_vietnam",
    "description": "Get current gold price in Vietnam from SJC. Returns the buy and sell price for SJC gold in Ho Chi Minh City.",
    "parameters": {
        "type": "object",
        "properties": {},
        "required": []
    }
}
```

### API Integration
- **API Endpoint**: `https://sjc.com.vn/GoldPrice/Services/PriceService.ashx`
- **Method**: HTTP GET
- **Response Format**: JSON with gold price data array
- **Data Source**: SJC (Saigon Jewelry Company) official API

## How Users Can Use This Tool

### Direct Request
Users can ask in natural language:
- "Get the price gold"
- "What's the gold price?"
- "Show me current gold prices"
- "Gold price in Vietnam"

### Requirements
1. **MCP Server Running**: The `mcp-server` must be running and accessible
2. **Connection Established**: User's device must be connected to XiaoZhi server
3. **Tool Registered**: Tool must be registered during connection initialization

### Configuration
The MCP server connection is configured in:
- `.mcp_server_settings.json` (for external MCP servers)
- Or via XiaoZhi MCP client (built-in connection)

## Code Locations

### Key Files
- **MCP Handler**: `mcp-server/internal/handlers/gold_price.go`
- **Gold Price Client**: `mcp-server/pkg/goldprice/client.go`
- **MCP Manager**: `src/core/mcp/manager.go`
- **XiaoZhi MCP Client**: `src/core/mcp/xiaozhi_client.go`
- **Connection Handler**: `src/core/connection.go`
- **Tool Registration**: `src/core/mcp/manager.go:registerAllToolsIfNeeded()`
- **Tool Execution**: `src/core/mcp/manager.go:ExecuteTool()`

## Error Handling

If the tool call fails:
1. Error is logged
2. Error message is returned to LLM
3. LLM can inform user about the failure
4. User receives: "Sorry, I couldn't fetch the gold price at this time"

## Future Enhancements

Potential improvements:
- Support for different gold types (not just SJC)
- Historical price data
- Price alerts/notifications
- Multiple location support
- Currency conversion

