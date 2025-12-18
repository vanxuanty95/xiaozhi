package openai

import (
	"xiaozhi-server-go/src/core/providers/vlllm"
	"xiaozhi-server-go/src/core/utils"
)

// OpenAIVLLMProvider OpenAI-type VLLLM provider
type OpenAIVLLMProvider struct {
	*vlllm.Provider
}

// NewProvider Creates OpenAI VLLLM provider instance
func NewProvider(config *vlllm.Config, logger *utils.Logger) (*vlllm.Provider, error) {
	// Directly use base VLLLM Provider, as it already reuses the LLM architecture
	// OpenAI-type VLLLM only needs to ensure using correct model name (e.g. glm-4v-flash)
	provider, err := vlllm.NewProvider(config, logger)
	if err != nil {
		return nil, err
	}

	logger.Debug("OpenAI VLLLM Provider created successfully %v", map[string]interface{}{
		"model_name": config.ModelName,
		"base_url":   config.BaseURL,
	})

	return provider, nil
}

// init Registers OpenAI VLLLM provider
func init() {
	vlllm.Register("openai", NewProvider)
}
