package server

import (
	"arg-luna/internal/config"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStudioHeaders(t *testing.T) {
	c := config.Default()
	r, _ := router.New(c)
	s := New(c, r, &telemetry.Store{}, slog.Default())
	req := httptest.NewRequest(http.MethodGet, "/studio", nil)
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing no-store")
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff")
	}
}
