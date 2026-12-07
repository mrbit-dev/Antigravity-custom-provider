package server

import (
	"arg-luna/internal/cloudcode"
	"arg-luna/internal/config"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func (s *Server) cloudCode(w http.ResponseWriter, r *http.Request) {
	up := os.Getenv("ARG_LUNA_CLOUDCODE_UPSTREAM")
	if up == "" {
		http.Error(w, "Cloud Code compatibility disabled", http.StatusNotFound)
		return
	}
	if err := cloudcode.ValidateUpstream(up); err != nil {
		http.Error(w, "invalid Cloud Code upstream", http.StatusBadRequest)
		return
	}
	if r.Body != nil {
		defer r.Body.Close()
	}
	client := s.cloudClient
	if client == nil {
		client = &http.Client{Timeout: s.cfg.Server.UpstreamTimeout()}
	}
	proxy := cloudcode.Proxy{Upstream: up, Client: client, Config: s.cfg}
	if isModelCatalogPath(r.URL.Path) {
		s.proxyCloudJSON(w, r, proxy, cloudcode.TransformJSON)
		return
	}
	if strings.Contains(r.URL.Path, "listExperiments") {
		s.proxyCloudJSON(w, r, proxy, cloudcode.TransformExperiments)
		return
	}
	if strings.Contains(r.URL.Path, "fetchConfig") {
		s.proxyCloudJSON(w, r, proxy, cloudcode.TransformConfig)
		return
	}
	proxy.Handle(w, r)

}

func isModelCatalogPath(path string) bool {
	return strings.Contains(path, "fetchAvailableModels")
}

func (s *Server) proxyCloudJSON(w http.ResponseWriter, r *http.Request, proxy cloudcode.Proxy, transform func([]byte, config.Config) ([]byte, error)) {
	resp, err := proxy.Do(r)
	if err != nil {
		http.Error(w, "Cloud Code upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	limit := s.cfg.Server.MaxBodyBytes
	if limit <= 0 {
		limit = 32 << 20
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		http.Error(w, "invalid catalog response", http.StatusBadGateway)
		return
	}
	if int64(len(body)) > limit {
		http.Error(w, fmt.Sprintf("Cloud Code response exceeds %d bytes", limit), http.StatusBadGateway)
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		copyResponseHeaders(w, resp)
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(body)
		return
	}
	out, err := transform(body, s.cfg)
	if err != nil {
		http.Error(w, "invalid catalog response", http.StatusBadGateway)
		return
	}
	copyResponseHeaders(w, resp)
	// The transformed body no longer matches upstream body framing or encoding.
	w.Header().Del("Content-Length")
	w.Header().Del("Content-Encoding")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(out)
}

func copyResponseHeaders(w http.ResponseWriter, resp *http.Response) {
	for k, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(k, value)
		}
	}
}
