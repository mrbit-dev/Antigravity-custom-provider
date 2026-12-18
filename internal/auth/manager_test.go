package auth

import (
	"arg-luna/internal/config"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestManagerMultiAccountCooldownFailoverAndEncryptedPersistence(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenDefaultTokenStore(dir, "encrypted-file")
	if err != nil {
		t.Fatal(err)
	}
	mgr := NewManager(store, 30*time.Second)

	cfg := config.AccountPoolConfig{
		Strategy:       "fill-first",
		CooldownSec:    30,
		StorageBackend: "encrypted-file",
		Accounts: []config.AccountMetadata{
			{ID: "acct-hi", Provider: "openai", Email: "hi@example.test", Priority: 10, Enabled: true},
			{ID: "acct-lo", Provider: "openai", Email: "lo@example.test", Priority: 1, Enabled: true},
		},
	}
	mgr.SyncFromConfig(context.Background(), cfg)
	if err := mgr.AddAccount(context.Background(), cfg.Accounts[0], Token{AccessToken: "tok-hi"}); err != nil {
		t.Fatal(err)
	}
	if err := mgr.AddAccount(context.Background(), cfg.Accounts[1], Token{AccessToken: "tok-lo"}); err != nil {
		t.Fatal(err)
	}

	// Highest priority account is chosen first.
	id, tok, ok := mgr.ResolveBearer(context.Background(), "openai")
	if !ok || id != "acct-hi" || tok != "tok-hi" {
		t.Fatalf("got id=%q tok=%q ok=%v", id, tok, ok)
	}

	// Simulate HTTP 429 rate limit -> failover to acct-lo.
	mgr.RecordRateLimit("acct-hi", 20*time.Second)
	id, tok, ok = mgr.ResolveBearer(context.Background(), "openai")
	if !ok || id != "acct-lo" || tok != "tok-lo" {
		t.Fatalf("expected failover to acct-lo, got id=%q tok=%q ok=%v", id, tok, ok)
	}

	// Reopen manager from encrypted storage and confirm tokens reload cleanly.
	store2, err := OpenDefaultTokenStore(dir, "encrypted-file")
	if err != nil {
		t.Fatal(err)
	}
	mgr2 := NewManager(store2, 30*time.Second)
	mgr2.SyncFromConfig(context.Background(), cfg)
	id, tok, ok = mgr2.ResolveBearer(context.Background(), "openai")
	if !ok || id != "acct-hi" || tok != "tok-hi" {
		t.Fatalf("reloaded manager got id=%q tok=%q ok=%v", id, tok, ok)
	}
}

func TestManagerRoundRobinAndRefresh(t *testing.T) {
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"access_token":"refreshed-tok","refresh_token":"rot-2","expires_in":3600}`))
	}))
	defer tokenSrv.Close()

	mgr := NewManager(NewMemoryStore(), 30*time.Second)
	cfg := config.AccountPoolConfig{
		Strategy: "round-robin",
		Accounts: []config.AccountMetadata{
			{ID: "a1", Provider: "codex", Enabled: true},
			{ID: "a2", Provider: "codex", Enabled: true},
		},
		OAuthProfiles: []config.OAuthProfileConfig{
			{
				Name:          "codex",
				Provider:      "codex",
				Authorization: "https://auth.example.test/authorize",
				Token:         tokenSrv.URL,
				ClientID:      "cid",
				RedirectURI:   "http://127.0.0.1:1455/callback",
			},
		},
	}
	mgr.SyncFromConfig(context.Background(), cfg)
	_ = mgr.AddAccount(context.Background(), cfg.Accounts[0], Token{AccessToken: "old", RefreshToken: "r1", ExpiresAt: time.Now().Add(-time.Minute)})
	_ = mgr.AddAccount(context.Background(), cfg.Accounts[1], Token{AccessToken: "tok-2"})

	id1, tok1, ok1 := mgr.ResolveBearer(context.Background(), "codex")
	id2, tok2, ok2 := mgr.ResolveBearer(context.Background(), "codex")
	if !ok1 || !ok2 || id1 == id2 {
		t.Fatalf("expected round-robin alternation: (%q,%q,%v) (%q,%q,%v)", id1, tok1, ok1, id2, tok2, ok2)
	}
	if (id1 == "a1" && tok1 != "refreshed-tok") || (id2 == "a1" && tok2 != "refreshed-tok") {
		t.Fatalf("expected refreshed token for a1, got tok1=%q tok2=%q", tok1, tok2)
	}
}

func TestImportAuthJSONAndSymlinkRejection(t *testing.T) {
	dir := t.TempDir()
	authFile := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(authFile, []byte(`{"tokens":{"access_token":"at-1","refresh_token":"rt-1"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	tok, err := ImportAuthJSON(authFile)
	if err != nil || tok.AccessToken != "at-1" || tok.RefreshToken != "rt-1" {
		t.Fatalf("import failed: tok=%+v err=%v", tok, err)
	}

	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(authFile, link); err == nil {
		if _, err := ImportAuthJSON(link); err == nil {
			t.Fatal("expected symlink auth import rejection")
		}
	}
}
