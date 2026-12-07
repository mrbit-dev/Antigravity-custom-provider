package server

import (
	"arg-luna/internal/config"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCloudCodeJSONResponseLimit(t *testing.T) {
	oldUpstream := os.Getenv("ARG_LUNA_CLOUDCODE_UPSTREAM")
	oldToken := os.Getenv("ARG_LUNA_ADMIN_TOKEN")
	t.Cleanup(func() {
		_ = os.Setenv("ARG_LUNA_CLOUDCODE_UPSTREAM", oldUpstream)
		_ = os.Setenv("ARG_LUNA_ADMIN_TOKEN", oldToken)
	})
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"models":[],"padding":"too-large"}`))
	}))
	defer upstream.Close()
	_ = os.Setenv("ARG_LUNA_CLOUDCODE_UPSTREAM", upstream.URL)
	_ = os.Setenv("ARG_LUNA_ADMIN_TOKEN", "secret")
	cfg := config.Default()
	cfg.Server.MaxBodyBytes = 16
	r, err := router.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	// Use the test server's transport so the self-signed fixture is trusted.
	s.cloudClient = upstream.Client()
	req := httptest.NewRequest(http.MethodGet, "/v1internal/fetchAvailableModels", strings.NewReader(""))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "exceeds") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
