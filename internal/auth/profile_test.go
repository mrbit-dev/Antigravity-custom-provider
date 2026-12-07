package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOAuthProfileUsesConfiguredEndpoints(t *testing.T) {
	profile := OAuthProfile{Name: "fake", Authorization: "https://issuer.test/authorize", Token: "http://127.0.0.1/token", JWKS: "http://127.0.0.1/jwks", Issuer: "https://issuer.test", Audience: "client", ClientID: "client", RedirectURI: "http://127.0.0.1/callback"}
	pkce, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := profile.Start(pkce); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"a","expires_in":3600}`))
	}))
	defer server.Close()
	profile.Token = server.URL
	if _, err := profile.Exchange(context.Background(), server.Client(), "code", pkce); err != nil {
		t.Fatal(err)
	}
}
