package cloudcode

import (
	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"strings"
	"testing"
)

func TestTransformExperimentsPreservesUnknownFields(t *testing.T) {
	out, err := TransformExperiments([]byte(`{"experiments":[{"name":"native"}],"unknown":{"keep":true}}`), config.Default())
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "native") || !strings.Contains(s, "arg-luna") || !strings.Contains(s, "keep") {
		t.Fatalf("%s", s)
	}
}

func TestTransformConfigInjectsModels(t *testing.T) {
	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Alias: "fast", Enabled: true}}}}
	out, err := TransformConfig([]byte(`{"models":[{"name":"native"}],"native":7}`), cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "native") || !strings.Contains(s, "arg-luna/fast") || !strings.Contains(s, "7") {
		t.Fatalf("%s", s)
	}
}

func TestTransformExperimentsAndConfigFlagsInjectRoles(t *testing.T) {
	cfg := config.Default()
	cfg.Antigravity.UnlockOrchestrator = true
	cfg.Antigravity.ExtraOrchestrators = []string{"gemini-2.5-flash"}
	cfg.Providers = []config.ProviderConfig{{
		ID:      "p",
		Enabled: true,
		Models:  []config.ModelConfig{{ID: "sona-hermes-model", Enabled: true}},
	}}

	expBody := []byte(`{"experimentIds":[1],"flags":[{"name":"orchestrator-model-roles","stringValue":"{\"orchestrators\":[\"gemini-native\"],\"executors\":[\"gemini-exec\"]}"}]}`)
	expOut, err := TransformExperiments(expBody, cfg)
	if err != nil {
		t.Fatal(err)
	}
	var expDoc map[string]any
	_ = json.Unmarshal(expOut, &expDoc)
	flagStr := expDoc["flags"].([]any)[0].(map[string]any)["stringValue"].(string)
	var roles struct {
		Orchestrators []string `json:"orchestrators"`
		Executors     []string `json:"executors"`
	}
	if err := json.Unmarshal([]byte(flagStr), &roles); err != nil {
		t.Fatal(err)
	}
	if roles.Orchestrators[0] != "arg-luna/sona-hermes-model" || roles.Orchestrators[len(roles.Orchestrators)-1] != "gemini-2.5-flash" {
		t.Fatalf("unexpected orchestrators: %v", roles.Orchestrators)
	}
	if roles.Executors[0] != "arg-luna/sona-hermes-model" {
		t.Fatalf("unexpected executors: %v", roles.Executors)
	}

	cfgBody := []byte(`{"experimentConfig":{"experimentFlags":[{"name":"orchestrator-model-roles","stringValue":"{\"orchestrators\":[\"gemini-native\"],\"executors\":[\"gemini-exec\"]}"}]}}`)
	cfg.Antigravity.UnlockOrchestrator = false
	cfgOut, err := TransformConfig(cfgBody, cfg)
	if err != nil {
		t.Fatal(err)
	}
	var cfgDoc map[string]any
	_ = json.Unmarshal(cfgOut, &cfgDoc)
	cfgFlagStr := cfgDoc["experimentConfig"].(map[string]any)["experimentFlags"].([]any)[0].(map[string]any)["stringValue"].(string)
	roles.Orchestrators, roles.Executors = nil, nil
	_ = json.Unmarshal([]byte(cfgFlagStr), &roles)
	if roles.Orchestrators[0] != "gemini-native" || roles.Orchestrators[1] != "arg-luna/sona-hermes-model" {
		t.Fatalf("when unlock=false, arg-luna should append after native: %v", roles.Orchestrators)
	}
}

func TestSanitizeRequestBodyPlainAndGzip(t *testing.T) {
	const synthetic = "YWd5LW9wZW5haS1yZWFzb25pbmctdjE6ZXhhbXBsZQ==" // agy-openai-reasoning-v1:example
	plain := []byte(`{"request":{"contents":[{"role":"model","parts":[{"functionCall":{"name":"run"},"thoughtSignature":"` + synthetic + `"},{"text":"ponder","thoughtSignature":"` + synthetic + `"}]}]}}`)

	var compressed bytes.Buffer
	gz := gzip.NewWriter(&compressed)
	_, _ = gz.Write(plain)
	_ = gz.Close()

	out, stripped, modified := SanitizeRequestBody(compressed.Bytes(), "gzip")
	if !stripped || !modified {
		t.Fatalf("expected stripped=true modified=true, got stripped=%v modified=%v", stripped, modified)
	}
	if bytes.Contains(out, []byte(synthetic)) || !bytes.Contains(out, []byte(protocol.PlaceholderThoughtSignature)) {
		t.Fatalf("sanitized body wrong: %s", out)
	}

	// Native signature untouched byte-for-byte
	native := []byte(` { "parts": [{"thoughtSignature":"native-google-signature"}] } `)
	outNat, strippedNat, modNat := SanitizeRequestBody(native, "")
	if strippedNat || modNat || !bytes.Equal(outNat, native) {
		t.Fatalf("native body mutated: stripped=%v mod=%v out=%s", strippedNat, modNat, outNat)
	}
}
