package server

import (
	"arg-luna/internal/antigravity"
	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestCloudCodeColonRoutingGzipAndFallback(t *testing.T) {
	t.Setenv("ARG_LUNA_CLOUDCODE_UPSTREAM", "")
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "admin-secret")
	t.Setenv("ARG_LUNA_CONFIG", filepath.Join(t.TempDir(), "config.json"))

	dailyCalls := 0
	mockDaily := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dailyCalls++
		if r.URL.Path == "/v1internal:someEndpoint" {
			http.Error(w, "not on daily", http.StatusNotFound)
			return
		}
		if r.URL.Path == "/v1internal:fetchAvailableModels" {
			if r.Header.Get("Authorization") != "Bearer google-oauth" {
				http.Error(w, "missing google oauth", http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Content-Encoding", "gzip")
			gz := gzip.NewWriter(w)
			_, _ = gz.Write([]byte(`{"models":{"gemini-2.5-pro":{"model":"MODEL_PLACEHOLDER_M334","displayName":"Gemini 2.5 Pro"}},"groupedModels":{},"agentModelSorts":[]}`))
			_ = gz.Close()
			return
		}
		http.NotFound(w, r)
	}))
	defer mockDaily.Close()

	prodCalls := 0
	mockProd := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		prodCalls++
		if r.URL.Path == "/v1internal:someEndpoint" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer mockProd.Close()

	mockAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1alpha:fetchConfig" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"experimentConfig":{"experimentFlags":[{"name":"orchestrator-model-roles","stringValue":"{\"orchestrators\":[\"gemini-native\"],\"executors\":[]}"}]}}`))
	}))
	defer mockAI.Close()

	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{
		ID:      "proxy-router",
		API:     "openai-compatible",
		BaseURL: "https://proxy.example.com/v1",
		Enabled: true,
		Models:  []config.ModelConfig{{ID: "sona-hermes-model", Enabled: true}},
	}}
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	s.cloudDailyURL = mockDaily.URL
	s.cloudProdURL = mockProd.URL
	s.aiCodeURL = mockAI.URL
	ts := httptest.NewServer(s.http.Handler)
	defer ts.Close()

	// 1. 404 on daily falls back to prod cleanly even with multi-step replay.
	resp1, err := http.Post(ts.URL+"/v1internal:someEndpoint", "application/json", strings.NewReader(`{}`))
	if err != nil || resp1.StatusCode != http.StatusOK {
		t.Fatalf("fallback failed: status=%v err=%v", resp1, err)
	}
	resp1.Body.Close()
	if prodCalls != 1 {
		t.Fatalf("expected prod fallback call, prodCalls=%d", prodCalls)
	}

	// 2. fetchAvailableModels still prefers daily, forwards Google OAuth, gunzips, injects model.
	req2, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1internal:fetchAvailableModels", strings.NewReader(`{}`))
	req2.Header.Set("Authorization", "Bearer google-oauth")
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("catalog status = %d", resp2.StatusCode)
	}
	var doc map[string]any
	if err := json.NewDecoder(resp2.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	models := doc["models"].(map[string]any)
	injected, ok := models["arg-luna/sona-hermes-model"].(map[string]any)
	if !ok || injected["modelUrl"] != "gemini-api://sona-hermes-model" {
		t.Fatalf("missing injected model: %+v", models)
	}
	if dailyCalls != 2 {
		t.Fatalf("daily should remain primary after prod fallback, dailyCalls=%d", dailyCalls)
	}

	// 3. AICode fetchConfig injects roles cleanly.
	resp3, err := http.Get(ts.URL + "/v1alpha:fetchConfig")
	if err != nil || resp3.StatusCode != http.StatusOK {
		t.Fatalf("aicode fetchConfig failed: resp=%v err=%v", resp3, err)
	}
	defer resp3.Body.Close()
	aiBytes, _ := io.ReadAll(resp3.Body)
	if !strings.Contains(string(aiBytes), "arg-luna/sona-hermes-model") {
		t.Fatalf("expected injected model in aicode config: %s", aiBytes)
	}
}

func TestCloudCodeGzipGenerationSanitizedAndAdminTokenNotForwarded(t *testing.T) {
	t.Setenv("ARG_LUNA_ADMIN_TOKEN", "local-admin-secret")
	t.Setenv("ARG_LUNA_CLOUDCODE_UPSTREAM", "")

	var gotBody []byte
	var gotAuth, gotEncoding string
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		gotAuth = r.Header.Get("Authorization")
		gotEncoding = r.Header.Get("Content-Encoding")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"response":{}}`))
	}))
	defer mock.Close()

	cfg := config.Default()
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())
	s.cloudDailyURL = mock.URL
	ts := httptest.NewServer(s.http.Handler)
	defer ts.Close()

	const synthetic = "YWd5LW9wZW5haS1yZWFzb25pbmctdjE6ZXhhbXBsZQ=="
	plain := []byte(`{"request":{"contents":[{"parts":[{"functionCall":{"name":"run"},"thoughtSignature":"` + synthetic + `"}]}]}}`)
	var gzBuf bytes.Buffer
	gz := gzip.NewWriter(&gzBuf)
	_, _ = gz.Write(plain)
	_ = gz.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1internal:generateContent", bytes.NewReader(gzBuf.Bytes()))
	req.Header.Set("Content-Encoding", "gzip")
	req.Header.Set("Authorization", "Bearer local-admin-secret")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if gotAuth != "" {
		t.Fatalf("admin token must not leak upstream, got %q", gotAuth)
	}
	if gotEncoding != "" {
		t.Fatalf("expected stripped Content-Encoding, got %q", gotEncoding)
	}
	if !bytes.Contains(gotBody, []byte(protocol.PlaceholderThoughtSignature)) {
		t.Fatalf("expected sanitized placeholder in upstream body: %s", gotBody)
	}
}

func TestGeminiModelsDiscoveryAndEffortSuffixRouting(t *testing.T) {
	var seenReasoningEffort string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		seenReasoningEffort, _ = body["reasoning_effort"].(string)
		w.Header().Set("Content-Type", "application/json")
		if body["stream"] == true {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: {\"id\":\"c1\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"hi\"}}]}\n\n")
			_, _ = io.WriteString(w, "data: {\"id\":\"c1\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		_, _ = io.WriteString(w, `{"id":"u1","model":"sona-hermes-model","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`)
	}))
	defer upstream.Close()

	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{
		ID:      "proxy-router",
		API:     "openai-compatible",
		BaseURL: upstream.URL + "/v1",
		Enabled: true,
		Models: []config.ModelConfig{
			{ID: "sona-hermes-model", Enabled: true, ContextWindow: 128000, MaxTokens: 16384},
			{ID: "hidden-fallback", Enabled: true, Hidden: true},
		},
	}}
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())

	// 1. GET /v1beta/models skips hidden models
	recList := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(recList, httptest.NewRequest(http.MethodGet, "/v1beta/models?pageSize=1000", nil))
	if recList.Code != http.StatusOK || !strings.Contains(recList.Body.String(), "models/sona-hermes-model") || strings.Contains(recList.Body.String(), "hidden-fallback") {
		t.Fatalf("GET /v1beta/models = %d %s", recList.Code, recList.Body.String())
	}

	// 2. POST /v1beta/models/arg-luna/sona-hermes-model@max:generateContent resolves model & clamps effort
	recGen := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(recGen, httptest.NewRequest(http.MethodPost, "/v1beta/models/arg-luna/sona-hermes-model@max:generateContent", strings.NewReader(`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)))
	if recGen.Code != http.StatusOK {
		t.Fatalf("generateContent = %d %s", recGen.Code, recGen.Body.String())
	}
	if seenReasoningEffort != "high" {
		t.Fatalf("reasoning_effort = %q, want high", seenReasoningEffort)
	}
	if !strings.Contains(recGen.Body.String(), `"finishReason":"STOP"`) {
		t.Fatalf("expected STOP finishReason in response: %s", recGen.Body.String())
	}

	// 3. Stream Gemini emits terminal finishReason STOP
	recStream := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(recStream, httptest.NewRequest(http.MethodPost, "/v1beta/models/sona-hermes-model@low:streamGenerateContent?alt=sse", strings.NewReader(`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)))
	if recStream.Code != http.StatusOK || !strings.Contains(recStream.Body.String(), `"finishReason":"STOP"`) {
		t.Fatalf("streamGenerateContent = %d %s", recStream.Code, recStream.Body.String())
	}
}

func TestLoopbackTLSMultiplexingServesHTTPAndH2OnSamePort(t *testing.T) {
	certsDir := filepath.Join(t.TempDir(), "certs")
	cert, _, err := antigravity.EnsureLoopbackCerts(certsDir)
	if err != nil {
		t.Fatal(err)
	}
	caPEM, err := os.ReadFile(filepath.Join(certsDir, "ca.crt"))
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		t.Fatal("failed to parse local CA")
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	muxLn := WrapLoopbackTLSMux(ln, cert)
	defer muxLn.Close()

	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok:" + r.Proto))
	})}
	go func() { _ = srv.Serve(muxLn) }()
	defer srv.Close()

	addr := ln.Addr().String()

	// 1. Plain HTTP client
	httpResp, err := http.Get("http://" + addr + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	httpBody, _ := io.ReadAll(httpResp.Body)
	httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusOK || !strings.HasPrefix(string(httpBody), "ok:HTTP/1.") {
		t.Fatalf("plain HTTP failed: %d %s", httpResp.StatusCode, httpBody)
	}

	// 2. HTTPS + HTTP/2 client on same port
	tlsClient := &http.Client{
		Transport: &http.Transport{
			ForceAttemptHTTP2: true,
			TLSClientConfig:   &tls.Config{RootCAs: pool},
		},
	}
	httpsResp, err := tlsClient.Get("https://" + addr + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	httpsBody, _ := io.ReadAll(httpsResp.Body)
	httpsResp.Body.Close()
	if httpsResp.StatusCode != http.StatusOK || httpsResp.ProtoMajor != 2 || !strings.Contains(string(httpsBody), "HTTP/2") {
		t.Fatalf("HTTPS H2 failed: status=%d proto=%s body=%s", httpsResp.StatusCode, httpsResp.Proto, httpsBody)
	}
}

func TestGeminiStreamParametersJsonSchemaAndFragmentedToolCalls(t *testing.T) {
	var seenReq map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &seenReq)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-live\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\"}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-live\",\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"id\":\"call_live_1\",\"type\":\"function\",\"function\":{\"name\":\"get_time\",\"arguments\":\"\"}}]}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-live\",\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"id\":\"\",\"type\":\"\",\"function\":{\"name\":\"\",\"arguments\":\"{\\\"\"}}]}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-live\",\"choices\":[{\"index\":0,\"delta\":{\"tool_calls\":[{\"id\":\"\",\"type\":\"\",\"function\":{\"name\":\"\",\"arguments\":\"tz\\\":\\\"UTC\\\"}\"}}]}}]}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"cmpl-live\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer upstream.Close()

	cfg := config.Default()
	cfg.Providers = []config.ProviderConfig{{
		ID:      "proxy-router",
		API:     "openai-compatible",
		BaseURL: upstream.URL + "/v1",
		Enabled: true,
		Models:  []config.ModelConfig{{ID: "sona-hermes-model", Enabled: true}},
	}}
	r, _ := router.New(cfg)
	s := New(cfg, r, &telemetry.Store{}, slog.Default())

	reqBody := `{"system_instruction":{"parts":[{"text":"you are helpful"}]},"contents":[{"role":"user","parts":[{"text":"call get_time"}]}],"tools":[{"functionDeclarations":[{"name":"get_time","description":"Get time","parametersJsonSchema":{"type":"OBJECT","properties":{"tz":{"type":"STRING"}},"required":["tz"]}}]}],"toolConfig":{"functionCallingConfig":{"mode":"AUTO"}},"safetySettings":[{"category":"HARM_CATEGORY_DANGEROUS_CONTENT"}]}`
	rec := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1beta/models/sona-hermes-model:streamGenerateContent?alt=sse", strings.NewReader(reqBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("streamGenerateContent = %d body=%s", rec.Code, rec.Body.String())
	}

	// Verify normalized OpenAI tool schema arrived upstream.
	tools, ok := seenReq["tools"].([]any)
	if !ok || len(tools) != 1 {
		t.Fatalf("expected 1 upstream tool, got %#v", seenReq["tools"])
	}
	fn := tools[0].(map[string]any)["function"].(map[string]any)
	params := fn["parameters"].(map[string]any)
	if params["type"] != "object" || params["properties"].(map[string]any)["tz"].(map[string]any)["type"] != "string" {
		t.Fatalf("expected normalized tool schema upstream, got %#v", params)
	}

	// Verify downstream Gemini SSE assembled exactly ONE complete functionCall part with thoughtSignature + STOP.
	var chunks []protocol.GeminiResponse
	for _, line := range strings.Split(rec.Body.String(), "\n") {
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var gr protocol.GeminiResponse
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &gr); err != nil {
			t.Fatalf("invalid SSE JSON %q: %v", line, err)
		}
		chunks = append(chunks, gr)
	}
	var fcParts []protocol.GeminiPart
	sawStop := false
	for _, ch := range chunks {
		for _, cand := range ch.Candidates {
			if cand.FinishReason == "STOP" {
				sawStop = true
			}
			for _, part := range cand.Content.Parts {
				if part.FunctionCall != nil {
					fcParts = append(fcParts, part)
				}
			}
		}
	}
	if len(fcParts) != 1 {
		t.Fatalf("expected 1 assembled functionCall part, got %d (%s)", len(fcParts), rec.Body.String())
	}
	if fcParts[0].FunctionCall["name"] != "get_time" || fcParts[0].FunctionCall["id"] != "call_live_1" {
		t.Fatalf("unexpected functionCall: %#v", fcParts[0].FunctionCall)
	}
	args, ok := fcParts[0].FunctionCall["args"].(map[string]any)
	if !ok || args["tz"] != "UTC" {
		t.Fatalf("expected parsed args {tz:UTC}, got %#v", fcParts[0].FunctionCall["args"])
	}
	if fcParts[0].ThoughtSignature != protocol.PlaceholderThoughtSignature {
		t.Fatalf("expected placeholder thoughtSignature, got %q", fcParts[0].ThoughtSignature)
	}
	if !sawStop {
		t.Fatalf("expected terminal STOP finishReason in stream: %s", rec.Body.String())
	}
}
