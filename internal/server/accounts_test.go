package server

import (
	"arg-luna/internal/auth"
	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAccountsStatusAuthModesAndRedaction(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")

	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	s.accounts = auth.NewPool([]auth.Account{{
		ID:             "acct-1",
		Provider:       "fake",
		Email:          "person@example.test",
		Enabled:        true,
		Token:          auth.Token{AccessToken: "access-secret", RefreshToken: "refresh-secret"},
		QuotaRemaining: ptrInt64(3),
		QuotaResetAt:   time.Unix(100, 0),
	}}, auth.FillFirst, 0)

	// Loopback without token succeeds (UX mode) and stays redacted.
	request := httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Origin", "http://127.0.0.1:24180")
	response := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "access-secret") || strings.Contains(response.Body.String(), "refresh-secret") {
		t.Fatalf("loopback status=%d body=%s", response.Code, response.Body.String())
	}

	// Foreign origin on loopback is blocked (CSRF protection).
	request = httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Origin", "https://evil.example")
	response = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("foreign origin status=%d", response.Code)
	}

	// Non-loopback without token is forbidden.
	request = httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.RemoteAddr = "192.0.2.1:12345"
	response = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("non-loopback status=%d", response.Code)
	}

	// Strict opt-in mode disables tokenless admin endpoints.
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "1")
	request = httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.RemoteAddr = "127.0.0.1:12345"
	response = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("strict mode without token status=%d", response.Code)
	}

	// Explicit token enforces Bearer auth.
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "admin-secret")
	request = httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Authorization", "Bearer wrong")
	response = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token status=%d", response.Code)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Authorization", "Bearer admin-secret")
	response = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), "access-secret") || strings.Contains(response.Body.String(), "refresh-secret") {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "acct-1") || !strings.Contains(response.Body.String(), "quotaRemaining") {
		t.Fatalf("metadata missing: %s", response.Body.String())
	}
}

func TestAccountsCRUDStrategyOAuthAnd429Failover(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("ARG_LUNA_CONFIG", cfgPath)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer tok-primary" {
			w.Header().Set("Retry-After", "10")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limit"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(protocol.ChatResponse{
			ID:      "ok-1",
			Model:   "demo-model",
			Choices: []protocol.Choice{{Index: 0, Message: protocol.Message{Role: "assistant", Content: []protocol.ContentPart{{Type: "text", Text: "failover ok"}}}, FinishReason: "stop"}},
		})
	}))
	defer upstream.Close()

	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{
		ID:      "pool-openai",
		API:     "openai",
		BaseURL: upstream.URL + "/v1",
		Enabled: true,
		Models:  []config.ModelConfig{{ID: "demo-model", Enabled: true}},
	}}
	cfg.Accounts.OAuthProfiles = []config.OAuthProfileConfig{{
		Name:          "codex",
		Provider:      "pool-openai",
		Authorization: "https://auth.example.test/authorize",
		Token:         "https://auth.example.test/token",
		Issuer:        "https://auth.example.test",
		Audience:      "cid",
		ClientID:      "cid",
		RedirectURI:   "http://127.0.0.1:1455/callback",
		Scopes:        []string{"openid"},
	}}
	r, err := router.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	if err := s.configStore().Save(cfg); err != nil {
		t.Fatal(err)
	}

	postLoopback := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		rec := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(rec, req)
		return rec
	}

	// Add two pooled accounts; tokens must NOT appear in config.json.
	if rec := postLoopback("/api/v1/accounts", `{"id":"acct-1","provider":"pool-openai","email":"p1@example.test","plan":"pro","priority":10,"accessToken":"tok-primary"}`); rec.Code != http.StatusOK {
		t.Fatalf("add acct-1: %d %s", rec.Code, rec.Body.String())
	}
	if rec := postLoopback("/api/v1/accounts", `{"id":"acct-2","provider":"pool-openai","email":"p2@example.test","plan":"plus","priority":1,"accessToken":"tok-backup"}`); rec.Code != http.StatusOK {
		t.Fatalf("add acct-2: %d %s", rec.Code, rec.Body.String())
	}
	rawCfg, _ := os.ReadFile(cfgPath)
	if strings.Contains(string(rawCfg), "tok-primary") || strings.Contains(string(rawCfg), "tok-backup") {
		t.Fatalf("raw token leaked into config.json: %s", rawCfg)
	}

	// First request hits acct-1 (429), triggers cooldown, and router retries onto acct-2!
	chatRec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(chatRec, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"demo-model","messages":[{"role":"user","content":"hi"}]}`)))
	if chatRec.Code != http.StatusOK || !strings.Contains(chatRec.Body.String(), "failover ok") {
		t.Fatalf("expected 429 failover success, got %d %s", chatRec.Code, chatRec.Body.String())
	}

	// Update strategy, start OAuth, reset cooldowns, and delete one account.
	if rec := postLoopback("/api/v1/accounts/strategy", `{"strategy":"round-robin","stickySec":15,"cooldownSec":45}`); rec.Code != http.StatusOK {
		t.Fatalf("strategy: %d %s", rec.Code, rec.Body.String())
	}
	if rec := postLoopback("/api/v1/accounts/oauth/start", `{"profile":"codex"}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "code_challenge_method=S256") {
		t.Fatalf("oauth start: %d %s", rec.Code, rec.Body.String())
	}
	if rec := postLoopback("/api/v1/accounts/reset", `{"id":"acct-1"}`); rec.Code != http.StatusOK {
		t.Fatalf("reset: %d %s", rec.Code, rec.Body.String())
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/accounts/acct-2", nil)
	delReq.RemoteAddr = "127.0.0.1:12345"
	delRec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK || strings.Contains(delRec.Body.String(), "acct-2") && !strings.Contains(delRec.Body.String(), `"deleted":"acct-2"`) {
		t.Fatalf("delete acct-2: %d %s", delRec.Code, delRec.Body.String())
	}
}

func ptrInt64(value int64) *int64 { return &value }

func TestChatGPTWebOAuthFlow(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	t.Setenv("ARG_LUNA_CONFIG", cfgPath)
	t.Setenv("ARG_LUNA_STORAGE_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cbPort := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	cbURI := fmt.Sprintf("http://127.0.0.1:%d/auth/callback", cbPort)
	t.Setenv("ARG_LUNA_CHATGPT_REDIRECT_URI", cbURI)

	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"oauth@example.test","https://api.openai.com/auth":{"chatgpt_account_id":"acct_web_1","chatgpt_plan_type":"plus"}}`))
	jwtToken := "eyJhbGciOiJSUzI1NiJ9." + payload + ".sig"

	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  jwtToken,
			"refresh_token": "rt-secret-web",
			"token_type":    "Bearer",
			"expires_in":    3600,
		})
	}))
	defer tokenSrv.Close()
	t.Setenv("ARG_LUNA_CHATGPT_TOKEN_URL", tokenSrv.URL)

	cfg := config.Default()
	rt, _ := router.New(cfg)
	s := NewWithStore(cfg, config.NewStore(cfgPath), rt, &telemetry.Store{}, slog.Default())

	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/accounts/chatgpt/login", strings.NewReader(`{"openBrowser":false}`))
	loginReq.RemoteAddr = "127.0.0.1:12345"
	loginRec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("start login: %d %s", loginRec.Code, loginRec.Body.String())
	}
	var startResp struct {
		OK           bool   `json:"ok"`
		Status       string `json:"status"`
		AuthorizeURL string `json:"authorizeUrl"`
		State        string `json:"state"`
		RedirectURI  string `json:"redirectUri"`
	}
	if err := json.Unmarshal(loginRec.Body.Bytes(), &startResp); err != nil {
		t.Fatal(err)
	}
	if !startResp.OK || startResp.Status != "pending" || !strings.Contains(startResp.AuthorizeURL, "code_challenge_method=S256") {
		t.Fatalf("unexpected start response: %+v", startResp)
	}

	// Simulate browser OAuth redirect once loopback listener is ready.
	var cbResp *http.Response
	for i := 0; i < 20; i++ {
		cbResp, err = http.Get(startResp.RedirectURI + "?code=auth-code-123&state=" + url.QueryEscape(startResp.State))
		if err == nil {
			cbResp.Body.Close()
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err != nil || cbResp.StatusCode != http.StatusOK {
		t.Fatalf("callback failed: err=%v resp=%+v", err, cbResp)
	}

	var statusResp struct {
		Status    string `json:"status"`
		Email     string `json:"email"`
		Plan      string `json:"plan"`
		AccountID string `json:"accountId"`
		Error     string `json:"error"`
	}
	for i := 0; i < 40; i++ {
		stReq := httptest.NewRequest(http.MethodGet, "/api/v1/accounts/chatgpt/status", nil)
		stReq.RemoteAddr = "127.0.0.1:12345"
		stRec := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(stRec, stReq)
		_ = json.Unmarshal(stRec.Body.Bytes(), &statusResp)
		if statusResp.Status == "completed" || statusResp.Status == "failed" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if statusResp.Status != "completed" || statusResp.Email != "oauth@example.test" || statusResp.Plan != "plus" {
		t.Fatalf("unexpected chatgpt login status: %+v", statusResp)
	}
	rawCfg, _ := os.ReadFile(cfgPath)
	if strings.Contains(string(rawCfg), "rt-secret-web") || !strings.Contains(string(rawCfg), `"chatgpt"`) {
		t.Fatalf("unexpected config persistence: %s", rawCfg)
	}
}
