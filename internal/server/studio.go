package server

import (
	"arg-luna/internal/studioassets"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

func setStudioHeaders(w http.ResponseWriter, contentType string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", contentType)
}

func (s *Server) studio(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := studioassets.IndexHTML()
	if err != nil {
		http.Error(w, "studio unavailable", http.StatusInternalServerError)
		return
	}
	setStudioHeaders(w, "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (s *Server) studioAsset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/studio/assets/")
	cleaned := path.Clean("/" + name)
	rel := strings.TrimPrefix(cleaned, "/")
	if rel == "" || rel == "." || strings.Contains(rel, "..") || strings.Contains(rel, "/") {
		http.NotFound(w, r)
		return
	}
	sub, err := fs.Sub(studioassets.FS, ".")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(sub, rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var ctype string
	switch path.Ext(rel) {
	case ".css":
		ctype = "text/css; charset=utf-8"
	case ".js":
		ctype = "application/javascript; charset=utf-8"
	case ".html":
		ctype = "text/html; charset=utf-8"
	default:
		ctype = mime.TypeByExtension(path.Ext(rel))
		if ctype == "" {
			ctype = "application/octet-stream"
		}
	}
	setStudioHeaders(w, ctype)
	_, _ = w.Write(data)
}
