package provider

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
)

type Provider interface {
	ID() string
	Complete(context.Context, protocol.ChatRequest) (protocol.ChatResponse, error)
}

// AuthHook binds a provider to the runtime multi-account credential pool.
type AuthHook struct {
	Resolve     func(ctx context.Context, providerID string) (accountID, token string, ok bool)
	OnRateLimit func(accountID string, retryAfter time.Duration)
	OnQuota     func(accountID string, remaining *int64, resetAt time.Time)
}

func (h *AuthHook) resolveKey(ctx context.Context, providerID, staticKey string) (string, string) {
	if h != nil && h.Resolve != nil {
		if accountID, tok, ok := h.Resolve(ctx, providerID); ok && tok != "" {
			return accountID, tok
		}
	}
	return "", staticKey
}

func (h *AuthHook) observeResponse(accountID string, resp *http.Response) {
	if h == nil || accountID == "" || resp == nil {
		return
	}
	if h.OnQuota != nil {
		if remRaw := strings.TrimSpace(resp.Header.Get("x-ratelimit-remaining-requests")); remRaw != "" {
			if rem, err := strconv.ParseInt(remRaw, 10, 64); err == nil {
				var resetAt time.Time
				if secRaw := strings.TrimSpace(resp.Header.Get("Retry-After")); secRaw != "" {
					if sec, err := strconv.Atoi(secRaw); err == nil && sec > 0 {
						resetAt = time.Now().Add(time.Duration(sec) * time.Second)
					}
				}
				h.OnQuota(accountID, &rem, resetAt)
			}
		}
	}
	if resp.StatusCode == http.StatusTooManyRequests && h.OnRateLimit != nil {
		var retryAfter time.Duration
		if secRaw := strings.TrimSpace(resp.Header.Get("Retry-After")); secRaw != "" {
			if sec, err := strconv.Atoi(secRaw); err == nil && sec > 0 {
				retryAfter = time.Duration(sec) * time.Second
			}
		}
		h.OnRateLimit(accountID, retryAfter)
	}
}

type Factory struct {
	Auth *AuthHook
}

func (f Factory) Build(cfg config.ProviderConfig, timeoutSec int) (Provider, error) {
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
		p := NewHTTP(cfg.ID, cfg.BaseURL, key, api, timeoutSec)
		p.auth = f.Auth
		return p, nil
	case "kiro":
		p := NewKiro(cfg.ID, cfg.BaseURL, key, timeoutSec)
		p.auth = f.Auth
		return p, nil
	case "anthropic", "anthropic-messages":
		p := NewHTTP(cfg.ID, cfg.BaseURL, key, "anthropic", timeoutSec)
		p.auth = f.Auth
		return p, nil
	default:
		return nil, fmt.Errorf("unsupported provider API %q", cfg.API)
	}
}
