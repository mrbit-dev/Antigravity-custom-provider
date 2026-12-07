package server

import (
	"arg-luna/internal/config"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	cfg := config.Default()
	r, err := router.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if _, err := io.ReadAll(rec.Result().Body); err != nil {
		t.Fatal(err)
	}
}
func TestGeminiCountTokens(t *testing.T) {
	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	req := httptest.NewRequest(http.MethodPost, "/v1beta/models/demo:countTokens", strings.NewReader(`{"contents":[{"parts":[{"text":"hello"}]}]}`))
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "totalTokens") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestMethodRejected(t *testing.T) {
	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	req := httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil)
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != 405 {
		t.Fatalf("status %d", rec.Code)
	}
}
