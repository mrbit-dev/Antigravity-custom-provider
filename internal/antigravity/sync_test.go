package antigravity

import (
	"arg-luna/internal/config"
	"encoding/json"
	"os"
	"path/filepath"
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
