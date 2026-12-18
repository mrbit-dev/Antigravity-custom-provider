package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func captureStdout(t *testing.T, fn func() error) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = orig }()

	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()

	runErr := fn()
	_ = w.Close()
	<-done
	_ = r.Close()
	if runErr != nil {
		t.Fatalf("command failed: %v (output=%s)", runErr, buf.String())
	}
	return buf.String()
}

func TestCLIPresetsJSON(t *testing.T) {
	out := captureStdout(t, func() error {
		return run([]string{"presets", "--json"})
	})
	var payload struct {
		Presets []map[string]any `json:"presets"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("invalid json: %v (%s)", err, out)
	}
	if len(payload.Presets) < 15 {
		t.Fatalf("expected >= 15 presets, got %d", len(payload.Presets))
	}
}

func TestCLIDesktopHookAndDetectLocal(t *testing.T) {
	t.Setenv("ARG_LUNA_CONFIG", filepath.Join(t.TempDir(), "config.json"))

	hookOut := captureStdout(t, func() error {
		return run([]string{"desktop-hook"})
	})
	if !strings.Contains(hookOut, "GOOGLE_GEMINI_BASE_URL") {
		t.Fatalf("unexpected desktop-hook output: %s", hookOut)
	}

	detectOut := captureStdout(t, func() error {
		return run([]string{"detect-local", "--json"})
	})
	if !strings.Contains(detectOut, `"runtimes"`) || !strings.Contains(detectOut, `"llamacpp"`) {
		t.Fatalf("unexpected detect-local output: %s", detectOut)
	}
}

func TestCLIAccountsPluginAndSyncTargets(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ARG_LUNA_CONFIG", filepath.Join(dir, "config.json"))
	t.Setenv("ARG_LUNA_STORAGE_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")

	authFile := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(authFile, []byte(`{"access_token":"secret-at","refresh_token":"secret-rt"}`), 0600); err != nil {
		t.Fatal(err)
	}

	out := captureStdout(t, func() error {
		return run([]string{"accounts", "import", "--id=acct-1", "--provider=openai", "--file=" + authFile, "--plan=pro"})
	})
	if !strings.Contains(out, `"acct-1"`) || strings.Contains(out, "secret-at") {
		t.Fatalf("unexpected accounts import output: %s", out)
	}

	statusOut := captureStdout(t, func() error {
		return run([]string{"accounts", "status", "--json"})
	})
	if !strings.Contains(statusOut, `"acct-1"`) {
		t.Fatalf("unexpected accounts status: %s", statusOut)
	}

	rmOut := captureStdout(t, func() error {
		return run([]string{"accounts", "remove", "--id=acct-1"})
	})
	if !strings.Contains(rmOut, `"deleted":"acct-1"`) {
		t.Fatalf("unexpected accounts remove: %s", rmOut)
	}

	plugDir := filepath.Join(dir, "plugin")
	_ = captureStdout(t, func() error {
		return run([]string{"install-plugin", "--path=" + plugDir, "--apply"})
	})
	pStat := captureStdout(t, func() error {
		return run([]string{"plugin-status", "--path=" + plugDir})
	})
	if !strings.Contains(pStat, `"valid":true`) {
		t.Fatalf("expected valid plugin status, got %s", pStat)
	}
	_ = captureStdout(t, func() error {
		return run([]string{"uninstall-plugin", "--path=" + plugDir, "--apply"})
	})

	cliSettings := filepath.Join(dir, "cli-settings.json")
	syncOut := captureStdout(t, func() error {
		return run([]string{"sync-antigravity", "--target=cli", "--path=" + cliSettings})
	})
	if !strings.Contains(syncOut, `"target":"cli"`) {
		t.Fatalf("unexpected sync-antigravity output: %s", syncOut)
	}

	t.Setenv("APPDATA", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("ARG_LUNA_NO_USER_ENV", "1")

	docOut := captureStdout(t, func() error {
		return run([]string{"doctor"})
	})
	if !strings.Contains(docOut, `"ok":true`) || !strings.Contains(docOut, `"antigravity"`) {
		t.Fatalf("unexpected doctor output: %s", docOut)
	}

	instOut := captureStdout(t, func() error {
		return run([]string{"install", "--dry-run", "--service-path=" + filepath.Join(dir, "svc"), "--plugin-path=" + filepath.Join(dir, "plug2")})
	})
	if !strings.Contains(instOut, `"dryRun":true`) || !strings.Contains(instOut, `"sidecars/luna_studio/main.mjs"`) {
		t.Fatalf("unexpected install dry-run output: %s", instOut)
	}
}

func TestCLIHelpAndUnknownFlagSafety(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ARG_LUNA_CONFIG", filepath.Join(dir, "config.json"))
	t.Setenv("APPDATA", dir)
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("ARG_LUNA_NO_USER_ENV", "1")

	helpOut := captureStdout(t, func() error {
		return run([]string{"install", "-h"})
	})
	if !strings.Contains(helpOut, "usage: arg-luna install") {
		t.Fatalf("expected install usage, got %s", helpOut)
	}
	unOut := captureStdout(t, func() error {
		return run([]string{"uninstall", "--help"})
	})
	if !strings.Contains(unOut, "usage: arg-luna uninstall") {
		t.Fatalf("expected uninstall usage, got %s", unOut)
	}
	if err := run([]string{"install", "--unknown-flag"}); err == nil {
		t.Fatal("expected error for unknown install flag")
	}
	if err := run([]string{"uninstall", "--unknown-flag"}); err == nil {
		t.Fatal("expected error for unknown uninstall flag")
	}
	if _, err := os.Stat(filepath.Join(dir, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "arg-luna.vbs")); !os.IsNotExist(err) {
		t.Fatalf("help/unknown flag should not create startup vbs, got err=%v", err)
	}
}
