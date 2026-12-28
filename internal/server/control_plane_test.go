package server

import (
	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestControlPlaneCRUDProbeToolTestRoutingAndExport(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")
	t.Setenv("ARG_LUNA_CONFIG", filepath.Join(t.TempDir(), "config.json"))

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if tools, ok := body["tools"]; ok && tools != nil {
			call := protocol.ToolCall{ID: "call_ping", Type: "function"}
			call.Function.Name = "ping_tool"
			call.Function.Arguments = `{"echo":"hello"}`
			_ = json.NewEncoder(w).Encode(protocol.ChatResponse{
				ID:      "t1",
				Model:   "m1",
				Choices: []protocol.Choice{{Index: 0, Message: protocol.Message{Role: "assistant", ToolCalls: []protocol.ToolCall{call}}, FinishReason: "tool_calls"}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(protocol.ChatResponse{
			ID:      "p1",
			Model:   "m1",
			Choices: []protocol.Choice{{Index: 0, Message: protocol.Message{Role: "assistant", Content: []protocol.ContentPart{{Type: "text", Text: "ok"}}}, FinishReason: "stop"}},
		})
	}))
	defer upstream.Close()

	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())

	doLoopback := func(method, path, body string) *httptest.ResponseRecorder {
		var reader *strings.Reader
		if body != "" {
			reader = strings.NewReader(body)
		} else {
			reader = strings.NewReader("")
		}
		req := httptest.NewRequest(method, path, reader)
		req.RemoteAddr = "127.0.0.1:12345"
		rec := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(rec, req)
		return rec
	}

	// 1. Upsert provider
	provPayload := `{"id":"mock","name":"Mock","api":"openai","baseUrl":"` + upstream.URL + `/v1","enabled":true,"models":[{"id":"m1","enabled":true}]}`
	if rec := doLoopback(http.MethodPost, "/api/v1/providers", provPayload); rec.Code != http.StatusOK {
		t.Fatalf("upsert provider: %d %s", rec.Code, rec.Body.String())
	}

	// 2. Toggle / add model and set default
	if rec := doLoopback(http.MethodPost, "/api/v1/models/toggle", `{"providerId":"mock","modelId":"m2","upsert":true,"enabled":true,"alias":"fast","supportsTools":true,"setDefault":true}`); rec.Code != http.StatusOK {
		t.Fatalf("toggle upsert model: %d %s", rec.Code, rec.Body.String())
	}

	// 3. Probe & tool-test
	probeRec := doLoopback(http.MethodPost, "/api/v1/probe", `{"model":"fast"}`)
	if probeRec.Code != http.StatusOK || !strings.Contains(probeRec.Body.String(), `"ok":true`) {
		t.Fatalf("probe failed: %d %s", probeRec.Code, probeRec.Body.String())
	}
	toolRec := doLoopback(http.MethodPost, "/api/v1/tool-test", `{"model":"fast"}`)
	if toolRec.Code != http.StatusOK || !strings.Contains(toolRec.Body.String(), `"supported":true`) {
		t.Fatalf("tool-test failed: %d %s", toolRec.Code, toolRec.Body.String())
	}

	// 4. Update routing & Antigravity slot assignment -> test virtual slot alias "orchestrator"
	routingRec := doLoopback(http.MethodPost, "/api/v1/routing", `{"routing":{"defaultModel":"fast","fallbackEnabled":true},"antigravity":{"orchestratorModel":"fast","enableRoleMapping":true}}`)
	if routingRec.Code != http.StatusOK {
		t.Fatalf("routing failed: %d %s", routingRec.Code, routingRec.Body.String())
	}
	slotChat := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(slotChat, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"orchestrator","messages":[{"role":"user","content":"hi"}]}`)))
	if slotChat.Code != http.StatusOK {
		t.Fatalf("expected virtual orchestrator slot route to succeed: %d %s", slotChat.Code, slotChat.Body.String())
	}

	// 5. Usage export JSON & CSV
	csvRec := doLoopback(http.MethodGet, "/api/v1/usage/export?format=csv", "")
	if csvRec.Code != http.StatusOK || !strings.Contains(csvRec.Body.String(), "requestId,endpoint,model") || !strings.Contains(csvRec.Body.String(), "orchestrator") {
		t.Fatalf("csv export failed: %d %s", csvRec.Code, csvRec.Body.String())
	}
	jsonRec := doLoopback(http.MethodGet, "/api/v1/usage/export?format=json", "")
	if jsonRec.Code != http.StatusOK || !strings.Contains(jsonRec.Body.String(), `"stats"`) {
		t.Fatalf("json export failed: %d %s", jsonRec.Code, jsonRec.Body.String())
	}

	// 6. Bulk toggle: disable all, then enable only m1
	if rec := doLoopback(http.MethodPost, "/api/v1/models/toggle", `{"providerId":"mock","bulk":true,"enabled":false}`); rec.Code != http.StatusOK {
		t.Fatalf("bulk disable: %d %s", rec.Code, rec.Body.String())
	} else if !strings.Contains(rec.Body.String(), `"updated":2`) {
		t.Fatalf("expected 2 updated models, got %s", rec.Body.String())
	}
	if rec := doLoopback(http.MethodPost, "/api/v1/models/toggle", `{"providerId":"mock","bulk":true,"enabled":true,"modelIds":["m1"]}`); rec.Code != http.StatusOK {
		t.Fatalf("bulk enable subset: %d %s", rec.Code, rec.Body.String())
	} else if !strings.Contains(rec.Body.String(), `"updated":1`) {
		t.Fatalf("expected 1 updated model, got %s", rec.Body.String())
	}
	cfgRec := doLoopback(http.MethodGet, "/api/v1/config", "")
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("get config: %d %s", cfgRec.Code, cfgRec.Body.String())
	}
	var cfgResp config.Config
	if err := json.Unmarshal(cfgRec.Body.Bytes(), &cfgResp); err != nil {
		t.Fatalf("unmarshal config: %v", err)
	}
	if len(cfgResp.Providers) == 0 || len(cfgResp.Providers[0].Models) != 2 || !cfgResp.Providers[0].Models[0].Enabled || cfgResp.Providers[0].Models[1].Enabled {
		t.Fatalf("unexpected model enabled states after bulk toggle: %+v", cfgResp.Providers)
	}

	// 7. Delete model & delete provider
	if rec := doLoopback(http.MethodPost, "/api/v1/models/toggle", `{"providerId":"mock","modelId":"m2","delete":true}`); rec.Code != http.StatusOK {
		t.Fatalf("delete model: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doLoopback(http.MethodDelete, "/api/v1/providers/mock", ""); rec.Code != http.StatusOK {
		t.Fatalf("delete provider: %d %s", rec.Code, rec.Body.String())
	}
}

func TestCustomProviderAutoFetchAndManualFetchModels(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")
	t.Setenv("ARG_LUNA_CONFIG", filepath.Join(t.TempDir(), "config.json"))

	modelCount := 1
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer proxy-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/v1/models" {
			if modelCount == 1 {
				_, _ = w.Write([]byte(`{"data":[{"id":"proxy-gpt"}]}`))
			} else {
				_, _ = w.Write([]byte(`{"data":[{"id":"proxy-gpt"},{"id":"proxy-claude"}]}`))
			}
			return
		}
		http.NotFound(w, r)
	}))
	defer proxySrv.Close()

	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())

	post := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		rec := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(rec, req)
		return rec
	}

	// Saving custom provider with empty models + inline apiKey auto-fetches /v1/models and stores key encrypted.
	rec := post("/api/v1/providers", `{"id":"my-proxy","api":"openai-compatible","baseUrl":"`+proxySrv.URL+`/v1","apiKey":"proxy-key","autoFetch":true}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"fetchedCount":1`) || !strings.Contains(rec.Body.String(), "proxy-gpt") {
		t.Fatalf("auto-fetch save failed: %d %s", rec.Code, rec.Body.String())
	}

	// Later, proxy adds a second model; clicking Fetch Models pulls it using the stored encrypted key.
	modelCount = 2
	fetchRec := post("/api/v1/providers/fetch-models", `{"providerId":"my-proxy","save":true}`)
	if fetchRec.Code != http.StatusOK || !strings.Contains(fetchRec.Body.String(), `"addedCount":1`) || !strings.Contains(fetchRec.Body.String(), "proxy-claude") {
		t.Fatalf("manual fetch-models failed: %d %s", fetchRec.Code, fetchRec.Body.String())
	}
}

func TestAPIKeyEnvSecretAutoMigratedToEncryptedStore(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("ARG_LUNA_CONFIG", cfgPath)

	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sk-live-secret-123" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"sona-hermes-model"}]}`))
	}))
	defer proxySrv.Close()

	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/providers", strings.NewReader(`{"id":"proxy-router","api":"openai-compatible","baseUrl":"`+proxySrv.URL+`/v1","apiKeyEnv":"sk-live-secret-123","autoFetch":true}`))
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"apiKeyMigrated":true`) || !strings.Contains(rec.Body.String(), "sona-hermes-model") {
		t.Fatalf("expected auto-migration & fetch success: %d %s", rec.Code, rec.Body.String())
	}

	rawCfg, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawCfg), "sk-live-secret-123") {
		t.Fatalf("raw API key leaked into config.json: %s", rawCfg)
	}
}

func TestControlPlaneExportImportSeriesResetAndSync(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("ARG_LUNA_NO_USER_ENV", "1")
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	_ = os.Unsetenv("ARG_LUNA_ADMIN_TOKEN")
	_ = os.Unsetenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN")
	cfgPath := filepath.Join(dir, "arg-luna", "config.json")
	t.Setenv("ARG_LUNA_CONFIG", cfgPath)

	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{
		ID:      "demo",
		API:     "openai-compatible",
		BaseURL: "https://api.example.com/v1",
		Enabled: true,
		Models:  []config.ModelConfig{{ID: "m1", Enabled: true}},
	}}
	cfg.Routing.DefaultModel = "m1"
	r, _ := router.New(cfg)
	tel := &telemetry.Store{}
	tel.Record(telemetry.Event{Provider: "demo", Model: "m1", Endpoint: "openai", Status: 200, LatencyMS: 25, InputTokens: 100, CachedTokens: 50, OutputTokens: 20, TotalTokens: 120})
	s := New(cfg, r, tel, slog.Default())

	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:12345"
		rec := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(rec, req)
		return rec
	}

	// 1. Export JSON & Base64
	expJSON := do(http.MethodGet, "/api/v1/config/export?format=json", "")
	if expJSON.Code != http.StatusOK || !strings.Contains(expJSON.Body.String(), `"m1"`) {
		t.Fatalf("export json failed: %d %s", expJSON.Code, expJSON.Body.String())
	}
	expB64 := do(http.MethodGet, "/api/v1/config/export/base64", "")
	if expB64.Code != http.StatusOK {
		t.Fatalf("export base64 failed: %d %s", expB64.Code, expB64.Body.String())
	}
	var b64Resp struct {
		Data string `json:"data"`
	}
	_ = json.Unmarshal(expB64.Body.Bytes(), &b64Resp)
	if b64Resp.Data == "" {
		t.Fatalf("empty base64 export: %s", expB64.Body.String())
	}

	// 2. Import Base64 in merge mode
	impRec := do(http.MethodPost, "/api/v1/config/import", `{"data":`+func() string { b, _ := json.Marshal(b64Resp.Data); return string(b) }()+`,"mode":"merge"}`)
	if impRec.Code != http.StatusOK || !strings.Contains(impRec.Body.String(), `"settingsChanged":`) {
		t.Fatalf("import failed: %d %s", impRec.Code, impRec.Body.String())
	}

	// 3. Usage series, metrics reset, breaker reset
	serRec := do(http.MethodPost, "/api/v1/usage/series", `{"range":"hourly"}`)
	if serRec.Code != http.StatusOK || !strings.Contains(serRec.Body.String(), `"buckets"`) {
		t.Fatalf("series failed: %d %s", serRec.Code, serRec.Body.String())
	}
	brkRec := do(http.MethodPost, "/api/v1/breaker/reset", `{}`)
	if brkRec.Code != http.StatusOK || !strings.Contains(brkRec.Body.String(), `"reset":1`) {
		t.Fatalf("breaker reset failed: %d %s", brkRec.Code, brkRec.Body.String())
	}
	metRec := do(http.MethodPost, "/api/v1/metrics/reset", `{}`)
	if metRec.Code != http.StatusOK || tel.Stats().Total != 0 {
		t.Fatalf("metrics reset failed: %d total=%d", metRec.Code, tel.Stats().Total)
	}

	// 4. Antigravity status & PUT /api/v1/config?sync=1
	stRec := do(http.MethodGet, "/api/v1/antigravity/status", "")
	if stRec.Code != http.StatusOK || !strings.Contains(stRec.Body.String(), `"snippet"`) {
		t.Fatalf("antigravity status failed: %d %s", stRec.Code, stRec.Body.String())
	}
	putBody, _ := json.Marshal(cfg)
	putRec := do(http.MethodPut, "/api/v1/config?sync=1", string(putBody))
	if putRec.Code != http.StatusOK || !strings.Contains(putRec.Body.String(), `"reloaded":true`) {
		t.Fatalf("put config sync=1 failed: %d %s", putRec.Code, putRec.Body.String())
	}
}

func TestSyncAntigravityRemovePersistsDisabledAndReenablesOnApply(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_NO_USER_ENV", "1")
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("APPDATA", filepath.Join(tmpHome, "AppData", "Roaming"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmpHome, ".config"))
	cfgPath := filepath.Join(tmpHome, "config.json")
	t.Setenv("ARG_LUNA_CONFIG", cfgPath)

	store := config.NewStore(cfgPath)
	cfg := config.Default()
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	rt, err := router.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := NewWithStore(cfg, store, rt, &telemetry.Store{}, slog.Default())

	do := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/antigravity/sync", strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:54321"
		rec := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(rec, req)
		return rec
	}

	// Pre-create plugin registration & sidecar entry in isolated temp HOME to verify remove cleans both.
	agyCfgPath := filepath.Join(tmpHome, ".gemini", "config", "config.json")
	if err := os.MkdirAll(filepath.Dir(agyCfgPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agyCfgPath, []byte(`{"plugins":{"arg-luna":{"enabled":true},"other":{"enabled":true}},"sidecars":{"arg-luna/luna_studio":{"schemaVersion":1},"other/side":{"schemaVersion":1}}}`), 0600); err != nil {
		t.Fatal(err)
	}

	// Remove integration should persist IntegrationDisabled=true and unregister plugin/sidecar.
	if rec := do(`{"target":"cli","dryRun":false,"remove":true}`); rec.Code != http.StatusOK {
		t.Fatalf("remove integration failed: %d %s", rec.Code, rec.Body.String())
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Antigravity.IntegrationDisabled {
		t.Fatalf("expected IntegrationDisabled=true after remove")
	}
	rawAfterRemove, err := os.ReadFile(agyCfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawAfterRemove), `"arg-luna"`) || strings.Contains(string(rawAfterRemove), `"arg-luna/luna_studio"`) || !strings.Contains(string(rawAfterRemove), `"other"`) {
		t.Fatalf("expected arg-luna plugin and sidecar removed from config.json, got: %s", rawAfterRemove)
	}

	// While IntegrationDisabled=true, PUT /api/v1/config?sync=1 must NOT re-sync Antigravity.
	putBody, _ := json.Marshal(loaded)
	putReq := httptest.NewRequest(http.MethodPut, "/api/v1/config?sync=1", strings.NewReader(string(putBody)))
	putReq.RemoteAddr = "127.0.0.1:54321"
	putRec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK || strings.Contains(putRec.Body.String(), `"sync":`) {
		t.Fatalf("expected PUT /api/v1/config?sync=1 to skip Antigravity sync when IntegrationDisabled=true, got %d %s", putRec.Code, putRec.Body.String())
	}

	// Re-applying integration should clear IntegrationDisabled=false and re-register plugin.
	if rec := do(`{"target":"cli","dryRun":false,"remove":false}`); rec.Code != http.StatusOK {
		t.Fatalf("apply integration failed: %d %s", rec.Code, rec.Body.String())
	}
	loaded, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Antigravity.IntegrationDisabled {
		t.Fatalf("expected IntegrationDisabled=false after apply")
	}
	rawAfterApply, err := os.ReadFile(agyCfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawAfterApply), `"arg-luna"`) {
		t.Fatalf("expected arg-luna plugin restored after apply, got: %s", rawAfterApply)
	}
}

func TestShutdownEndpointInvokesCallback(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "")
	t.Setenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN", "")
	cfg := config.Default()
	rt, err := router.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := New(cfg, rt, &telemetry.Store{}, slog.Default())
	called := make(chan struct{}, 1)
	s.SetShutdownFunc(func() {
		select {
		case called <- struct{}{}:
		default:
		}
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/shutdown", strings.NewReader(`{}`))
	req.RemoteAddr = "127.0.0.1:54321"
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"shuttingDown":true`) {
		t.Fatalf("unexpected shutdown response: %d %s", rec.Code, rec.Body.String())
	}
	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatalf("expected shutdown callback to be invoked")
	}
}
