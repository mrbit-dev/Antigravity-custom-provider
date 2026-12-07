package provider

import (
	"arg-luna/internal/protocol"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResponsesProviderUsesResponsesEndpoint(t *testing.T) {
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(protocol.ResponsesResponse{ID: "resp1", Model: "demo", Output: []protocol.ResponsesItem{{Type: "message", Role: "assistant", Content: []protocol.ResponsesContent{{Type: "output_text", Text: "ok"}}}}})
	}))
	defer server.Close()
	p := NewHTTP("p", server.URL, "key", "openai-responses", 10)
	out, err := p.Complete(context.Background(), protocol.ChatRequest{Model: "demo", Messages: []protocol.Message{{Role: "user", Content: []protocol.ContentPart{{Type: "text", Text: "hi"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if path != "/responses" {
		t.Fatalf("path %q", path)
	}
	if out.Choices[0].Message.Content[0].Text != "ok" {
		t.Fatalf("response %#v", out)
	}
}
func TestAnthropicProviderHeadersAndBody(t *testing.T) {
	var body string
	var gotKey, gotVersion string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, r.ContentLength)
		r.Body.Read(b)
		body = string(b)
		gotKey = r.Header.Get("x-api-key")
		gotVersion = r.Header.Get("anthropic-version")
		json.NewEncoder(w).Encode(protocol.AnthropicResponse{ID: "m1", Model: "demo", Content: []protocol.AnthropicContent{{Type: "text", Text: "ok"}}})
	}))
	defer server.Close()
	p := NewHTTP("p", server.URL, "secret", "anthropic", 10)
	_, err := p.Complete(context.Background(), protocol.ChatRequest{Model: "demo", MaxTokens: 10, Messages: []protocol.Message{{Role: "user", Content: []protocol.ContentPart{{Type: "text", Text: "hi"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if gotKey != "secret" || gotVersion != "2023-06-01" {
		t.Fatalf("headers key=%q version=%q", gotKey, gotVersion)
	}
	if !strings.Contains(body, "input_schema") && !strings.Contains(body, "messages") {
		t.Fatalf("unexpected body %s", body)
	}
}
