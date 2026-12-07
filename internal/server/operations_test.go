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

func TestOperationalEndpointsAreAdminGated(t *testing.T) {
	old := os.Getenv("ARG_LUNA_ADMIN_TOKEN")
	t.Cleanup(func() { _ = os.Setenv("ARG_LUNA_ADMIN_TOKEN", old) })
	r, _ := router.New(config.Default())
	s := New(config.Default(), r, &telemetry.Store{}, slog.Default())
	_ = os.Setenv("ARG_LUNA_ADMIN_TOKEN", "secret")
	for _, path := range []string{"/api/v1/stats", "/api/v1/activity", "/api/v1/mcp"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s status=%d", path, rec.Code)
		}
	}
}

func TestMCPHTTPReadOnlyRequest(t *testing.T) {
	old := os.Getenv("ARG_LUNA_ADMIN_TOKEN")
	t.Cleanup(func() { _ = os.Setenv("ARG_LUNA_ADMIN_TOKEN", old) })
	_ = os.Setenv("ARG_LUNA_ADMIN_TOKEN", "secret")
	r, _ := router.New(config.Default())
	s := New(config.Default(), r, &telemetry.Store{}, slog.Default())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "arg_luna_status") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
