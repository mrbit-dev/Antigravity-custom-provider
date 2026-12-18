package router

import (
	"arg-luna/internal/config"
	"testing"
)

func TestParseModelSpec(t *testing.T) {
	cases := []struct {
		in         string
		wantModel  string
		wantEffort string
	}{
		{"sona-hermes-model", "sona-hermes-model", ""},
		{"models/arg-luna/sona-hermes-model@high", "sona-hermes-model", "high"},
		{"arg-luna/p2/shared-model@ultra", "p2/shared-model", "ultra"},
		{"p1/gpt-5@medium", "p1/gpt-5", "medium"},
		{"user@example.com", "user@example.com", ""},
	}
	for _, tc := range cases {
		m, e := ParseModelSpec(tc.in)
		if m != tc.wantModel || e != tc.wantEffort {
			t.Errorf("ParseModelSpec(%q) = (%q, %q), want (%q, %q)", tc.in, m, e, tc.wantModel, tc.wantEffort)
		}
	}
}

func TestRouterSupportsPrefixEffortAndQualifiedProvider(t *testing.T) {
	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{
		{
			ID: "p1", API: "openai-compatible", BaseURL: "https://one.example.com/v1", Enabled: true,
			Models: []config.ModelConfig{{ID: "shared-model", Alias: "shared-one", Enabled: true}},
		},
		{
			ID: "p2", API: "openai-compatible", BaseURL: "https://two.example.com/v1", Enabled: true,
			Models: []config.ModelConfig{{ID: "shared-model", Alias: "shared-two", Enabled: true}},
		},
	}
	r, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.ResolveModel("models/arg-luna/shared-one@high"); got != "shared-one" {
		t.Fatalf("ResolveModel = %q, want shared-one", got)
	}
	if got := r.ProviderFor("p2/shared-model@low"); got != "p2" {
		t.Fatalf("ProviderFor(p2/shared-model@low) = %q, want p2", got)
	}
}
