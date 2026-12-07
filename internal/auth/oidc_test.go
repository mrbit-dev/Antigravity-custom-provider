package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func jwtPart(value any) string {
	data, _ := json.Marshal(value)
	return base64.RawURLEncoding.EncodeToString(data)
}

func TestJWKSVerifierValidatesIDTokenClaims(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	kid := "test-key"
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"keys":[{"kid":%q,"kty":"RSA","alg":"RS256","n":%q,"e":"AQAB"}]}`, kid, base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes()))
	}))
	defer jwks.Close()
	issuer := "https://issuer.example"
	header := jwtPart(map[string]string{"alg": "RS256", "kid": kid, "typ": "JWT"})
	claims := jwtPart(map[string]any{"iss": issuer, "sub": "user-1", "aud": []string{"client"}, "nonce": "nonce-1", "exp": time.Now().Add(time.Hour).Unix(), "email": "user@example.test"})
	input := header + "." + claims
	digest := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	token := input + "." + base64.RawURLEncoding.EncodeToString(sig)
	verifier := NewJWKSVerifier(jwks.Client(), time.Hour)
	got, err := verifier.VerifyIDToken(context.Background(), token, jwks.URL, issuer, "client", "nonce-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Subject != "user-1" || got.Email != "user@example.test" {
		t.Fatalf("claims = %#v", got)
	}
	if _, err := verifier.VerifyIDToken(context.Background(), token, jwks.URL, issuer, "wrong", "nonce-1"); err == nil {
		t.Fatal("wrong audience accepted")
	}
	if _, err := verifier.VerifyIDToken(context.Background(), token, jwks.URL, issuer, "client", "wrong"); err == nil {
		t.Fatal("wrong nonce accepted")
	}
}

func TestJWKSVerifierRejectsRemoteHTTP(t *testing.T) {
	verifier := NewJWKSVerifier(nil, time.Minute)
	_, err := verifier.VerifyIDToken(context.Background(), strings.Repeat("a", 3), "http://example.test/jwks", "issuer", "aud", "")
	if err == nil {
		t.Fatal("remote HTTP JWKS accepted")
	}
}
