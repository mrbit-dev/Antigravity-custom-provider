package mcp

import (
	"arg-luna/internal/config"
	"bytes"
	"strings"
	"testing"
)

func TestServeListsReadOnlyTools(t *testing.T) {
	var out bytes.Buffer
	err := Serve(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`+"\n"), &out, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, tool := range []string{"arg_luna_status", "arg_luna_stats", "arg_luna_routes", "byom_status", "byom_stats", "byom_routes"} {
		if !strings.Contains(s, tool) {
			t.Fatalf("missing tool %q in %s", tool, s)
		}
	}
}

func TestServeSupportsByomAliases(t *testing.T) {
	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{
		{ID: "ollama", API: "openai", BaseURL: "http://127.0.0.1:11434/v1", Enabled: true, Models: []config.ModelConfig{{ID: "llama3.2", Enabled: true}}},
	}
	var out bytes.Buffer
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"byom_status"}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"byom_stats"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"byom_routes"}}`,
	}, "\n") + "\n"
	if err := Serve(strings.NewReader(in), &out, cfg); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "service=arg-luna") || !strings.Contains(s, "enabled=1") || !strings.Contains(s, "ollama/llama3.2") {
		t.Fatalf("unexpected alias output: %s", s)
	}
}
func TestServeRejectsInvalidJSONRPC(t *testing.T) {
	var out bytes.Buffer
	if err := Serve(strings.NewReader(`{"jsonrpc":"1.0","id":1,"method":"ping"}`+"\n"), &out, config.Default()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "invalid Request") {
		t.Fatalf("unexpected %s", out.String())
	}
}

func TestServeNotificationHasNoResponse(t *testing.T) {
	var out bytes.Buffer
	if err := Serve(strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"), &out, config.Default()); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("notification response = %s", out.String())
	}
}

func TestServeRejectsUnknownMethod(t *testing.T) {
	var out bytes.Buffer
	err := Serve(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"nope"}`+"\n"), &out, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "method not found") {
		t.Fatalf("unexpected %s", out.String())
	}
}
