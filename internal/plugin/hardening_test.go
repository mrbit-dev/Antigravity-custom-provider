package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallRejectsSymlinkRoot(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "plugin")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := Install(link, false); err == nil {
		t.Fatal("symlink root accepted")
	}
}

func TestLoadManifestRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "manifest-target")
	if err := os.WriteFile(target, []byte(`{"name":"arg-luna","version":"0.1.0","readOnly":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "plugin.json")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := LoadManifest(dir); err == nil {
		t.Fatal("symlink manifest accepted")
	}
}
