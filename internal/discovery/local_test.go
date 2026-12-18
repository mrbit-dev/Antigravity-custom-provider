package discovery

import (
	"arg-luna/internal/config"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDefaultTargetsIncludesFourLocalRuntimes(t *testing.T) {
	targets := DefaultTargets()
	if len(targets) != 4 {
		t.Fatalf("expected 4 targets, got %d", len(targets))
	}
	want := map[string]bool{"ollama": false, "lmstudio": false, "vllm": false, "llamacpp": false}
	for _, tg := range targets {
		want[tg.ID] = true
	}
	for id, seen := range want {
		if !seen {
			t.Fatalf("missing default target %q", id)
		}
	}
}

func TestProbeOpenAIAndOllamaTagsFallback(t *testing.T) {
	openaiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"qwen2.5-coder"},{"id":"qwen2.5-coder"},{"id":"llama3.2"}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer openaiSrv.Close()

	ollamaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			http.NotFound(w, r)
		case "/api/tags":
			_, _ = w.Write([]byte(`{"models":[{"name":"deepseek-r1:8b"},{"name":"llama3.2:latest"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ollamaSrv.Close()

	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(250 * time.Millisecond)
		_, _ = w.Write([]byte(`{"data":[{"id":"late"}]}`))
	}))
	defer slowSrv.Close()

	targets := []Target{
		{ID: "llamacpp", Name: "llama.cpp", API: "openai", BaseURL: openaiSrv.URL + "/v1"},
		{ID: "ollama", Name: "Ollama", API: "openai", BaseURL: ollamaSrv.URL + "/v1", OllamaTagsURL: ollamaSrv.URL + "/api/tags"},
		{ID: "vllm", Name: "vLLM", API: "openai", BaseURL: slowSrv.URL + "/v1"},
		{ID: "remote", Name: "Remote", API: "openai", BaseURL: "https://example.invalid/v1"},
	}

	client := &http.Client{Timeout: 80 * time.Millisecond}
	runtimes := Probe(context.Background(), targets, client)
	if len(runtimes) != 4 {
		t.Fatalf("expected 4 results, got %d", len(runtimes))
	}
	if !runtimes[0].Reachable || len(runtimes[0].Models) != 2 || runtimes[0].Models[0] != "qwen2.5-coder" {
		t.Fatalf("unexpected llamacpp runtime: %+v", runtimes[0])
	}
	if !runtimes[1].Reachable || len(runtimes[1].Models) != 2 || runtimes[1].Models[0] != "deepseek-r1:8b" {
		t.Fatalf("unexpected ollama fallback runtime: %+v", runtimes[1])
	}
	if runtimes[2].Reachable {
		t.Fatalf("expected timed out slow server not reachable: %+v", runtimes[2])
	}
	if runtimes[3].Reachable {
		t.Fatalf("expected non-loopback target rejected: %+v", runtimes[3])
	}
}

func TestMergeDetectedPreservesAliasesAndIdempotency(t *testing.T) {
	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{
		{
			ID:      "ollama",
			Name:    "Ollama",
			API:     "openai",
			BaseURL: "http://127.0.0.1:11434/v1",
			Enabled: false,
			Models: []config.ModelConfig{
				{ID: "llama3.2", Alias: "my-local-llama", Enabled: true},
			},
		},
	}

	runtimes := []Runtime{
		{ID: "ollama", Name: "Ollama", API: "openai", BaseURL: "http://127.0.0.1:11434/v1", Reachable: true, Models: []string{"llama3.2", "qwen2.5-coder"}},
		{ID: "llamacpp", Name: "llama.cpp", API: "openai", BaseURL: "http://127.0.0.1:8080/v1", Reachable: true, Models: []string{"codestral"}},
		{ID: "lmstudio", Name: "LM Studio", API: "openai", BaseURL: "http://127.0.0.1:1234/v1", Reachable: true, Models: nil},
		{ID: "vllm", Name: "vLLM", API: "openai", BaseURL: "http://127.0.0.1:8000/v1", Reachable: false},
	}

	merged, updated := MergeDetected(cfg, runtimes)
	if len(updated) != 2 {
		t.Fatalf("expected 2 updated providers (ollama, llamacpp), got %v", updated)
	}
	if len(merged.Providers) != 2 {
		t.Fatalf("expected 2 providers in config, got %d", len(merged.Providers))
	}
	if !merged.Providers[0].Enabled || merged.Providers[0].Models[0].Alias != "my-local-llama" || len(merged.Providers[0].Models) != 2 {
		t.Fatalf("expected existing ollama alias preserved and new model appended: %+v", merged.Providers[0])
	}
	if merged.Routing.DefaultModel != "my-local-llama" {
		t.Fatalf("expected default model my-local-llama, got %q", merged.Routing.DefaultModel)
	}

	// Merging again should remain idempotent in provider/model count.
	merged2, _ := MergeDetected(merged, runtimes)
	if len(merged2.Providers) != 2 || len(merged2.Providers[0].Models) != 2 || len(merged2.Providers[1].Models) != 1 {
		t.Fatalf("expected idempotent merge, got %+v", merged2.Providers)
	}
}
