package antigravity

import (
	"arg-luna/internal/config"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeRegistry struct {
	supported bool
	user      map[string]string
	machine   map[string]string
	broadcast int
}

func (f *fakeRegistry) Supported() bool { return f.supported }
func (f *fakeRegistry) Get(name string) (string, bool, error) {
	v, ok := f.user[name]
	return v, ok, nil
}
func (f *fakeRegistry) Set(name, value string) error {
	if f.user == nil {
		f.user = map[string]string{}
	}
	f.user[name] = value
	return nil
}
func (f *fakeRegistry) Delete(name string) error {
	delete(f.user, name)
	return nil
}
func (f *fakeRegistry) Broadcast() error {
	f.broadcast++
	return nil
}
func (f *fakeRegistry) MachineHas(name string) bool {
	return f.machine[name] != ""
}

func TestWindowsUserEnvLifecyclePreservesUserAndMachineKeys(t *testing.T) {
	t.Setenv("ARG_LUNA_NO_USER_ENV", "")
	reg := &fakeRegistry{
		supported: true,
		user: map[string]string{
			"GEMINI_API_KEY": "real-user-gemini-key",
			"OTHER_USER_VAR": "keep",
		},
		machine: map[string]string{},
	}

	cfg := config.Default()
	res := ensureWindowsUserEnvWith(reg, cfg, false)
	if !res.Applied || res.Error != "" {
		t.Fatalf("ensure failed: %+v", res)
	}
	if reg.user["GEMINI_API_KEY"] != "real-user-gemini-key" {
		t.Fatalf("overwrote real user GEMINI_API_KEY: %q", reg.user["GEMINI_API_KEY"])
	}
	if reg.user["CLOUD_CODE_URL"] != "http://127.0.0.1:27128" || reg.user["AICODE_ENDPOINT_URL"] != "http://127.0.0.1:27128" {
		t.Fatalf("unexpected URLs: %+v", reg.user)
	}
	if strings.Contains(reg.user[winEnvOwnershipVar], "GEMINI_API_KEY") {
		t.Fatalf("should not claim ownership of user key: %q", reg.user[winEnvOwnershipVar])
	}
	if reg.broadcast != 1 {
		t.Fatalf("expected 1 broadcast, got %d", reg.broadcast)
	}

	// Port update updates owned URL keys cleanly.
	cfg.Server.Port = 24181
	res2 := ensureWindowsUserEnvWith(reg, cfg, false)
	if !res2.Applied || reg.user["GOOGLE_GEMINI_BASE_URL"] != "http://127.0.0.1:24181" {
		t.Fatalf("port update failed: %+v user=%+v", res2, reg.user)
	}

	// Status reports active
	st := windowsUserEnvStatusWith(reg)
	if !st.Active || st.Endpoint != "http://127.0.0.1:24181" {
		t.Fatalf("status = %+v", st)
	}

	// Cleanup deletes ONLY owned vars, leaving user's GEMINI_API_KEY & OTHER_USER_VAR untouched.
	clean := cleanupWindowsUserEnvWith(reg, false)
	if !clean.Removed || clean.Error != "" {
		t.Fatalf("cleanup failed: %+v", clean)
	}
	if reg.user["GEMINI_API_KEY"] != "real-user-gemini-key" || reg.user["OTHER_USER_VAR"] != "keep" {
		t.Fatalf("cleanup damaged user keys: %+v", reg.user)
	}
	if _, stillSet := reg.user["CLOUD_CODE_URL"]; stillSet {
		t.Fatalf("owned CLOUD_CODE_URL survived cleanup: %+v", reg.user)
	}
	if _, stillOwned := reg.user[winEnvOwnershipVar]; stillOwned {
		t.Fatalf("ownership var survived cleanup: %+v", reg.user)
	}
}

func TestWindowsUserEnvSetsDefaultKeyWhenAbsentAndRespectsOptOut(t *testing.T) {
	reg := &fakeRegistry{supported: true, user: map[string]string{}}
	cfg := config.Default()

	t.Setenv("ARG_LUNA_NO_USER_ENV", "1")
	skipped := ensureWindowsUserEnvWith(reg, cfg, false)
	if !skipped.Skipped || skipped.Applied {
		t.Fatalf("expected skip when opted out: %+v", skipped)
	}

	t.Setenv("ARG_LUNA_NO_USER_ENV", "")
	cfg.Antigravity.IntegrationDisabled = true
	disabled := ensureWindowsUserEnvWith(reg, cfg, false)
	if !disabled.Skipped || disabled.Applied {
		t.Fatalf("expected skip when integration disabled: %+v", disabled)
	}
	cfg.Antigravity.IntegrationDisabled = false

	applied := ensureWindowsUserEnvWith(reg, cfg, false)
	if !applied.Applied || reg.user["GEMINI_API_KEY"] != "arg-luna-local" {
		t.Fatalf("expected arg-luna-local key: %+v user=%+v", applied, reg.user)
	}
	clean := cleanupWindowsUserEnvWith(reg, false)
	if !clean.Removed || len(reg.user) != 0 {
		t.Fatalf("expected clean empty env after cleanup: %+v user=%+v", clean, reg.user)
	}
}

func TestWriteWindowsLauncher(t *testing.T) {
	cfg := config.Default()
	cfg.Server.Port = 24999
	p := filepath.Join(t.TempDir(), "launch-antigravity.cmd")
	res := WriteWindowsLauncher(cfg, p, false)
	if res.Error != "" || !res.Changed {
		t.Fatalf("launcher failed: %+v", res)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "http://127.0.0.1:24999") || !strings.Contains(text, `Antigravity.exe`) {
		t.Fatalf("unexpected launcher content:\n%s", text)
	}
	// Idempotent rewrite
	res2 := WriteWindowsLauncher(cfg, p, false)
	if res2.Changed {
		t.Fatalf("expected no change on second write: %+v", res2)
	}
}
