package agents

import (
	"arg-luna/internal/config"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	AgentClaudeCode = "claude-code"
	AgentCodex      = "codex"
	AgentOpenCode   = "opencode"
)

const (
	codexTopBegin      = "# BEGIN ARG-LUNA TOP"
	codexTopEnd        = "# END ARG-LUNA TOP"
	codexProviderBegin = "# BEGIN ARG-LUNA PROVIDER"
	codexProviderEnd   = "# END ARG-LUNA PROVIDER"
	codexOrigPrefix    = "# arg-luna-orig: "
)

type AgentStatus struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Protocol    string `json:"protocol"`
	Endpoint    string `json:"endpoint"`
	ConfigPath  string `json:"configPath"`
	Detected    bool   `json:"detected"`
	Integrated  bool   `json:"integrated"`
	ActiveModel string `json:"activeModel,omitempty"`
	Snippet     string `json:"snippet"`
	Notes       string `json:"notes,omitempty"`
}

type SyncOptions struct {
	Agent      string `json:"agent"`
	Model      string `json:"model,omitempty"`
	DryRun     bool   `json:"dryRun"`
	Remove     bool   `json:"remove"`
	ConfigPath string `json:"configPath,omitempty"`
}

type SyncResult struct {
	Agent       string `json:"agent"`
	ConfigPath  string `json:"configPath"`
	DryRun      bool   `json:"dryRun"`
	Remove      bool   `json:"remove"`
	Changed     bool   `json:"changed"`
	Backup      string `json:"backup,omitempty"`
	ActiveModel string `json:"activeModel,omitempty"`
	Snippet     string `json:"snippet,omitempty"`
	Error       string `json:"error,omitempty"`
}

func gatewayOrigin(cfg config.Config) string {
	host := cfg.Server.Host
	if host == "" {
		host = "127.0.0.1"
	}
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	port := cfg.Server.Port
	if port == 0 {
		port = 27128
	}
	return fmt.Sprintf("http://%s:%d", host, port)
}

func defaultModel(cfg config.Config, requested string) string {
	if m := strings.TrimSpace(requested); m != "" {
		return m
	}
	if m := strings.TrimSpace(cfg.Routing.DefaultModel); m != "" {
		return m
	}
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if m.Enabled && !m.Hidden {
				if m.Alias != "" {
					return m.Alias
				}
				return m.ID
			}
		}
	}
	return "gpt-4.1"
}

func userHome() string {
	if h := strings.TrimSpace(os.Getenv("USERPROFILE")); h != "" {
		return h
	}
	if h := strings.TrimSpace(os.Getenv("HOME")); h != "" {
		return h
	}
	h, _ := os.UserHomeDir()
	return h
}

func DefaultClaudeSettingsPath() string {
	return filepath.Join(userHome(), ".claude", "settings.json")
}

func DefaultCodexConfigPath() string {
	return filepath.Join(userHome(), ".codex", "config.toml")
}

func DefaultOpenCodeConfigPath() string {
	base := filepath.Join(userHome(), ".config", "opencode")
	jsonc := filepath.Join(base, "opencode.jsonc")
	if _, err := os.Stat(jsonc); err == nil {
		return jsonc
	}
	jsonPath := filepath.Join(base, "opencode.json")
	if _, err := os.Stat(jsonPath); err == nil {
		return jsonPath
	}
	return jsonPath
}

func isLoopbackGateway(urlStr, origin string) bool {
	u := strings.TrimRight(strings.TrimSpace(urlStr), "/")
	o := strings.TrimRight(origin, "/")
	if u == "" {
		return false
	}
	if u == o || u == o+"/v1" {
		return true
	}
	return strings.HasPrefix(u, "http://127.0.0.1:27128") || strings.HasPrefix(u, "http://localhost:27128")
}

func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp.%d", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return os.WriteFile(path, data, 0600)
	}
	return nil
}

func ensureBackup(path string, orig []byte) string {
	if len(orig) == 0 {
		return ""
	}
	bak := path + ".arg-luna.bak"
	if _, err := os.Stat(bak); os.IsNotExist(err) {
		if err := os.WriteFile(bak, orig, 0600); err == nil {
			return bak
		}
	}
	return bak
}

func checkNoSymlink(path string) error {
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink config path: %s", path)
	}
	return nil
}

// StatusAll inspects supported external coding agents read-only without modifying any file.
func StatusAll(cfg config.Config) []AgentStatus {
	return []AgentStatus{
		claudeCodeStatus(cfg, DefaultClaudeSettingsPath()),
		codexStatus(cfg, DefaultCodexConfigPath()),
		openCodeStatus(cfg, DefaultOpenCodeConfigPath()),
	}
}

// Sync previews, applies, or removes Arg-Luna integration for a supported external coding agent.
func Sync(cfg config.Config, opts SyncOptions) (SyncResult, error) {
	switch strings.ToLower(strings.TrimSpace(opts.Agent)) {
	case AgentClaudeCode:
		path := opts.ConfigPath
		if path == "" {
			path = DefaultClaudeSettingsPath()
		}
		return syncClaudeCode(cfg, path, opts.Model, opts.DryRun, opts.Remove)
	case AgentCodex:
		path := opts.ConfigPath
		if path == "" {
			path = DefaultCodexConfigPath()
		}
		return syncCodex(cfg, path, opts.Model, opts.DryRun, opts.Remove)
	case AgentOpenCode:
		path := opts.ConfigPath
		if path == "" {
			path = DefaultOpenCodeConfigPath()
		}
		return syncOpenCode(cfg, path, opts.Model, opts.DryRun, opts.Remove)
	default:
		return SyncResult{}, fmt.Errorf("unsupported agent %q (expected claude-code, codex, or opencode)", opts.Agent)
	}
}

// --- Claude Code (~/.claude/settings.json) ---

func claudeSnippet(origin, model string) string {
	doc := map[string]any{
		"env": map[string]any{
			"ANTHROPIC_BASE_URL":   origin,
			"ANTHROPIC_AUTH_TOKEN": "arg-luna-local",
			"ANTHROPIC_MODEL":      model,
		},
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return string(b)
}

func claudeCodeStatus(cfg config.Config, path string) AgentStatus {
	origin := gatewayOrigin(cfg)
	mod := defaultModel(cfg, "")
	st := AgentStatus{
		ID:         AgentClaudeCode,
		Name:       "Claude Code",
		Protocol:   "Anthropic /v1/messages",
		Endpoint:   origin,
		ConfigPath: path,
		Snippet:    claudeSnippet(origin, mod),
		Notes:      "Routes Claude Code via ~/.claude/settings.json env overrides while preserving hooks, MCP servers, and other env vars.",
	}
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		st.Detected = true
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	st.Detected = true
	var doc map[string]any
	if json.Unmarshal(raw, &doc) == nil {
		if envMap, ok := doc["env"].(map[string]any); ok {
			baseURL, _ := envMap["ANTHROPIC_BASE_URL"].(string)
			if isLoopbackGateway(baseURL, origin) {
				st.Integrated = true
				if m, _ := envMap["ANTHROPIC_MODEL"].(string); m != "" {
					st.ActiveModel = m
				}
			}
		}
	}
	return st
}

func syncClaudeCode(cfg config.Config, path, reqModel string, dry, remove bool) (SyncResult, error) {
	origin := gatewayOrigin(cfg)
	mod := defaultModel(cfg, reqModel)
	res := SyncResult{
		Agent:       AgentClaudeCode,
		ConfigPath:  path,
		DryRun:      dry,
		Remove:      remove,
		ActiveModel: mod,
		Snippet:     claudeSnippet(origin, mod),
	}
	if err := checkNoSymlink(path); err != nil {
		return res, err
	}
	raw, err := os.ReadFile(path)
	var doc map[string]any
	if os.IsNotExist(err) {
		if remove {
			return res, nil
		}
		doc = map[string]any{}
	} else if err != nil {
		return res, err
	} else {
		if err := json.Unmarshal(raw, &doc); err != nil {
			return res, fmt.Errorf("parse %s: %w", path, err)
		}
	}
	if doc == nil {
		doc = map[string]any{}
	}
	before, _ := json.Marshal(doc)
	envMap, _ := doc["env"].(map[string]any)

	if remove {
		if envMap != nil {
			if orig, ok := envMap["ARG_LUNA_ORIG_BASE_URL"].(string); ok && orig != "" {
				envMap["ANTHROPIC_BASE_URL"] = orig
			} else if cur, _ := envMap["ANTHROPIC_BASE_URL"].(string); isLoopbackGateway(cur, origin) {
				delete(envMap, "ANTHROPIC_BASE_URL")
			}
			if orig, ok := envMap["ARG_LUNA_ORIG_AUTH_TOKEN"].(string); ok && orig != "" {
				envMap["ANTHROPIC_AUTH_TOKEN"] = orig
			} else if cur, _ := envMap["ANTHROPIC_AUTH_TOKEN"].(string); cur == "arg-luna-local" {
				delete(envMap, "ANTHROPIC_AUTH_TOKEN")
			}
			if orig, ok := envMap["ARG_LUNA_ORIG_MODEL"].(string); ok && orig != "" {
				envMap["ANTHROPIC_MODEL"] = orig
			} else if _, managed := envMap["ARG_LUNA_MANAGED"]; managed {
				delete(envMap, "ANTHROPIC_MODEL")
			}
			delete(envMap, "ARG_LUNA_MANAGED")
			delete(envMap, "ARG_LUNA_ORIG_BASE_URL")
			delete(envMap, "ARG_LUNA_ORIG_AUTH_TOKEN")
			delete(envMap, "ARG_LUNA_ORIG_MODEL")
			if len(envMap) == 0 {
				delete(doc, "env")
			} else {
				doc["env"] = envMap
			}
		}
		res.ActiveModel = ""
	} else {
		if envMap == nil {
			envMap = map[string]any{}
		}
		if _, already := envMap["ARG_LUNA_MANAGED"]; !already {
			if cur, _ := envMap["ANTHROPIC_BASE_URL"].(string); cur != "" && !isLoopbackGateway(cur, origin) {
				envMap["ARG_LUNA_ORIG_BASE_URL"] = cur
			}
			if cur, _ := envMap["ANTHROPIC_AUTH_TOKEN"].(string); cur != "" && cur != "arg-luna-local" {
				envMap["ARG_LUNA_ORIG_AUTH_TOKEN"] = cur
			}
			if cur, _ := envMap["ANTHROPIC_MODEL"].(string); cur != "" {
				envMap["ARG_LUNA_ORIG_MODEL"] = cur
			}
		}
		envMap["ANTHROPIC_BASE_URL"] = origin
		envMap["ANTHROPIC_AUTH_TOKEN"] = "arg-luna-local"
		envMap["ANTHROPIC_MODEL"] = mod
		envMap["ARG_LUNA_MANAGED"] = "1"
		doc["env"] = envMap
	}

	after, _ := json.Marshal(doc)
	res.Changed = string(before) != string(after)
	if dry || !res.Changed {
		return res, nil
	}
	res.Backup = ensureBackup(path, raw)
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return res, err
	}
	if err := writeAtomic(path, append(encoded, '\n')); err != nil {
		return res, err
	}
	return res, nil
}

// --- OpenAI Codex CLI (~/.codex/config.toml) ---

func codexSnippet(origin, model string) string {
	return fmt.Sprintf("model_provider = \"arg-luna\"\nmodel = %q\n\n[model_providers.arg-luna]\nname = \"Arg-Luna Local Gateway\"\nbase_url = %q\nwire_api = \"responses\"\n", model, origin+"/v1")
}

func codexStatus(cfg config.Config, path string) AgentStatus {
	origin := gatewayOrigin(cfg)
	mod := defaultModel(cfg, "")
	st := AgentStatus{
		ID:         AgentCodex,
		Name:       "OpenAI Codex CLI",
		Protocol:   "OpenAI /v1/responses",
		Endpoint:   origin + "/v1",
		ConfigPath: path,
		Snippet:    codexSnippet(origin, mod),
		Notes:      "Adds [model_providers.arg-luna] and selects it in ~/.codex/config.toml while backing up original model settings for clean restore.",
	}
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		st.Detected = true
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	st.Detected = true
	text := string(raw)
	if strings.Contains(text, codexProviderBegin) || strings.Contains(text, "[model_providers.arg-luna]") {
		st.Integrated = true
		for _, line := range strings.Split(text, "\n") {
			trim := strings.TrimSpace(line)
			if strings.HasPrefix(trim, "model =") {
				val := strings.TrimSpace(strings.TrimPrefix(trim, "model ="))
				val = strings.Trim(val, `"'`)
				if val != "" {
					st.ActiveModel = val
					break
				}
			}
		}
	}
	return st
}

func stripMarkedBlock(lines []string, beginMarker, endMarker string) []string {
	out := make([]string, 0, len(lines))
	skipping := false
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == beginMarker {
			skipping = true
			continue
		}
		if skipping {
			if trim == endMarker {
				skipping = false
			}
			continue
		}
		out = append(out, line)
	}
	return out
}

func syncCodex(cfg config.Config, path, reqModel string, dry, remove bool) (SyncResult, error) {
	origin := gatewayOrigin(cfg)
	mod := defaultModel(cfg, reqModel)
	res := SyncResult{
		Agent:       AgentCodex,
		ConfigPath:  path,
		DryRun:      dry,
		Remove:      remove,
		ActiveModel: mod,
		Snippet:     codexSnippet(origin, mod),
	}
	if err := checkNoSymlink(path); err != nil {
		return res, err
	}
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if remove {
			return res, nil
		}
		raw = nil
	} else if err != nil {
		return res, err
	}

	origText := string(raw)
	norm := strings.ReplaceAll(origText, "\r\n", "\n")
	lines := []string{}
	if norm != "" {
		lines = strings.Split(strings.TrimRight(norm, "\n"), "\n")
	}

	// Remove any existing Arg-Luna blocks first for idempotency.
	lines = stripMarkedBlock(lines, codexTopBegin, codexTopEnd)
	lines = stripMarkedBlock(lines, codexProviderBegin, codexProviderEnd)

	// Restore any commented-out original top-level lines.
	restored := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, codexOrigPrefix) {
			restored = append(restored, strings.TrimPrefix(line, codexOrigPrefix))
		} else {
			restored = append(restored, line)
		}
	}
	lines = restored

	var nextText string
	if remove {
		cleaned := strings.TrimSpace(strings.Join(lines, "\n"))
		if cleaned != "" {
			nextText = cleaned + "\n"
		}
		res.ActiveModel = ""
	} else {
		// Comment out existing top-level model / model_provider keys before the first [table]
		// so TOML never has duplicate keys and Remove can restore them losslessly.
		inSection := false
		body := make([]string, 0, len(lines))
		for _, line := range lines {
			trim := strings.TrimSpace(line)
			if strings.HasPrefix(trim, "[") && !strings.HasPrefix(trim, "[[") || strings.HasPrefix(trim, "[[") {
				inSection = true
			}
			if !inSection && !strings.HasPrefix(trim, "#") {
				if eq := strings.IndexByte(trim, '='); eq > 0 {
					key := strings.TrimSpace(trim[:eq])
					if key == "model" || key == "model_provider" {
						body = append(body, codexOrigPrefix+line)
						continue
					}
				}
			}
			body = append(body, line)
		}
		topBlock := []string{
			codexTopBegin,
			`model_provider = "arg-luna"`,
			fmt.Sprintf("model = %q", mod),
			codexTopEnd,
		}
		provBlock := []string{
			codexProviderBegin,
			"[model_providers.arg-luna]",
			`name = "Arg-Luna Local Gateway"`,
			fmt.Sprintf("base_url = %q", origin+"/v1"),
			`wire_api = "responses"`,
			codexProviderEnd,
		}
		parts := []string{strings.Join(topBlock, "\n")}
		bodyJoined := strings.TrimSpace(strings.Join(body, "\n"))
		if bodyJoined != "" {
			parts = append(parts, bodyJoined)
		}
		parts = append(parts, strings.Join(provBlock, "\n"))
		nextText = strings.Join(parts, "\n\n") + "\n"
	}

	res.Changed = strings.ReplaceAll(origText, "\r\n", "\n") != nextText
	if dry || !res.Changed {
		return res, nil
	}
	res.Backup = ensureBackup(path, raw)
	if err := writeAtomic(path, []byte(nextText)); err != nil {
		return res, err
	}
	return res, nil
}

// --- OpenCode (~/.config/opencode/opencode.json or opencode.jsonc) ---

func openCodeProviderBlock(cfg config.Config, origin, model string) map[string]any {
	models := map[string]any{}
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
			models[id] = map[string]any{"name": "Luna " + id}
		}
	}
	if len(models) == 0 {
		models[model] = map[string]any{"name": "Luna " + model}
	}
	return map[string]any{
		"npm":  "@ai-sdk/openai-compatible",
		"name": "Arg-Luna Gateway",
		"options": map[string]any{
			"baseURL": origin + "/v1",
			"apiKey":  "arg-luna-local",
		},
		"models": models,
	}
}

func openCodeSnippet(cfg config.Config, origin, model string) string {
	doc := map[string]any{
		"provider": map[string]any{
			"arg-luna": openCodeProviderBlock(cfg, origin, model),
		},
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return string(b)
}

func stripJSONC(raw []byte) []byte {
	var out strings.Builder
	inStr := false
	escaped := false
	n := len(raw)
	for i := 0; i < n; i++ {
		c := raw[i]
		if inStr {
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			out.WriteByte(c)
			continue
		}
		if c == '/' && i+1 < n && raw[i+1] == '/' {
			for i < n && raw[i] != '\n' {
				i++
			}
			if i < n {
				out.WriteByte('\n')
			}
			continue
		}
		if c == '/' && i+1 < n && raw[i+1] == '*' {
			i += 2
			for i+1 < n && !(raw[i] == '*' && raw[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		out.WriteByte(c)
	}
	// Strip simple trailing commas before } or ].
	s := out.String()
	var clean strings.Builder
	inStr = false
	escaped = false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			clean.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			clean.WriteByte(c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(s) && (s[j] == ' ' || s[j] == '\t' || s[j] == '\r' || s[j] == '\n') {
				j++
			}
			if j < len(s) && (s[j] == '}' || s[j] == ']') {
				continue
			}
		}
		clean.WriteByte(c)
	}
	return []byte(clean.String())
}

func openCodeStatus(cfg config.Config, path string) AgentStatus {
	origin := gatewayOrigin(cfg)
	mod := defaultModel(cfg, "")
	st := AgentStatus{
		ID:         AgentOpenCode,
		Name:       "OpenCode",
		Protocol:   "OpenAI /v1/chat/completions",
		Endpoint:   origin + "/v1",
		ConfigPath: path,
		Snippet:    openCodeSnippet(cfg, origin, mod),
		Notes:      "Registers provider[\"arg-luna\"] in ~/.config/opencode/opencode.json(c) exposing all enabled Arg-Luna models.",
	}
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		st.Detected = true
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	st.Detected = true
	var doc map[string]any
	if json.Unmarshal(stripJSONC(raw), &doc) == nil {
		if provs, ok := doc["provider"].(map[string]any); ok {
			if _, has := provs["arg-luna"]; has {
				st.Integrated = true
				st.ActiveModel = mod
			}
		}
	}
	return st
}

func syncOpenCode(cfg config.Config, path, reqModel string, dry, remove bool) (SyncResult, error) {
	origin := gatewayOrigin(cfg)
	mod := defaultModel(cfg, reqModel)
	res := SyncResult{
		Agent:       AgentOpenCode,
		ConfigPath:  path,
		DryRun:      dry,
		Remove:      remove,
		ActiveModel: mod,
		Snippet:     openCodeSnippet(cfg, origin, mod),
	}
	if err := checkNoSymlink(path); err != nil {
		return res, err
	}
	raw, err := os.ReadFile(path)
	var doc map[string]any
	if os.IsNotExist(err) {
		if remove {
			return res, nil
		}
		doc = map[string]any{}
	} else if err != nil {
		return res, err
	} else {
		if err := json.Unmarshal(stripJSONC(raw), &doc); err != nil {
			return res, fmt.Errorf("parse %s: %w", path, err)
		}
	}
	if doc == nil {
		doc = map[string]any{}
	}
	before, _ := json.Marshal(doc)
	provs, _ := doc["provider"].(map[string]any)
	if remove {
		if provs != nil {
			delete(provs, "arg-luna")
			if len(provs) == 0 {
				delete(doc, "provider")
			} else {
				doc["provider"] = provs
			}
		}
		res.ActiveModel = ""
	} else {
		if provs == nil {
			provs = map[string]any{}
		}
		provs["arg-luna"] = openCodeProviderBlock(cfg, origin, mod)
		doc["provider"] = provs
	}

	after, _ := json.Marshal(doc)
	res.Changed = string(before) != string(after)
	if dry || !res.Changed {
		return res, nil
	}
	res.Backup = ensureBackup(path, raw)
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return res, err
	}
	if err := writeAtomic(path, append(encoded, '\n')); err != nil {
		return res, err
	}
	return res, nil
}
