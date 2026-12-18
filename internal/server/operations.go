package server

import (
	"arg-luna/internal/mcp"
	"encoding/json"
	"io"
	"net/http"
)

func (s *Server) statsStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, s.telemetry.Stats())
}

func (s *Server) activityStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	events := s.telemetry.Snapshot()
	if len(events) > 100 {
		events = events[len(events)-100:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (s *Server) mcpHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	var req mcp.Request
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, mcp.Response{JSONRPC: "2.0", Error: &mcp.Error{Code: -32700, Message: "parse error"}})
		return
	}
	cfg, _ := s.current()
	resp := mcp.HandleRequest(req, cfg)
	if req.ID == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
