package pool

import (
	"fmt"
	"time"
	"xiaozhi-server-go/src/configs"
	"xiaozhi-server-go/src/core/mcp"
	"xiaozhi-server-go/src/core/providers"
	"xiaozhi-server-go/src/core/providers/vlllm"
	"xiaozhi-server-go/src/core/utils"
)

// PoolManager Resource pool manager
type PoolManager struct {
	asrPool   *ResourcePool
	llmPool   *ResourcePool
	ttsPool   *ResourcePool
	vlllmPool *ResourcePool
	mcpPool   *ResourcePool
	logger    *utils.Logger
}

// ProviderSet Provider set
type ProviderSet struct {
	ASR   providers.ASRProvider
	LLM   providers.LLMProvider
	TTS   providers.TTSProvider
	VLLLM *vlllm.Provider
	MCP   *mcp.Manager
}

// NewPoolManager Creates resource pool manager
func NewPoolManager(config *configs.Config, logger *utils.Logger) (*PoolManager, error) {
	pm := &PoolManager{
		logger: logger,
	}

	poolConfig := PoolConfig{
		MinSize:       config.PoolConfig.PoolMinSize,
		MaxSize:       config.PoolConfig.PoolMaxSize,
		RefillSize:    config.PoolConfig.PoolRefillSize,
		CheckInterval: 30 * time.Second,
	}

	// Check if configuration contains required modules
	selectedModule := config.SelectedModule

	// Initialize ASR pool
	if asrType, ok := selectedModule["ASR"]; ok && asrType != "" {
		asrFactory := NewASRFactory(asrType, config, logger)
		if asrFactory == nil {
			return nil, fmt.Errorf("Failed to create ASR factory: configuration not found %s", asrType)
		}
		asrPool, err := NewResourcePool("asrPool", asrFactory, poolConfig, logger)
		if err != nil {
			return nil, fmt.Errorf("Failed to initialize ASR resource pool: %v", err)
		}
		pm.asrPool = asrPool
		_, cnt := asrPool.GetStats()
		logger.Info("[Resource Pool] [ASR %s/%d] Initialized successfully", asrType, cnt)
	}

	// Initialize LLM pool
	if llmType, ok := selectedModule["LLM"]; ok && llmType != "" {
		llmFactory := NewLLMFactory(llmType, config, logger)
		if llmFactory == nil {
			return nil, fmt.Errorf("Failed to create LLM factory: configuration not found %s", llmType)
		}
		llmPool, err := NewResourcePool("llmPool", llmFactory, poolConfig, logger)
		if err != nil {
			return nil, fmt.Errorf("Failed to initialize LLM resource pool: %v", err)
		}
		pm.llmPool = llmPool
		_, cnt := llmPool.GetStats()
		logger.Info("[Resource Pool] [LLM %s/%d] Initialized successfully", llmType, cnt)
	}

	// Initialize TTS pool
	if ttsType, ok := selectedModule["TTS"]; ok && ttsType != "" {
		ttsFactory := NewTTSFactory(ttsType, config, logger)
		if ttsFactory == nil {
			return nil, fmt.Errorf("Failed to create TTS factory: configuration not found %s", ttsType)
		}
		ttsPool, err := NewResourcePool("ttsPool", ttsFactory, poolConfig, logger)
		if err != nil {
			return nil, fmt.Errorf("Failed to initialize TTS resource pool: %v", err)
		}
		pm.ttsPool = ttsPool
		_, cnt := ttsPool.GetStats()
		logger.Info("[Resource Pool] [TTS %s/%d] Initialized successfully", ttsType, cnt)
	}

	// Initialize VLLLM pool (optional)
	if vlllmType, ok := selectedModule["VLLLM"]; ok && vlllmType != "" {
		vlllmFactory := NewVLLLMFactory(vlllmType, config, logger)
		if vlllmFactory == nil {
			logger.Warn("Failed to create VLLLM factory: configuration not found %s", vlllmType)
		} else {
			vlllmPool, err := NewResourcePool("vllmPool", vlllmFactory, poolConfig, logger)
			if err != nil {
				logger.Warn("Failed to initialize VLLLM resource pool (will continue using regular LLM): %v", err)
			} else {
				pm.vlllmPool = vlllmPool
			}
		}
		if pm.vlllmPool != nil {
			_, cnt := pm.vlllmPool.GetStats()
			logger.Info("[Resource Pool] [VLLLM %s/%d] Initialized successfully", vlllmType, cnt)
		} else {
			logger.Warn("VLLLM resource pool not initialized, will use regular LLM")
		}
	}

	poolConfig = PoolConfig{
		MinSize:       config.McpPoolConfig.PoolMinSize,
		MaxSize:       config.McpPoolConfig.PoolMaxSize,
		RefillSize:    config.McpPoolConfig.PoolRefillSize,
		CheckInterval: time.Duration(config.McpPoolConfig.PoolCheckInterval) * time.Second,
	}

	// Initialize MCP pool (always initialize, as MCP is core functionality)
	logger.Info("Starting MCP resource pool initialization, please wait...")
	mcpFactory := NewMCPFactory(config, logger)
	if mcpFactory != nil {
		mcpPool, err := NewResourcePool("mcpPool", mcpFactory, poolConfig, logger)
		if err != nil {
			return nil, fmt.Errorf("Failed to initialize MCP resource pool: %v", err)
		}
		pm.mcpPool = mcpPool
		_, cnt := mcpPool.GetStats()
		logger.Info("[Resource Pool] [MCP %d] Initialized successfully", cnt)
	} else {
		logger.Warn("Failed to create MCP factory, MCP functionality will be unavailable")
	}

	return pm, nil
}

// GetProviderSet Gets a set of providers
func (pm *PoolManager) GetProviderSet() (*ProviderSet, error) {
	set := &ProviderSet{}

	if pm.asrPool != nil {
		asr, err := pm.asrPool.Get()
		if err != nil {
			return nil, fmt.Errorf("Failed to get ASR provider: %v", err)
		}
		if asr == nil {
			return nil, fmt.Errorf("ASR provider is nil")
		}
		asrProvider, ok := asr.(providers.ASRProvider)
		if !ok {
			return nil, fmt.Errorf("Failed to assert ASR provider type: got %T", asr)
		}
		set.ASR = asrProvider
	}

	if pm.llmPool != nil {
		llm, err := pm.llmPool.Get()
		if err != nil {
			return nil, fmt.Errorf("Failed to get LLM provider: %v", err)
		}
		if llm == nil {
			return nil, fmt.Errorf("LLM provider is nil")
		}
		llmProvider, ok := llm.(providers.LLMProvider)
		if !ok {
			return nil, fmt.Errorf("Failed to assert LLM provider type: got %T", llm)
		}
		set.LLM = llmProvider
	}

	if pm.ttsPool != nil {
		tts, err := pm.ttsPool.Get()
		if err != nil {
			return nil, fmt.Errorf("Failed to get TTS provider: %v", err)
		}
		if tts == nil {
			return nil, fmt.Errorf("TTS provider is nil")
		}
		ttsProvider, ok := tts.(providers.TTSProvider)
		if !ok {
			return nil, fmt.Errorf("Failed to assert TTS provider type: got %T", tts)
		}
		set.TTS = ttsProvider
	}

	if pm.vlllmPool != nil {
		vlllmProvider, err := pm.vlllmPool.Get()
		if err == nil && vlllmProvider != nil {
			// Direct conversion, as we know it was created from vlllm factory
			if vlllm, ok := vlllmProvider.(*vlllm.Provider); ok {
				set.VLLLM = vlllm
			}
		}
	}

	if pm.mcpPool != nil {
		mcpManager, err := pm.mcpPool.Get()
		if err == nil && mcpManager != nil {
			// Direct conversion, as we know it was created from mcp factory
			if mcp, ok := mcpManager.(*mcp.Manager); ok {
				set.MCP = mcp
				set.MCP.AutoReturnToPool = true
			}
		}
	}

	return set, nil
}

func (pm *PoolManager) GetMcpManager() (*mcp.Manager, error) {
	if pm.mcpPool != nil {
		mcpManager, err := pm.mcpPool.Get()
		if err != nil {
			return nil, fmt.Errorf("Failed to get MCP manager from pool: %v", err)
		}
		if mcpManager == nil {
			return nil, fmt.Errorf("MCP manager is nil")
		}
		if mcp, ok := mcpManager.(*mcp.Manager); ok {
			return mcp, nil
		}
		return nil, fmt.Errorf("Failed to assert MCP manager type: got %T", mcpManager)
	}
	return nil, fmt.Errorf("MCP pool is not initialized")
}

func (pm *PoolManager) ReturnMcpManager(m *mcp.Manager) error {
	if pm.mcpPool != nil && m != nil {
		// Reset resource state
		if err := pm.mcpPool.Reset(m); err != nil {
			pm.logger.Warn("Failed to reset MCP resource state: %v", err)
		}
		// Return to pool
		if err := pm.mcpPool.Put(m); err != nil {
			pm.logger.Error("Failed to return MCP provider: %v", err)
		}
	}
	return nil
}

// Close Closes all resource pools
func (pm *PoolManager) Close() {
	if pm.asrPool != nil {
		pm.asrPool.Close()
	}
	if pm.llmPool != nil {
		pm.llmPool.Close()
	}
	if pm.ttsPool != nil {
		pm.ttsPool.Close()
	}
	if pm.vlllmPool != nil {
		pm.vlllmPool.Close()
	}
	if pm.mcpPool != nil {
		pm.mcpPool.Close()
	}
}

// ReturnProviderSet Returns provider set to pool
func (pm *PoolManager) ReturnProviderSet(set *ProviderSet) error {
	if set == nil {
		return fmt.Errorf("Provider set is empty, cannot return")
	}

	var errs []error

	// Return ASR provider
	if set.ASR != nil && pm.asrPool != nil {
		// Reset resource state
		if err := pm.asrPool.Reset(set.ASR); err != nil {
			pm.logger.Warn("Failed to reset ASR resource state: %v", err)
		}
		// Return to pool
		if err := pm.asrPool.Put(set.ASR); err != nil {
			errs = append(errs, fmt.Errorf("Failed to return ASR provider: %v", err))
			pm.logger.Error("Failed to return ASR provider: %v", err)
		} else {
			pm.logger.Debug("ASR provider successfully returned to pool")
		}
	}

	// Return LLM provider
	if set.LLM != nil && pm.llmPool != nil {
		if err := pm.llmPool.Reset(set.LLM); err != nil {
			pm.logger.Warn("Failed to reset LLM resource state: %v", err)
		}
		if err := pm.llmPool.Put(set.LLM); err != nil {
			errs = append(errs, fmt.Errorf("Failed to return LLM provider: %v", err))
			pm.logger.Error("Failed to return LLM provider: %v", err)
		} else {
			pm.logger.Debug("LLM provider successfully returned to pool")
		}
	}

	// Return TTS provider
	if set.TTS != nil && pm.ttsPool != nil {
		if err := pm.ttsPool.Reset(set.TTS); err != nil {
			pm.logger.Warn("Failed to reset TTS resource state: %v", err)
		}
		if err := pm.ttsPool.Put(set.TTS); err != nil {
			errs = append(errs, fmt.Errorf("Failed to return TTS provider: %v", err))
			pm.logger.Error("Failed to return TTS provider: %v", err)
		} else {
			pm.logger.Debug("TTS provider successfully returned to pool")
		}
	}

	// Return VLLLM provider
	if set.VLLLM != nil && pm.vlllmPool != nil {
		if err := pm.vlllmPool.Reset(set.VLLLM); err != nil {
			pm.logger.Warn("Failed to reset VLLLM resource state: %v", err)
		}
		if err := pm.vlllmPool.Put(set.VLLLM); err != nil {
			errs = append(errs, fmt.Errorf("Failed to return VLLLM provider: %v", err))
			pm.logger.Error("Failed to return VLLLM provider: %v", err)
		} else {
			pm.logger.Debug("VLLLM provider successfully returned to pool")
		}
	}

	// Return MCP provider
	if set.MCP != nil && pm.mcpPool != nil && set.MCP.AutoReturnToPool {
		if err := pm.mcpPool.Reset(set.MCP); err != nil {
			pm.logger.Warn("Failed to reset MCP resource state: %v", err)
		}
		if err := pm.mcpPool.Put(set.MCP); err != nil {
			errs = append(errs, fmt.Errorf("Failed to return MCP provider: %v", err))
			pm.logger.Error("Failed to return MCP provider: %v", err)
		} else {
			pm.logger.Debug("MCP provider successfully returned to pool")
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("Multiple errors occurred during return process: %v", errs)
	}

	pm.logger.Debug("All providers successfully returned to pool")
	return nil
}

// GetStats Gets statistics for all pools
func (pm *PoolManager) GetStats() map[string]map[string]int {
	stats := make(map[string]map[string]int)

	if pm.asrPool != nil {
		available, total := pm.asrPool.GetStats()
		stats["asr"] = map[string]int{"available": available, "total": total}
	}

	if pm.llmPool != nil {
		available, total := pm.llmPool.GetStats()
		stats["llm"] = map[string]int{"available": available, "total": total}
	}

	if pm.ttsPool != nil {
		available, total := pm.ttsPool.GetStats()
		stats["tts"] = map[string]int{"available": available, "total": total}
	}

	if pm.vlllmPool != nil {
		available, total := pm.vlllmPool.GetStats()
		stats["vlllm"] = map[string]int{"available": available, "total": total}
	}

	if pm.mcpPool != nil {
		available, total := pm.mcpPool.GetStats()
		stats["mcp"] = map[string]int{"available": available, "total": total}
	}

	return stats
}

// GetDetailedStats Gets detailed statistics for all pools
func (pm *PoolManager) GetDetailedStats() map[string]map[string]int {
	stats := make(map[string]map[string]int)

	if pm.asrPool != nil {
		stats["asr"] = pm.asrPool.GetDetailedStats()
	}

	if pm.llmPool != nil {
		stats["llm"] = pm.llmPool.GetDetailedStats()
	}

	if pm.ttsPool != nil {
		stats["tts"] = pm.ttsPool.GetDetailedStats()
	}

	if pm.vlllmPool != nil {
		stats["vlllm"] = pm.vlllmPool.GetDetailedStats()
	}

	if pm.mcpPool != nil {
		stats["mcp"] = pm.mcpPool.GetDetailedStats()
	}

	return stats
}
