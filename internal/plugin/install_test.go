package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallDryRun(t *testing.T) {
	r, err := Install(filepath.Join(t.TempDir(), "plugin"), true)
	if err != nil {
		t.Fatal(err)
	}
	if !r.DryRun || len(r.Files) == 0 {
		t.Fatalf("%#v", r)
	}
}

func TestInstallSidecarManifestAndConfigRegistration(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "plugin")
	if _, err := Install(root, false); err != nil {
		t.Fatal(err)
	}
	m, err := LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "arg-luna" || !m.ReadOnly || m.MCPConfig != "./mcp_config.json" {
		t.Fatalf("unexpected manifest: %#v", m)
	}
	for _, rel := range []string{
		"mcp_config.json",
		"rules/arg-luna.md",
		"skills/arg-luna-gateway/SKILL.md",
		"sidecars/luna_studio/sidecar.json",
		"sidecars/luna_studio/main.mjs",
		"sidecars/luna_studio/ui.html",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("missing installed plugin file %s: %v", rel, err)
		}
	}
	mcpRaw, _ := os.ReadFile(filepath.Join(root, "mcp_config.json"))
	if !strings.Contains(string(mcpRaw), `"mcpServers"`) || !strings.Contains(string(mcpRaw), `"arg-luna-telemetry"`) {
		t.Fatalf("unexpected mcp_config.json: %s", mcpRaw)
	}
	uiRaw, _ := os.ReadFile(filepath.Join(root, "sidecars", "luna_studio", "ui.html"))
	if !strings.Contains(string(uiRaw), "/preload.js") || !strings.Contains(string(uiRaw), "Luna Studio") {
		t.Fatalf("unexpected ui.html sidecar bundle")
	}

	agyCfgPath := filepath.Join(dir, ".gemini", "config", "config.json")
	if err := os.MkdirAll(filepath.Dir(agyCfgPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agyCfgPath, []byte(`{"plugins":{"chrome-devtools-plugin":{"enabled":true}},"sidecars":{"arg-luna/luna_studio":{"schemaVersion":1},"swarm/swarm_board":{"schemaVersion":1}},"userSettings":{"theme":"dark"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	changed, err := RegisterInAntigravityConfig(agyCfgPath, true, false)
	if err != nil || !changed {
		t.Fatalf("Register enable failed: changed=%v err=%v", changed, err)
	}
	rawCfg, _ := os.ReadFile(agyCfgPath)
	if !strings.Contains(string(rawCfg), `"arg-luna"`) || !strings.Contains(string(rawCfg), `"chrome-devtools-plugin"`) || !strings.Contains(string(rawCfg), `"userSettings"`) {
		t.Fatalf("registration mutated unrelated keys: %s", rawCfg)
	}
	changedOff, err := RegisterInAntigravityConfig(agyCfgPath, false, false)
	if err != nil || !changedOff {
		t.Fatalf("Register disable failed: changed=%v err=%v", changedOff, err)
	}
	rawCfgOff, _ := os.ReadFile(agyCfgPath)
	if strings.Contains(string(rawCfgOff), `"arg-luna"`) || strings.Contains(string(rawCfgOff), `"arg-luna/luna_studio"`) || !strings.Contains(string(rawCfgOff), `"chrome-devtools-plugin"`) || !strings.Contains(string(rawCfgOff), `"swarm/swarm_board"`) {
		t.Fatalf("unregister failed: %s", rawCfgOff)
	}

	if _, err := Uninstall(root, true); err != nil {
		t.Fatalf("dry uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "plugin.json")); err != nil {
		t.Fatalf("dry uninstall removed manifest: %v", err)
	}
	if _, err := Uninstall(root, false); err != nil {
		t.Fatalf("apply uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "plugin.json")); !os.IsNotExist(err) {
		t.Fatalf("expected plugin.json removed after uninstall")
	}
}
