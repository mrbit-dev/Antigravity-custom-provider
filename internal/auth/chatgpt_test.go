package auth

import (
	"arg-luna/internal/config"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestChatGPTAuthorizeURLAndJWTClaims(t *testing.T) {
	cfg := DefaultChatGPTAuthConfig()
	pkce, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	rawURL, err := ChatGPTAuthorizeURL(cfg, pkce)
	if err != nil {
		t.Fatalf("ChatGPTAuthorizeURL: %v", err)
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("client_id") != DefaultChatGPTClientID || q.Get("code_challenge_method") != "S256" {
		t.Fatalf("unexpected authorize query: %v", q)
	}
	if q.Get("id_token_add_organizations") != "true" || q.Get("codex_cli_simplified_flow") != "true" || q.Get("originator") != "codex_cli_rs" {
		t.Fatalf("missing simplified flow params: %v", q)
	}

	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"User@Example.com","https://api.openai.com/auth":{"chatgpt_account_id":"acct_99","chatgpt_plan_type":"plus"}}`))
	jwt := "eyJhbGciOiJSUzI1NiJ9." + payload + ".sig"
	email, acctID, plan := ParseChatGPTJWTClaims(jwt)
	if email != "User@Example.com" || acctID != "acct_99" || plan != "plus" {
		t.Fatalf("unexpected claims: email=%q acct=%q plan=%q", email, acctID, plan)
	}

	next, meta, _, _, _ := ApplyChatGPTLoginConfig(config.Default(), cfg, Token{AccessToken: jwt})
	if meta.Provider != "chatgpt" || meta.Plan != "plus" || !strings.HasPrefix(meta.ID, "chatgpt-user-example-com") {
		t.Fatalf("unexpected account metadata: %#v", meta)
	}
	if len(next.Providers) != 1 || next.Providers[0].ID != "chatgpt" || len(next.Providers[0].Models) < 3 {
		t.Fatalf("expected chatgpt provider auto-configured, got %#v", next.Providers)
	}
}

func TestFetchChatGPTModelsParsesCodexCatalogAndSkipsHidden(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("ChatGPT-Account-Id") != "acct_99" {
			t.Fatalf("missing ChatGPT-Account-Id header: %q", r.Header.Get("ChatGPT-Account-Id"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"models":[{"slug":"gpt-5.4","display_name":"GPT 5.4","context_window":272000,"visibility":"list"},{"slug":"hidden-internal","visibility":"hide"}]}`))
	}))
	defer srv.Close()

	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"u@example.com","https://api.openai.com/auth":{"chatgpt_account_id":"acct_99","chatgpt_plan_type":"plus"}}`))
	tok := Token{AccessToken: "eyJhbGciOiJSUzI1NiJ9." + payload + ".sig"}
	models, err := FetchChatGPTModels(context.Background(), srv.Client(), srv.URL, tok)
	if err != nil {
		t.Fatalf("FetchChatGPTModels: %v", err)
	}
	if len(models) != 1 || models[0].ID != "gpt-5.4" || models[0].ContextWindow != 272000 {
		t.Fatalf("unexpected fetched models: %#v", models)
	}
}

func TestOpenBrowserRejectsNonHTTPS(t *testing.T) {
	for _, bad := range []string{"http://example.com", "javascript:alert(1)", "file:///C:/Windows/calc.exe", ""} {
		if err := OpenBrowser(bad); err == nil {
			t.Fatalf("expected error for non-https URL %q", bad)
		}
	}
}
