package antigravity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"arg-luna/internal/config"
)

const defaultOwnedPrefix = "gemini-api://127.0.0.1:24180/models/"

type SyncOptions struct {
	Path        string
	DryRun      bool
	Remove      bool
	Backup      bool
	LockTimeout time.Duration
}

type SyncResult struct {
	Path    string   `json:"path"`
	Changed bool     `json:"changed"`
	Backup  string   `json:"backup,omitempty"`
	Models  []string `json:"models"`
}

func DefaultSettingsPath() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".gemini", "antigravity-cli", "settings.json")
}

func ownedPrefix(cfg config.Config) string {
	host := cfg.Server.Host
	if host == "" {
		host = "127.0.0.1"
	}
	return fmt.Sprintf("gemini-api://%s:%d/models/", host, cfg.Server.Port)
}

func isOwnedModel(name string, cfg config.Config) bool {
	return strings.HasPrefix(name, ownedPrefix(cfg)) || strings.HasPrefix(name, defaultOwnedPrefix)
}

func BuildModels(cfg config.Config) []map[string]any {
	prefix := ownedPrefix(cfg)
	var out []map[string]any
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if !m.Enabled {
				continue
			}
			id := m.ID
			if m.Alias != "" {
				id = m.Alias
			}
			out = append(out, map[string]any{"modelName": prefix + id, "label": "Luna " + id})
		}
	}
	return out
}

func Sync(cfg config.Config, opts SyncOptions) (SyncResult, error) {
	path := opts.Path
	if path == "" {
		path = DefaultSettingsPath()
	}
	result := SyncResult{Path: path}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return result, fmt.Errorf("refusing symlink settings")
	}
	if !opts.DryRun {
		unlock, lockErr := acquireLock(path, opts.LockTimeout)
		if lockErr != nil {
			return result, lockErr
		}
		defer unlock()
	}
	raw, err := os.ReadFile(path)
	var root map[string]any
	if os.IsNotExist(err) {
		root = map[string]any{}
		raw = nil
	} else if err != nil {
		return result, err
	} else if err := unmarshalSettings(raw, &root); err != nil {
		return result, fmt.Errorf("parse Antigravity settings: %w", err)
	}
	if root == nil {
		root = map[string]any{}
	}
	cfgBlock, _ := root["customModelsConfig"].(map[string]any)
	if cfgBlock == nil {
		cfgBlock = map[string]any{}
	}
	old, _ := cfgBlock["customModels"].([]any)
	var kept []any
	for _, value := range old {
		model, ok := value.(map[string]any)
		if !ok {
			continue
		}
		name, _ := model["modelName"].(string)
		if !isOwnedModel(name, cfg) {
			kept = append(kept, value)
		}
	}
	if !opts.Remove {
		for _, model := range BuildModels(cfg) {
			kept = append(kept, model)
			if name, ok := model["modelName"].(string); ok {
				result.Models = append(result.Models, name)
			}
		}
	}
	if len(kept) == 0 {
		delete(cfgBlock, "customModels")
	} else {
		cfgBlock["customModels"] = kept
	}
	if len(cfgBlock) == 0 {
		delete(root, "customModelsConfig")
	} else {
		root["customModelsConfig"] = cfgBlock
	}
	newRaw, err := renderSettings(raw, root, kept)
	if err != nil {
		return result, err
	}
	result.Changed = !bytes.Equal(bytes.TrimSpace(raw), bytes.TrimSpace(newRaw))
	if hasJSONCComments(raw) && !result.Changed {
		return result, nil
	}
	if !result.Changed || opts.DryRun {
		return result, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return result, err
	}
	if opts.Backup {
		backup := path + ".arg-luna.bak"
		if _, err := os.Stat(backup); os.IsNotExist(err) && len(raw) > 0 {
			if err := writeFileSecure(backup, raw); err != nil {
				return result, err
			}
		}
		if _, err := os.Stat(backup); err == nil {
			result.Backup = backup
		}
	}
	if err := writeAtomicVerified(path, newRaw, raw); err != nil {
		return result, err
	}
	return result, nil
}

func unmarshalSettings(raw []byte, dst *map[string]any) error {
	clean, err := stripJSONC(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(clean, dst)
}

// stripJSONC accepts the comments and trailing commas emitted by common
// settings.jsonc files. Writes remain canonical JSON until a comment-preserving
// document writer is available; malformed or ambiguous input is rejected.
func stripJSONC(raw []byte) ([]byte, error) {
	var out strings.Builder
	inString, escaped, lineComment, blockComment := false, false, false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if lineComment {
			if c == '\n' {
				lineComment = false
				out.WriteByte(c)
			}
			continue
		}
		if blockComment {
			if c == '*' && i+1 < len(raw) && raw[i+1] == '/' {
				blockComment = false
				i++
			}
			continue
		}
		if inString {
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			out.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '/' {
			lineComment = true
			i++
			continue
		}
		if c == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			blockComment = true
			i++
			continue
		}
		out.WriteByte(c)
	}
	if inString || blockComment {
		return nil, fmt.Errorf("unterminated JSON string or comment")
	}
	data := []byte(out.String())
	for i := 0; i < len(data); i++ {
		if data[i] != ',' {
			continue
		}
		j := i + 1
		for j < len(data) && (data[j] == ' ' || data[j] == '\t' || data[j] == '\r' || data[j] == '\n') {
			j++
		}
		if j < len(data) && (data[j] == '}' || data[j] == ']') {
			data[i] = ' '
		}
	}
	return data, nil
}

func acquireLock(path string, timeout time.Duration) (func(), error) {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	lockPath := path + ".arg-luna.lock"
	deadline := time.Now().Add(timeout)
	for {
		f, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err == nil {
			_, _ = fmt.Fprintf(f, "pid=%d\n", os.Getpid())
			_ = f.Close()
			return func() { _ = os.Remove(lockPath) }, nil
		}
		if !os.IsExist(err) || time.Now().After(deadline) {
			return nil, fmt.Errorf("acquire settings lock: %w", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func writeFileSecure(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

func writeAtomicVerified(path string, data, previous []byte) error {
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink settings")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".arg-luna-settings-*.tmp")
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
	if err != nil {
		return err
	}
	var renameErr error
	for attempt := 0; attempt < 5; attempt++ {
		renameErr = os.Rename(name, path)
		if renameErr == nil {
			break
		}
		time.Sleep(time.Duration(attempt+1) * 25 * time.Millisecond)
	}
	if renameErr != nil {
		return renameErr
	}
	check, err := os.ReadFile(path)
	if err == nil {
		var root map[string]any
		err = unmarshalSettings(check, &root)
	}
	if err == nil {
		return nil
	}
	if len(previous) > 0 {
		_ = writeFileSecure(path, previous)
	}
	return fmt.Errorf("verify settings write: %w", err)
}

func Platform() string { return runtime.GOOS }
