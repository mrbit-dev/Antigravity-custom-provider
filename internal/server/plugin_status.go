package server

import (
	"arg-luna/internal/plugin"
	"net/http"
	"os"
)

func (s *Server) pluginStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root := os.Getenv("ARG_LUNA_PLUGIN_ROOT")
	if root == "" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "plugin root is not configured"})
		return
	}
	status, err := plugin.StatusOf(root)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "plugin status unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, status)
}
