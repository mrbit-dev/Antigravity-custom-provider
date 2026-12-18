package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildWindowsStartupVBS(t *testing.T) {
	vbs := BuildWindowsStartupVBS(`C:\Users\Test User\arg-luna.exe`)
	if !strings.Contains(vbs, "WScript.Shell") || !strings.Contains(vbs, `arg-luna.exe"" serve", 0, False`) {
		t.Fatalf("unexpected vbs:\n%s", vbs)
	}
}

func TestInstallAndUninstallUserService(t *testing.T) {
	dir := t.TempDir()
	svcPath := filepath.Join(dir, "startup", "arg-luna.service")
	bin := filepath.Join(dir, "arg-luna")
	d, err := InstallUserService(bin, svcPath, false, false, "")
	if err != nil {
		t.Fatalf("InstallUserService: %v", err)
	}
	if d.Path != svcPath {
		t.Fatalf("path=%q want %q", d.Path, svcPath)
	}
	raw, err := os.ReadFile(svcPath)
	if err != nil || !ownedDescriptor(raw) {
		t.Fatalf("installed service not owned/readable: err=%v raw=%s", err, raw)
	}

	if _, err := UninstallUserService(svcPath, false); err != nil {
		t.Fatalf("UninstallUserService: %v", err)
	}
	if _, err := os.Stat(svcPath); !os.IsNotExist(err) {
		t.Fatalf("expected service file removed")
	}

	// Refuse overwriting unowned file.
	unowned := filepath.Join(dir, "startup", "other.service")
	_ = os.WriteFile(unowned, []byte("third-party"), 0600)
	if _, err := InstallUserService(bin, unowned, false, false, ""); err == nil {
		t.Fatal("expected error overwriting unowned file")
	}
}
