package antigravity

import (
	"arg-luna/internal/config"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncDryRunPreservesUnowned(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	orig := map[string]any{"customModelsConfig": map[string]any{"customModels": []any{map[string]any{"modelName": "other://model"}}}, "keep": true}
	b, _ := json.Marshal(orig)
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	c := config.Default()
	c.Providers = []config.ProviderConfig{{ID: "local", API: "openai", BaseURL: "http://127.0.0.1:11434/v1", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Enabled: true}}}}
	res, err := Sync(c, SyncOptions{Path: p, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Changed || len(res.Models) != 1 {
		t.Fatalf("result %#v", res)
	}
	after, _ := os.ReadFile(p)
	if string(after) != string(b) {
		t.Fatal("dry run changed file")
	}
}
func TestSyncApplyBackupAndRemove(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"other":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	c := config.Default()
	c.Providers = []config.ProviderConfig{{ID: "local", API: "openai", BaseURL: "http://127.0.0.1:11434/v1", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Enabled: true}}}}
	if _, err := Sync(c, SyncOptions{Path: p, Backup: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p + ".arg-luna.bak"); err != nil {
		t.Fatal(err)
	}
	if _, err := Sync(c, SyncOptions{Path: p, Remove: true}); err != nil {
		t.Fatal(err)
	}
}

func TestBuildModelsIncludesAntigravitySlots(t *testing.T) {
	c := config.Default()
	c.Providers = []config.ProviderConfig{{ID: "local", API: "openai", BaseURL: "http://127.0.0.1:11434/v1", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Enabled: true, SupportsTools: true}, {ID: "secret-hidden", Enabled: true, Hidden: true}}}}
	c.Antigravity = config.AntigravityConfig{
		OrchestratorModel: "demo",
		ExecutorModel:     "demo",
		SwarmModel:        "demo",
		SubagentModels:    map[string]string{"research": "demo"},
	}
	models := BuildModels(c)
	if len(models) != 5 {
		t.Fatalf("expected 5 models (1 visible model + 4 slots), got %d: %#v", len(models), models)
	}
	if models[0]["modelName"] != "gemini-api://http://127.0.0.1:24180/models/demo" {
		t.Fatalf("modelName = %v, want gemini-api://http://127.0.0.1:24180/models/demo", models[0]["modelName"])
	}
}

func TestSyncMigratesLegacyPrefixAndAdaptsToAgyVersion(t *testing.T) {
	origProbe := probeAgyVersion
	defer func() { probeAgyVersion = origProbe }()

	dir := t.TempDir()
	p := filepath.Join(dir, "settings.json")
	legacy := `{"customModelsConfig":{"customModels":[{"label":"Old","modelName":"gemini-api://127.0.0.1:24180/models/old"},{"label":"Keep","modelName":"other://model"}]}}`
	if err := os.WriteFile(p, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}

	c := config.Default()
	c.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "sona-hermes-model", Enabled: true}}}}

	// 1. agy < 1.5.30 uses array and migrates old prefix.
	probeAgyVersion = func() string { return "1.5.27" }
	if _, err := Sync(c, SyncOptions{Path: p, Backup: true}); err != nil {
		t.Fatal(err)
	}
	rawArr, _ := os.ReadFile(p)
	if strings.Contains(string(rawArr), "gemini-api://127.0.0.1:24180/models/old") {
		t.Fatalf("legacy model not removed: %s", rawArr)
	}
	if !strings.Contains(string(rawArr), "gemini-api://http://127.0.0.1:24180/models/sona-hermes-model") || !strings.Contains(string(rawArr), "other://model") {
		t.Fatalf("unexpected array sync result: %s", rawArr)
	}

	// 2. agy >= 1.5.30 converts customModels to label-keyed map while keeping unowned entries.
	probeAgyVersion = func() string { return "1.5.32" }
	if _, err := Sync(c, SyncOptions{Path: p}); err != nil {
		t.Fatal(err)
	}
	rawObj, _ := os.ReadFile(p)
	var doc map[string]any
	if err := json.Unmarshal(rawObj, &doc); err != nil {
		t.Fatal(err)
	}
	customMap, ok := doc["customModelsConfig"].(map[string]any)["customModels"].(map[string]any)
	if !ok {
		t.Fatalf("expected object-format customModels for >= 1.5.30: %s", rawObj)
	}
	if _, hasLuna := customMap["Luna sona-hermes-model"]; !hasLuna {
		t.Fatalf("missing Luna key in object map: %+v", customMap)
	}
	if _, hasOther := customMap["Keep"]; !hasOther {
		t.Fatalf("lost unowned entry Keep when converting to object map: %+v", customMap)
	}
}
