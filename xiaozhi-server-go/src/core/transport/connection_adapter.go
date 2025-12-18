package transport

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/core"
	"xiaozhi-server-go/src/core/pool"
	"xiaozhi-server-go/src/core/utils"
	"xiaozhi-server-go/src/task"
)

// ConnectionContextAdapter Connection context adapter, fully compatible with existing ConnectionContext logic
type ConnectionContextAdapter struct {
	handler     *core.ConnectionHandler
	providerSet *pool.ProviderSet
	poolManager *pool.PoolManager
	clientID    string
	logger      *utils.Logger
	conn        Connection
	ctx         context.Context
	cancel      context.CancelFunc
	closed      int32 // Atomic operation flag, 0=active, 1=closed
}

// NewConnectionContextAdapter Creates new connection context adapter
func NewConnectionContextAdapter(
	conn Connection,
	config *configs.Config,
	providerSet *pool.ProviderSet,
	poolManager *pool.PoolManager,
	taskMgr *task.TaskManager,
	logger *utils.Logger,
	req *http.Request,
) *ConnectionContextAdapter {
	clientID := conn.GetID()
	connCtx, connCancel := context.WithCancel(context.Background())

	// Create ConnectionHandler
	handler := core.NewConnectionHandler(config, providerSet, logger, req, connCtx)

	adapter := &ConnectionContextAdapter{
		handler:     handler,
		providerSet: providerSet,
		poolManager: poolManager,
		clientID:    clientID,
		logger:      logger,
		conn:        conn,
		ctx:         connCtx,
		cancel:      connCancel,
		closed:      0,
	}

	// Set TaskManager and callback
	handler.SetTaskCallback(adapter.CreateSafeCallback())

	return adapter
}

// Handle Implements Handle method of ConnectionHandler interface
func (a *ConnectionContextAdapter) Handle() {
	// Adapt original Handle method, pass in adapted connection
	a.handler.Handle(a.conn)
	a.logger.Info(fmt.Sprintf("Client %s connection handling completed", a.clientID))
}

// Close Implements Close method of ConnectionHandler interface, fully compatible with original logic
func (a *ConnectionContextAdapter) Close() {
	// Use atomic operation to mark as closed
	if !atomic.CompareAndSwapInt32(&a.closed, 0, 1) {
		a.logger.Info(fmt.Sprintf("Client %s connection already closed, skipping duplicate close", a.clientID))
		return // Already closed
	}

	// Cancel context, notify all related operations to stop
	a.cancel()

	// Close connection handler first
	if a.handler != nil {
		a.handler.Close()
	}

	// Close connection
	if a.conn != nil {
		a.conn.Close()
	}

	// Return resources to pool
	if a.providerSet != nil && a.poolManager != nil {
		if err := a.poolManager.ReturnProviderSet(a.providerSet); err != nil {
			a.logger.Error("Client %s failed to return resources: %v", a.clientID, err)
		} else {
			a.logger.Info("Client %s resources successfully returned to pool", a.clientID)
		}
	}
}

// GetSessionID Implements GetSessionID method of ConnectionHandler interface
func (a *ConnectionContextAdapter) GetSessionID() string {
	return a.clientID
}

// IsActive Checks if connection is still active
func (a *ConnectionContextAdapter) IsActive() bool {
	return atomic.LoadInt32(&a.closed) == 0
}

// GetContext Gets context (for canceling operations)
func (a *ConnectionContextAdapter) GetContext() context.Context {
	return a.ctx
}

// GetConnectionHandler Gets internal ConnectionHandler
func (a *ConnectionContextAdapter) GetConnectionHandler() *core.ConnectionHandler {
	return a.handler
}

// CreateSafeCallback Creates safe callback function, fully compatible with original logic
func (a *ConnectionContextAdapter) CreateSafeCallback() func(func(*core.ConnectionHandler)) func() {
	return func(callback func(*core.ConnectionHandler)) func() {
		return func() {
			// Check if connection is still active
			if !a.IsActive() {
				a.logger.Info(fmt.Sprintf("Client %s connection closed, skipping callback", a.clientID))
				return
			}

			// Check if context is cancelled
			select {
			case <-a.ctx.Done():
				a.logger.Info(fmt.Sprintf("Client %s context cancelled, skipping callback", a.clientID))
				return
			default:
			}

			// Execute callback
			if a.handler != nil {
				callback(a.handler)
			}
		}
	}
}

// DefaultConnectionHandlerFactory Default connection handler factory
type DefaultConnectionHandlerFactory struct {
	config      *configs.Config
	poolManager *pool.PoolManager
	taskMgr     *task.TaskManager
	logger      *utils.Logger
}

// NewDefaultConnectionHandlerFactory Creates default connection handler factory
func NewDefaultConnectionHandlerFactory(
	config *configs.Config,
	poolManager *pool.PoolManager,
	taskMgr *task.TaskManager,
	logger *utils.Logger,
) *DefaultConnectionHandlerFactory {
	return &DefaultConnectionHandlerFactory{
		config:      config,
		poolManager: poolManager,
		taskMgr:     taskMgr,
		logger:      logger,
	}
}

// CreateHandler Implements ConnectionHandlerFactory interface
func (f *DefaultConnectionHandlerFactory) CreateHandler(
	conn Connection,
	req *http.Request,
) ConnectionHandler {
	// Get provider set from resource pool
	providerSet, err := f.poolManager.GetProviderSet()
	if err != nil {
		f.logger.Error(fmt.Sprintf("Failed to get provider set: %v", err))
		return nil
	}
	//Check if conn has mcpManager attribute
	if holder, ok := conn.(MCPManagerHolder); ok {
		if mgr := holder.GetMCPManager(); mgr != nil {
			f.poolManager.ReturnMcpManager(providerSet.MCP)
			providerSet.MCP = mgr
			fmt.Println("Creating handler using existing MCPManager")
		} else {
			fmt.Println("Connection has no existing MCPManager")
		}
	} else {
		fmt.Println("Connection has no MCPManagerHolder interface")
	}

	// Create connection context adapter
	adapter := NewConnectionContextAdapter(
		conn,
		f.config,
		providerSet,
		f.poolManager,
		f.taskMgr,
		f.logger,
		req,
	)

	return adapter
}
