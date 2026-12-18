package cloudcode

import (
	"arg-luna/internal/config"
	"encoding/json"
	"strings"
	"testing"
)

func TestInjectModelsPreservesNative(t *testing.T) {
	c := config.Default()
	c.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Alias: "fast", Enabled: true}}}}
	b, err := TransformJSON([]byte(`{"models":[{"name":"native/x"}]}`), c)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "native/x") || !strings.Contains(s, "arg-luna/fast") {
		t.Fatalf("%s", s)
	}
	if !strings.Contains(s, "arg-luna") {
		t.Fatalf("missing source metadata: %s", s)
	}
}

func TestInjectModelsIncludesAntigravityRoles(t *testing.T) {
	c := config.Default()
	c.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Alias: "fast", Enabled: true}}}}
	c.Antigravity = config.AntigravityConfig{
		OrchestratorModel: "fast",
		SwarmModel:        "demo",
		EnableRoleMapping: true,
	}
	b, err := TransformJSON([]byte(`{"models":[]}`), c)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `"orchestrator"`) || !strings.Contains(s, `"swarm"`) {
		t.Fatalf("expected role metadata in catalog: %s", s)
	}
}

func TestTransformJSONMapSchemaCatalogAndCheckpointerInheritance(t *testing.T) {
	cfg := config.Default()
	cfg.Antigravity.UnlockOrchestrator = true
	cfg.Antigravity.OrchestratorModel = "sona-hermes"
	cfg.Providers = []config.ProviderConfig{
		{
			ID: "proxy-router", Name: "Proxy", Enabled: true, API: "openai-compatible", BaseURL: "http://127.0.0.1:8317/v1",
			Models: []config.ModelConfig{
				{
					ID:            "sona-hermes-model",
					Alias:         "sona-hermes",
					Name:          "Sona Hermes",
					Enabled:       true,
					Reasoning:     true,
					Inputs:        []string{"text", "image"},
					ContextWindow: 500000,
					MaxTokens:     128000,
				},
				{
					ID:      "hidden-fallback",
					Enabled: true,
					Hidden:  true,
				},
			},
		},
		{
			ID: "p2", Name: "Second", Enabled: true, API: "openai-compatible", BaseURL: "https://two.example.com/v1",
			Models: []config.ModelConfig{
				{ID: "shared-id", Alias: "one-a", Enabled: true},
			},
		},
		{
			ID: "p3", Name: "Third", Enabled: true, API: "openai-compatible", BaseURL: "https://three.example.com/v1",
			Models: []config.ModelConfig{
				{ID: "shared-id", Alias: "one-b", Enabled: true},
			},
		},
	}

	nativeCP := `{"strategy":"CHECKPOINT_STRATEGY_SAME_MODEL","enabled":true,"max_token_limit":"512000","max_overhead_ratio":"0.15","checkpoint_model":"MODEL_PLACEHOLDER_M50","context_window":"1048576"}`
	input := map[string]any{
		"models": map[string]any{
			"arg-luna/stale-entry": map[string]any{"model": "MODEL_PLACEHOLDER_M335", "modelUrl": "gemini-api://old"},
			"gemini-2.5-pro": map[string]any{
				"model":            "MODEL_PLACEHOLDER_M334",
				"displayName":      "Gemini 2.5 Pro",
				"modelExperiments": map[string]any{"experiments": map[string]any{"CASCADE_USE_EXPERIMENT_CHECKPOINTER": map[string]any{"stringValue": nativeCP}}},
			},
		},
		"groupedModels": map[string]any{
			"gemini-2.5-pro": map[string]any{"displayName": "Gemini 2.5 Pro"},
		},
		"agentModelSorts": []any{
			map[string]any{"displayName": "Recommended", "groups": []any{map[string]any{"displayName": "Models", "modelIds": []any{"gemini-2.5-pro", "arg-luna/old"}}}},
		},
	}
	rawIn, _ := json.Marshal(input)
	rawOut, injected, native, err := TransformJSONWithStats(rawIn, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if injected != 3 || native != 1 {
		t.Fatalf("injected=%d native=%d, want 3 and 1", injected, native)
	}

	var doc map[string]any
	if err := json.Unmarshal(rawOut, &doc); err != nil {
		t.Fatal(err)
	}
	models := doc["models"].(map[string]any)
	if _, hasNative := models["gemini-2.5-pro"]; !hasNative {
		t.Fatal("native model missing")
	}
	if _, hasStale := models["arg-luna/stale-entry"]; hasStale {
		t.Fatal("stale entry was not cleaned")
	}
	if _, hasHidden := models["arg-luna/hidden-fallback"]; hasHidden {
		t.Fatal("hidden model leaked into catalog")
	}

	entry := models["arg-luna/sona-hermes"].(map[string]any)
	if entry["model"] == "MODEL_PLACEHOLDER_M334" {
		t.Fatalf("collided with native slot M334: %+v", entry)
	}
	if entry["modelUrl"] != "gemini-api://sona-hermes-model" {
		t.Fatalf("modelUrl = %v", entry["modelUrl"])
	}
	if entry["maxTokens"] != float64(628000) {
		t.Fatalf("maxTokens = %v, want 628000 (500k + 128k)", entry["maxTokens"])
	}
	if entry["supportsImages"] != true || entry["supportsVideo"] != false {
		t.Fatalf("media flags mismatch: %+v", entry)
	}

	cpRaw := entry["modelExperiments"].(map[string]any)["experiments"].(map[string]any)["CASCADE_USE_EXPERIMENT_CHECKPOINTER"].(map[string]any)["stringValue"].(string)
	var cp map[string]any
	if err := json.Unmarshal([]byte(cpRaw), &cp); err != nil {
		t.Fatal(err)
	}
	if cp["max_token_limit"] != "500000" || cp["max_overhead_ratio"] != "0.15" || cp["checkpoint_model"] != entry["model"] {
		t.Fatalf("unexpected checkpointer: %+v", cp)
	}
	if _, leaked := cp["context_window"]; leaked {
		t.Fatalf("leaked native context_window: %+v", cp)
	}

	// Duplicate ID must be provider-qualified
	dupEntry := models["arg-luna/one-b"].(map[string]any)
	if dupEntry["modelUrl"] != "gemini-api://p3/shared-id" {
		t.Fatalf("duplicate wire URL = %v, want gemini-api://p3/shared-id", dupEntry["modelUrl"])
	}

	// UnlockOrchestrator injects placeholder backed by configured orchestrator
	orch := models["gemini-pro-orchestrator"].(map[string]any)
	if orch["modelUrl"] != "gemini-api://sona-hermes-model" || orch["recommended"] != false {
		t.Fatalf("unexpected orchestrator placeholder: %+v", orch)
	}

	// Re-injection with UnlockOrchestrator=false removes placeholder cleanly.
	cfg.Antigravity.UnlockOrchestrator = false
	rawOut2, err := TransformJSON(rawOut, cfg)
	if err != nil {
		t.Fatal(err)
	}
	var doc2 map[string]any
	_ = json.Unmarshal(rawOut2, &doc2)
	models2 := doc2["models"].(map[string]any)
	if _, stillHasOrch := models2["gemini-pro-orchestrator"]; stillHasOrch {
		t.Fatal("gemini-pro-orchestrator survived when UnlockOrchestrator=false")
	}
}
