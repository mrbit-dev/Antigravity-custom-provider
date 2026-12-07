package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestManifestExcludesSelfReferentialFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "arg-luna-linux-amd64"), []byte("binary"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS.txt"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	manifest, err := BuildManifest(dir, "1.0.0", time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Artifacts) != 1 || manifest.Artifacts[0].Name != "arg-luna-linux-amd64" {
		t.Fatalf("manifest = %#v", manifest)
	}
	if err := WriteChecksums(filepath.Join(dir, "SHA256SUMS.txt"), manifest); err != nil {
		t.Fatal(err)
	}
	checksums, _ := os.ReadFile(filepath.Join(dir, "SHA256SUMS.txt"))
	if !strings.Contains(string(checksums), manifest.Artifacts[0].SHA256) || strings.Contains(string(checksums), "SHA256SUMS") {
		t.Fatalf("checksums = %s", checksums)
	}
}

func TestManifestSortsArtifacts(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"z.bin", "a.bin"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	manifest, err := BuildManifest(dir, "1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Artifacts[0].Name != "a.bin" || manifest.Artifacts[1].Name != "z.bin" {
		t.Fatalf("artifacts = %#v", manifest.Artifacts)
	}
}
