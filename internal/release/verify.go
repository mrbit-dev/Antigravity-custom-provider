package release

import (
	"fmt"
	"path/filepath"
	"strings"
)

func VerifyManifest(dir string, manifest Manifest) error {
	root := filepath.Clean(dir)
	for _, artifact := range manifest.Artifacts {
		name := filepath.Clean(artifact.Name)
		if name == "." || filepath.IsAbs(name) || filepath.Dir(name) != "." || strings.Contains(name, "..") {
			return fmt.Errorf("unsafe release artifact path %q", artifact.Name)
		}
		path := filepath.Join(root, name)
		hash, err := fileSHA256(path)
		if err != nil {
			return fmt.Errorf("verify %s: %w", artifact.Name, err)
		}
		if hash != artifact.SHA256 {
			return fmt.Errorf("checksum mismatch for %s", artifact.Name)
		}
	}
	return nil
}
