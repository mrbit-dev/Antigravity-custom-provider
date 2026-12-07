package release

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
)

func TestManifestSignatureRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "manifest.json")
	if err := os.WriteFile(path, []byte(`{"version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := SignManifest(path, private); err != nil {
		t.Fatal(err)
	}
	if err := VerifyManifestSignature(path, path+".sig", public); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version":"tampered"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyManifestSignature(path, path+".sig", public); err == nil {
		t.Fatal("tampered manifest accepted")
	}
}
