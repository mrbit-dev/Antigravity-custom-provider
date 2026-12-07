package plugin

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Manifest struct {
	Name     string            `json:"name"`
	Version  string            `json:"version"`
	ReadOnly bool              `json:"readOnly"`
	Files    map[string]string `json:"files,omitempty"`
}

type Result struct {
	Root   string   `json:"root"`
	Files  []string `json:"files"`
	DryRun bool     `json:"dryRun"`
}

type Status struct {
	Root     string   `json:"root"`
	Valid    bool     `json:"valid"`
	Manifest Manifest `json:"manifest"`
	Missing  []string `json:"missing,omitempty"`
	Changed  []string `json:"changed,omitempty"`
}

var files = map[string]string{
	"mcp_config.json": `{"name":"arg-luna-telemetry","command":"arg-luna","args":["mcp"],"readOnly":true}`,
	"README.md":       "# arg-luna companion\n\nRead-only companion metadata.\n",
}

func Install(root string, dry bool) (Result, error) {
	if strings.TrimSpace(root) == "" {
		return Result{}, fmt.Errorf("plugin root required")
	}
	root = filepath.Clean(root)
	if st, err := os.Lstat(root); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return Result{}, fmt.Errorf("refusing symlink plugin root")
	}
	r := Result{Root: root, DryRun: dry, Files: []string{"plugin.json"}}
	for name := range files {
		r.Files = append(r.Files, name)
	}
	sort.Strings(r.Files)
	if dry {
		return r, nil
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return r, err
	}
	if err := ValidateTree(root); err != nil {
		return r, err
	}
	previous := map[string][]byte{}
	for _, name := range append([]string{"plugin.json"}, assetNames()...) {
		path := filepath.Join(root, name)
		if old, err := os.ReadFile(path); err == nil {
			previous[name] = old
		}
	}
	rollback := func() {
		for _, name := range append([]string{"plugin.json"}, assetNames()...) {
			path := filepath.Join(root, name)
			if old, ok := previous[name]; ok {
				_ = writeAtomic(path, old)
			} else {
				_ = os.Remove(path)
			}
		}
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := validatePluginFilePath(root, path, name); err != nil {
			rollback()
			return r, err
		}
		if err := writeAtomic(path, []byte(content)); err != nil {
			rollback()
			return r, err
		}
	}
	hashes := map[string]string{}
	for _, name := range assetNames() {
		hash, err := fileHash(filepath.Join(root, name))
		if err != nil {
			rollback()
			return r, err
		}
		hashes[name] = hash
	}
	manifestData, err := json.MarshalIndent(Manifest{Name: "arg-luna", Version: "0.1.0", ReadOnly: true, Files: hashes}, "", "  ")
	if err != nil {
		rollback()
		return r, err
	}
	manifestData = append(manifestData, '\n')
	if err := writeAtomic(filepath.Join(root, "plugin.json"), manifestData); err != nil {
		rollback()
		return r, err
	}
	if _, err := LoadManifest(root); err != nil {
		rollback()
		return r, fmt.Errorf("verify plugin manifest: %w", err)
	}
	return r, nil
}

func assetNames() []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func validatePluginFilePath(root, path, name string) error {
	if filepath.Dir(path) != root || filepath.Base(path) != name {
		return fmt.Errorf("unsafe plugin path")
	}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink plugin file %q", name)
	}
	return nil
}

func StatusOf(root string) (Status, error) {
	status := Status{Root: filepath.Clean(root)}
	manifest, err := LoadManifest(root)
	if err != nil {
		return status, err
	}
	status.Manifest = manifest
	status.Valid = true
	for name, expected := range manifest.Files {
		hash, err := fileHash(filepath.Join(root, name))
		if os.IsNotExist(err) {
			status.Valid = false
			status.Missing = append(status.Missing, name)
			continue
		}
		if err != nil || hash != expected {
			status.Valid = false
			status.Changed = append(status.Changed, name)
		}
	}
	sort.Strings(status.Missing)
	sort.Strings(status.Changed)
	return status, nil
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".arg-luna-plugin-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(0600); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	return err
}

func LoadManifest(root string) (Manifest, error) {
	path := filepath.Join(root, "plugin.json")
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return Manifest{}, fmt.Errorf("refusing symlink plugin manifest")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return m, err
	}
	if m.Name != "arg-luna" || m.Version == "" || !m.ReadOnly {
		return m, fmt.Errorf("invalid plugin manifest")
	}
	return m, nil
}

func fileHash(path string) (string, error) {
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

func ValidateTree(root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != root && d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink in plugin tree: %s", path)
		}
		if strings.Contains(filepath.Base(path), "..") && path != root {
			return fmt.Errorf("unsafe plugin path")
		}
		return nil
	})
}
