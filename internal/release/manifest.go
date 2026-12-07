package release

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Artifact struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	Project   string     `json:"project"`
	Version   string     `json:"version"`
	CreatedAt string     `json:"createdAt"`
	Artifacts []Artifact `json:"artifacts"`
}

func BuildManifest(dir, version string, now time.Time) (Manifest, error) {
	if strings.TrimSpace(dir) == "" || strings.TrimSpace(version) == "" {
		return Manifest{}, fmt.Errorf("release directory and version are required")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Manifest{}, err
	}
	manifest := Manifest{Project: "arg-luna", Version: version, CreatedAt: now.UTC().Format(time.RFC3339Nano)}
	for _, entry := range entries {
		if entry.IsDir() || strings.EqualFold(entry.Name(), "SHA256SUMS.txt") || strings.EqualFold(entry.Name(), "manifest.json") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			return Manifest{}, err
		}
		hash, err := fileSHA256(path)
		if err != nil {
			return Manifest{}, err
		}
		manifest.Artifacts = append(manifest.Artifacts, Artifact{Name: entry.Name(), Size: info.Size(), SHA256: hash})
	}
	sort.Slice(manifest.Artifacts, func(i, j int) bool { return manifest.Artifacts[i].Name < manifest.Artifacts[j].Name })
	return manifest, nil
}

func WriteManifest(path string, manifest Manifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeAtomic(path, data)
}

func WriteChecksums(path string, manifest Manifest) error {
	var b strings.Builder
	for _, artifact := range manifest.Artifacts {
		fmt.Fprintf(&b, "%s  %s\n", artifact.SHA256, artifact.Name)
	}
	return writeAtomic(path, []byte(b.String()))
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".arg-luna-release-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
