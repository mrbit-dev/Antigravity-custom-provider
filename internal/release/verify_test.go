package release

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestVerifyManifestDetectsTamperAndMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "arg-luna.bin")
	if err := os.WriteFile(path, []byte("stable"), 0600); err != nil {
		t.Fatal(err)
	}
	manifest, err := BuildManifest(dir, "1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyManifest(dir, manifest); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyManifest(dir, manifest); err == nil {
		t.Fatal("tampered artifact accepted")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := VerifyManifest(dir, manifest); err == nil {
		t.Fatal("missing artifact accepted")
	}
}

func TestVerifyManifestRejectsTraversal(t *testing.T) {
	if err := VerifyManifest(t.TempDir(), Manifest{Artifacts: []Artifact{{Name: "../outside", SHA256: "x"}}}); err == nil {
		t.Fatal("traversal accepted")
	}
}
