package ollama

import (
	"xiaozhi-server-go/src/core/providers/vlllm"
	"xiaozhi-server-go/src/core/utils"
)

// OllamaVLLMProvider Ollama-type VLLLM provider
type OllamaVLLMProvider struct {
	*vlllm.Provider
}

// NewProvider Creates Ollama VLLLM provider instance
func NewProvider(config *vlllm.Config, logger *utils.Logger) (*vlllm.Provider, error) {
	// Directly use base VLLLM Provider, as it already reuses the LLM architecture
	// Ollama-type VLLLM only needs to ensure using correct model name (e.g. qwen2-vl:7b)
	provider, err := vlllm.NewProvider(config, logger)
	if err != nil {
		return nil, err
	}

	logger.Debug("Ollama VLLLM Provider created successfully %v", map[string]interface{}{
		"model_name": config.ModelName,
		"base_url":   config.BaseURL,
	})

	return provider, nil
}

// init Registers Ollama VLLLM provider
func init() {
	vlllm.Register("ollama", NewProvider)
}
