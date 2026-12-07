package server

import (
	"crypto/subtle"
	"net/http"
	"os"
)

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := os.Getenv("ARG_LUNA_ADMIN_TOKEN")
		if expected == "" {
			http.Error(w, "admin API disabled", http.StatusNotFound)
			return
		}
		got := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if len(got) <= len(prefix) || got[:len(prefix)] != prefix || subtle.ConstantTimeCompare([]byte(got[len(prefix):]), []byte(expected)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
