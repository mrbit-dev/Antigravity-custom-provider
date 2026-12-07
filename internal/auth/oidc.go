package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type IDClaims struct {
	Subject string
	Issuer  string
	Email   string
	Nonce   string
	Expiry  time.Time
	Raw     map[string]any
}

type JWKSVerifier struct {
	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
	maxAge  time.Duration
	client  *http.Client
}

func NewJWKSVerifier(client *http.Client, maxAge time.Duration) *JWKSVerifier {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	if maxAge <= 0 {
		maxAge = 10 * time.Minute
	}
	return &JWKSVerifier{keys: map[string]*rsa.PublicKey{}, maxAge: maxAge, client: client}
}

func (v *JWKSVerifier) VerifyIDToken(ctx context.Context, rawToken, jwksURL, issuer, audience, nonce string) (IDClaims, error) {
	parts := strings.Split(rawToken, ".")
	if len(parts) != 3 {
		return IDClaims{}, fmt.Errorf("invalid ID token")
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := decodeJWTPart(parts[0], &header); err != nil || header.Alg != "RS256" || header.Kid == "" {
		return IDClaims{}, fmt.Errorf("unsupported ID token header")
	}
	var claims map[string]any
	if err := decodeJWTPart(parts[1], &claims); err != nil {
		return IDClaims{}, fmt.Errorf("invalid ID token claims")
	}
	key, err := v.key(ctx, jwksURL, header.Kid)
	if err != nil {
		return IDClaims{}, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return IDClaims{}, fmt.Errorf("invalid ID token signature")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], sig); err != nil {
		return IDClaims{}, fmt.Errorf("invalid ID token signature")
	}
	return validateClaims(claims, issuer, audience, nonce, time.Now())
}

func (v *JWKSVerifier) key(ctx context.Context, rawURL, kid string) (*rsa.PublicKey, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" || u.User != nil {
		return nil, fmt.Errorf("invalid JWKS URL")
	}
	if u.Scheme != "https" {
		host := strings.ToLower(u.Hostname())
		if host != "127.0.0.1" && host != "localhost" && host != "::1" {
			return nil, fmt.Errorf("JWKS URL must use HTTPS")
		}
	}
	v.mu.Lock()
	if key := v.keys[kid]; key != nil && time.Since(v.fetched) < v.maxAge {
		v.mu.Unlock()
		return key, nil
	}
	v.mu.Unlock()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := v.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("JWKS request failed: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	var document struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			Alg string `json:"alg"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(body, &document); err != nil {
		return nil, fmt.Errorf("invalid JWKS: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, item := range document.Keys {
		if item.Kid == "" || item.Kty != "RSA" || (item.Alg != "" && item.Alg != "RS256") || item.N == "" || item.E == "" {
			continue
		}
		n, err := base64.RawURLEncoding.DecodeString(item.N)
		if err != nil {
			continue
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(item.E)
		if err != nil || len(eBytes) == 0 || len(eBytes) > 4 {
			continue
		}
		e := 0
		for _, b := range eBytes {
			e = e<<8 | int(b)
		}
		if e < 3 {
			continue
		}
		keys[item.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: e}
	}
	v.mu.Lock()
	v.keys = keys
	v.fetched = time.Now()
	key := v.keys[kid]
	v.mu.Unlock()
	if key == nil {
		return nil, fmt.Errorf("JWKS key not found")
	}
	return key, nil
}

func validateClaims(claims map[string]any, issuer, audience, nonce string, now time.Time) (IDClaims, error) {
	iss, _ := claims["iss"].(string)
	sub, _ := claims["sub"].(string)
	if issuer == "" || iss != issuer || sub == "" {
		return IDClaims{}, fmt.Errorf("invalid ID token issuer or subject")
	}
	if !hasAudience(claims["aud"], audience) {
		return IDClaims{}, fmt.Errorf("invalid ID token audience")
	}
	exp, ok := numberClaim(claims["exp"])
	if !ok || !now.Before(time.Unix(int64(exp), 0)) {
		return IDClaims{}, fmt.Errorf("ID token is expired")
	}
	if nbf, ok := numberClaim(claims["nbf"]); ok && now.Add(30*time.Second).Before(time.Unix(int64(nbf), 0)) {
		return IDClaims{}, fmt.Errorf("ID token is not active")
	}
	tokenNonce, _ := claims["nonce"].(string)
	if nonce != "" && tokenNonce != nonce {
		return IDClaims{}, fmt.Errorf("ID token nonce mismatch")
	}
	email, _ := claims["email"].(string)
	return IDClaims{Subject: sub, Issuer: iss, Email: email, Nonce: tokenNonce, Expiry: time.Unix(int64(exp), 0), Raw: claims}, nil
}

func hasAudience(value any, want string) bool {
	if want == "" {
		return false
	}
	if one, ok := value.(string); ok {
		return one == want
	}
	many, ok := value.([]any)
	if !ok {
		return false
	}
	for _, item := range many {
		if value, ok := item.(string); ok && value == want {
			return true
		}
	}
	return false
}

func numberClaim(value any) (float64, bool) {
	n, ok := value.(float64)
	return n, ok
}

func decodeJWTPart(part string, value any) error {
	data, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}
