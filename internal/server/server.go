package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"arg-luna/internal/auth"
	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
	"arg-luna/internal/provider"
	"arg-luna/internal/release"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
)

type CloudCodeDiagnostics struct {
	mu                sync.RWMutex
	LastCatalogAt     time.Time `json:"lastCatalogAt,omitempty"`
	LastCatalogStatus int       `json:"lastCatalogStatus,omitempty"`
	LastUpstream      string    `json:"lastUpstream,omitempty"`
	InjectedModels    int       `json:"injectedModels"`
	NativeModels      int       `json:"nativeModels"`
	LastError         string    `json:"lastError,omitempty"`
}

func (d *CloudCodeDiagnostics) recordCatalog(upstream string, status, injected, native int, errMsg string) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.LastCatalogAt = time.Now().UTC()
	d.LastCatalogStatus = status
	d.LastUpstream = upstream
	d.InjectedModels = injected
	d.NativeModels = native
	d.LastError = errMsg
}

func (d *CloudCodeDiagnostics) snapshot() map[string]any {
	if d == nil {
		return map[string]any{}
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := map[string]any{
		"injectedModels": d.InjectedModels,
		"nativeModels":   d.NativeModels,
	}
	if !d.LastCatalogAt.IsZero() {
		out["lastCatalogAt"] = d.LastCatalogAt.Format(time.RFC3339)
	}
	if d.LastCatalogStatus != 0 {
		out["lastCatalogStatus"] = d.LastCatalogStatus
	}
	if d.LastUpstream != "" {
		out["lastUpstream"] = d.LastUpstream
	}
	if d.LastError != "" {
		out["lastError"] = d.LastError
	}
	return out
}

type Server struct {
	mu            sync.RWMutex
	cfg           config.Config
	router        *router.Router
	store         *config.Store
	telemetry     *telemetry.Store
	http          *http.Server
	log           *slog.Logger
	authMgr       *auth.Manager
	accounts      *auth.Pool
	cloudClient   *http.Client
	updateChecker *release.CachedUpdateChecker
	cloudDiag     *CloudCodeDiagnostics
	cloudDailyURL string
	cloudProdURL  string
	aiCodeURL     string
	chatgptMu     sync.Mutex
	chatgptCancel context.CancelFunc
	chatgptState  chatgptLoginState
	shutdownMu    sync.Mutex
	shutdownFn    func()
}

// SetShutdownFunc registers a graceful shutdown callback invoked by POST /api/v1/shutdown.
func (s *Server) SetShutdownFunc(fn func()) {
	s.shutdownMu.Lock()
	s.shutdownFn = fn
	s.shutdownMu.Unlock()
}

func New(cfg config.Config, r *router.Router, t *telemetry.Store, log *slog.Logger) *Server {
	return NewWithStore(cfg, nil, r, t, log)
}

// NewWithStore constructs a Server bound to an explicit config.Store so live
// token encryption and config persistence target st.Path() even without
// ARG_LUNA_CONFIG set in the environment.
func NewWithStore(cfg config.Config, st *config.Store, r *router.Router, t *telemetry.Store, log *slog.Logger) *Server {
	s := &Server{
		cfg:           cfg,
		router:        r,
		store:         st,
		telemetry:     t,
		log:           log,
		updateChecker: release.NewCachedUpdateChecker(15 * time.Minute),
		cloudDiag:     &CloudCodeDiagnostics{},
	}
	s.initAuth(cfg)
	if len(cfg.Accounts.Accounts) > 0 {
		if authRouter, err := router.NewWithAuth(cfg, s.authHook()); err == nil {
			s.router = authRouter
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/studio", s.studio)
	mux.HandleFunc("/studio/", s.studio)
	mux.HandleFunc("/studio/assets/", s.studioAsset)
	mux.HandleFunc("/v1/chat/completions", s.chat)
	mux.HandleFunc("/v1/messages", s.anthropic)
	mux.HandleFunc("/v1/responses", s.responses)
	mux.HandleFunc("/v1/models", s.models)
	mux.HandleFunc("/models", s.models)
	mux.Handle("/api/v1/overview", s.requireAdmin(http.HandlerFunc(s.overview)))
	mux.Handle("/api/v1/config/export/base64", s.requireAdmin(http.HandlerFunc(s.configExport)))
	mux.Handle("/api/v1/config/export", s.requireAdmin(http.HandlerFunc(s.configExport)))
	mux.Handle("/api/v1/config/import", s.requireAdmin(http.HandlerFunc(s.configImport)))
	mux.Handle("/api/v1/config", s.requireAdmin(http.HandlerFunc(s.adminConfig)))
	mux.Handle("/api/v1/reload", s.requireAdmin(http.HandlerFunc(s.reload)))
	mux.Handle("/api/v1/antigravity/sync", s.requireAdmin(http.HandlerFunc(s.syncAntigravity)))
	mux.Handle("/api/v1/antigravity/status", s.requireAdmin(http.HandlerFunc(s.antigravityStatus)))
	mux.Handle("/api/v1/agents/status", s.requireAdmin(http.HandlerFunc(s.agentsStatus)))
	mux.Handle("/api/v1/agents/sync", s.requireAdmin(http.HandlerFunc(s.syncAgent)))
	mux.Handle("/api/v1/detect-local", s.requireAdmin(http.HandlerFunc(s.detectLocal)))
	mux.Handle("/api/v1/presets", s.requireAdmin(http.HandlerFunc(s.listPresets)))
	mux.Handle("/api/v1/providers/from-preset", s.requireAdmin(http.HandlerFunc(s.addProviderFromPreset)))
	mux.Handle("/api/v1/providers/fetch-models", s.requireAdmin(http.HandlerFunc(s.fetchProviderModels)))
	mux.Handle("/api/v1/providers/delete", s.requireAdmin(http.HandlerFunc(s.deleteProviderBody)))
	mux.Handle("/api/v1/providers", s.requireAdmin(http.HandlerFunc(s.upsertProvider)))
	mux.Handle("/api/v1/providers/", s.requireAdmin(http.HandlerFunc(s.providerByID)))
	mux.Handle("/api/v1/models/toggle", s.requireAdmin(http.HandlerFunc(s.toggleModel)))
	mux.Handle("/api/v1/routing", s.requireAdmin(http.HandlerFunc(s.updateRouting)))
	mux.Handle("/api/v1/probe", s.requireAdmin(http.HandlerFunc(s.probeModel)))
	mux.Handle("/api/v1/tool-test", s.requireAdmin(http.HandlerFunc(s.toolTestModel)))
	mux.Handle("/api/v1/usage/series", s.requireAdmin(http.HandlerFunc(s.usageSeries)))
	mux.Handle("/api/v1/usage/export", s.requireAdmin(http.HandlerFunc(s.exportUsage)))
	mux.Handle("/api/v1/metrics/reset", s.requireAdmin(http.HandlerFunc(s.resetMetrics)))
	mux.Handle("/api/v1/breaker/reset", s.requireAdmin(http.HandlerFunc(s.resetBreakers)))
	mux.Handle("/api/v1/update/check", s.requireAdmin(http.HandlerFunc(s.checkUpdate)))
	mux.Handle("/api/v1/accounts", s.requireAdmin(http.HandlerFunc(s.accountsHandler)))
	mux.Handle("/api/v1/accounts/delete", s.requireAdmin(http.HandlerFunc(s.deleteAccountBody)))
	mux.Handle("/api/v1/accounts/", s.requireAdmin(http.HandlerFunc(s.accountByID)))
	mux.Handle("/api/v1/accounts/strategy", s.requireAdmin(http.HandlerFunc(s.updateAccountStrategy)))
	mux.Handle("/api/v1/accounts/reset", s.requireAdmin(http.HandlerFunc(s.resetAccounts)))
	mux.Handle("/api/v1/accounts/oauth/start", s.requireAdmin(http.HandlerFunc(s.startOAuth)))
	mux.Handle("/api/v1/accounts/chatgpt/login", s.requireAdmin(http.HandlerFunc(s.startChatGPTLogin)))
	mux.Handle("/api/v1/accounts/chatgpt/status", s.requireAdmin(http.HandlerFunc(s.chatGPTLoginStatus)))
	mux.Handle("/api/v1/stats", s.requireAdmin(http.HandlerFunc(s.statsStatus)))
	mux.Handle("/api/v1/activity", s.requireAdmin(http.HandlerFunc(s.activityStatus)))
	mux.Handle("/api/v1/mcp", s.requireAdmin(http.HandlerFunc(s.mcpHTTP)))
	mux.Handle("/api/v1/plugin/status", s.requireAdmin(http.HandlerFunc(s.pluginStatus)))
	mux.Handle("/api/v1/shutdown", s.requireAdmin(http.HandlerFunc(s.shutdownServer)))
	mux.HandleFunc("/v1beta/models/", s.gemini)
	mux.HandleFunc("/v1/models/", s.gemini)
	s.http = &http.Server{Addr: fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port), Handler: s.middleware(s.dispatch(mux)), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 0, IdleTimeout: 90 * time.Second}
	return s
}

func (s *Server) dispatch(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case p == "/v1beta/models" || p == "/v1beta/models/":
			if r.Method == http.MethodGet {
				s.geminiModels(w, r)
				return
			}
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		case p == "/models":
			s.models(w, r)
			return
		case strings.HasPrefix(p, "/models/"):
			s.gemini(w, r)
			return
		case isCloudCodePath(p):
			s.cloudCode(w, r)
			return
		default:
			mux.ServeHTTP(w, r)
		}
	})
}

func isCloudCodePath(p string) bool {
	return strings.HasPrefix(p, "/v1internal:") ||
		strings.HasPrefix(p, "/v1internal/") ||
		strings.HasPrefix(p, "/v1alpha:") ||
		strings.HasPrefix(p, "/v1alpha/") ||
		strings.HasPrefix(p, "/v1main:") ||
		strings.HasPrefix(p, "/v1main/") ||
		strings.HasPrefix(p, "/aicode/") ||
		strings.HasPrefix(p, "/grpc/") ||
		strings.HasPrefix(p, "/google.")
}

func (s *Server) persistentTokenStoreEnabled(cfg config.Config) bool {
	if cfg.Accounts.StorageBackend == "memory" {
		return false
	}
	s.mu.RLock()
	hasExplicitStore := s.store != nil
	s.mu.RUnlock()
	return hasExplicitStore || len(cfg.Accounts.Accounts) > 0 || cfg.Accounts.StorageBackend != "" || os.Getenv("ARG_LUNA_CONFIG") != ""
}

func (s *Server) initAuth(cfg config.Config) {
	var tokenStore auth.TokenStore
	if s.persistentTokenStoreEnabled(cfg) {
		dir := filepath.Dir(s.configStore().Path())
		if st, err := auth.OpenDefaultTokenStore(dir, cfg.Accounts.StorageBackend); err == nil {
			tokenStore = st
		}
	}
	if tokenStore == nil {
		tokenStore = auth.NewMemoryStore()
	}
	cooldown := time.Duration(cfg.Accounts.CooldownSec) * time.Second
	s.authMgr = auth.NewManager(tokenStore, cooldown)
	s.authMgr.SyncFromConfig(context.Background(), cfg.Accounts)
	s.accounts = s.authMgr.Pool()
}

func (s *Server) authHook() *provider.AuthHook {
	return &provider.AuthHook{
		Resolve: func(ctx context.Context, providerID string) (string, string, bool) {
			if s.authMgr == nil {
				return "", "", false
			}
			return s.authMgr.ResolveBearer(ctx, providerID)
		},
		OnRateLimit: func(accountID string, retryAfter time.Duration) {
			if s.authMgr != nil {
				s.authMgr.RecordRateLimit(accountID, retryAfter)
			}
		},
		OnQuota: func(accountID string, remaining *int64, resetAt time.Time) {
			if s.authMgr != nil {
				s.authMgr.UpdateQuota(accountID, remaining, resetAt)
			}
		},
	}
}

func (s *Server) current() (config.Config, *router.Router) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg, s.router
}

func (s *Server) configStore() *config.Store {
	s.mu.RLock()
	st := s.store
	s.mu.RUnlock()
	if st != nil {
		return st
	}
	return config.NewStore("")
}

func (s *Server) applyConfig(c config.Config) (bool, error) {
	c = c.Normalize()
	if err := c.Validate(); err != nil {
		return false, err
	}
	if s.authMgr == nil {
		s.initAuth(c)
	} else {
		s.authMgr.SyncFromConfig(context.Background(), c.Accounts)
	}
	nextRouter, err := router.NewWithAuth(c, s.authHook())
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	old := s.cfg
	s.cfg = c
	s.router = nextRouter
	s.mu.Unlock()
	restartRequired := c.Server.Host != old.Server.Host || c.Server.Port != old.Server.Port
	return restartRequired, nil
}

func (s *Server) ListenAndServe() error              { return s.ListenAndServeWithHook(nil) }
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }
func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		id := r.Header.Get("X-Request-ID")
		if id == "" || len(id) > 128 {
			id = fmt.Sprintf("luna-%d", time.Now().UnixNano())
		}
		w.Header().Set("X-Request-ID", id)
		defer func() {
			if recover() != nil {
				http.Error(w, "internal server error", 500)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"ok": true, "service": "arg-luna"})
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	_, rt := s.current()
	if len(rt.Status()) == 0 {
		writeJSON(w, 503, map[string]any{"ready": false})
		return
	}
	writeJSON(w, 200, map[string]any{"ready": true, "routes": rt.Status()})
}
func (s *Server) anthropic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, rt := s.current()
	start := time.Now()
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	var in protocol.AnthropicRequest
	if err := protocol.DecodeRequestBody(r.Body, &in); err != nil {
		s.recordTelemetry(w, "anthropic", false, "", "", http.StatusBadRequest, start, protocol.Usage{}, err)
		writeJSON(w, http.StatusBadRequest, map[string]any{"type": "error", "error": map[string]string{"type": "invalid_request_error", "message": "invalid request"}})
		return
	}
	req, err := protocol.FromAnthropicRequest(in)
	if err != nil {
		s.recordTelemetry(w, "anthropic", in.Stream, in.Model, "", http.StatusBadRequest, start, protocol.Usage{}, err)
		writeJSON(w, http.StatusBadRequest, map[string]any{"type": "error", "error": map[string]string{"type": "invalid_request_error", "message": protocol.SanitizeErrorMessage(err.Error())}})
		return
	}
	if req.Stream {
		s.streamAnthropic(w, r, req)
		return
	}
	model := rt.ResolveModel(req.Model)
	provID := rt.ProviderFor(model)
	resp, err := rt.Complete(r.Context(), req)
	if err != nil {
		s.recordTelemetry(w, "anthropic", false, model, provID, errorStatus(err), start, protocol.Usage{}, err)
		s.writeError(w, err)
		return
	}
	s.recordTelemetry(w, "anthropic", false, model, provID, http.StatusOK, start, resp.Usage, nil)
	writeJSON(w, http.StatusOK, protocol.ToAnthropicResponse(resp))
}
func (s *Server) responses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, rt := s.current()
	start := time.Now()
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	var in protocol.ResponsesRequest
	if err := protocol.DecodeRequestBody(r.Body, &in); err != nil {
		s.recordTelemetry(w, "responses", false, "", "", http.StatusBadRequest, start, protocol.Usage{}, err)
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"message": "invalid request"}})
		return
	}
	req, err := protocol.FromResponsesRequest(in)
	if err != nil {
		s.recordTelemetry(w, "responses", in.Stream, in.Model, "", http.StatusBadRequest, start, protocol.Usage{}, err)
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"message": protocol.SanitizeErrorMessage(err.Error())}})
		return
	}
	if req.Stream {
		s.streamResponses(w, r, req)
		return
	}
	model := rt.ResolveModel(req.Model)
	provID := rt.ProviderFor(model)
	resp, err := rt.Complete(r.Context(), req)
	if err != nil {
		s.recordTelemetry(w, "responses", false, model, provID, errorStatus(err), start, protocol.Usage{}, err)
		s.writeError(w, err)
		return
	}
	s.recordTelemetry(w, "responses", false, model, provID, http.StatusOK, start, resp.Usage, nil)
	writeJSON(w, http.StatusOK, protocol.ToResponsesResponse(resp))
}
func (s *Server) chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	cfg, rt := s.current()
	start := time.Now()
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	var in protocol.OpenAIRequest
	if err := protocol.DecodeRequestBody(r.Body, &in); err != nil {
		s.recordTelemetry(w, "openai", false, "", "", http.StatusBadRequest, start, protocol.Usage{}, err)
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	req, err := protocol.FromOpenAI(in)
	if err != nil {
		s.recordTelemetry(w, "openai", in.Stream, in.Model, "", http.StatusBadRequest, start, protocol.Usage{}, err)
		writeJSON(w, 400, map[string]string{"error": protocol.SanitizeErrorMessage(err.Error())})
		return
	}
	if req.Stream {
		s.streamOpenAI(w, r, req)
		return
	}
	model := rt.ResolveModel(req.Model)
	provID := rt.ProviderFor(model)
	resp, err := rt.Complete(r.Context(), req)
	if err != nil {
		s.recordTelemetry(w, "openai", false, model, provID, errorStatus(err), start, protocol.Usage{}, err)
		s.writeError(w, err)
		return
	}
	s.recordTelemetry(w, "openai", false, model, provID, http.StatusOK, start, resp.Usage, nil)
	writeJSON(w, 200, resp)
}
func (s *Server) gemini(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	cfg, rt := s.current()
	start := time.Now()
	path := strings.TrimPrefix(r.URL.Path, "/v1beta/models/")
	path = strings.TrimPrefix(path, "/v1/models/")
	path = strings.TrimPrefix(path, "/models/")
	colon := strings.LastIndex(path, ":")
	action := "generateContent"
	if colon >= 0 {
		action, path = path[colon+1:], path[:colon]
	}
	modelSpec, effort := router.ParseModelSpec(path)
	if modelSpec == "" || (action != "generateContent" && action != "streamGenerateContent" && action != "countTokens") {
		writeJSON(w, 400, map[string]string{"error": "unsupported model action"})
		return
	}
	if action == "countTokens" {
		defer r.Body.Close()
		r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
		var in protocol.GeminiRequest
		if err := protocol.DecodeRequestBody(r.Body, &in); err != nil {
			s.recordTelemetry(w, "gemini-count", false, modelSpec, "", http.StatusBadRequest, start, protocol.Usage{}, err)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
			return
		}
		count, err := protocol.EstimateGeminiTokens(in)
		if err != nil {
			s.recordTelemetry(w, "gemini-count", false, modelSpec, "", http.StatusBadRequest, start, protocol.Usage{}, err)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": protocol.SanitizeErrorMessage(err.Error())})
			return
		}
		s.recordTelemetry(w, "gemini-count", false, modelSpec, "", http.StatusOK, start, protocol.Usage{}, nil)
		writeJSON(w, http.StatusOK, count)
		return
	}
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	var in protocol.GeminiRequest
	if err := protocol.DecodeRequestBody(r.Body, &in); err != nil {
		s.recordTelemetry(w, "gemini", action == "streamGenerateContent", modelSpec, "", http.StatusBadRequest, start, protocol.Usage{}, err)
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	req, err := protocol.FromGemini(modelSpec, in)
	if err != nil {
		s.recordTelemetry(w, "gemini", action == "streamGenerateContent", modelSpec, "", http.StatusBadRequest, start, protocol.Usage{}, err)
		writeJSON(w, 400, map[string]string{"error": protocol.SanitizeErrorMessage(err.Error())})
		return
	}
	if effort != "" && req.ReasoningEffort == "" {
		req.ReasoningEffort = protocol.ClampReasoningEffort("gemini", effort)
	}
	if action == "streamGenerateContent" {
		req.Stream = true
		s.streamGemini(w, r, req)
		return
	}
	model := rt.ResolveModel(req.Model)
	provID := rt.ProviderFor(model)
	resp, err := rt.Complete(r.Context(), req)
	if err != nil {
		s.recordTelemetry(w, "gemini", false, model, provID, errorStatus(err), start, protocol.Usage{}, err)
		s.writeError(w, err)
		return
	}
	s.recordTelemetry(w, "gemini", false, model, provID, http.StatusOK, start, resp.Usage, nil)
	writeJSON(w, 200, protocol.ToGeminiResponse(resp))
}
func (s *Server) recordTelemetry(w http.ResponseWriter, endpoint string, stream bool, model, providerID string, status int, start time.Time, usage protocol.Usage, err error) {
	if s.telemetry == nil {
		return
	}
	ev := telemetry.Event{
		At:           time.Now(),
		RequestID:    w.Header().Get("X-Request-ID"),
		Model:        model,
		Provider:     providerID,
		Endpoint:     endpoint,
		Stream:       stream,
		Status:       status,
		LatencyMS:    time.Since(start).Milliseconds(),
		InputTokens:  usage.InputTokens,
		OutputTokens: usage.OutputTokens,
		CachedTokens: usage.CachedTokens,
		TotalTokens:  usage.TotalTokens,
	}
	if err != nil {
		ev.Error = protocol.SanitizeErrorMessage(err.Error())
	}
	s.telemetry.Record(ev)
}
func errorStatus(err error) int {
	status := http.StatusBadGateway
	var pe *protocol.ProviderError
	if errors.As(err, &pe) && pe.StatusCode >= 400 && pe.StatusCode < 600 {
		status = pe.StatusCode
	}
	return status
}
func (s *Server) writeError(w http.ResponseWriter, err error) {
	status := errorStatus(err)
	msg := protocol.SanitizeErrorMessage(err.Error())
	writeJSON(w, status, map[string]any{"error": map[string]string{"message": msg}})
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
