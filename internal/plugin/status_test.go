package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStatusOfDetectsTamperAndMissing(t *testing.T) {
	root := filepath.Join(t.TempDir(), "plugin")
	if _, err := Install(root, false); err != nil {
		t.Fatal(err)
	}
	status, err := StatusOf(root)
	if err != nil || !status.Valid {
		t.Fatalf("status=%#v err=%v", status, err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	status, err = StatusOf(root)
	if err != nil || status.Valid || len(status.Changed) != 1 {
		t.Fatalf("tamper status=%#v err=%v", status, err)
	}
	if err := os.Remove(filepath.Join(root, "mcp_config.json")); err != nil {
		t.Fatal(err)
	}
	status, err = StatusOf(root)
	if err != nil || status.Valid || len(status.Missing) != 1 {
		t.Fatalf("missing status=%#v err=%v", status, err)
	}
}
