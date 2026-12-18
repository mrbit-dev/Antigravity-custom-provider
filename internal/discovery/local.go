package discovery

import (
	"arg-luna/internal/config"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultProbeTimeout = 1500 * time.Millisecond
	maxProbeBodyBytes   = 2 << 20
)

// Target defines a local OpenAI-compatible runtime endpoint to probe.
type Target struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	API           string `json:"api"`
	BaseURL       string `json:"baseUrl"`
	OllamaTagsURL string `json:"ollamaTagsUrl,omitempty"`
}

// Runtime describes the probe outcome for a local runtime target.
type Runtime struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	API       string   `json:"api"`
	BaseURL   string   `json:"baseUrl"`
	Reachable bool     `json:"reachable"`
	LatencyMS int64    `json:"latencyMs,omitempty"`
	Models    []string `json:"models,omitempty"`
}

// DefaultTargets returns the standard loopback runtimes supported by Arg-Luna.
func DefaultTargets() []Target {
	return []Target{
		{
			ID:            "ollama",
			Name:          "Ollama",
			API:           "openai",
			BaseURL:       "http://127.0.0.1:11434/v1",
			OllamaTagsURL: "http://127.0.0.1:11434/api/tags",
		},
		{
			ID:      "lmstudio",
			Name:    "LM Studio",
			API:     "openai",
			BaseURL: "http://127.0.0.1:1234/v1",
		},
		{
			ID:      "vllm",
			Name:    "vLLM",
			API:     "openai",
			BaseURL: "http://127.0.0.1:8000/v1",
		},
		{
			ID:      "llamacpp",
			Name:    "llama.cpp",
			API:     "openai",
			BaseURL: "http://127.0.0.1:8080/v1",
		},
	}
}

// Probe checks each loopback target concurrently and extracts available model IDs.
// Non-loopback targets are rejected and never contacted.
func Probe(ctx context.Context, targets []Target, client *http.Client) []Runtime {
	httpClient := sanitizeClient(client)
	results := make([]Runtime, len(targets))
	var wg sync.WaitGroup
	for i, target := range targets {
		wg.Add(1)
		go func(idx int, t Target) {
			defer wg.Done()
			results[idx] = probeOne(ctx, t, httpClient)
		}(i, target)
	}
	wg.Wait()
	return results
}

func sanitizeClient(client *http.Client) *http.Client {
	var c http.Client
	if client != nil {
		c = *client
	}
	if c.Timeout <= 0 {
		c.Timeout = defaultProbeTimeout
	}
	c.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &c
}

func isLoopbackURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return false
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") || host == "::1" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func probeOne(ctx context.Context, t Target, client *http.Client) Runtime {
	rt := Runtime{
		ID:      t.ID,
		Name:    t.Name,
		API:     t.API,
		BaseURL: t.BaseURL,
	}
	if !isLoopbackURL(t.BaseURL) {
		return rt
	}
	start := time.Now()
	modelsURL := strings.TrimRight(t.BaseURL, "/") + "/models"
	models, ok := fetchOpenAIModels(ctx, client, modelsURL)
	if ok {
		rt.Reachable = true
		rt.Models = models
	}
	if t.OllamaTagsURL != "" && (!ok || len(models) == 0) && isLoopbackURL(t.OllamaTagsURL) {
		if tagModels, tagOK := fetchOllamaTags(ctx, client, t.OllamaTagsURL); tagOK {
			rt.Reachable = true
			if len(tagModels) > 0 {
				rt.Models = dedupeStrings(append(rt.Models, tagModels...))
			}
		}
	}
	if rt.Reachable {
		rt.LatencyMS = time.Since(start).Milliseconds()
	}
	return rt
}

func fetchOpenAIModels(ctx context.Context, client *http.Client, endpoint string) ([]string, bool) {
	body, ok := fetchLimited(ctx, client, endpoint)
	if !ok {
		return nil, false
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, false
	}
	var ids []string
	for _, item := range payload.Data {
		if id := strings.TrimSpace(item.ID); id != "" {
			ids = append(ids, id)
		}
	}
	return dedupeStrings(ids), true
}

func fetchOllamaTags(ctx context.Context, client *http.Client, endpoint string) ([]string, bool) {
	body, ok := fetchLimited(ctx, client, endpoint)
	if !ok {
		return nil, false
	}
	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, false
	}
	var ids []string
	for _, item := range payload.Models {
		if name := strings.TrimSpace(item.Name); name != "" {
			ids = append(ids, name)
		}
	}
	return dedupeStrings(ids), true
}

func fetchLimited(ctx context.Context, client *http.Client, endpoint string) ([]byte, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, false
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, false
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxProbeBodyBytes+1))
	if err != nil || int64(len(data)) > maxProbeBodyBytes {
		return nil, false
	}
	return data, true
}

func dedupeStrings(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(items))
	var out []string
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

// MergeDetected adds or updates reachable runtimes in cfg.Providers while preserving
// existing model aliases and settings. It returns the provider IDs that were updated or added.
func MergeDetected(cfg config.Config, runtimes []Runtime) (config.Config, []string) {
	out := cfg
	out.Providers = make([]config.ProviderConfig, len(cfg.Providers))
	copy(out.Providers, cfg.Providers)

	indexByID := make(map[string]int, len(out.Providers))
	for i, p := range out.Providers {
		indexByID[p.ID] = i
	}

	var updated []string
	for _, rt := range runtimes {
		if !rt.Reachable {
			continue
		}
		if idx, exists := indexByID[rt.ID]; exists {
			existing := out.Providers[idx]
			existing.Enabled = true
			if existing.API == "" {
				existing.API = rt.API
			}
			if existing.BaseURL == "" {
				existing.BaseURL = rt.BaseURL
			}
			if existing.Name == "" {
				existing.Name = rt.Name
			}
			existing.Models = mergeModels(existing.Models, rt.Models)
			out.Providers[idx] = existing
			updated = append(updated, rt.ID)
			continue
		}
		if len(rt.Models) == 0 {
			continue
		}
		prov := config.ProviderConfig{
			ID:      rt.ID,
			Name:    rt.Name,
			API:     rt.API,
			BaseURL: rt.BaseURL,
			Enabled: true,
			Models:  mergeModels(nil, rt.Models),
		}
		indexByID[rt.ID] = len(out.Providers)
		out.Providers = append(out.Providers, prov)
		updated = append(updated, rt.ID)
	}

	if out.Routing.DefaultModel == "" {
		for _, p := range out.Providers {
			if !p.Enabled {
				continue
			}
			for _, m := range p.Models {
				if !m.Enabled {
					continue
				}
				if m.Alias != "" {
					out.Routing.DefaultModel = m.Alias
				} else {
					out.Routing.DefaultModel = m.ID
				}
				return out, updated
			}
		}
	}
	return out, updated
}

func mergeModels(existing []config.ModelConfig, discovered []string) []config.ModelConfig {
	out := make([]config.ModelConfig, len(existing))
	copy(out, existing)
	seen := make(map[string]bool, len(out))
	for _, m := range out {
		seen[m.ID] = true
	}
	for _, id := range discovered {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, config.ModelConfig{ID: id, Enabled: true})
	}
	return out
}
