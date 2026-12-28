package plugin

import (
	"arg-luna/internal/buildinfo"
	"arg-luna/internal/studioassets"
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
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Description string            `json:"description,omitempty"`
	ReadOnly    bool              `json:"readOnly"`
	MCPConfig   string            `json:"mcpConfig,omitempty"`
	Files       map[string]string `json:"files,omitempty"`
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

const sidecarJSONContent = `{
  "command": "node",
  "args": ["main.mjs"],
  "restart_policy": "always",
  "display_name": "Luna Studio",
  "description": "Manage custom model providers, toggle models in Antigravity, tune routing and guardrails, and inspect live usage and activity.",
  "has_web_ui": true,
  "agent_permissions": {
    "allows_user_interactions": false
  },
  "ui_config": {
    "display_name": "Luna Studio",
    "views": [
      {
        "path": "/",
        "entrypoint": "SIDECAR_UI_ENTRYPOINT_AUX_PANE",
        "title": "Luna Studio"
      }
    ]
  }
}
`

const sidecarMainMJSContent = `import { readFileSync, statSync } from 'node:fs';
import { SidecarApp, Response } from 'sidecar_sdk';

const GATEWAY = (process.env.ARG_LUNA_URL || 'http://127.0.0.1:24180').replace(/\/+$/, '');

async function proxyGateway(path, opts = {}, timeoutMs = 20000) {
  const headers = { 'Content-Type': 'application/json', ...(opts.headers || {}) };
  if (process.env.ARG_LUNA_ADMIN_TOKEN) {
    headers['Authorization'] = ` + "`Bearer ${process.env.ARG_LUNA_ADMIN_TOKEN}`" + `;
  }
  try {
    const res = await fetch(` + "`${GATEWAY}${path}`" + `, {
      ...opts,
      headers,
      signal: AbortSignal.timeout(timeoutMs),
    });
    const text = await res.text();
    let data;
    try {
      data = JSON.parse(text);
    } catch {
      data = { raw: text };
    }
    return new Response(JSON.stringify(data), {
      status: res.status,
      contentType: 'application/json; charset=utf-8',
    });
  } catch (err) {
    return new Response(JSON.stringify({ offline: true, error: String(err?.message || err) }), {
      status: 503,
      contentType: 'application/json; charset=utf-8',
    });
  }
}

const HTML_PATH = new URL('./ui.html', import.meta.url);
let htmlCache = { mtimeMs: -1, html: null };

function loadHTML() {
  const mtimeMs = statSync(HTML_PATH).mtimeMs;
  if (htmlCache.html === null || mtimeMs !== htmlCache.mtimeMs) {
    htmlCache = { mtimeMs, html: readFileSync(HTML_PATH, 'utf8') };
  }
  return htmlCache.html;
}

const app = new SidecarApp();

app.page('/', () => new Response(loadHTML(), { contentType: 'text/html; charset=utf-8' }));

app.api('/api/overview', () => proxyGateway('/api/v1/overview'), 'GET');
app.api('/api/presets', () => proxyGateway('/api/v1/presets'), 'GET');
app.api('/api/stats', () => proxyGateway('/api/v1/stats'), 'GET');
app.api('/api/activity', () => proxyGateway('/api/v1/activity'), 'GET');
app.api('/api/config', () => proxyGateway('/api/v1/config'), 'GET');
app.api('/api/config', (data) => proxyGateway('/api/v1/config?sync=1', { method: 'PUT', body: JSON.stringify(data || {}) }), 'PUT');
app.api('/api/config/export', () => proxyGateway('/api/v1/config/export?format=json'), 'GET');
app.api('/api/config/export/base64', () => proxyGateway('/api/v1/config/export?format=base64'), 'GET');
app.api('/api/config/import', (data) => proxyGateway('/api/v1/config/import', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/usage/series', (data) => proxyGateway('/api/v1/usage/series', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/usage/export', (data) => proxyGateway('/api/v1/usage/export', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/metrics/reset', () => proxyGateway('/api/v1/metrics/reset', { method: 'POST', body: '{}' }), 'POST');
app.api('/api/breaker/reset', () => proxyGateway('/api/v1/breaker/reset', { method: 'POST', body: '{}' }), 'POST');
app.api('/api/detect-local', () => proxyGateway('/api/v1/detect-local'), 'GET');
app.api('/api/detect-local', (data) => proxyGateway('/api/v1/detect-local', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/providers/from-preset', (data) => proxyGateway('/api/v1/providers/from-preset', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/providers/fetch-models', (data) => proxyGateway('/api/v1/providers/fetch-models', { method: 'POST', body: JSON.stringify(data || {}) }, 45000), 'POST');
app.api('/api/providers', (data) => proxyGateway('/api/v1/providers', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/providers/delete', (data) => proxyGateway('/api/v1/providers/delete', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/models/toggle', (data) => proxyGateway('/api/v1/models/toggle', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/routing', (data) => proxyGateway('/api/v1/routing', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/probe', (data) => proxyGateway('/api/v1/probe', { method: 'POST', body: JSON.stringify(data || {}) }, 30000), 'POST');
app.api('/api/tool-test', (data) => proxyGateway('/api/v1/tool-test', { method: 'POST', body: JSON.stringify(data || {}) }, 30000), 'POST');
app.api('/api/accounts', () => proxyGateway('/api/v1/accounts'), 'GET');
app.api('/api/accounts', (data) => proxyGateway('/api/v1/accounts', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/delete', (data) => proxyGateway('/api/v1/accounts/delete', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/strategy', (data) => proxyGateway('/api/v1/accounts/strategy', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/reset', (data) => proxyGateway('/api/v1/accounts/reset', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/oauth/start', (data) => proxyGateway('/api/v1/accounts/oauth/start', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/chatgpt/login', (data) => proxyGateway('/api/v1/accounts/chatgpt/login', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/accounts/chatgpt/status', () => proxyGateway('/api/v1/accounts/chatgpt/status'), 'GET');
app.api('/api/antigravity/status', () => proxyGateway('/api/v1/antigravity/status'), 'GET');
app.api('/api/antigravity/sync', (data) => proxyGateway('/api/v1/antigravity/sync', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/agents/status', () => proxyGateway('/api/v1/agents/status'), 'GET');
app.api('/api/agents/sync', (data) => proxyGateway('/api/v1/agents/sync', { method: 'POST', body: JSON.stringify(data || {}) }), 'POST');
app.api('/api/reload', () => proxyGateway('/api/v1/reload', { method: 'POST', body: '{}' }), 'POST');
app.api('/api/plugin/status', () => proxyGateway('/api/v1/plugin/status'), 'GET');
app.api('/api/shutdown', () => proxyGateway('/api/v1/shutdown', { method: 'POST', body: '{}' }), 'POST');
app.api('/api/update/check', () => proxyGateway('/api/v1/update/check?force=true'), 'GET');

app.run();
`

// DefaultInstallPath returns Antigravity's official user plugin directory.
func DefaultInstallPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gemini", "config", "plugins", "arg-luna")
}

// DefaultAntigravityConfigPath returns Antigravity's plugin registration file (~/.gemini/config/config.json).
func DefaultAntigravityConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gemini", "config", "config.json")
}

func buildFiles() (map[string][]byte, error) {
	uiHTML, err := studioassets.BuildSidecarHTML()
	if err != nil {
		return nil, fmt.Errorf("build sidecar html: %w", err)
	}
	return map[string][]byte{
		"mcp_config.json":                   []byte("{\n  \"mcpServers\": {\n    \"arg-luna-telemetry\": {\n      \"command\": \"arg-luna\",\n      \"args\": [\"mcp\"]\n    }\n  }\n}\n"),
		"README.md":                         []byte("# arg-luna companion\n\nSelf-contained Luna Studio sidecar inside Antigravity plus read-only MCP telemetry (`arg-luna mcp`).\n"),
		"rules/arg-luna.md":                 []byte("# Arg-Luna Gateway Rules\n\n- Gateway defaults to loopback `http://127.0.0.1:24180` and Studio UI at `http://127.0.0.1:24180/studio`.\n- Read-only MCP tools: `arg_luna_status`, `arg_luna_stats`, `arg_luna_routes`.\n- Never patch `app.asar` or log API keys/OAuth tokens.\n"),
		"skills/arg-luna-gateway/SKILL.md":  []byte("---\nname: arg-luna-gateway\ndescription: Inspect local Arg-Luna gateway status, routes, and stats safely.\n---\n\n# Arg-Luna Gateway Skill\n\n1. Check gateway health at `GET http://127.0.0.1:24180/healthz` or MCP `arg_luna_status`.\n2. List configured routes via `arg_luna_routes`.\n3. Discover local runtimes with `arg-luna detect-local --add --sync`.\n"),
		"sidecars/luna_studio/sidecar.json": []byte(sidecarJSONContent),
		"sidecars/luna_studio/main.mjs":     []byte(sidecarMainMJSContent),
		"sidecars/luna_studio/ui.html":      uiHTML,
	}, nil
}

func Install(root string, dry bool) (Result, error) {
	if strings.TrimSpace(root) == "" {
		return Result{}, fmt.Errorf("plugin root required")
	}
	root = filepath.Clean(root)
	if st, err := os.Lstat(root); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return Result{}, fmt.Errorf("refusing symlink plugin root")
	}
	files, err := buildFiles()
	if err != nil {
		return Result{}, err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	r := Result{Root: root, DryRun: dry, Files: append([]string{"plugin.json"}, names...)}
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
	for _, name := range append([]string{"plugin.json"}, names...) {
		path := filepath.Join(root, filepath.FromSlash(name))
		if old, err := os.ReadFile(path); err == nil {
			previous[name] = old
		}
	}
	rollback := func() {
		for _, name := range append([]string{"plugin.json"}, names...) {
			path := filepath.Join(root, filepath.FromSlash(name))
			if old, ok := previous[name]; ok {
				_ = os.MkdirAll(filepath.Dir(path), 0700)
				_ = writeAtomic(path, old)
			} else {
				_ = os.Remove(path)
			}
		}
	}
	for _, name := range names {
		content := files[name]
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := validatePluginFilePath(root, path, name); err != nil {
			rollback()
			return r, err
		}
		if err := ensureNoSymlinkParents(root, filepath.Dir(path)); err != nil {
			rollback()
			return r, err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			rollback()
			return r, err
		}
		if err := writeAtomic(path, content); err != nil {
			rollback()
			return r, err
		}
	}
	hashes := map[string]string{}
	for _, name := range names {
		hash, err := fileHash(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			rollback()
			return r, err
		}
		hashes[name] = hash
	}
	ver := buildinfo.Version
	if ver == "" {
		ver = "0.1.0"
	}
	manifestData, err := json.MarshalIndent(Manifest{
		Name:        "arg-luna",
		Version:     ver,
		Description: "Self-contained Luna Studio sidecar inside Antigravity plus read-only MCP telemetry tools.",
		ReadOnly:    true,
		MCPConfig:   "./mcp_config.json",
		Files:       hashes,
	}, "", "  ")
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

// RegisterInAntigravityConfig merges or removes plugins["arg-luna"] inside
// Antigravity's ~/.gemini/config/config.json while leaving all other plugins
// and user settings intact.
func RegisterInAntigravityConfig(configPath string, enable bool, dry bool) (bool, error) {
	if configPath == "" {
		configPath = DefaultAntigravityConfigPath()
	}
	if st, err := os.Lstat(configPath); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("refusing symlink config.json")
	}
	raw, err := os.ReadFile(configPath)
	var doc map[string]any
	if os.IsNotExist(err) {
		if !enable {
			return false, nil
		}
		doc = map[string]any{}
	} else if err != nil {
		return false, err
	} else {
		if err := json.Unmarshal(raw, &doc); err != nil {
			return false, fmt.Errorf("parse Antigravity config.json: %w", err)
		}
	}
	if doc == nil {
		doc = map[string]any{}
	}
	before, _ := json.Marshal(doc)
	plugins, _ := doc["plugins"].(map[string]any)
	if enable {
		if plugins == nil {
			plugins = map[string]any{}
		}
		existing, _ := plugins["arg-luna"].(map[string]any)
		if existing == nil {
			existing = map[string]any{}
		}
		existing["enabled"] = true
		plugins["arg-luna"] = existing
		doc["plugins"] = plugins
	} else {
		if plugins != nil {
			delete(plugins, "arg-luna")
			if len(plugins) == 0 {
				delete(doc, "plugins")
			} else {
				doc["plugins"] = plugins
			}
		}
		if sidecars, ok := doc["sidecars"].(map[string]any); ok && sidecars != nil {
			delete(sidecars, "arg-luna/luna_studio")
			if len(sidecars) == 0 {
				delete(doc, "sidecars")
			} else {
				doc["sidecars"] = sidecars
			}
		}
	}
	after, _ := json.Marshal(doc)
	changed := string(before) != string(after)
	if dry || !changed {
		return changed, nil
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0700); err != nil {
		return false, err
	}
	backup := configPath + ".arg-luna.bak"
	if _, err := os.Stat(backup); os.IsNotExist(err) && len(raw) > 0 {
		_ = writeAtomic(backup, raw)
	}
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return false, err
	}
	if err := writeAtomic(configPath, append(encoded, '\n')); err != nil {
		return false, err
	}
	return true, nil
}

// Uninstall removes only manifest-owned files and plugin.json inside root.
func Uninstall(root string, dry bool) (Result, error) {
	if strings.TrimSpace(root) == "" {
		return Result{}, fmt.Errorf("plugin root required")
	}
	root = filepath.Clean(root)
	if st, err := os.Lstat(root); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return Result{}, fmt.Errorf("refusing symlink plugin root")
	}
	manifest, err := LoadManifest(root)
	if err != nil {
		return Result{Root: root, DryRun: dry}, err
	}
	r := Result{Root: root, DryRun: dry, Files: []string{"plugin.json"}}
	for name := range manifest.Files {
		r.Files = append(r.Files, name)
	}
	sort.Strings(r.Files)
	if dry {
		return r, nil
	}
	if err := ValidateTree(root); err != nil {
		return r, err
	}
	for _, name := range r.Files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := validatePluginFilePath(root, path, name); err != nil {
			return r, err
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return r, err
		}
	}
	for _, sub := range []string{
		"rules",
		filepath.Join("skills", "arg-luna-gateway"),
		"skills",
		filepath.Join("sidecars", "luna_studio"),
		"sidecars",
	} {
		_ = os.Remove(filepath.Join(root, sub))
	}
	_ = os.Remove(root)
	return r, nil
}

func validatePluginFilePath(root, path, name string) error {
	rel := filepath.Clean(filepath.FromSlash(name))
	if rel == "." || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || strings.Contains(name, "..") {
		return fmt.Errorf("unsafe plugin path")
	}
	if path != filepath.Join(root, rel) {
		return fmt.Errorf("unsafe plugin path")
	}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink plugin file %q", name)
	}
	return nil
}

func ensureNoSymlinkParents(root, dir string) error {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return err
	}
	if rel == "." {
		return nil
	}
	cur := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		if st, err := os.Lstat(cur); err == nil && st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink directory %q", cur)
		}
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
		path := filepath.Join(status.Root, filepath.FromSlash(name))
		if err := validatePluginFilePath(status.Root, path, name); err != nil {
			status.Valid = false
			status.Changed = append(status.Changed, name)
			continue
		}
		hash, err := fileHash(path)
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
