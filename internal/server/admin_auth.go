package server

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && !isLoopbackOrigin(origin) {
			http.Error(w, "cross-origin admin request forbidden", http.StatusForbidden)
			return
		}
		expected := os.Getenv("ARG_LUNA_ADMIN_TOKEN")
		if expected != "" {
			got := r.Header.Get("Authorization")
			const prefix = "Bearer "
			if len(got) <= len(prefix) || got[:len(prefix)] != prefix || subtle.ConstantTimeCompare([]byte(got[len(prefix):]), []byte(expected)) != 1 {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		if os.Getenv("ARG_LUNA_REQUIRE_ADMIN_TOKEN") == "1" {
			http.Error(w, "admin API disabled", http.StatusNotFound)
			return
		}
		if !isLoopbackRemote(r.RemoteAddr) {
			http.Error(w, "admin API requires loopback or ARG_LUNA_ADMIN_TOKEN", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackOrigin(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return false
	}
	return isLoopbackHost(u.Hostname())
}

func isLoopbackRemote(remoteAddr string) bool {
	host := strings.TrimSpace(remoteAddr)
	if host == "" {
		return false
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	return isLoopbackHost(host)
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") || host == "::1" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
