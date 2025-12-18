package websocket

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/configs/database"
	"xiaozhi-server-go/src/core/transport"
	"xiaozhi-server-go/src/core/utils"

	"github.com/gorilla/websocket"
)

type activeConnInfo struct {
	deviceID string
	handler  transport.ConnectionHandler
}

// WebSocketTransport WebSocket transport layer implementation
type WebSocketTransport struct {
	config            *configs.Config
	server            *http.Server
	logger            *utils.Logger
	connHandler       transport.ConnectionHandlerFactory
	activeConnections sync.Map
	upgrader          *websocket.Upgrader
}

// NewWebSocketTransport Creates new WebSocket transport layer
func NewWebSocketTransport(config *configs.Config, logger *utils.Logger) *WebSocketTransport {
	return &WebSocketTransport{
		config: config,
		logger: logger,
		upgrader: &websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow connections from all origins
			},
		},
	}
}

// Start Starts WebSocket transport layer
func (t *WebSocketTransport) Start(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%d", t.config.Transport.WebSocket.IP, t.config.Transport.WebSocket.Port)

	mux := http.NewServeMux()
	mux.HandleFunc("/", t.handleWebSocket)

	t.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	t.logger.Info("Starting WebSocket transport layer ws://%s", addr)

	// Listen for close signal
	go func() {
		<-ctx.Done()
		t.Stop()
	}()

	if err := t.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("WebSocket transport layer failed to start: %v", err)
	}

	return nil
}

// Stop Stops WebSocket transport layer
func (t *WebSocketTransport) Stop() error {
	if t.server != nil {
		t.logger.Info("WebSocket transport layer...")

		// Close all active connections
		t.activeConnections.Range(func(key, value interface{}) bool {
			if info, ok := value.(activeConnInfo); ok {
				info.handler.Close()
				if info.deviceID != "" {
					// Best-effort mark offline on shutdown
					if err := database.UpdateDeviceOnlineStatus(database.GetDB(), info.deviceID, false); err != nil {
						t.logger.Debug("Failed to mark device offline on shutdown (%s): %v", info.deviceID, err)
					}
				}
			}
			t.activeConnections.Delete(key)
			return true
		})

		return t.server.Close()
	}
	return nil
}

// SetConnectionHandler Sets connection handler factory
func (t *WebSocketTransport) SetConnectionHandler(handler transport.ConnectionHandlerFactory) {
	t.connHandler = handler
}

// GetActiveConnectionCount Gets active connection count
func (t *WebSocketTransport) GetActiveConnectionCount() (int, int) {
	count := 0
	t.activeConnections.Range(func(key, value interface{}) bool {
		count++
		return true
	})
	return count, count
}

func (t *WebSocketTransport) hasOtherConnectionForDevice(deviceID string, excludingClientID string) bool {
	if deviceID == "" {
		return false
	}
	found := false
	t.activeConnections.Range(func(key, value interface{}) bool {
		clientID, _ := key.(string)
		if clientID == excludingClientID {
			return true
		}
		info, ok := value.(activeConnInfo)
		if !ok {
			return true
		}
		if info.deviceID == deviceID {
			found = true
			return false
		}
		return true
	})
	return found
}

// GetType Gets transport type
func (t *WebSocketTransport) GetType() string {
	return "websocket"
}

// handleWebSocket Handles WebSocket connection
func (t *WebSocketTransport) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := t.upgrader.Upgrade(w, r, nil)
	if err != nil {
		t.logger.Error("WebSocket upgrade failed: %v", err)
		return
	}

	deviceID := r.Header.Get("Device-Id")
	clientID := r.Header.Get("Client-Id")
	if deviceID == "" {
		// Try to get from url
		deviceID = r.URL.Query().Get("device-id")
		r.Header.Set("Device-Id", deviceID)
		t.logger.Info("Trying to get Device-Id from URL: %v", r.URL)
	}
	if clientID == "" {
		// Try to get from url
		clientID = r.URL.Query().Get("client-id")
		r.Header.Set("Client-Id", clientID)
	}
	if clientID == "" {
		clientID = fmt.Sprintf("%p", conn)
	}
	t.logger.Info("[WebSocket] [Connection request %s/%s]", deviceID, clientID)
	wsConn := NewWebSocketConnection(clientID, conn)

	if t.connHandler == nil {
		t.logger.Error("Connection handler factory not set")
		conn.Close()
		return
	}

	handler := t.connHandler.CreateHandler(wsConn, r)
	if handler == nil {
		t.logger.Error("Failed to create connection handler")
		conn.Close()
		return
	}

	t.activeConnections.Store(clientID, activeConnInfo{deviceID: deviceID, handler: handler})
	t.logger.Info("[WebSocket] [Connection established %s] Resources allocated", clientID)

	if deviceID != "" {
		// Best-effort mark online when a device connects.
		if err := database.UpdateDeviceOnlineStatus(database.GetDB(), deviceID, true); err != nil {
			t.logger.Debug("Failed to mark device online (%s): %v", deviceID, err)
		}
	} else {
		t.logger.Debug("WebSocket connection missing deviceID; skipping online status update (clientID=%s)", clientID)
	}

	// Start connection handling and cleanup resources when finished
	go func() {
		defer func() {
			// Cleanup when connection ends
			t.activeConnections.Delete(clientID)
			handler.Close()

			if deviceID != "" {
				// Avoid flapping offline if the device reconnects (or is connected multiple times).
				time.Sleep(200 * time.Millisecond)
				if !t.hasOtherConnectionForDevice(deviceID, clientID) {
					if err := database.UpdateDeviceOnlineStatus(database.GetDB(), deviceID, false); err != nil {
						t.logger.Debug("Failed to mark device offline (%s): %v", deviceID, err)
					}
				}
			}
		}()

		handler.Handle()
	}()
}
