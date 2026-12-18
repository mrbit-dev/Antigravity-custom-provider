package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	TokenType    string    `json:"token_type,omitempty"`
	ExpiresAt    time.Time `json:"expires_at,omitempty"`
	Scope        string    `json:"scope,omitempty"`
}

func (t Token) Valid(now time.Time) bool {
	return t.AccessToken != "" && (t.ExpiresAt.IsZero() || now.Before(t.ExpiresAt.Add(-30*time.Second)))
}

type TokenStore interface {
	Load(context.Context, string) (Token, error)
	Save(context.Context, string, Token) error
	Delete(context.Context, string) error
}

type MemoryStore struct {
	mu     sync.RWMutex
	tokens map[string]Token
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{tokens: map[string]Token{}} }
func (s *MemoryStore) Load(ctx context.Context, id string) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tokens[id]
	if !ok {
		return Token{}, fmt.Errorf("token not found")
	}
	return t, nil
}
func (s *MemoryStore) Save(ctx context.Context, id string, t Token) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" || strings.TrimSpace(t.AccessToken) == "" {
		return fmt.Errorf("token id and access token are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[id] = t
	return nil
}
func (s *MemoryStore) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tokens, id)
	return nil
}

type PKCE struct {
	Verifier  string
	Challenge string
	State     string
	Nonce     string
}

func NewPKCE() (PKCE, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return PKCE{}, err
	}
	v := base64.RawURLEncoding.EncodeToString(raw)
	state := make([]byte, 24)
	if _, err := rand.Read(state); err != nil {
		return PKCE{}, err
	}
	nonce := make([]byte, 24)
	if _, err := rand.Read(nonce); err != nil {
		return PKCE{}, err
	}
	sum := sha256.Sum256([]byte(v))
	return PKCE{Verifier: v, Challenge: base64.RawURLEncoding.EncodeToString(sum[:]), State: base64.RawURLEncoding.EncodeToString(state), Nonce: base64.RawURLEncoding.EncodeToString(nonce)}, nil
}

func (p PKCE) AuthorizeURL(raw string, clientID, redirectURI string, scopes []string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", fmt.Errorf("authorization endpoint must be HTTPS")
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("code_challenge", p.Challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", p.State)
	if p.Nonce != "" {
		q.Set("nonce", p.Nonce)
	}
	q.Set("scope", strings.Join(scopes, " "))
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func ValidateCallback(p PKCE, state, nonce string) error {
	if p.State == "" || state == "" || state != p.State {
		return fmt.Errorf("oauth state mismatch")
	}
	if p.Nonce != "" && nonce != p.Nonce {
		return fmt.Errorf("oauth nonce mismatch")
	}
	return nil
}

func validateTokenEndpoint(endpoint string) error {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return fmt.Errorf("token endpoint must be HTTPS or local development")
	}
	if u.Scheme != "https" {
		host := strings.ToLower(u.Hostname())
		if u.Scheme != "http" || (host != "127.0.0.1" && host != "localhost" && host != "::1") {
			return fmt.Errorf("token endpoint must be HTTPS or local development")
		}
	}
	return nil
}

func ExchangeCode(ctx context.Context, client *http.Client, endpoint, clientID, redirectURI, code string, p PKCE) (Token, error) {
	if p.Verifier == "" || code == "" || clientID == "" {
		return Token{}, fmt.Errorf("oauth code exchange parameters are incomplete")
	}
	form := url.Values{"grant_type": {"authorization_code"}, "client_id": {clientID}, "redirect_uri": {redirectURI}, "code": {code}, "code_verifier": {p.Verifier}}
	return postTokenForm(ctx, client, endpoint, form)
}

// RefreshAccessToken exchanges a refresh_token for a new access token.
func RefreshAccessToken(ctx context.Context, client *http.Client, endpoint, clientID, refreshToken string) (Token, error) {
	if clientID == "" || refreshToken == "" {
		return Token{}, fmt.Errorf("oauth refresh parameters are incomplete")
	}
	form := url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID}, "refresh_token": {refreshToken}}
	return postTokenForm(ctx, client, endpoint, form)
}

func postTokenForm(ctx context.Context, client *http.Client, endpoint string, form url.Values) (Token, error) {
	if client == nil {
		client = http.DefaultClient
	}
	if err := validateTokenEndpoint(endpoint); err != nil {
		return Token{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return Token{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Token{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Token{}, fmt.Errorf("oauth token exchange failed: %s", safeStatus(resp.StatusCode))
	}
	var t Token
	if err := json.Unmarshal(body, &t); err != nil {
		return Token{}, fmt.Errorf("invalid oauth token response: %w", err)
	}
	if t.AccessToken == "" {
		return Token{}, fmt.Errorf("oauth token response has no access token")
	}
	if t.ExpiresAt.IsZero() {
		var aux struct {
			ExpiresIn int `json:"expires_in"`
		}
		if json.Unmarshal(body, &aux) == nil && aux.ExpiresIn > 0 {
			t.ExpiresAt = time.Now().Add(time.Duration(aux.ExpiresIn) * time.Second)
		}
	}
	return t, nil
}

func safeStatus(code int) string { return fmt.Sprintf("HTTP %d", code) }
