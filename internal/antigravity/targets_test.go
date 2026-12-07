package antigravity

import (
	"arg-luna/internal/config"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncIDE(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"other":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	c := config.Default()
	r := SyncIDE(c, p, false)
	if r.Error != "" || !r.Changed {
		t.Fatalf("%#v", r)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "jetski.cloudCodeUrl") || !strings.Contains(string(b), "arg-luna-local") {
		t.Fatalf("%s", b)
	}
}
func TestSyncIDEDryRun(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"other":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	r := SyncIDE(config.Default(), p, true)
	if !r.Changed {
		t.Fatal("expected planned change")
	}
	b, _ := os.ReadFile(p)
	if strings.Contains(string(b), "cloudCodeUrl") {
		t.Fatal("dry run wrote")
	}
}
