package task

import (
	"fmt"
	"sync"
	"time"
)

// ClientManager manages client contexts and resources
type ClientManager struct {
	clients map[string]*ClientContext
	mu      sync.RWMutex
}

// NewClientManager creates a new client manager
func NewClientManager() *ClientManager {
	return &ClientManager{
		clients: make(map[string]*ClientContext),
	}
}

// GetClientContext gets or creates a client context
func (cm *ClientManager) GetClientContext(clientID string) (*ClientContext, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if ctx, exists := cm.clients[clientID]; exists {
		return ctx, nil
	}

	// Create new client context
	ctx := &ClientContext{
		ID:                 clientID,
		MaxConcurrentTasks: 10, // Default value, should be configurable
		TaskQueue:          make(chan *Task, 100),
		ActiveTasks:        make(map[string]*Task),
		ResourceQuota:      NewResourceQuota(),
	}

	cm.clients[clientID] = ctx
	return ctx, nil
}

func (cm *ClientManager) checkDailyReset() {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	for _, ctx := range cm.clients {
		ctx.ResourceQuota.CheckAndResetDailyQuota()
	}
}

// RemoveClient removes a client context
func (cm *ClientManager) RemoveClient(clientID string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if ctx, exists := cm.clients[clientID]; exists {
		close(ctx.TaskQueue)
		delete(cm.clients, clientID)
	}
}

// NewResourceQuota creates a new resource quota instance
// TODO: Add configuration for max tasks
//
// TODO: Different levels of users can set different quotas
func NewResourceQuota() *ResourceQuota {
	now := time.Now()
	quota := &ResourceQuota{
		MaxTotalTasks:      100, // Default daily total limit
		MaxConcurrentTasks: 10,  // Default concurrent limit
		TotalUsedQuota:     0,
		TotalRunningTasks:  0,
		UserLevel:          UserLevelBasic,
		LastResetDate: time.Date(
			now.Year(),
			now.Month(),
			now.Day(),
			0,
			0,
			0,
			0,
			now.Location(),
		),
	}

	return quota
}

// Method to set user quota
func (rq *ResourceQuota) SetUserLevel(level UserLevel) {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	rq.UserLevel = level

	// Set different quotas based on user level
	switch level {
	case UserLevelBasic:
		rq.MaxTotalTasks = 100
		rq.MaxConcurrentTasks = 5
	case UserLevelPremium:
		rq.MaxTotalTasks = 500
		rq.MaxConcurrentTasks = 15
	case UserLevelBusiness:
		rq.MaxTotalTasks = 2000
		rq.MaxConcurrentTasks = 50
	}
}

func (rq *ResourceQuota) CheckAndResetDailyQuota() {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// If it's been a day since the last reset
	if rq.LastResetDate.Before(today) {
		rq.TotalUsedQuota = 0
		rq.LastResetDate = today
		fmt.Printf("Daily quota reset, client time: %s\n", today.Format("2006-01-02"))
	}
}

func (rq *ResourceQuota) TryIncrementQuota() error {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	// Atomically check and increment
	if rq.TotalUsedQuota >= rq.MaxTotalTasks {
		return fmt.Errorf("daily task quota exceeded")
	}
	if rq.TotalRunningTasks >= rq.MaxConcurrentTasks {
		return fmt.Errorf("concurrent task limit exceeded")
	}

	rq.TotalUsedQuota++
	rq.TotalRunningTasks++
	return nil
}

// CompleteTask marks a task as completed and decrements the running count
func (rq *ResourceQuota) CompleteTask(taskType TaskType) {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	rq.TotalRunningTasks--
}

// DecrementQuota decrements the used quota for a task type
func (rq *ResourceQuota) DecrementQuota(taskType TaskType) {
	rq.mu.Lock()
	defer rq.mu.Unlock()

	if rq.TotalUsedQuota > 0 {
		rq.TotalUsedQuota--
	}
}

// ResetQuota resets quotas for a task type
func (rq *ResourceQuota) ResetQuota(taskType TaskType) {
	rq.mu.Lock()
	defer rq.mu.Unlock()
	rq.TotalUsedQuota = 0
}
