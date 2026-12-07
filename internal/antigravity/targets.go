package antigravity

import (
	"arg-luna/internal/config"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type TargetResult struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Changed bool   `json:"changed"`
	DryRun  bool   `json:"dryRun"`
	Error   string `json:"error,omitempty"`
}

func DefaultHubPath() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".gemini", "antigravity", "settings.json")
}

func DefaultIDEPath() string {
	var base string
	if runtime.GOOS == "windows" {
		base = os.Getenv("APPDATA")
	} else if runtime.GOOS == "darwin" {
		h, _ := os.UserHomeDir()
		base = filepath.Join(h, "Library", "Application Support")
	} else {
		base = os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			h, _ := os.UserHomeDir()
			base = filepath.Join(h, ".config")
		}
	}
	return filepath.Join(base, "Antigravity IDE", "User", "settings.json")
}

func modelEndpoint(cfg config.Config) string {
	host := cfg.Server.Host
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	return fmt.Sprintf("http://%s:%d", host, cfg.Server.Port)
}

func SyncIDE(cfg config.Config, path string, dry bool) TargetResult {
	if path == "" {
		path = DefaultIDEPath()
	}
	result := TargetResult{Name: "ide", Path: path, DryRun: dry}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		result.Error = "refusing symlink IDE settings"
		return result
	}
	var unlock func()
	var err error
	if !dry {
		unlock, err = acquireLock(path, 5*1000000000)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		defer unlock()
	}
	raw, err := os.ReadFile(path)
	var m map[string]any
	if os.IsNotExist(err) {
		m = map[string]any{}
		raw = nil
	} else if err != nil {
		result.Error = err.Error()
		return result
	} else if err := unmarshalSettings(raw, &m); err != nil {
		result.Error = "IDE settings are not valid JSON/JSONC; refusing rewrite"
		return result
	}
	if m == nil {
		m = map[string]any{}
	}
	before, _ := json.Marshal(m)
	m["jetski.cloudCodeUrl"] = modelEndpoint(cfg)
	m["codeiumDev.disableOneLS"] = true
	env, _ := m["codeiumDev.languageServerEnv"].(map[string]any)
	if env == nil {
		env = map[string]any{}
	}
	env["GEMINI_API_KEY"] = "arg-luna-local"
	env["GOOGLE_GEMINI_BASE_URL"] = modelEndpoint(cfg)
	m["codeiumDev.languageServerEnv"] = env
	after, _ := json.Marshal(m)
	result.Changed = string(before) != string(after)
	if dry || !result.Changed {
		return result
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		result.Error = err.Error()
		return result
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		result.Error = err.Error()
		return result
	}
	if err := writeAtomicVerified(path, append(data, '\n'), raw); err != nil {
		result.Error = err.Error()
	}
	return result
}
