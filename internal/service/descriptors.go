package service

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

type Descriptor struct {
	Platform string
	Path     string
	Content  string
}

func Generate(binary string) (Descriptor, error) {
	if binary == "" {
		return Descriptor{}, fmt.Errorf("binary path required")
	}
	switch runtime.GOOS {
	case "linux":
		return Descriptor{Platform: "linux", Path: filepath.Join("systemd", "user", "arg-luna.service"), Content: fmt.Sprintf("[Unit]\nDescription=arg-luna local gateway\n[Service]\nExecStart=%s serve\nRestart=on-failure\nNoNewPrivileges=true\n[Install]\nWantedBy=default.target\n", binary)}, nil
	case "darwin":
		return Descriptor{Platform: "darwin", Path: filepath.Join("LaunchAgents", "com.arg-luna.gateway.plist"), Content: fmt.Sprintf("<?xml version=\"1.0\"?><plist version=\"1.0\"><dict><key>Label</key><string>com.arg-luna.gateway</string><key>ProgramArguments</key><array><string>%s</string><string>serve</string></array><key>RunAtLoad</key><true/></dict></plist>", binary)}, nil
	case "windows":
		quoted := strings.ReplaceAll(binary, "\"", "\"\"")
		return Descriptor{Platform: "windows", Path: filepath.Join("Startup", "arg-luna.cmd"), Content: fmt.Sprintf("@echo off\n\"%s\" serve\n", quoted)}, nil
	default:
		return Descriptor{}, fmt.Errorf("unsupported platform %s", runtime.GOOS)
	}
}
