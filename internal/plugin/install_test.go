package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallDryRun(t *testing.T) {
	r, err := Install(filepath.Join(t.TempDir(), "plugin"), true)
	if err != nil {
		t.Fatal(err)
	}
	if !r.DryRun || len(r.Files) == 0 {
		t.Fatalf("%#v", r)
	}
}
func TestInstallAndManifest(t *testing.T) {
	root := filepath.Join(t.TempDir(), "plugin")
	if _, err := Install(root, false); err != nil {
		t.Fatal(err)
	}
	m, err := LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "arg-luna" || !m.ReadOnly {
		t.Fatalf("%#v", m)
	}
	if _, err := os.Stat(filepath.Join(root, "mcp_config.json")); err != nil {
		t.Fatal(err)
	}
}
