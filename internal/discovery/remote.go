package discovery

import (
	"arg-luna/internal/config"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultRemoteFetchTimeout = 8 * time.Second
	maxRemoteModelsBodyBytes  = 4 << 20
)

// FetchProviderModels queries a configured provider's /models endpoint (with
// bounded response, TLS >= 1.2, proxy env support, and redirect rejection) and
// returns discovered model IDs.
func FetchProviderModels(
	ctx context.Context,
	client *http.Client,
	cfg config.ProviderConfig,
	explicitKey string,
	authResolve func(context.Context, string) (string, string, bool),
) ([]string, error) {
	if err := config.ValidateBaseURL(cfg.BaseURL); err != nil {
		return nil, err
	}
	httpClient := remoteFetchClient(client)
	key := strings.TrimSpace(explicitKey)
	if key == "" && cfg.APIKeyEnv != "" {
		key = strings.TrimSpace(os.Getenv(cfg.APIKeyEnv))
	}
	if key == "" && authResolve != nil && cfg.ID != "" {
		if _, tok, ok := authResolve(ctx, cfg.ID); ok && strings.TrimSpace(tok) != "" {
			key = strings.TrimSpace(tok)
		}
	}

	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	candidates := []string{base + "/models"}
	if !strings.HasSuffix(base, "/v1") {
		candidates = append(candidates, base+"/v1/models")
	}

	var lastErr error
	for _, endpoint := range candidates {
		ids, err := fetchModelsEndpoint(ctx, httpClient, endpoint, cfg.API, key)
		if err == nil {
			return ids, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no models discovered")
	}
	return nil, lastErr
}

func remoteFetchClient(client *http.Client) *http.Client {
	var c http.Client
	if client != nil {
		c = *client
	} else {
		c = http.Client{
			Transport: &http.Transport{
				TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
				Proxy:                 http.ProxyFromEnvironment,
				MaxIdleConns:          8,
				IdleConnTimeout:       30 * time.Second,
				ResponseHeaderTimeout: defaultRemoteFetchTimeout,
			},
			Timeout: defaultRemoteFetchTimeout,
		}
	}
	if c.Timeout <= 0 {
		c.Timeout = defaultRemoteFetchTimeout
	}
	c.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return fmt.Errorf("upstream redirects are disabled")
	}
	return &c
}

func fetchModelsEndpoint(ctx context.Context, client *http.Client, endpoint, api, key string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if key != "" {
		if strings.EqualFold(strings.TrimSpace(api), "anthropic") || strings.EqualFold(strings.TrimSpace(api), "anthropic-messages") {
			req.Header.Set("x-api-key", key)
			req.Header.Set("anthropic-version", "2023-06-01")
		} else {
			req.Header.Set("Authorization", "Bearer "+key)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRemoteModelsBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxRemoteModelsBodyBytes {
		return nil, fmt.Errorf("models response exceeds limit")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("upstream HTTP %d", resp.StatusCode)
	}
	ids, err := parseModelListJSON(body)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func parseModelListJSON(body []byte) ([]string, error) {
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("invalid models JSON: %w", err)
	}
	var ids []string
	for _, item := range payload.Data {
		if id := strings.TrimSpace(item.ID); id != "" {
			ids = append(ids, id)
		}
	}
	for _, item := range payload.Models {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			id = strings.TrimPrefix(strings.TrimSpace(item.Name), "models/")
		}
		if id != "" {
			ids = append(ids, id)
		}
	}
	return dedupeStrings(ids), nil
}

// MergeProviderModels appends newly discovered model IDs to prov.Models while
// preserving existing model entries, aliases, and enabled flags.
func MergeProviderModels(prov config.ProviderConfig, discovered []string) (config.ProviderConfig, int) {
	out := prov
	before := len(out.Models)
	out.Models = mergeModels(prov.Models, discovered)
	return out, len(out.Models) - before
}
