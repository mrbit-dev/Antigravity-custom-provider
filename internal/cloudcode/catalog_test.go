package cloudcode

import (
	"arg-luna/internal/config"
	"strings"
	"testing"
)

func TestInjectModelsPreservesNative(t *testing.T) {
	c := config.Default()
	c.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Alias: "fast", Enabled: true}}}}
	b, err := TransformJSON([]byte(`{"models":[{"name":"native/x"}]}`), c)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "native/x") || !strings.Contains(s, "arg-luna/fast") {
		t.Fatalf("%s", s)
	}
	if !strings.Contains(s, "arg-luna") {
		t.Fatalf("missing source metadata: %s", s)
	}
}
