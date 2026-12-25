package service

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// BuildWindowsStartupVBS renders a Windows Script Host VBS launcher that runs
// `arg-luna serve` hidden without opening a console window.
func BuildWindowsStartupVBS(binary string) string {
	escaped := strings.ReplaceAll(binary, `"`, `""`)
	return fmt.Sprintf("Set WshShell = CreateObject(\"WScript.Shell\")\r\nWshShell.Run \"\"\"%s\"\" serve\", 0, False\r\n", escaped)
}

// DefaultUserServicePath returns the OS-specific user startup service descriptor path.
func DefaultUserServicePath() (string, error) {
	switch runtime.GOOS {
	case "windows":
		appData := strings.TrimSpace(os.Getenv("APPDATA"))
		if appData == "" {
			return "", fmt.Errorf("APPDATA environment variable is not set")
		}
		return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "arg-luna.vbs"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "LaunchAgents", "com.arg-luna.gateway.plist"), nil
	case "linux":
		base := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".config")
		}
		return filepath.Join(base, "systemd", "user", "arg-luna.service"), nil
	default:
		return "", fmt.Errorf("unsupported platform %s", runtime.GOOS)
	}
}

func gatewayPortListening(addr string) bool {
	if addr == "" {
		addr = "127.0.0.1:24180"
	}
	conn, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// InstallUserService writes the background service descriptor (hidden .vbs on
// Windows, LaunchAgent on macOS, systemd user unit on Linux) and optionally starts it.
func InstallUserService(binary, overridePath string, dry, startNow bool, listenAddr string) (Descriptor, error) {
	if strings.TrimSpace(binary) == "" {
		return Descriptor{}, fmt.Errorf("binary path required")
	}
	absBin := binary
	if resolved, err := filepath.Abs(binary); err == nil {
		absBin = resolved
	}
	d, err := Generate(absBin)
	if err != nil {
		return Descriptor{}, err
	}
	if runtime.GOOS == "windows" {
		d.Content = BuildWindowsStartupVBS(absBin)
	}
	if overridePath != "" {
		d.Path = overridePath
	} else {
		defPath, err := DefaultUserServicePath()
		if err != nil {
			return Descriptor{}, err
		}
		d.Path = defPath
	}
	if dry {
		return d, nil
	}
	if st, err := os.Lstat(d.Path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return d, fmt.Errorf("refusing symlink service descriptor")
	}
	if err := os.MkdirAll(filepath.Dir(d.Path), 0700); err != nil {
		return d, err
	}
	previous, readErr := os.ReadFile(d.Path)
	if readErr == nil && !ownedDescriptor(previous) {
		return d, fmt.Errorf("refusing to overwrite unowned service file (%s)", filepath.Base(d.Path))
	}
	backup := d.Path + ".arg-luna.bak"
	if len(previous) > 0 {
		if _, err := os.Stat(backup); os.IsNotExist(err) {
			if err := writeSecure(backup, previous); err != nil {
				return d, err
			}
		}
	}
	if err := writeAtomic(d.Path, []byte(d.Content)); err != nil {
		return d, err
	}
	if startNow {
		switch runtime.GOOS {
		case "windows":
			if !gatewayPortListening(listenAddr) {
				// Hand off to explorer.exe so the launched gateway is detached from
				// any parent terminal / IDE Job Object and survives Antigravity restarts.
				if err := exec.Command("explorer.exe", d.Path).Start(); err != nil {
					_ = exec.Command("wscript.exe", d.Path).Start()
				}
			}
		case "linux", "darwin":
			_ = ApplyRegistration(context.Background(), OSCommandRunner{}, runtime.GOOS, d.Path)
		}
	}
	return d, nil
}

// UninstallUserService removes the installed user startup descriptor when owned by arg-luna.
func UninstallUserService(overridePath string, dry bool) (string, error) {
	path := overridePath
	if path == "" {
		defPath, err := DefaultUserServicePath()
		if err != nil {
			return "", err
		}
		path = defPath
	}
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return path, fmt.Errorf("refusing to remove symlink service descriptor")
	} else if os.IsNotExist(err) {
		return path, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return path, err
	}
	if !ownedDescriptor(raw) {
		return path, fmt.Errorf("refusing to remove unowned service file")
	}
	if dry {
		return path, nil
	}
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		_ = ApplyUnregistration(context.Background(), OSCommandRunner{}, runtime.GOOS, path)
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return path, err
	}
	return path, nil
}
