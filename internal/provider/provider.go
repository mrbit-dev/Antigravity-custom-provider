package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
)

type Provider interface {
	ID() string
	Complete(context.Context, protocol.ChatRequest) (protocol.ChatResponse, error)
}

type Factory struct{}

func (Factory) Build(cfg config.ProviderConfig, timeoutSec int) (Provider, error) {
	if !cfg.Enabled {
		return nil, fmt.Errorf("provider %q is disabled", cfg.ID)
	}
	key := ""
	if cfg.APIKeyEnv != "" {
		key = os.Getenv(cfg.APIKeyEnv)
	}
	api := strings.ToLower(strings.TrimSpace(cfg.API))
	switch api {
	case "openai", "openai-compatible", "openai-responses":
		return NewHTTP(cfg.ID, cfg.BaseURL, key, api, timeoutSec), nil
	case "kiro":
		return NewKiro(cfg.ID, cfg.BaseURL, key, timeoutSec), nil
	case "anthropic", "anthropic-messages":
		return NewHTTP(cfg.ID, cfg.BaseURL, key, "anthropic", timeoutSec), nil
	default:
		return nil, fmt.Errorf("unsupported provider API %q", cfg.API)
	}
}
