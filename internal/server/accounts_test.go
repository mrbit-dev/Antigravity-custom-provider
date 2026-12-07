package server

import (
	"arg-luna/internal/auth"
	"arg-luna/internal/config"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAccountsStatusIsAdminGatedAndRedacted(t *testing.T) {
	old := os.Getenv("ARG_LUNA_ADMIN_TOKEN")
	t.Cleanup(func() { _ = os.Setenv("ARG_LUNA_ADMIN_TOKEN", old) })
	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	s.accounts = auth.NewPool([]auth.Account{{ID: "acct-1", Provider: "fake", Email: "person@example.test", Enabled: true, Token: auth.Token{AccessToken: "access-secret", RefreshToken: "refresh-secret"}, QuotaRemaining: ptrInt64(3), QuotaResetAt: time.Unix(100, 0)}}, auth.FillFirst, 0)

	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	request := httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	response := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("without token status=%d", response.Code)
	}

	_ = os.Setenv("ARG_LUNA_ADMIN_TOKEN", "admin-secret")
	request = httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	request.Header.Set("Authorization", "Bearer wrong")
	response = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token status=%d", response.Code)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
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

func ptrInt64(value int64) *int64 { return &value }
