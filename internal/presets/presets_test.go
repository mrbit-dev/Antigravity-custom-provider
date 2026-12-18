package presets

import (
	"arg-luna/internal/config"
	"arg-luna/internal/provider"
	"testing"
)

func TestPresetsCatalogValidity(t *testing.T) {
	all := All()
	if len(all) < 15 {
		t.Fatalf("expected at least 15 presets, got %d", len(all))
	}
	seen := map[string]bool{}
	factory := provider.Factory{}
	for _, p := range all {
		if p.ID == "" || seen[p.ID] {
			t.Fatalf("duplicate or empty preset id: %q", p.ID)
		}
		seen[p.ID] = true
		if err := config.ValidateBaseURL(p.BaseURL); err != nil {
			t.Fatalf("preset %s invalid baseUrl %q: %v", p.ID, p.BaseURL, err)
		}
		prov := ToProviderConfig(p, nil, "", "")
		cfg := UpsertProvider(config.Default(), prov)
		if err := cfg.Normalize().Validate(); err != nil {
			t.Fatalf("preset %s produced invalid config: %v", p.ID, err)
		}
		if _, err := factory.Build(prov, 30); err != nil {
			t.Fatalf("preset %s factory.Build failed: %v", p.ID, err)
		}
	}
}

func TestFindCaseInsensitiveAndUpsert(t *testing.T) {
	p, ok := Find("  OpenRouter ")
	if !ok || p.ID != "openrouter" {
		t.Fatalf("unexpected find result: ok=%v p=%+v", ok, p)
	}
	if _, ok := Find("does-not-exist"); ok {
		t.Fatal("expected missing preset to return false")
	}

	cfg := config.Default()
	prov := ToProviderConfig(p, []string{"openai/gpt-4.1", "deepseek/deepseek-r1"}, "CUSTOM_OR_KEY", "")
	if prov.APIKeyEnv != "CUSTOM_OR_KEY" || len(prov.Models) != 2 {
		t.Fatalf("unexpected provider: %+v", prov)
	}
	cfg = UpsertProvider(cfg, prov)
	if cfg.Routing.DefaultModel != "openai/gpt-4.1" {
		t.Fatalf("expected defaultModel to be set, got %q", cfg.Routing.DefaultModel)
	}
	// Upserting again with same ID should replace rather than duplicate.
	prov2 := ToProviderConfig(p, []string{"anthropic/claude-sonnet-4"}, "", "")
	cfg = UpsertProvider(cfg, prov2)
	if len(cfg.Providers) != 1 || cfg.Providers[0].Models[0].ID != "anthropic/claude-sonnet-4" {
		t.Fatalf("expected upsert replacement, got %+v", cfg.Providers)
	}
}
