package server

import (
	"arg-luna/internal/antigravity"
	"arg-luna/internal/config"
	"encoding/json"
	"net/http"
	"reflect"
)

func (s *Server) models(w http.ResponseWriter, r *http.Request) {
	var data []map[string]any
	for _, p := range s.cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if !m.Enabled {
				continue
			}
			id := m.ID
			if m.Alias != "" {
				id = m.Alias
			}
			data = append(data, map[string]any{"id": id, "object": "model", "owned_by": "arg-luna", "provider": p.ID})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"object": "list", "data": data})
}
func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"service": "arg-luna", "version": "0.1.0", "listen": s.http.Addr, "routes": s.router.Status(), "providers": len(s.cfg.Providers)})
}
func (s *Server) adminConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, s.cfg)
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", 405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.Server.MaxBodyBytes)
	defer r.Body.Close()
	var c config.Config
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid config"})
		return
	}
	c = c.Normalize()
	if err := c.Validate(); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	path := config.NewStore("")
	if err := path.Save(c); err != nil {
		writeJSON(w, 500, map[string]string{"error": "config save failed"})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "restartRequired": true})
}
func (s *Server) syncAntigravity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	dry := r.URL.Query().Get("dryRun") != "false"
	remove := r.URL.Query().Get("remove") == "true"
	res, err := antigravity.Sync(s.cfg, antigravity.SyncOptions{DryRun: dry, Remove: remove, Backup: true})
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, res)
}
func (s *Server) detectLocal(w http.ResponseWriter, r *http.Request) {
	hosts := []string{"http://127.0.0.1:11434/v1", "http://127.0.0.1:1234/v1", "http://127.0.0.1:8000/v1"}
	var found []string
	for _, h := range hosts {
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, h+"/models", nil)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 {
				found = append(found, h)
			}
		}
	}
	writeJSON(w, 200, map[string]any{"providers": found})
}
func (s *Server) reload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	st := config.NewStore("")
	c, err := st.Load()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "reload failed"})
		return
	}
	if !reflect.DeepEqual(s.cfg, c) {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "restartRequired": true, "message": "configuration loaded but active providers require restart"})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "changed": false})
}
