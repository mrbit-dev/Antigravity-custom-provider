package server

import (
	"net/http"
	"time"
)

func (s *Server) accountsStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts": s.accounts.Snapshot(),
		"at":       time.Now().UTC(),
	})
}
