package antigravity

import (
	"fmt"
	"path/filepath"
	"runtime"
)

type HookPlan struct {
	Platform string `json:"platform"`
	Path     string `json:"path"`
	Content  string `json:"content"`
}

// BuildDesktopHook creates an explicit, secret-free environment hook plan. It
// never writes files; callers must present the plan and request apply through
// their own confirmation flow.
func BuildDesktopHook(cfgHost string, cfgPort int) (HookPlan, error) {
	if cfgHost == "" || cfgPort < 1 || cfgPort > 65535 {
		return HookPlan{}, fmt.Errorf("invalid gateway endpoint")
	}
	endpoint := fmt.Sprintf("http://%s:%d", cfgHost, cfgPort)
	switch runtime.GOOS {
	case "windows":
		return HookPlan{Platform: "windows", Path: filepath.Join("Environment", "arg-luna.cmd"), Content: fmt.Sprintf("@echo off\nset GOOGLE_GEMINI_BASE_URL=%s\n", endpoint)}, nil
	case "darwin":
		return HookPlan{Platform: "darwin", Path: filepath.Join("Library", "LaunchAgents", "com.arg-luna.env.plist"), Content: fmt.Sprintf("<?xml version=\"1.0\"?><plist version=\"1.0\"><dict><key>GOOGLE_GEMINI_BASE_URL</key><string>%s</string></dict></plist>", endpoint)}, nil
	case "linux":
		return HookPlan{Platform: "linux", Path: filepath.Join(".config", "arg-luna", "environment"), Content: fmt.Sprintf("GOOGLE_GEMINI_BASE_URL=%s\n", endpoint)}, nil
	default:
		return HookPlan{}, fmt.Errorf("unsupported platform %s", runtime.GOOS)
	}
}
