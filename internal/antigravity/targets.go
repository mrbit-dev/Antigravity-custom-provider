package antigravity

import (
	"arg-luna/internal/config"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type TargetResult struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Changed bool   `json:"changed"`
	DryRun  bool   `json:"dryRun"`
	Error   string `json:"error,omitempty"`
}

type MultiSyncOptions struct {
	Target       string
	CLIPath      string
	HubPath      string
	AppPath      string
	IDEPath      string
	GatewayPath  string
	LauncherPath string
	DryRun       bool
	Remove       bool
	Backup       bool
	SkipWinEnv   bool
	GatewayAlive bool
}

type MultiSyncResult struct {
	Target   string        `json:"target"`
	DryRun   bool          `json:"dryRun"`
	CLI      *SyncResult   `json:"cli,omitempty"`
	Hub      *SyncResult   `json:"hub,omitempty"`
	App      *TargetResult `json:"app,omitempty"`
	IDE      *TargetResult `json:"ide,omitempty"`
	Gateway  *TargetResult `json:"gateway,omitempty"`
	WinEnv   *WinEnvResult `json:"winEnv,omitempty"`
	Launcher *TargetResult `json:"launcher,omitempty"`
	Hook     *HookPlan     `json:"hook,omitempty"`
	Changed  bool          `json:"changed"`
}

func appDataBase() string {
	switch runtime.GOOS {
	case "windows":
		return os.Getenv("APPDATA")
	case "darwin":
		h, _ := os.UserHomeDir()
		return filepath.Join(h, "Library", "Application Support")
	default:
		if base := os.Getenv("XDG_CONFIG_HOME"); base != "" {
			return base
		}
		h, _ := os.UserHomeDir()
		return filepath.Join(h, ".config")
	}
}

func DefaultHubPath() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".gemini", "antigravity", "settings.json")
}

// DefaultAppPath returns Antigravity Desktop App's VS Code/Electron user settings path.
func DefaultAppPath() string {
	return filepath.Join(appDataBase(), "Antigravity", "User", "settings.json")
}

func DefaultIDEPath() string {
	return filepath.Join(appDataBase(), "Antigravity IDE", "User", "settings.json")
}

func modelEndpoint(cfg config.Config) string {
	host := cfg.Server.Host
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
	return fmt.Sprintf("http://%s:%d", host, port)
}

func applyDesktopSettingsUpdate(cfg config.Config) func(map[string]any) {
	return func(m map[string]any) {
		endpoint := modelEndpoint(cfg)
		if cur, ok := m["jetski.cloudCodeUrl"].(string); !ok || cur == "" || isLoopbackURL(cur) {
			m["jetski.cloudCodeUrl"] = endpoint
		}
		m["codeiumDev.disableOneLS"] = true
		env, _ := m["codeiumDev.languageServerEnv"].(map[string]any)
		if env == nil {
			env = map[string]any{}
		}
		if curKey, _ := env["GEMINI_API_KEY"].(string); curKey == "" || curKey == "arg-luna-local" {
			env["GEMINI_API_KEY"] = "arg-luna-local"
		}
		for _, k := range []string{"GOOGLE_GEMINI_BASE_URL", "GEMINI_API_BASE_URL", "AICODE_ENDPOINT_URL"} {
			if curURL, _ := env[k].(string); curURL == "" || isLoopbackURL(curURL) {
				env[k] = endpoint
			}
		}
		m["codeiumDev.languageServerEnv"] = env
	}
}

func removeDesktopSettingsUpdate(cfg config.Config) func(map[string]any) {
	return func(m map[string]any) {
		endpoint := modelEndpoint(cfg)
		const defaultEndpoint = "http://127.0.0.1:24180"
		owned := false

		if v, ok := m["jetski.cloudCodeUrl"].(string); ok && (v == endpoint || v == defaultEndpoint || isLoopbackURL(v)) {
			delete(m, "jetski.cloudCodeUrl")
			owned = true
		}
		if env, ok := m["codeiumDev.languageServerEnv"].(map[string]any); ok {
			if k, _ := env["GEMINI_API_KEY"].(string); k == "arg-luna-local" {
				delete(env, "GEMINI_API_KEY")
				owned = true
			}
			for _, k := range []string{"GOOGLE_GEMINI_BASE_URL", "GEMINI_API_BASE_URL", "AICODE_ENDPOINT_URL"} {
				if u, _ := env[k].(string); u == endpoint || u == defaultEndpoint || isLoopbackURL(u) {
					delete(env, k)
					owned = true
				}
			}
			if len(env) == 0 {
				delete(m, "codeiumDev.languageServerEnv")
			} else {
				m["codeiumDev.languageServerEnv"] = env
			}
		}
		if owned {
			if v, ok := m["codeiumDev.disableOneLS"].(bool); ok && v {
				delete(m, "codeiumDev.disableOneLS")
			}
		}
	}
}

// SyncApp writes Antigravity Desktop App settings (%APPDATA%\Antigravity\User\settings.json on Windows).
func SyncApp(cfg config.Config, path string, dry bool) TargetResult {
	autoDetected := path == ""
	if autoDetected {
		path = DefaultAppPath()
	}
	return mutateDesktopSettings("app", path, dry, false, autoDetected, applyDesktopSettingsUpdate(cfg))
}

// RemoveApp removes only Arg-Luna-owned keys from Antigravity Desktop App settings.
func RemoveApp(cfg config.Config, path string, dry bool) TargetResult {
	if path == "" {
		path = DefaultAppPath()
	}
	return mutateDesktopSettings("app", path, dry, true, false, removeDesktopSettingsUpdate(cfg))
}

func SyncIDE(cfg config.Config, path string, dry bool) TargetResult {
	autoDetected := path == ""
	if autoDetected {
		path = DefaultIDEPath()
	}
	return mutateDesktopSettings("ide", path, dry, false, autoDetected, applyDesktopSettingsUpdate(cfg))
}

// RemoveIDE removes only Arg-Luna-owned keys from an Antigravity IDE settings file.
func RemoveIDE(cfg config.Config, path string, dry bool) TargetResult {
	if path == "" {
		path = DefaultIDEPath()
	}
	return mutateDesktopSettings("ide", path, dry, true, false, removeDesktopSettingsUpdate(cfg))
}

func desktopInstallRootExists(settingsPath string) bool {
	// <Base>/<Product>/User/settings.json -> check <Base>/<Product>
	productDir := filepath.Dir(filepath.Dir(settingsPath))
	_, err := os.Stat(productDir)
	return err == nil
}

func mutateDesktopSettings(name, path string, dry, missingOK, skipIfNotInstalled bool, update func(map[string]any)) TargetResult {
	result := TargetResult{Name: name, Path: path, DryRun: dry}
	if skipIfNotInstalled && !desktopInstallRootExists(path) {
		return result
	}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		result.Error = fmt.Sprintf("refusing symlink %s settings", name)
		return result
	}
	if !dry {
		unlock, err := acquireLock(path, 5*time.Second)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		defer unlock()
	}
	raw, err := os.ReadFile(path)
	var m map[string]any
	if os.IsNotExist(err) {
		if missingOK {
			return result
		}
		m = map[string]any{}
		raw = nil
	} else if err != nil {
		result.Error = err.Error()
		return result
	} else if err := unmarshalSettings(raw, &m); err != nil {
		result.Error = fmt.Sprintf("%s settings are not valid JSON/JSONC; refusing rewrite", name)
		return result
	}
	if m == nil {
		m = map[string]any{}
	}
	before, _ := json.Marshal(m)
	update(m)
	after, _ := json.Marshal(m)
	result.Changed = string(before) != string(after)
	if dry || !result.Changed {
		return result
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		result.Error = err.Error()
		return result
	}
	backup := path + ".arg-luna.bak"
	if _, err := os.Stat(backup); os.IsNotExist(err) && len(raw) > 0 {
		if err := writeFileSecure(backup, raw); err != nil {
			result.Error = err.Error()
			return result
		}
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

// SyncTargets synchronizes one or all Antigravity surfaces (cli, hub, app, ide, gateway, or all).
func SyncTargets(cfg config.Config, opts MultiSyncOptions) (MultiSyncResult, error) {
	target := strings.ToLower(strings.TrimSpace(opts.Target))
	if target == "" {
		target = "cli"
	}
	out := MultiSyncResult{Target: target, DryRun: opts.DryRun}

	syncCLI := func() error {
		res, err := Sync(cfg, SyncOptions{
			Path:   opts.CLIPath,
			DryRun: opts.DryRun,
			Remove: opts.Remove,
			Backup: opts.Backup,
		})
		if err != nil {
			return err
		}
		out.CLI = &res
		return nil
	}
	syncHub := func() error {
		hubPath := opts.HubPath
		if hubPath == "" {
			hubPath = DefaultHubPath()
		}
		res, err := Sync(cfg, SyncOptions{
			Path:   hubPath,
			DryRun: opts.DryRun,
			Remove: opts.Remove,
			Backup: opts.Backup,
		})
		if err != nil {
			return err
		}
		out.Hub = &res
		return nil
	}
	syncApp := func() error {
		var res TargetResult
		if opts.Remove {
			res = RemoveApp(cfg, opts.AppPath, opts.DryRun)
		} else {
			res = SyncApp(cfg, opts.AppPath, opts.DryRun)
		}
		out.App = &res
		if res.Error != "" {
			return fmt.Errorf("%s", res.Error)
		}
		return nil
	}
	syncIDE := func() error {
		var res TargetResult
		if opts.Remove {
			res = RemoveIDE(cfg, opts.IDEPath, opts.DryRun)
		} else {
			res = SyncIDE(cfg, opts.IDEPath, opts.DryRun)
		}
		out.IDE = &res
		if res.Error != "" {
			return fmt.Errorf("%s", res.Error)
		}
		return nil
	}
	syncGateway := func() error {
		res := SyncGatewayConfig(cfg, opts.GatewayPath, opts.DryRun, opts.Remove)
		out.Gateway = &res
		if res.Error != "" {
			return fmt.Errorf("%s", res.Error)
		}
		return nil
	}

	switch target {
	case "cli":
		if err := syncCLI(); err != nil {
			return out, err
		}
	case "hub":
		if err := syncHub(); err != nil {
			return out, err
		}
	case "app":
		if err := syncApp(); err != nil {
			return out, err
		}
	case "ide":
		if err := syncIDE(); err != nil {
			return out, err
		}
	case "gateway":
		if err := syncGateway(); err != nil {
			return out, err
		}
	case "all":
		if err := syncCLI(); err != nil {
			return out, err
		}
		if err := syncHub(); err != nil {
			return out, err
		}
		if err := syncApp(); err != nil {
			return out, err
		}
		if err := syncIDE(); err != nil {
			return out, err
		}
		if err := syncGateway(); err != nil {
			return out, err
		}
		if !opts.SkipWinEnv && runtime.GOOS == "windows" {
			reg := newOSRegistry()
			if opts.Remove {
				we := cleanupWindowsUserEnvWith(reg, opts.DryRun)
				out.WinEnv = &we
			} else if opts.GatewayAlive || GatewayHealthOK(cfg) {
				we := ensureWindowsUserEnvWith(reg, cfg, opts.DryRun)
				out.WinEnv = &we
			} else {
				out.WinEnv = &WinEnvResult{
					Supported: true,
					Skipped:   true,
					Reason:    "gateway not listening on /healthz; user env stays clean until serve starts",
				}
			}
			if opts.Remove {
				lp := opts.LauncherPath
				if lp == "" {
					lp = DefaultWindowsLauncherPath()
				}
				if lp != "" && !opts.DryRun {
					if err := os.Remove(lp); err == nil {
						out.Launcher = &TargetResult{Name: "launcher", Path: lp, Changed: true}
					}
				}
			} else {
				l := WriteWindowsLauncher(cfg, opts.LauncherPath, opts.DryRun)
				out.Launcher = &l
				if out.WinEnv != nil && l.Path != "" {
					out.WinEnv.LauncherPath = l.Path
				}
			}
		}
		if !opts.Remove {
			if hook, err := BuildDesktopHook(cfg.Server.Host, cfg.Server.Port); err == nil {
				out.Hook = &hook
			}
		}
	default:
		return out, fmt.Errorf("unsupported sync target %q (expected cli, hub, app, ide, gateway, or all)", opts.Target)
	}

	out.Changed = (out.CLI != nil && out.CLI.Changed) ||
		(out.Hub != nil && out.Hub.Changed) ||
		(out.App != nil && out.App.Changed) ||
		(out.IDE != nil && out.IDE.Changed) ||
		(out.Gateway != nil && out.Gateway.Changed) ||
		(out.Launcher != nil && out.Launcher.Changed) ||
		(out.WinEnv != nil && (out.WinEnv.Applied || out.WinEnv.Removed))
	return out, nil
}
