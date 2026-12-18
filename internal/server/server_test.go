package server

import (
	"arg-luna/internal/config"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestPresetsAndHotReload(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")

	cfgPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("ARG_LUNA_CONFIG", cfgPath)

	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())

	// List presets on loopback.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/presets", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("presets status=%d body=%s", rec.Code, rec.Body.String())
	}
	var presetsResp struct {
		Presets []map[string]any `json:"presets"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &presetsResp); err != nil || len(presetsResp.Presets) < 15 {
		t.Fatalf("unexpected presets response err=%v len=%d", err, len(presetsResp.Presets))
	}

	// Add provider from preset and verify live router hot-reload.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/providers/from-preset", strings.NewReader(`{"presetId":"deepseek","models":["deepseek-chat"]}`))
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"reloaded":true`) {
		t.Fatalf("from-preset status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/models", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "deepseek-chat") {
		t.Fatalf("models after preset add status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "deepseek-chat") {
		t.Fatalf("readyz after preset add status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Modify config file on disk and trigger /api/v1/reload.
	st := config.NewStore(cfgPath)
	diskCfg, err := st.Load()
	if err != nil {
		t.Fatal(err)
	}
	diskCfg.Providers[0].Models = append(diskCfg.Providers[0].Models, config.ModelConfig{ID: "deepseek-reasoner", Enabled: true})
	if err := st.Save(diskCfg); err != nil {
		t.Fatal(err)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/reload", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"changed":true`) || !strings.Contains(rec.Body.String(), `"reloaded":true`) {
		t.Fatalf("reload status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/models", nil))
	if !strings.Contains(rec.Body.String(), "deepseek-reasoner") {
		t.Fatalf("expected hot-reloaded model in /v1/models: %s", rec.Body.String())
	}
}

func TestDetectLocalReturnsRuntimes(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")

	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/detect-local", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("detect-local status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, needle := range []string{`"providers"`, `"runtimes"`, `"llamacpp"`, `"ollama"`} {
		if !strings.Contains(body, needle) {
			t.Fatalf("detect-local missing %s in %s", needle, body)
		}
	}
}

func TestTelemetryRecordedAcrossAllEndpointsAndStreams(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		if strings.Contains(string(bodyBytes), `"stream":true`) {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: {\"id\":\"c1\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"hi\"}}]}\n\n")
			_, _ = io.WriteString(w, "data: {\"id\":\"c1\",\"choices\":[],\"usage\":{\"prompt_tokens\":4,\"completion_tokens\":6,\"total_tokens\":10}}\n\n")
			_, _ = io.WriteString(w, "data: {\"id\":\"c1\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"u1","model":"demo-model","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":5,"total_tokens":8}}`)
	}))
	defer upstream.Close()

	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{
		ID:      "fake-openai",
		API:     "openai",
		BaseURL: upstream.URL + "/v1",
		Enabled: true,
		Models:  []config.ModelConfig{{ID: "demo-model", Enabled: true}},
	}}
	r, err := router.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := New(cfg, r, &telemetry.Store{}, slog.Default())

	requests := []struct {
		path string
		body string
	}{
		{"/v1/chat/completions", `{"model":"demo-model","messages":[{"role":"user","content":"hi"}]}`},
		{"/v1/chat/completions", `{"model":"demo-model","stream":true,"messages":[{"role":"user","content":"hi"}]}`},
		{"/v1/messages", `{"model":"demo-model","max_tokens":16,"messages":[{"role":"user","content":"hi"}]}`},
		{"/v1/messages", `{"model":"demo-model","max_tokens":16,"stream":true,"messages":[{"role":"user","content":"hi"}]}`},
		{"/v1/responses", `{"model":"demo-model","input":"hi"}`},
		{"/v1/responses", `{"model":"demo-model","stream":true,"input":"hi"}`},
		{"/v1beta/models/demo-model:generateContent", `{"contents":[{"parts":[{"text":"hi"}]}]}`},
		{"/v1beta/models/demo-model:streamGenerateContent", `{"contents":[{"parts":[{"text":"hi"}]}]}`},
	}

	for _, tc := range requests {
		rec := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d body=%s", tc.path, rec.Code, rec.Body.String())
		}
	}

	statsReq := httptest.NewRequest(http.MethodGet, "/api/v1/stats", nil)
	statsReq.RemoteAddr = "127.0.0.1:12345"
	statsRec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(statsRec, statsReq)
	if statsRec.Code != http.StatusOK {
		t.Fatalf("stats status=%d body=%s", statsRec.Code, statsRec.Body.String())
	}
	var st telemetry.Stats
	if err := json.Unmarshal(statsRec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Total != 8 {
		t.Fatalf("expected 8 recorded requests, got %+v", st)
	}
	for _, ep := range []string{"openai", "anthropic", "responses", "gemini"} {
		if st.ByEndpoint[ep] != 2 {
			t.Fatalf("expected 2 events for endpoint %q, got %+v", ep, st.ByEndpoint)
		}
	}
	if st.ByProvider["fake-openai"] != 8 {
		t.Fatalf("expected provider count 8, got %+v", st.ByProvider)
	}
	if st.TotalTokens == 0 {
		t.Fatalf("expected non-zero total tokens, got %+v", st)
	}
}
