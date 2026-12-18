package server

import (
	"arg-luna/internal/plugin"
	"net/http"
	"os"
)

func resolvePluginRoot() string {
	if root := os.Getenv("ARG_LUNA_PLUGIN_ROOT"); root != "" {
		return root
	}
	return plugin.DefaultInstallPath()
}

func (s *Server) currentPluginStatus() plugin.Status {
	root := resolvePluginRoot()
	st, err := plugin.StatusOf(root)
	if err != nil {
		return plugin.Status{Root: root, Valid: false}
	}
	return st
}

func (s *Server) pluginStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root := resolvePluginRoot()
	status, err := plugin.StatusOf(root)
	if err != nil {
		if os.Getenv("ARG_LUNA_PLUGIN_ROOT") != "" {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "plugin status unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, plugin.Status{Root: root, Valid: false})
		return
	}
	writeJSON(w, http.StatusOK, status)
}
