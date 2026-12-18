package antigravity

import (
	"arg-luna/internal/config"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncIDE(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"other":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	c := config.Default()
	r := SyncIDE(c, p, false)
	if r.Error != "" || !r.Changed {
		t.Fatalf("%#v", r)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), "jetski.cloudCodeUrl") || !strings.Contains(string(b), "arg-luna-local") {
		t.Fatalf("%s", b)
	}
}

func TestSyncIDEDryRun(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"other":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	r := SyncIDE(config.Default(), p, true)
	if !r.Changed {
		t.Fatal("expected planned change")
	}
	b, _ := os.ReadFile(p)
	if strings.Contains(string(b), "cloudCodeUrl") {
		t.Fatal("dry run wrote")
	}
}

func TestRemoveIDEPreservesUnrelatedKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	c := config.Default()
	if err := os.WriteFile(p, []byte(`{"other":true,"codeiumDev.languageServerEnv":{"KEEP_VAR":"1"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if r := SyncIDE(c, p, false); r.Error != "" || !r.Changed {
		t.Fatalf("sync failed: %#v", r)
	}
	dry := RemoveIDE(c, p, true)
	if dry.Error != "" || !dry.Changed || !dry.DryRun {
		t.Fatalf("dry remove failed: %#v", dry)
	}
	res := RemoveIDE(c, p, false)
	if res.Error != "" || !res.Changed {
		t.Fatalf("apply remove failed: %#v", res)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	if strings.Contains(s, "jetski.cloudCodeUrl") || strings.Contains(s, "arg-luna-local") || strings.Contains(s, "GOOGLE_GEMINI_BASE_URL") {
		t.Fatalf("expected arg-luna IDE keys removed: %s", s)
	}
	if !strings.Contains(s, `"other": true`) || !strings.Contains(s, `"KEEP_VAR": "1"`) {
		t.Fatalf("expected unrelated keys preserved: %s", s)
	}
}

func TestSyncTargetsHubAndAll(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("ARG_LUNA_NO_USER_ENV", "1")
	cliPath := filepath.Join(dir, "cli", "settings.json")
	hubPath := filepath.Join(dir, "hub", "settings.json")
	idePath := filepath.Join(dir, "ide", "settings.json")

	c := config.Default()
	c.Providers = []config.ProviderConfig{
		{
			ID:      "local",
			API:     "openai",
			BaseURL: "http://127.0.0.1:11434/v1",
			Enabled: true,
			Models:  []config.ModelConfig{{ID: "llama3.2", Enabled: true}},
		},
	}

	hubOnly, err := SyncTargets(c, MultiSyncOptions{Target: "hub", HubPath: hubPath, DryRun: false, Backup: true})
	if err != nil || hubOnly.Hub == nil || !hubOnly.Changed || hubOnly.CLI != nil || hubOnly.IDE != nil {
		t.Fatalf("unexpected hub sync: res=%#v err=%v", hubOnly, err)
	}

	allDry, err := SyncTargets(c, MultiSyncOptions{Target: "all", CLIPath: cliPath, HubPath: hubPath, IDEPath: idePath, DryRun: true, Backup: true})
	if err != nil || allDry.CLI == nil || allDry.Hub == nil || allDry.IDE == nil || allDry.Hook == nil {
		t.Fatalf("unexpected all dry sync: res=%#v err=%v", allDry, err)
	}
	if _, err := os.Stat(cliPath); !os.IsNotExist(err) {
		t.Fatal("dry run created cli file")
	}

	allApply, err := SyncTargets(c, MultiSyncOptions{Target: "all", CLIPath: cliPath, HubPath: hubPath, IDEPath: idePath, DryRun: false, Backup: true})
	if err != nil || !allApply.Changed {
		t.Fatalf("all apply failed: res=%#v err=%v", allApply, err)
	}

	allRemove, err := SyncTargets(c, MultiSyncOptions{Target: "all", CLIPath: cliPath, HubPath: hubPath, IDEPath: idePath, DryRun: false, Remove: true})
	if err != nil || !allRemove.Changed || allRemove.Hook != nil {
		t.Fatalf("all remove failed: res=%#v err=%v", allRemove, err)
	}

	if _, err := SyncTargets(c, MultiSyncOptions{Target: "unknown"}); err == nil {
		t.Fatal("expected error for unknown target")
	}
}

func TestSyncAppPreservesRealKeyCreatesBackupAndCleanRemove(t *testing.T) {
	dir := t.TempDir()
	appPath := filepath.Join(dir, "Antigravity", "User", "settings.json")
	if err := os.MkdirAll(filepath.Dir(appPath), 0700); err != nil {
		t.Fatal(err)
	}
	initial := `{
  "workbench.colorTheme": "Default Dark+",
  "codeiumDev.languageServerEnv": {
    "GEMINI_API_KEY": "real-user-key",
    "MY_VAR": "1"
  }
}`
	if err := os.WriteFile(appPath, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}

	c := config.Default()
	res := SyncApp(c, appPath, false)
	if res.Error != "" || !res.Changed {
		t.Fatalf("SyncApp failed: %+v", res)
	}
	bak, err := os.ReadFile(appPath + ".arg-luna.bak")
	if err != nil || string(bak) != initial {
		t.Fatalf("expected original backup preserved: err=%v bak=%s", err, bak)
	}
	raw, _ := os.ReadFile(appPath)
	var doc map[string]any
	_ = json.Unmarshal(raw, &doc)
	if doc["jetski.cloudCodeUrl"] != "http://127.0.0.1:24180" {
		t.Fatalf("missing jetski.cloudCodeUrl: %v", doc)
	}
	env := doc["codeiumDev.languageServerEnv"].(map[string]any)
	if env["GEMINI_API_KEY"] != "real-user-key" || env["MY_VAR"] != "1" || env["GOOGLE_GEMINI_BASE_URL"] != "http://127.0.0.1:24180" || env["AICODE_ENDPOINT_URL"] != "http://127.0.0.1:24180" {
		t.Fatalf("unexpected env merge: %+v", env)
	}

	// Remove cleans owned URLs while keeping real user key & unrelated keys.
	rm := RemoveApp(c, appPath, false)
	if rm.Error != "" || !rm.Changed {
		t.Fatalf("RemoveApp failed: %+v", rm)
	}
	rawAfter, _ := os.ReadFile(appPath)
	var docAfter map[string]any
	_ = json.Unmarshal(rawAfter, &docAfter)
	if _, hasCC := docAfter["jetski.cloudCodeUrl"]; hasCC {
		t.Fatalf("jetski.cloudCodeUrl survived remove: %+v", docAfter)
	}
	envAfter := docAfter["codeiumDev.languageServerEnv"].(map[string]any)
	if envAfter["GEMINI_API_KEY"] != "real-user-key" || envAfter["MY_VAR"] != "1" {
		t.Fatalf("user key damaged on remove: %+v", envAfter)
	}
	if _, hasURL := envAfter["GOOGLE_GEMINI_BASE_URL"]; hasURL {
		t.Fatalf("loopback URL survived remove: %+v", envAfter)
	}
}

func TestGatewayConfigMergeAndRemovePreservesPlugins(t *testing.T) {
	dir := t.TempDir()
	gwPath := filepath.Join(dir, ".gemini", "config", "config.json")
	if err := os.MkdirAll(filepath.Dir(gwPath), 0700); err != nil {
		t.Fatal(err)
	}
	orig := `{"plugins":{"chrome-devtools-plugin":{"enabled":true}},"userSettings":{"voiceName":"Fola"}}`
	if err := os.WriteFile(gwPath, []byte(orig), 0600); err != nil {
		t.Fatal(err)
	}

	cfg := config.Default()
	cfg.Antigravity.GatewayMode = true
	res := SyncGatewayConfig(cfg, gwPath, false, false)
	if res.Error != "" || !res.Changed {
		t.Fatalf("apply gateway failed: %+v", res)
	}
	raw, _ := os.ReadFile(gwPath)
	if !strings.Contains(string(raw), "chrome-devtools-plugin") || !strings.Contains(string(raw), `"wireProtocol": "genai"`) {
		t.Fatalf("unexpected gateway config: %s", raw)
	}

	// Disabling gatewayMode cleans owned gateway block cleanly without touching plugins/userSettings.
	cfg.Antigravity.GatewayMode = false
	resOff := SyncGatewayConfig(cfg, gwPath, false, false)
	if resOff.Error != "" || !resOff.Changed {
		t.Fatalf("remove gateway failed: %+v", resOff)
	}
	rawOff, _ := os.ReadFile(gwPath)
	if strings.Contains(string(rawOff), `"gateway"`) || !strings.Contains(string(rawOff), "chrome-devtools-plugin") || !strings.Contains(string(rawOff), "Fola") {
		t.Fatalf("gateway cleanup failed: %s", rawOff)
	}
}
