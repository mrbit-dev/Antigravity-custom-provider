package antigravity

import (
	"arg-luna/internal/config"
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const winEnvOwnershipVar = "ARG_LUNA_USER_ENV"

var managedWinURLKeys = []string{
	"CLOUD_CODE_URL",
	"GOOGLE_GEMINI_BASE_URL",
	"GEMINI_API_BASE_URL",
	"AICODE_ENDPOINT_URL",
}

var allowedCleanupKeys = map[string]bool{
	"CLOUD_CODE_URL":         true,
	"GOOGLE_GEMINI_BASE_URL": true,
	"GEMINI_API_BASE_URL":    true,
	"AICODE_ENDPOINT_URL":    true,
	"GEMINI_API_KEY":         true,
	"SSL_CERT_FILE":          true,
}

type WinEnvResult struct {
	Supported    bool     `json:"supported"`
	Applied      bool     `json:"applied"`
	Removed      bool     `json:"removed,omitempty"`
	Skipped      bool     `json:"skipped,omitempty"`
	Reason       string   `json:"reason,omitempty"`
	OwnedKeys    []string `json:"ownedKeys,omitempty"`
	LauncherPath string   `json:"launcherPath,omitempty"`
	Error        string   `json:"error,omitempty"`
}

type WinEnvStatus struct {
	Supported bool     `json:"supported"`
	Active    bool     `json:"active"`
	OwnedKeys []string `json:"ownedKeys,omitempty"`
	Endpoint  string   `json:"endpoint,omitempty"`
}

type envRegistry interface {
	Supported() bool
	Get(name string) (string, bool, error)
	Set(name, value string) error
	Delete(name string) error
	Broadcast() error
	MachineHas(name string) bool
}

func parseOwnedEnvList(raw string) map[string]bool {
	out := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		k := strings.TrimSpace(part)
		if allowedCleanupKeys[k] {
			out[k] = true
		}
	}
	return out
}

func formatOwnedEnvList(owned map[string]bool) string {
	keys := make([]string, 0, len(owned))
	for k, ok := range owned {
		if ok && allowedCleanupKeys[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func ensureWindowsUserEnvWith(reg envRegistry, cfg config.Config, dry bool) WinEnvResult {
	res := WinEnvResult{Supported: reg.Supported()}
	if !reg.Supported() {
		res.Skipped = true
		res.Reason = "unsupported OS"
		return res
	}
	if os.Getenv("ARG_LUNA_NO_USER_ENV") == "1" {
		res.Skipped = true
		res.Reason = "disabled via ARG_LUNA_NO_USER_ENV=1"
		return res
	}
	if cfg.Antigravity.IntegrationDisabled {
		res.Skipped = true
		res.Reason = "integration disabled by user"
		return res
	}

	endpoint := modelEndpoint(cfg)
	ownedRaw, _, _ := reg.Get(winEnvOwnershipVar)
	owned := parseOwnedEnvList(ownedRaw)
	nextOwned := map[string]bool{}
	for k, v := range owned {
		nextOwned[k] = v
	}

	desired := make(map[string]string, len(managedWinURLKeys)+1)
	changed := false

	for _, k := range managedWinURLKeys {
		cur, exists, err := reg.Get(k)
		if err != nil {
			res.Error = err.Error()
			return res
		}
		if !exists || strings.TrimSpace(cur) == "" || owned[k] {
			desired[k] = endpoint
			nextOwned[k] = true
			if !exists || cur != endpoint {
				changed = true
			}
		}
	}

	curKey, keyExists, err := reg.Get("GEMINI_API_KEY")
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if (!keyExists || strings.TrimSpace(curKey) == "") && !reg.MachineHas("GEMINI_API_KEY") || owned["GEMINI_API_KEY"] {
		desired["GEMINI_API_KEY"] = "arg-luna-local"
		nextOwned["GEMINI_API_KEY"] = true
		if !keyExists || curKey != "arg-luna-local" {
			changed = true
		}
	}

	nextList := formatOwnedEnvList(nextOwned)
	if nextList != ownedRaw {
		changed = true
	}
	res.OwnedKeys = strings.Split(nextList, ",")
	if len(res.OwnedKeys) == 1 && res.OwnedKeys[0] == "" {
		res.OwnedKeys = nil
	}
	if dry || !changed {
		res.Applied = !dry && len(res.OwnedKeys) > 0
		return res
	}

	for k, val := range desired {
		if err := reg.Set(k, val); err != nil {
			res.Error = fmt.Sprintf("set %s: %v", k, err)
			return res
		}
	}
	if nextList != "" {
		if err := reg.Set(winEnvOwnershipVar, nextList); err != nil {
			res.Error = fmt.Sprintf("set %s: %v", winEnvOwnershipVar, err)
			return res
		}
	}
	_ = reg.Broadcast()
	res.Applied = true
	return res
}

func cleanupWindowsUserEnvWith(reg envRegistry, dry bool) WinEnvResult {
	res := WinEnvResult{Supported: reg.Supported()}
	if !reg.Supported() {
		res.Skipped = true
		res.Reason = "unsupported OS"
		return res
	}
	ownedRaw, exists, err := reg.Get(winEnvOwnershipVar)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if !exists || strings.TrimSpace(ownedRaw) == "" {
		return res
	}
	owned := parseOwnedEnvList(ownedRaw)
	keys := make([]string, 0, len(owned))
	for k := range owned {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	res.OwnedKeys = keys
	if dry {
		res.Removed = true
		return res
	}
	for _, k := range keys {
		if err := reg.Delete(k); err != nil {
			res.Error = fmt.Sprintf("delete %s: %v", k, err)
			return res
		}
	}
	if err := reg.Delete(winEnvOwnershipVar); err != nil {
		res.Error = fmt.Sprintf("delete %s: %v", winEnvOwnershipVar, err)
		return res
	}
	_ = reg.Broadcast()
	res.Removed = true
	return res
}

func windowsUserEnvStatusWith(reg envRegistry) WinEnvStatus {
	st := WinEnvStatus{Supported: reg.Supported()}
	if !reg.Supported() {
		return st
	}
	ownedRaw, ok, err := reg.Get(winEnvOwnershipVar)
	if err != nil || !ok || strings.TrimSpace(ownedRaw) == "" {
		return st
	}
	owned := parseOwnedEnvList(ownedRaw)
	keys := make([]string, 0, len(owned))
	for k := range owned {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	st.OwnedKeys = keys
	if ep, epOK, _ := reg.Get("CLOUD_CODE_URL"); epOK {
		st.Endpoint = ep
	}
	st.Active = len(keys) > 0 && st.Endpoint != ""
	return st
}

// EnsureWindowsUserEnv writes Arg-Luna routing variables to HKCU\Environment
// while preserving user-provided keys and tracking ownership in ARG_LUNA_USER_ENV.
func EnsureWindowsUserEnv(cfg config.Config) WinEnvResult {
	return ensureWindowsUserEnvWith(newOSRegistry(), cfg, false)
}

// CleanupWindowsUserEnv removes only variables recorded in ARG_LUNA_USER_ENV.
func CleanupWindowsUserEnv() WinEnvResult {
	return cleanupWindowsUserEnvWith(newOSRegistry(), false)
}

// WindowsUserEnvStatus inspects HKCU\Environment without modifying it.
func WindowsUserEnvStatus() WinEnvStatus {
	return windowsUserEnvStatusWith(newOSRegistry())
}

// GatewayHealthOK reports whether the local gateway /healthz responds 200 OK.
func GatewayHealthOK(cfg config.Config) bool {
	url := modelEndpoint(cfg) + "/healthz"
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// DefaultWindowsLauncherPath returns the Windows desktop launcher path under %APPDATA%\arg-luna.
func DefaultWindowsLauncherPath() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	return filepath.Join(base, "arg-luna", "launch-antigravity.cmd")
}

// WriteWindowsLauncher writes a launch-antigravity.cmd helper script on Windows
// (or to an explicit test path) with the local gateway environment variables.
func WriteWindowsLauncher(cfg config.Config, path string, dry bool) TargetResult {
	if path == "" && runtime.GOOS != "windows" {
		return TargetResult{Name: "launcher", DryRun: dry, Changed: false}
	}
	if path == "" {
		path = DefaultWindowsLauncherPath()
	}
	res := TargetResult{Name: "launcher", Path: path, DryRun: dry}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		res.Error = "refusing symlink launcher script"
		return res
	}
	endpoint := modelEndpoint(cfg)
	content := strings.Join([]string{
		"@echo off",
		"set \"CLOUD_CODE_URL=" + endpoint + "\"",
		"set \"GOOGLE_GEMINI_BASE_URL=" + endpoint + "\"",
		"set \"GEMINI_API_BASE_URL=" + endpoint + "\"",
		"set \"AICODE_ENDPOINT_URL=" + endpoint + "\"",
		"if \"%GEMINI_API_KEY%\"==\"\" set \"GEMINI_API_KEY=arg-luna-local\"",
		"for %%P in (",
		"  \"%LOCALAPPDATA%\\Programs\\antigravity\\Antigravity.exe\"",
		"  \"%LOCALAPPDATA%\\Programs\\Antigravity\\Antigravity.exe\"",
		"  \"%LOCALAPPDATA%\\Antigravity\\Antigravity.exe\"",
		"  \"%ProgramFiles%\\Antigravity\\Antigravity.exe\"",
		"  \"%LOCALAPPDATA%\\Programs\\Antigravity IDE\\Antigravity IDE.exe\"",
		"  \"%ProgramFiles%\\Antigravity IDE\\Antigravity IDE.exe\"",
		") do (",
		"  if exist %%P (",
		"    start \"\" %%P %*",
		"    exit /b 0",
		"  )",
		")",
		"echo Antigravity executable not found in standard install directories.",
		"exit /b 1",
		"",
	}, "\r\n")

	prev, err := os.ReadFile(path)
	if err == nil && bytes.Equal(prev, []byte(content)) {
		return res
	}
	res.Changed = true
	if dry {
		return res
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		res.Error = err.Error()
		return res
	}
	if err := writeFileSecure(path, []byte(content)); err != nil {
		res.Error = err.Error()
	}
	return res
}
