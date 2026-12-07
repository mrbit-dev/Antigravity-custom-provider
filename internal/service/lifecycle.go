package service

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Status struct {
	Path    string `json:"path"`
	Present bool   `json:"present"`
	Owned   bool   `json:"owned"`
	Size    int64  `json:"size,omitempty"`
	ModTime string `json:"modifiedAt,omitempty"`
}

func Inspect(path string) (Status, error) {
	if strings.TrimSpace(path) == "" {
		return Status{}, fmt.Errorf("service path required")
	}
	st := Status{Path: filepath.Clean(path)}
	info, err := os.Stat(st.Path)
	if os.IsNotExist(err) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	st.Present = true
	st.Size = info.Size()
	st.ModTime = info.ModTime().UTC().Format(time.RFC3339Nano)
	body, err := os.ReadFile(st.Path)
	if err != nil {
		return st, err
	}
	st.Owned = ownedDescriptor(body)
	return st, nil
}

func ownedDescriptor(body []byte) bool {
	text := string(body)
	return strings.Contains(text, "arg-luna") && strings.Contains(text, "serve")
}

func DefaultPath(binary string) (string, error) {
	d, err := Generate(binary)
	if err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, d.Path), nil
}

// Platform returns the target platform used by descriptor and lifecycle code.
func Platform() string { return runtime.GOOS }
