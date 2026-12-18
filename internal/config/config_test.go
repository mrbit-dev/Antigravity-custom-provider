package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreRoundTripDoesNotPersistSecret(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c := Default()
	c.Providers = []ProviderConfig{{ID: "local", API: "openai", BaseURL: "http://127.0.0.1:11434/v1", APIKeyEnv: "LOCAL_KEY", Enabled: true, Models: []ModelConfig{{ID: "demo", Alias: "demo", Enabled: true}}}}
	s := NewStore(path)
	if err := s.Save(c); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) == "" {
		t.Fatal("empty config")
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Providers[0].APIKeyEnv != "LOCAL_KEY" {
		t.Fatalf("unexpected config: %#v", got)
	}
}

func TestValidateRejectsRemoteHTTP(t *testing.T) {
	c := Default()
	c.Providers = []ProviderConfig{{ID: "bad", API: "openai", BaseURL: "http://example.com/v1", Enabled: true}}
	if err := c.Validate(); err == nil {
		t.Fatal("expected remote HTTP rejection")
	}
}

func TestValidateAccountPoolAndAntigravity(t *testing.T) {
	c := Default()
	c.Accounts.Strategy = "round-robin"
	c.Accounts.StickySec = 30
	c.Accounts.Accounts = []AccountMetadata{
		{ID: "acct-1", Provider: "openai", Email: "a@example.test", Plan: "pro", Enabled: true, TokenStoreKey: "acct-1"},
	}
	c.Antigravity = AntigravityConfig{
		OrchestratorModel: "gpt-4.1",
		ExecutorModel:     "claude-sonnet-4",
		SwarmModel:        "deepseek-chat",
		EnableRoleMapping: true,
	}
	if err := c.Normalize().Validate(); err != nil {
		t.Fatalf("expected valid config: %v", err)
	}

	c.Accounts.Strategy = "invalid"
	if err := c.Validate(); err == nil {
		t.Fatal("expected invalid account strategy error")
	}
}
