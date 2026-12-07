package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPKCEExchangeDoesNotExposeSecrets(t *testing.T) {
	p, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	if p.Verifier == p.Challenge || p.State == "" {
		t.Fatal("invalid pkce")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			t.Fatal(r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("code_verifier") != p.Verifier {
			t.Fatal("verifier missing")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"a","refresh_token":"r","expires_in":3600}`))
	}))
	defer srv.Close()
	tok, err := ExchangeCode(context.Background(), srv.Client(), srv.URL+"/token", "client", "http://127.0.0.1/cb", "code", p)
	if err != nil {
		t.Fatal(err)
	}
	if !tok.Valid(time.Now()) || strings.Contains(tok.AccessToken, p.Verifier) {
		t.Fatal("bad token")
	}
}
func TestPoolCooldown(t *testing.T) {
	now := time.Now()
	p := NewPool([]Account{{ID: "a", Enabled: true, Token: Token{AccessToken: "x"}}}, FillFirst, 0)
	if _, err := p.Select(now); err != nil {
		t.Fatal(err)
	}
	p.Cooldown("a", time.Minute, now)
	if _, err := p.Select(now); err == nil {
		t.Fatal("expected exhaustion")
	}
}
