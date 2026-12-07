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
	if !strings.Contains(out.String(), "arg_luna_status") || !strings.Contains(out.String(), "arg_luna_routes") {
		t.Fatalf("unexpected %s", out.String())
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
