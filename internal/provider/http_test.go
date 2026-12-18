package provider

import (
	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestAuthHookResolvesAndReports429AndQuota(t *testing.T) {
	var rateLimited string
	var gotQuota int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-ratelimit-remaining-requests", "42")
		if r.Header.Get("Authorization") == "Bearer tok-1" {
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limited"}`))
			return
		}
		json.NewEncoder(w).Encode(protocol.ChatResponse{ID: "c2", Model: "demo", Choices: []protocol.Choice{{Message: protocol.Message{Role: "assistant", Content: []protocol.ContentPart{{Type: "text", Text: "ok"}}}}}})
	}))
	defer srv.Close()

	calls := 0
	hook := &AuthHook{
		Resolve: func(_ context.Context, providerID string) (string, string, bool) {
			calls++
			if calls == 1 {
				return "acct-1", "tok-1", true
			}
			return "acct-2", "tok-2", true
		},
		OnRateLimit: func(accountID string, _ time.Duration) { rateLimited = accountID },
		OnQuota:     func(_ string, rem *int64, _ time.Time) { gotQuota = *rem },
	}
	prov, err := (Factory{Auth: hook}).Build(config.ProviderConfig{
		ID:      "openai",
		API:     "openai",
		BaseURL: srv.URL,
		Enabled: true,
	}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prov.Complete(context.Background(), protocol.ChatRequest{Model: "demo", Messages: []protocol.Message{{Role: "user", Content: []protocol.ContentPart{{Type: "text", Text: "hi"}}}}}); err == nil {
		t.Fatal("expected 429 error on first account")
	}
	if rateLimited != "acct-1" || gotQuota != 42 {
		t.Fatalf("expected cooldown and quota update, got rateLimited=%q quota=%d", rateLimited, gotQuota)
	}
	resp, err := prov.Complete(context.Background(), protocol.ChatRequest{Model: "demo", Messages: []protocol.Message{{Role: "user", Content: []protocol.ContentPart{{Type: "text", Text: "hi"}}}}})
	if err != nil || resp.Choices[0].Message.Content[0].Text != "ok" {
		t.Fatalf("expected second account success: resp=%+v err=%v", resp, err)
	}
}
