package cloudcode

import (
	"arg-luna/internal/config"
	"strings"
	"testing"
)

func TestTransformExperimentsPreservesUnknownFields(t *testing.T) {
	out, err := TransformExperiments([]byte(`{"experiments":[{"name":"native"}],"unknown":{"keep":true}}`), config.Default())
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "native") || !strings.Contains(s, "arg-luna") || !strings.Contains(s, "keep") {
		t.Fatalf("%s", s)
	}
}

func TestTransformConfigInjectsModels(t *testing.T) {
	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{ID: "p", Enabled: true, Models: []config.ModelConfig{{ID: "demo", Alias: "fast", Enabled: true}}}}
	out, err := TransformConfig([]byte(`{"models":[{"name":"native"}],"native":7}`), cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "native") || !strings.Contains(s, "arg-luna/fast") || !strings.Contains(s, "7") {
		t.Fatalf("%s", s)
	}
}
