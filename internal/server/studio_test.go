package server

import (
	"arg-luna/internal/config"
	"arg-luna/internal/router"
	"arg-luna/internal/studioassets"
	"arg-luna/internal/telemetry"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStudioHeadersAndAssets(t *testing.T) {
	c := config.Default()
	r, _ := router.New(c)
	s := New(c, r, &telemetry.Store{}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/studio", nil)
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing security headers on /studio")
	}
	htmlBody := rec.Body.String()
	for _, needle := range []string{
		"lang-toggle", "btn-theme", "btn-save",
		"panel-models", "panel-usage", "panel-connect", "panel-more", "panel-advanced",
		"sub-activity", "sub-routing", "sub-integration",
		"confirm-backdrop", "/studio/assets/app.js", "/studio/assets/app.css",
	} {
		if !strings.Contains(htmlBody, needle) {
			t.Fatalf("studio html missing %q", needle)
		}
	}

	jsRec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(jsRec, httptest.NewRequest(http.MethodGet, "/studio/assets/app.js", nil))
	if jsRec.Code != 200 || jsRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("app.js status=%d", jsRec.Code)
	}
	for _, needle := range []string{
		"/api/v1/presets", "/api/v1/detect-local", "/api/v1/providers/from-preset",
		"/api/v1/antigravity/sync", "/api/v1/antigravity/status", "/api/v1/reload",
		"/api/v1/probe", "/api/v1/tool-test", "/api/v1/usage/export", "/api/v1/usage/series",
		"/api/v1/config/export", "/api/v1/config/import", "/api/v1/breaker/reset", "/api/v1/metrics/reset",
	} {
		if !strings.Contains(jsRec.Body.String(), needle) {
			t.Fatalf("app.js missing %q", needle)
		}
	}

	cssRec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(cssRec, httptest.NewRequest(http.MethodGet, "/studio/assets/app.css", nil))
	if cssRec.Code != 200 {
		t.Fatalf("app.css status=%d", cssRec.Code)
	}
	for _, cssToken := range []string{"--background", "--foreground", `--luna-primary`, `[data-theme="dark"]`, `[data-theme-override="dark"]`, ".kpi-strip", ".switch-track", ".confirm-dialog"} {
		if !strings.Contains(cssRec.Body.String(), cssToken) {
			t.Fatalf("app.css missing %q", cssToken)
		}
	}

	sidecarHTML, err := studioassets.BuildSidecarHTML()
	if err != nil {
		t.Fatalf("BuildSidecarHTML: %v", err)
	}
	sidecarStr := string(sidecarHTML)
	if !strings.Contains(sidecarStr, `<script src="/preload.js"></script>`) || !strings.Contains(sidecarStr, "<style>") || !strings.Contains(sidecarStr, "--luna-primary") {
		t.Fatalf("BuildSidecarHTML missing expected host preload/inlined assets")
	}
	if strings.Contains(sidecarStr, `href="/studio/assets/app.css"`) {
		t.Fatalf("BuildSidecarHTML should inline CSS rather than linking external asset")
	}

	travRec := httptest.NewRecorder()
	s.studioAsset(travRec, httptest.NewRequest(http.MethodGet, "/studio/assets/../studio.go", nil))
	if travRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for traversal asset path, got %d", travRec.Code)
	}
	subRec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(subRec, httptest.NewRequest(http.MethodGet, "/studio/assets/sub/file.js", nil))
	if subRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing nested asset path, got %d", subRec.Code)
	}
}
