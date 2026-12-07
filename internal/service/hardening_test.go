package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func generatedFixturePath(t *testing.T, root, binary string) string {
	t.Helper()
	d, err := Generate(binary)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(root, d.Path)
}

func TestInstallRejectsUnownedDescriptor(t *testing.T) {
	root := t.TempDir()
	path := generatedFixturePath(t, root, "/opt/arg-luna")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[Service]\nExecStart=/other serve\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root, "/opt/arg-luna", false); err == nil {
		t.Fatal("unowned descriptor overwritten")
	}
}

func TestInstallCreatesBackupAndStatus(t *testing.T) {
	root := t.TempDir()
	binary := "/old/arg-luna"
	path := generatedFixturePath(t, root, binary)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	d, err := Generate(binary)
	if err != nil {
		t.Fatal(err)
	}
	old := d.Content
	if err := os.WriteFile(path, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(root, "/new/arg-luna", false); err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile(path + ".arg-luna.bak")
	if err != nil || string(backup) != old {
		t.Fatalf("backup=%q err=%v", backup, err)
	}
	status, err := Inspect(path)
	if err != nil || !status.Present || !status.Owned {
		t.Fatalf("status=%#v err=%v", status, err)
	}
	body, _ := os.ReadFile(path)
	if !strings.Contains(string(body), "/new/arg-luna") {
		t.Fatalf("body=%s", body)
	}
}

func TestInspectMissing(t *testing.T) {
	status, err := Inspect(filepath.Join(t.TempDir(), "missing.service"))
	if err != nil || status.Present {
		t.Fatalf("status=%#v err=%v", status, err)
	}
}
