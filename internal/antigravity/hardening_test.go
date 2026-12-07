package antigravity

import (
	"arg-luna/internal/config"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSyncReadsJSONCAndUsesConfiguredEndpoint(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.jsonc")
	contents := `{
  // keep native settings
  "keep": true,
  "customModelsConfig": {"customModels": [],},
}`
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Server.Host = "127.0.0.1"
	cfg.Server.Port = 25123
	cfg.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Enabled: true}}}}
	result, err := Sync(cfg, SyncOptions{Path: path, Backup: true})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Changed || len(result.Models) != 1 {
		t.Fatalf("result = %#v", result)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), ":25123/models/demo") || !strings.Contains(string(data), `"keep": true`) {
		t.Fatalf("settings = %s", data)
	}
	if _, err := os.Stat(path + ".arg-luna.lock"); !os.IsNotExist(err) {
		t.Fatalf("lock remains: %v", err)
	}
}

func TestSyncLockTimeoutDoesNotWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"keep":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	lock := path + ".arg-luna.lock"
	if err := os.WriteFile(lock, []byte("held"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Enabled: true}}}}
	result, err := Sync(cfg, SyncOptions{Path: path, LockTimeout: 20 * time.Millisecond})
	if err == nil || result.Changed {
		t.Fatalf("result=%#v err=%v", result, err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != `{"keep":true}` {
		t.Fatalf("settings changed: %s", data)
	}
}

func TestSyncRejectsMalformedJSONC(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.jsonc")
	if err := os.WriteFile(path, []byte(`{"unterminated:"`), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := Sync(config.Default(), SyncOptions{Path: path, DryRun: true})
	if err == nil {
		t.Fatal("malformed JSONC unexpectedly accepted")
	}
}

func TestSyncIDERejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.json")
	link := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(target, []byte(`{"keep":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	result := SyncIDE(config.Default(), link, false)
	if result.Error == "" || !strings.Contains(result.Error, "symlink") {
		t.Fatalf("result = %#v", result)
	}
}
