package agents

import (
	"arg-luna/internal/config"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testConfig() config.Config {
	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{
		{
			ID:      "openrouter",
			Name:    "OpenRouter",
			API:     "openai-compatible",
			BaseURL: "https://openrouter.ai/api/v1",
			Enabled: true,
			Models: []config.ModelConfig{
				{ID: "openrouter/free", Enabled: true, SupportsTools: true},
			},
		},
	}
	cfg.Routing.DefaultModel = "openrouter/free"
	return cfg
}

func TestClaudeCodeApplyAndRemovePreservesUserSettings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	orig := `{
  "env": {
    "ANTHROPIC_BASE_URL": "https://api.anthropic.com",
    "ANTHROPIC_MODEL": "claude-sonnet-4-5",
    "CLAUDE_CODE_LOG_LEVEL": "info"
  },
  "theme": "dark",
  "mcpServers": {"demo": {}}
}`
	if err := os.WriteFile(path, []byte(orig), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()

	// Dry-run does not modify disk.
	dry, err := Sync(cfg, SyncOptions{Agent: AgentClaudeCode, Model: "openrouter/free", DryRun: true, ConfigPath: path})
	if err != nil || !dry.Changed {
		t.Fatalf("dry-run failed: %+v err=%v", dry, err)
	}
	afterDry, _ := os.ReadFile(path)
	if string(afterDry) != orig {
		t.Fatalf("dry-run mutated file")
	}

	// Apply merges Arg-Luna env and keeps unrelated keys.
	res, err := Sync(cfg, SyncOptions{Agent: AgentClaudeCode, Model: "openrouter/free", DryRun: false, ConfigPath: path})
	if err != nil || !res.Changed || res.Backup == "" {
		t.Fatalf("apply failed: %+v err=%v", res, err)
	}
	raw, _ := os.ReadFile(path)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	envMap := doc["env"].(map[string]any)
	if envMap["ANTHROPIC_BASE_URL"] != "http://127.0.0.1:24180" || envMap["ANTHROPIC_MODEL"] != "openrouter/free" || envMap["CLAUDE_CODE_LOG_LEVEL"] != "info" {
		t.Fatalf("unexpected env after apply: %+v", envMap)
	}
	if doc["theme"] != "dark" {
		t.Fatalf("lost unrelated top-level key: %+v", doc)
	}

	// Remove restores original ANTHROPIC_BASE_URL and ANTHROPIC_MODEL cleanly.
	rem, err := Sync(cfg, SyncOptions{Agent: AgentClaudeCode, DryRun: false, Remove: true, ConfigPath: path})
	if err != nil || !rem.Changed {
		t.Fatalf("remove failed: %+v err=%v", rem, err)
	}
	raw2, _ := os.ReadFile(path)
	var doc2 map[string]any
	_ = json.Unmarshal(raw2, &doc2)
	env2 := doc2["env"].(map[string]any)
	if env2["ANTHROPIC_BASE_URL"] != "https://api.anthropic.com" || env2["ANTHROPIC_MODEL"] != "claude-sonnet-4-5" || env2["CLAUDE_CODE_LOG_LEVEL"] != "info" {
		t.Fatalf("unexpected env after remove: %+v", env2)
	}
	if _, still := env2["ARG_LUNA_MANAGED"]; still {
		t.Fatalf("expected ARG_LUNA_MANAGED removed: %+v", env2)
	}
}

func TestCodexApplyAndRemovePreservesTablesAndRestoresModel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	orig := "model = \"gpt-5.6-sol\"\nmodel_reasoning_effort = \"high\"\n\n[windows]\nsandbox = \"elevated\"\n"
	if err := os.WriteFile(path, []byte(orig), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()

	res, err := Sync(cfg, SyncOptions{Agent: AgentCodex, Model: "openrouter/free", DryRun: false, ConfigPath: path})
	if err != nil || !res.Changed {
		t.Fatalf("apply codex failed: %+v err=%v", res, err)
	}
	after, _ := os.ReadFile(path)
	text := string(after)
	topIdx := strings.Index(text, `model_provider = "arg-luna"`)
	winIdx := strings.Index(text, `[windows]`)
	provIdx := strings.Index(text, `[model_providers.arg-luna]`)
	if topIdx < 0 || winIdx < 0 || provIdx < 0 || topIdx > winIdx || provIdx < winIdx {
		t.Fatalf("invalid TOML ordering:\n%s", text)
	}
	if !strings.Contains(text, `sandbox = "elevated"`) || !strings.Contains(text, `model_reasoning_effort = "high"`) {
		t.Fatalf("lost existing codex settings:\n%s", text)
	}

	// Idempotent second apply should report Changed=false.
	res2, err := Sync(cfg, SyncOptions{Agent: AgentCodex, Model: "openrouter/free", DryRun: false, ConfigPath: path})
	if err != nil || res2.Changed {
		t.Fatalf("expected idempotent apply: %+v err=%v", res2, err)
	}

	// Remove should restore original model line cleanly.
	rem, err := Sync(cfg, SyncOptions{Agent: AgentCodex, DryRun: false, Remove: true, ConfigPath: path})
	if err != nil || !rem.Changed {
		t.Fatalf("remove codex failed: %+v err=%v", rem, err)
	}
	restored, _ := os.ReadFile(path)
	if string(restored) != orig {
		t.Fatalf("expected exact restore:\ngot:\n%s\nwant:\n%s", restored, orig)
	}
}

func TestOpenCodeApplyAndRemovePreservesJSONCProviders(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "opencode.jsonc")
	orig := `{
  // user comment
  "provider": {
    "existing": { "name": "Existing" },
  },
  "theme": "system",
}`
	if err := os.WriteFile(path, []byte(orig), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig()

	res, err := Sync(cfg, SyncOptions{Agent: AgentOpenCode, Model: "openrouter/free", DryRun: false, ConfigPath: path})
	if err != nil || !res.Changed {
		t.Fatalf("apply opencode failed: %+v err=%v", res, err)
	}
	raw, _ := os.ReadFile(path)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal after apply: %v\n%s", err, raw)
	}
	provs := doc["provider"].(map[string]any)
	if _, ok := provs["arg-luna"]; !ok {
		t.Fatalf("missing arg-luna provider: %+v", provs)
	}
	if _, ok := provs["existing"]; !ok {
		t.Fatalf("lost existing provider: %+v", provs)
	}

	rem, err := Sync(cfg, SyncOptions{Agent: AgentOpenCode, DryRun: false, Remove: true, ConfigPath: path})
	if err != nil || !rem.Changed {
		t.Fatalf("remove opencode failed: %+v err=%v", rem, err)
	}
	raw2, _ := os.ReadFile(path)
	var doc2 map[string]any
	_ = json.Unmarshal(raw2, &doc2)
	provs2 := doc2["provider"].(map[string]any)
	if _, still := provs2["arg-luna"]; still {
		t.Fatalf("expected arg-luna removed: %+v", provs2)
	}
	if _, ok := provs2["existing"]; !ok {
		t.Fatalf("lost existing provider after remove: %+v", provs2)
	}
}
