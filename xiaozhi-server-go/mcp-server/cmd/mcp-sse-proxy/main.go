package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// proxyServer wraps a network MCP client and exposes a simple HTTP/SSE API.
type proxyServer struct {
	mu          sync.RWMutex
	httpClient  *http.Client
	baseURL     string
	initialized bool

	// SSE clients
	sseMu      sync.RWMutex
	sseClients map[chan []byte]struct{}
}

func newProxyServer() *proxyServer {
	baseURL := os.Getenv("MCP_SERVER_URL")
	if baseURL == "" {
		baseURL = "http://xiaozhi-mcp-server:8080"
	}
	// Ensure URL has http:// prefix if not present
	if !(len(baseURL) > 7 && (baseURL[:7] == "http://" || baseURL[:8] == "https://")) {
		baseURL = "http://" + baseURL
	}

	return &proxyServer{
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		baseURL:    baseURL,
		sseClients: make(map[chan []byte]struct{}),
	}
}

// initMCP lazily initializes the HTTP connection to the MCP server.
func (p *proxyServer) initMCP(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.initialized {
		return nil
	}

	log.Printf("[proxy] initializing HTTP connection to MCP server at %s", p.baseURL)

	// Initialize MCP server via HTTP
	initURL := fmt.Sprintf("%s/mcp/initialize", p.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", initURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create initialize request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to initialize MCP server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("initialize failed with status %d: %s", resp.StatusCode, string(body))
	}

	p.initialized = true
	log.Printf("[proxy] MCP HTTP client initialized successfully at %s", p.baseURL)
	return nil
}

// broadcastEvent sends a JSON-encoded event to all connected SSE clients.
func (p *proxyServer) broadcastEvent(data interface{}) {
	payload, err := json.Marshal(data)
	if err != nil {
		log.Printf("[proxy] failed to marshal SSE payload: %v", err)
		return
	}

	p.sseMu.RLock()
	defer p.sseMu.RUnlock()

	for ch := range p.sseClients {
		select {
		case ch <- payload:
		default:
			// Slow client, drop the event for this subscriber.
		}
	}
}

// handleInitialize handles MCP initialization requests.
// POST /mcp/initialize
func (p *proxyServer) handleInitialize(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := p.initMCP(ctx); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	// Forward initialize request to MCP server
	initURL := fmt.Sprintf("%s/mcp/initialize", p.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", initURL, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create request: %v", err), http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		http.Error(w, fmt.Sprintf("initialize failed: status %d, %s", resp.StatusCode, string(body)), resp.StatusCode)
		return
	}

	// Forward response
	w.Header().Set("Content-Type", "application/json")
	io.Copy(w, resp.Body)
}

// handleToolsList handles MCP tools/list requests.
// GET /mcp/tools or POST /mcp/tools
func (p *proxyServer) handleToolsList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := p.initMCP(ctx); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	// Fetch tools list via HTTP
	toolsURL := fmt.Sprintf("%s/mcp/tools", p.baseURL)
	req, err := http.NewRequestWithContext(ctx, "GET", toolsURL, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create request: %v", err), http.StatusInternalServerError)
		return
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		log.Printf("[proxy] failed to fetch tools: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("[proxy] failed to fetch tools: status %d, body: %s", resp.StatusCode, string(body))
		http.Error(w, fmt.Sprintf("failed to fetch tools: status %d", resp.StatusCode), http.StatusBadGateway)
		return
	}

	// Forward response
	w.Header().Set("Content-Type", "application/json")
	io.Copy(w, resp.Body)
}

// handleCall handles synchronous MCP tool calls over HTTP.
// POST /mcp/call
// Body: {"name":"tool_name","arguments":{...}}
func (p *proxyServer) handleCall(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := p.initMCP(ctx); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	var req struct {
		Name      string                 `json:"name"`
		Arguments map[string]interface{} `json:"arguments"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, "missing tool name", http.StatusBadRequest)
		return
	}
	if req.Arguments == nil {
		req.Arguments = make(map[string]interface{})
	}

	log.Printf("[proxy] calling tool %s with args: %+v", req.Name, req.Arguments)

	// Call tool via HTTP
	callURL := fmt.Sprintf("%s/mcp/call", p.baseURL)
	requestBody := map[string]interface{}{
		"name":      req.Name,
		"arguments": req.Arguments,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to marshal request: %v", err), http.StatusInternalServerError)
		return
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", callURL, bytes.NewBuffer(jsonData))
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create request: %v", err), http.StatusInternalServerError)
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")

	ctxCall, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	resp, err := p.httpClient.Do(httpReq.WithContext(ctxCall))
	if err != nil {
		log.Printf("[proxy] tool %s failed: %v", req.Name, err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("[proxy] tool %s failed: status %d, body: %s", req.Name, resp.StatusCode, string(body))
		http.Error(w, fmt.Sprintf("tool call failed: status %d", resp.StatusCode), resp.StatusCode)
		return
	}

	// Read result for broadcasting (but forward response directly)
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[proxy] failed to read response: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	log.Printf("[proxy] tool %s succeeded, response length: %d bytes", req.Name, len(bodyBytes))

	// Parse for SSE broadcasting (but don't fail if parsing fails)
	var resultMap map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &resultMap); err == nil {
		// Broadcast result to SSE subscribers
		p.broadcastEvent(map[string]interface{}{
			"type":   "tool_result",
			"name":   req.Name,
			"result": resultMap,
		})
	} else {
		log.Printf("[proxy] warning: failed to parse result for SSE broadcast: %v", err)
	}

	// Forward response directly without unmarshaling/remarshaling
	// This avoids the Content type unmarshaling issue
	w.Header().Set("Content-Type", "application/json")
	w.Write(bodyBytes)
}

// handleSSE provides a basic Server-Sent Events stream of tool results.
// GET /mcp/events
func (p *proxyServer) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan []byte, 16)

	p.sseMu.Lock()
	p.sseClients[ch] = struct{}{}
	p.sseMu.Unlock()

	defer func() {
		p.sseMu.Lock()
		delete(p.sseClients, ch)
		p.sseMu.Unlock()
		close(ch)
	}()

	// Send initial ready event.
	fmt.Fprintf(w, "event: ready\ndata: %s\n\n", `{"status":"ok"}`)
	flusher.Flush()

	notify := r.Context().Done()

	for {
		select {
		case <-notify:
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
			flusher.Flush()
		}
	}
}

func main() {
	log.Println("[proxy] Starting XiaoZhi MCP SSE proxy...")

	ctx := context.Background()
	proxy := newProxyServer()

	// Optionally initialize MCP at startup; errors here are logged but non-fatal
	// because initMCP is also called lazily on first request.
	go func() {
		if err := proxy.initMCP(ctx); err != nil {
			log.Printf("[proxy] initial MCP initialization failed: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/mcp/initialize", proxy.handleInitialize)
	mux.HandleFunc("/mcp/tools", proxy.handleToolsList)
	mux.HandleFunc("/mcp/call", proxy.handleCall)
	mux.HandleFunc("/mcp/events", proxy.handleSSE)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	addr := os.Getenv("MCP_PROXY_ADDR")
	if addr == "" {
		addr = ":8081"
	}

	log.Printf("[proxy] HTTP server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("[proxy] HTTP server error: %v", err)
	}
}
