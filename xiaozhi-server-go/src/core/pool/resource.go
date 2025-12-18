package pool

import (
	"context"
	"fmt"
	"sync"
	"time"
	"xiaozhi-server-go/src/core/utils"
)

/*
* Resource pool resource class, initializes the resource pool, creates minimum resource quantity,
* maintains the pool size, provides interfaces for acquiring and releasing resources.
* Supports resource creation and destruction, dynamic expansion and contraction of the resource pool.
* The resource pool maintenance goroutine periodically checks the current resource quantity,
* and creates new resources if the quantity falls below the set refill threshold.

 */

// ResourceFactory Resource factory interface
type ResourceFactory interface {
	Create() (interface{}, error)
	Destroy(resource interface{}) error
}

// ResourcePool Generic resource pool
type ResourcePool struct {
	poolName    string
	factory     ResourceFactory
	pool        chan interface{}
	minSize     int
	maxSize     int
	currentSize int
	mutex       sync.RWMutex
	logger      *utils.Logger
	ctx         context.Context
	cancel      context.CancelFunc
}

// PoolConfig Resource pool configuration
type PoolConfig struct {
	MinSize       int           // Minimum resource quantity
	MaxSize       int           // Maximum resource quantity
	RefillSize    int           // Refill threshold
	CheckInterval time.Duration // Check interval
}

// NewResourcePool Creates a resource pool
func NewResourcePool(
	poolName string,
	factory ResourceFactory,
	config PoolConfig,
	logger *utils.Logger,
) (*ResourcePool, error) {
	ctx, cancel := context.WithCancel(context.Background())

	pool := &ResourcePool{
		poolName: poolName,
		factory:  factory,
		pool:     make(chan interface{}, config.MaxSize),
		minSize:  config.MinSize,
		maxSize:  config.MaxSize,
		logger:   logger,
		ctx:      ctx,
		cancel:   cancel,
	}

	// Pre-create minimum quantity of resources
	if err := pool.initializePool(); err != nil {
		cancel()
		return nil, err
	}

	// Start resource pool maintenance goroutine
	go pool.maintain(config.RefillSize, config.CheckInterval)

	return pool, nil
}

// Get Acquires a resource
func (p *ResourcePool) Get() (interface{}, error) {
	select {
	case resource := <-p.pool:
		p.mutex.Lock()
		p.currentSize--
		p.mutex.Unlock()
		return resource, nil
	default:
		// When no resources available in pool, check if new resource can be created
		p.logger.Info("%s No available resources in pool, attempting to create new resource", p.poolName)
		p.mutex.Lock()
		if p.currentSize >= p.maxSize {
			p.mutex.Unlock()
			return nil, fmt.Errorf("%s Resource pool has reached maximum capacity %d, cannot create new resource", p.poolName, p.maxSize)
		}
		p.currentSize++
		p.mutex.Unlock()
		return p.factory.Create()
	}
}

// initializePool Initializes the resource pool
func (p *ResourcePool) initializePool() error {
	for i := 0; i < p.minSize; i++ {
		resource, err := p.factory.Create()
		if err != nil {
			return err
		}
		p.pool <- resource
		p.currentSize++
	}
	return nil
}

// maintain Maintains the resource pool
func (p *ResourcePool) maintain(refillSize int, checkInterval time.Duration) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			p.refillPool(refillSize)
		}
	}
}

// refillPool Refills the resource pool
func (p *ResourcePool) refillPool(refillSize int) {
	p.mutex.RLock()
	currentSize := p.currentSize
	p.mutex.RUnlock()

	if currentSize < refillSize {
		needCreate := refillSize - currentSize
		for i := 0; i < needCreate && currentSize < p.maxSize; i++ {
			p.logger.Info(
				"%s Current resource count in pool %d, creating new resource for refill (%d/%d)",
				p.poolName,
				currentSize,
				i+1,
				needCreate,
			)
			resource, err := p.factory.Create()
			if err != nil {
				p.logger.Error("%s Failed to create resource: %v", p.poolName, err)
				continue
			}

			select {
			case p.pool <- resource:
				p.mutex.Lock()
				p.currentSize++
				p.mutex.Unlock()
			default:
				// Pool is full, destroy the resource
				p.logger.Warn("%s Resource pool is full, destroying newly created resource", p.poolName)
				p.factory.Destroy(resource)
			}
		}
	}
}

// Close Closes the resource pool
func (p *ResourcePool) Close() {
	p.cancel()
	close(p.pool)

	// Destroy remaining resources
	for resource := range p.pool {
		p.logger.Info("[Close] %s Resource pool closed, destroying resource", p.poolName)
		p.factory.Destroy(resource)
	}
}

// Put Returns a resource to the pool
func (p *ResourcePool) Put(resource interface{}) error {
	if resource == nil {
		return fmt.Errorf("%s Cannot return nil resource to pool", p.poolName)
	}

	// Check if pool is closed
	select {
	case <-p.ctx.Done():
		p.logger.Warn("[Put] %s Resource pool closed, destroying returned resource", p.poolName)
		return p.factory.Destroy(resource)
	default:
	}

	// Set return timeout
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()

	select {
	case p.pool <- resource:
		p.mutex.Lock()
		p.currentSize++
		p.mutex.Unlock()
		return nil
	case <-timeout.C:
		// Destroy resource after timeout instead of blocking
		p.logger.Warn("[Put] %s Resource return timeout, destroying resource", p.poolName)
		return p.factory.Destroy(resource)
	default:
		// Pool is full, destroy excess resource
		p.logger.Info("[Put] %s Resource pool is full, destroying returned resource", p.poolName)
		return p.factory.Destroy(resource)
	}
}

// Reset Resets resource state (called before returning)
func (p *ResourcePool) Reset(resource interface{}) error {
	// Try to call the resource's Reset method
	if resetter, ok := resource.(interface{ Reset() error }); ok {
		return resetter.Reset()
	}
	return nil
}

// GetStats Gets pool status
func (p *ResourcePool) GetStats() (available, total int) {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return len(p.pool), p.currentSize
}

// GetDetailedStats Gets detailed pool status
func (p *ResourcePool) GetDetailedStats() map[string]int {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return map[string]int{
		"available": len(p.pool),
		"total":     p.currentSize,
		"max":       p.maxSize,
		"min":       p.minSize,
		"in_use":    p.currentSize - len(p.pool),
	}
}
