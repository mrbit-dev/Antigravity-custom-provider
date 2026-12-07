package antigravity

import (
	"arg-luna/internal/config"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncPreservesJSONCComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.jsonc")
	raw := []byte(`{
  // user note must survive
  "keep": true,
  "customModelsConfig": {
    "customModels": [], // model note
  },
}
`)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Enabled: true}}}}
	if _, err := Sync(cfg, SyncOptions{Path: path, Backup: true}); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "user note must survive") || !strings.Contains(string(out), "model note") || !strings.Contains(string(out), "demo") {
		t.Fatalf("JSONC content was not preserved: %s", out)
	}
}
