package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"arg-luna/internal/auth"
	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
	"arg-luna/internal/router"
	"arg-luna/internal/telemetry"
)

type Server struct {
	cfg         config.Config
	router      *router.Router
	telemetry   *telemetry.Store
	http        *http.Server
	log         *slog.Logger
	accounts    *auth.Pool
	cloudClient *http.Client
}

func New(cfg config.Config, r *router.Router, t *telemetry.Store, log *slog.Logger) *Server {
	s := &Server{cfg: cfg, router: r, telemetry: t, log: log, accounts: auth.NewPool(nil, auth.FillFirst, 0)}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/studio", s.studio)
	mux.HandleFunc("/studio/", s.studio)
	mux.HandleFunc("/v1/chat/completions", s.chat)
	mux.HandleFunc("/v1/messages", s.anthropic)
	mux.HandleFunc("/v1/responses", s.responses)
	mux.HandleFunc("/v1/models", s.models)
	mux.HandleFunc("/models", s.models)
	mux.Handle("/api/v1/overview", s.requireAdmin(http.HandlerFunc(s.overview)))
	mux.Handle("/api/v1/config", s.requireAdmin(http.HandlerFunc(s.adminConfig)))
	mux.Handle("/api/v1/reload", s.requireAdmin(http.HandlerFunc(s.reload)))
	mux.Handle("/api/v1/antigravity/sync", s.requireAdmin(http.HandlerFunc(s.syncAntigravity)))
	mux.Handle("/api/v1/detect-local", s.requireAdmin(http.HandlerFunc(s.detectLocal)))
	mux.Handle("/api/v1/accounts", s.requireAdmin(http.HandlerFunc(s.accountsStatus)))
	mux.Handle("/api/v1/stats", s.requireAdmin(http.HandlerFunc(s.statsStatus)))
	mux.Handle("/api/v1/activity", s.requireAdmin(http.HandlerFunc(s.activityStatus)))
	mux.Handle("/api/v1/mcp", s.requireAdmin(http.HandlerFunc(s.mcpHTTP)))
	mux.Handle("/api/v1/plugin/status", s.requireAdmin(http.HandlerFunc(s.pluginStatus)))
	mux.HandleFunc("/v1beta/models/", s.gemini)
	mux.HandleFunc("/v1/models/", s.gemini)
	mux.Handle("/v1internal/", s.requireAdmin(http.HandlerFunc(s.cloudCode)))
	mux.Handle("/v1internal:", s.requireAdmin(http.HandlerFunc(s.cloudCode)))
	mux.Handle("/v1alpha/", s.requireAdmin(http.HandlerFunc(s.cloudCode)))
	mux.Handle("/v1main/", s.requireAdmin(http.HandlerFunc(s.cloudCode)))
	mux.Handle("/aicode/", s.requireAdmin(http.HandlerFunc(s.cloudCode)))
	mux.Handle("/grpc/", s.requireAdmin(http.HandlerFunc(s.cloudCode)))
	s.http = &http.Server{Addr: fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port), Handler: s.middleware(mux), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 0, IdleTimeout: 90 * time.Second}
	return s
}
func (s *Server) ListenAndServe() error              { return s.http.ListenAndServe() }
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
	if len(s.router.Status()) == 0 {
		writeJSON(w, 503, map[string]any{"ready": false})
		return
	}
	writeJSON(w, 200, map[string]any{"ready": true, "routes": s.router.Status()})
}
func (s *Server) anthropic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.Server.MaxBodyBytes)
	var in protocol.AnthropicRequest
	if err := protocol.DecodeStrictBody(r.Body, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"type": "error", "error": map[string]string{"type": "invalid_request_error", "message": "invalid request"}})
		return
	}
	req, err := protocol.FromAnthropicRequest(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"type": "error", "error": map[string]string{"type": "invalid_request_error", "message": protocol.SanitizeErrorMessage(err.Error())}})
		return
	}
	if req.Stream {
		s.streamAnthropic(w, r, req)
		return
	}
	resp, err := s.router.Complete(r.Context(), req)
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, protocol.ToAnthropicResponse(resp))
}
func (s *Server) responses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.Server.MaxBodyBytes)
	var in protocol.ResponsesRequest
	if err := protocol.DecodeStrictBody(r.Body, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"message": "invalid request"}})
		return
	}
	req, err := protocol.FromResponsesRequest(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"message": protocol.SanitizeErrorMessage(err.Error())}})
		return
	}
	if req.Stream {
		s.streamResponses(w, r, req)
		return
	}
	resp, err := s.router.Complete(r.Context(), req)
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, protocol.ToResponsesResponse(resp))
}
func (s *Server) chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.Server.MaxBodyBytes)
	var in protocol.OpenAIRequest
	if err := protocol.DecodeStrictBody(r.Body, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	req, err := protocol.FromOpenAI(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": protocol.SanitizeErrorMessage(err.Error())})
		return
	}
	if req.Stream {
		s.streamOpenAI(w, r, req)
		return
	}
	start := time.Now()
	resp, err := s.router.Complete(r.Context(), req)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.telemetry.Record(telemetry.Event{At: time.Now(), RequestID: w.Header().Get("X-Request-ID"), Model: req.Model, Status: 200, LatencyMS: time.Since(start).Milliseconds()})
	writeJSON(w, 200, resp)
}
func (s *Server) gemini(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/v1beta/models/")
	path = strings.TrimPrefix(path, "/v1/models/")
	path = strings.TrimPrefix(path, "/models/")
	colon := strings.LastIndex(path, ":")
	action := "generateContent"
	if colon >= 0 {
		action, path = path[colon+1:], path[:colon]
	}
	if path == "" || (action != "generateContent" && action != "streamGenerateContent" && action != "countTokens") {
		writeJSON(w, 400, map[string]string{"error": "unsupported model action"})
		return
	}
	if action == "countTokens" {
		defer r.Body.Close()
		r.Body = http.MaxBytesReader(w, r.Body, s.cfg.Server.MaxBodyBytes)
		var in protocol.GeminiRequest
		if err := protocol.DecodeStrictBody(r.Body, &in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
			return
		}
		count, err := protocol.EstimateGeminiTokens(in)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": protocol.SanitizeErrorMessage(err.Error())})
			return
		}
		writeJSON(w, http.StatusOK, count)
		return
	}
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.Server.MaxBodyBytes)
	var in protocol.GeminiRequest
	if err := protocol.DecodeStrictBody(r.Body, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	req, err := protocol.FromGemini(path, in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": protocol.SanitizeErrorMessage(err.Error())})
		return
	}
	if action == "streamGenerateContent" {
		s.streamGemini(w, r, req)
		return
	}
	resp, err := s.router.Complete(r.Context(), req)
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, 200, protocol.ToGeminiResponse(resp))
}
func (s *Server) writeError(w http.ResponseWriter, err error) {
	status := 502
	msg := protocol.SanitizeErrorMessage(err.Error())
	if p, ok := err.(*protocol.ProviderError); ok && p.StatusCode >= 400 && p.StatusCode < 600 {
		status = p.StatusCode
	}
	writeJSON(w, status, map[string]any{"error": map[string]string{"message": msg}})
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
