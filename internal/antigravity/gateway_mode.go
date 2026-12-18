package antigravity

import (
	"arg-luna/internal/config"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DefaultGatewayConfigPath returns Antigravity's shared config path
// (~/.gemini/config/config.json) which supports opt-in custom-model-only gateway mode.
func DefaultGatewayConfigPath() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".gemini", "config", "config.json")
}

func isLoopbackURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false
	}
	return isLoopbackHostname(u.Hostname())
}

func isLoopbackHostname(host string) bool {
	h := strings.TrimSpace(strings.Trim(host, "[]"))
	return strings.EqualFold(h, "localhost") || h == "::1" || h == "127.0.0.1"
}

// SyncGatewayConfig merges or removes the opt-in "gateway" block in
// ~/.gemini/config/config.json while preserving plugins, sidecars, and
// userSettings untouched. When cfg.Antigravity.GatewayMode is false or
// remove is true, only an Arg-Luna-owned loopback gateway block is removed.
func SyncGatewayConfig(cfg config.Config, path string, dry, remove bool) TargetResult {
	if path == "" {
		path = DefaultGatewayConfigPath()
	}
	wantApply := cfg.Antigravity.GatewayMode && !remove
	res := TargetResult{Name: "gateway", Path: path, DryRun: dry}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		res.Error = "refusing symlink gateway config"
		return res
	}
	if !wantApply {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return res
		}
	}
	if !dry {
		unlock, err := acquireLock(path, 5*time.Second)
		if err != nil {
			res.Error = err.Error()
			return res
		}
		defer unlock()
	}

	raw, err := os.ReadFile(path)
	var m map[string]any
	if os.IsNotExist(err) {
		if !wantApply {
			return res
		}
		m = map[string]any{}
		raw = nil
	} else if err != nil {
		res.Error = err.Error()
		return res
	} else if err := unmarshalSettings(raw, &m); err != nil {
		res.Error = "Antigravity config.json is not valid JSON/JSONC; refusing rewrite"
		return res
	}
	if m == nil {
		m = map[string]any{}
	}

	before, _ := json.Marshal(m)
	if wantApply {
		endpoint := modelEndpoint(cfg)
		m["gateway"] = map[string]any{
			"enabled":      true,
			"url":          endpoint,
			"wireProtocol": "genai",
			"apiKey":       "arg-luna-local",
		}
	} else if gw, ok := m["gateway"].(map[string]any); ok {
		u, _ := gw["url"].(string)
		k, _ := gw["apiKey"].(string)
		if u == "" || isLoopbackURL(u) || k == "arg-luna-local" {
			delete(m, "gateway")
		}
	}
	after, _ := json.Marshal(m)
	res.Changed = string(before) != string(after)
	if dry || !res.Changed {
		return res
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		res.Error = err.Error()
		return res
	}
	backup := path + ".arg-luna.bak"
	if _, err := os.Stat(backup); os.IsNotExist(err) && len(raw) > 0 {
		if err := writeFileSecure(backup, raw); err != nil {
			res.Error = err.Error()
			return res
		}
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if err := writeAtomicVerified(path, append(data, '\n'), raw); err != nil {
		res.Error = err.Error()
	}
	return res
}
