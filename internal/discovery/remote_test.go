package discovery

import (
	"arg-luna/internal/config"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchProviderModelsWithBearerAndV1Fallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer proxy-secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"gpt-4.1"},{"id":"claude-sonnet-4"},{"id":"gpt-4.1"}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	// BaseURL without /v1 should fall back cleanly to /v1/models.
	prov := config.ProviderConfig{
		ID:      "my-proxy",
		API:     "openai-compatible",
		BaseURL: srv.URL,
		Enabled: true,
		Models:  []config.ModelConfig{{ID: "gpt-4.1", Alias: "smart", Enabled: true}},
	}
	models, err := FetchProviderModels(context.Background(), nil, prov, "", func(_ context.Context, id string) (string, string, bool) {
		if id == "my-proxy" {
			return "acct-proxy", "proxy-secret", true
		}
		return "", "", false
	})
	if err != nil {
		t.Fatalf("fetch failed: %v", err)
	}
	if len(models) != 2 || models[0] != "gpt-4.1" || models[1] != "claude-sonnet-4" {
		t.Fatalf("unexpected models: %v", models)
	}

	merged, added := MergeProviderModels(prov, models)
	if added != 1 || len(merged.Models) != 2 || merged.Models[0].Alias != "smart" {
		t.Fatalf("unexpected merge result added=%d prov=%+v", added, merged)
	}
}
