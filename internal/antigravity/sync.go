package antigravity

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"arg-luna/internal/config"
)

const (
	defaultOwnedPrefix       = "gemini-api://http://127.0.0.1:24180/models/"
	defaultLegacyOwnedPrefix = "gemini-api://127.0.0.1:24180/models/"
)

type SyncOptions struct {
	Path         string
	DryRun       bool
	Remove       bool
	Backup       bool
	LockTimeout  time.Duration
	ObjectFormat *bool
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
	host := strings.TrimSpace(cfg.Server.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	port := cfg.Server.Port
	if port == 0 {
		port = 24180
	}
	return fmt.Sprintf("gemini-api://http://%s:%d/models/", host, port)
}

func legacyOwnedPrefix(cfg config.Config) string {
	host := strings.TrimSpace(cfg.Server.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	port := cfg.Server.Port
	if port == 0 {
		port = 24180
	}
	return fmt.Sprintf("gemini-api://%s:%d/models/", host, port)
}

func isOwnedModel(name string, cfg config.Config) bool {
	return strings.HasPrefix(name, ownedPrefix(cfg)) ||
		strings.HasPrefix(name, legacyOwnedPrefix(cfg)) ||
		strings.HasPrefix(name, defaultOwnedPrefix) ||
		strings.HasPrefix(name, defaultLegacyOwnedPrefix)
}

// ParseAgyUsesObjectFormat returns true when version text represents agy CLI >= 1.5.30.
func ParseAgyUsesObjectFormat(versionOut string) (objectFormat bool, ok bool) {
	fields := strings.Fields(versionOut)
	for _, f := range fields {
		clean := strings.TrimPrefix(strings.TrimSpace(f), "v")
		if idx := strings.IndexAny(clean, "-+"); idx > 0 {
			clean = clean[:idx]
		}
		parts := strings.Split(clean, ".")
		if len(parts) < 3 {
			continue
		}
		maj, err1 := strconv.Atoi(parts[0])
		min, err2 := strconv.Atoi(parts[1])
		pat, err3 := strconv.Atoi(parts[2])
		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		if maj > 1 {
			return true, true
		}
		if maj < 1 {
			return false, true
		}
		if min > 5 {
			return true, true
		}
		if min < 5 {
			return false, true
		}
		return pat >= 30, true
	}
	return false, false
}

var probeAgyVersion = func() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "agy", "--version").Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func resolveObjectFormat(opts SyncOptions, existingRaw any) bool {
	if opts.ObjectFormat != nil {
		return *opts.ObjectFormat
	}
	if useObj, ok := ParseAgyUsesObjectFormat(probeAgyVersion()); ok {
		return useObj
	}
	if _, isMap := existingRaw.(map[string]any); isMap {
		return true
	}
	return false
}

func BuildModels(cfg config.Config) []map[string]any {
	prefix := ownedPrefix(cfg)
	var out []map[string]any
	seen := map[string]bool{}
	appendEntry := func(id, label string, supportsTools bool) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		entry := map[string]any{"modelName": prefix + id, "label": label}
		if supportsTools {
			entry["supportsTools"] = true
		}
		out = append(out, entry)
	}
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if !m.Enabled || m.Hidden {
				continue
			}
			id := m.ID
			if m.Alias != "" {
				id = m.Alias
			}
			appendEntry(id, "Luna "+id, m.SupportsTools)
		}
	}
	if cfg.Antigravity.OrchestratorModel != "" {
		appendEntry("luna-orchestrator", "Luna Orchestrator ("+cfg.Antigravity.OrchestratorModel+")", true)
	}
	if cfg.Antigravity.ExecutorModel != "" {
		appendEntry("luna-executor", "Luna Executor ("+cfg.Antigravity.ExecutorModel+")", true)
	}
	if cfg.Antigravity.SwarmModel != "" {
		appendEntry("luna-swarm", "Luna Swarm ("+cfg.Antigravity.SwarmModel+")", true)
	}
	if len(cfg.Antigravity.SubagentModels) > 0 {
		roles := make([]string, 0, len(cfg.Antigravity.SubagentModels))
		for role := range cfg.Antigravity.SubagentModels {
			roles = append(roles, role)
		}
		sort.Strings(roles)
		for _, role := range roles {
			target := cfg.Antigravity.SubagentModels[role]
			cleanRole := strings.ToLower(strings.TrimSpace(role))
			if cleanRole == "" || target == "" {
				continue
			}
			appendEntry("luna-subagent-"+cleanRole, "Luna Subagent "+cleanRole+" ("+target+")", true)
		}
	}
	return out
}

func extractUnownedCustomModels(rawCustom any, cfg config.Config) []map[string]any {
	var unowned []map[string]any
	switch v := rawCustom.(type) {
	case []any:
		for _, item := range v {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			name, _ := m["modelName"].(string)
			if !isOwnedModel(name, cfg) {
				unowned = append(unowned, m)
			}
		}
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			m, ok := v[k].(map[string]any)
			if !ok {
				continue
			}
			name, _ := m["modelName"].(string)
			if isOwnedModel(name, cfg) {
				continue
			}
			cloned := make(map[string]any, len(m)+1)
			for ek, ev := range m {
				cloned[ek] = ev
			}
			if _, hasLabel := cloned["label"]; !hasLabel {
				cloned["label"] = k
			}
			unowned = append(unowned, cloned)
		}
	}
	return unowned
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

	rawCustom := cfgBlock["customModels"]
	useObject := resolveObjectFormat(opts, rawCustom)
	merged := extractUnownedCustomModels(rawCustom, cfg)
	if !opts.Remove {
		for _, model := range BuildModels(cfg) {
			merged = append(merged, model)
			if name, ok := model["modelName"].(string); ok {
				result.Models = append(result.Models, name)
			}
		}
	}

	var renderedCustom any
	if len(merged) == 0 {
		delete(cfgBlock, "customModels")
	} else if useObject {
		obj := make(map[string]any, len(merged))
		for _, m := range merged {
			label, _ := m["label"].(string)
			if label == "" {
				label, _ = m["modelName"].(string)
			}
			entry := make(map[string]any, len(m))
			for k, v := range m {
				if k == "label" {
					continue
				}
				entry[k] = v
			}
			obj[label] = entry
		}
		cfgBlock["customModels"] = obj
		renderedCustom = obj
	} else {
		arr := make([]any, len(merged))
		for i, m := range merged {
			arr[i] = m
		}
		cfgBlock["customModels"] = arr
		renderedCustom = arr
	}

	if len(cfgBlock) == 0 {
		delete(root, "customModelsConfig")
	} else {
		root["customModelsConfig"] = cfgBlock
	}
	newRaw, err := renderSettings(raw, root, renderedCustom)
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
	dir := filepath.Dir(path)
	if st, err := os.Lstat(dir); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("refusing symlink settings directory")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("prepare settings lock directory: %w", err)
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
