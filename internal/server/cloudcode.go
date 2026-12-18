package server

import (
	"arg-luna/internal/cloudcode"
	"arg-luna/internal/config"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func (s *Server) cloudCodeStatus() map[string]any {
	return s.cloudDiag.snapshot()
}

func isAICodePath(p string) bool {
	return strings.HasPrefix(p, "/v1alpha:") ||
		strings.HasPrefix(p, "/v1alpha/") ||
		strings.HasPrefix(p, "/aicode/") ||
		strings.Contains(p, "google.gca.aicode")
}

func (s *Server) cloudCodeUpstreams(path string) (upstreams []string, isTestOverride bool, err error) {
	if isAICodePath(path) {
		if s.aiCodeURL != "" {
			return []string{s.aiCodeURL}, true, nil
		}
		if override := strings.TrimSpace(os.Getenv("ARG_LUNA_AICODE_UPSTREAM")); override != "" {
			if err := cloudcode.ValidateUpstream(override); err != nil {
				return nil, false, err
			}
			return []string{override}, true, nil
		}
		if override := strings.TrimSpace(os.Getenv("ARG_LUNA_CLOUDCODE_UPSTREAM")); override != "" {
			if err := cloudcode.ValidateUpstream(override); err != nil {
				return nil, false, err
			}
			return []string{override}, true, nil
		}
		return []string{cloudcode.DefaultAICodeUpstream}, false, nil
	}

	if s.cloudDailyURL != "" || s.cloudProdURL != "" {
		var list []string
		if s.cloudDailyURL != "" {
			list = append(list, s.cloudDailyURL)
		}
		if s.cloudProdURL != "" {
			list = append(list, s.cloudProdURL)
		}
		return list, true, nil
	}
	if override := strings.TrimSpace(os.Getenv("ARG_LUNA_CLOUDCODE_UPSTREAM")); override != "" {
		if err := cloudcode.ValidateUpstream(override); err != nil {
			return nil, false, err
		}
		return []string{override}, true, nil
	}
	return []string{cloudcode.DefaultDailyUpstream, cloudcode.DefaultProdUpstream}, false, nil
}

func isModelCatalogPath(path string) bool {
	return strings.Contains(path, "fetchAvailableModels")
}

func isGenerationPassthroughPath(path string) bool {
	return strings.Contains(path, ":generateContent") ||
		strings.Contains(path, ":streamGenerateContent") ||
		strings.Contains(path, ":countTokens")
}

func shouldRetryCloudUpstream(status int) bool {
	return status == http.StatusNotFound || status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
}

func (s *Server) cloudCode(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("ARG_LUNA_DISABLE_CLOUDCODE") == "1" {
		http.Error(w, "Cloud Code compatibility disabled", http.StatusNotFound)
		return
	}
	upstreams, allowTestAuth, err := s.cloudCodeUpstreams(r.URL.Path)
	if err != nil || len(upstreams) == 0 {
		http.Error(w, "invalid Cloud Code upstream", http.StatusBadRequest)
		return
	}
	if r.Body != nil {
		defer r.Body.Close()
	}

	cfg, _ := s.current()
	limit := cfg.Server.MaxBodyBytes
	if limit <= 0 {
		limit = 32 << 20
	}

	client := s.cloudClient
	if client == nil {
		client = &http.Client{Timeout: cfg.Server.UpstreamTimeout()}
	}

	// Read bounded body when sanitization is needed or multiple upstreams may require replay.
	var cachedBody []byte
	hasCachedBody := false
	needBuffer := len(upstreams) > 1 || (r.Method == http.MethodPost && isGenerationPassthroughPath(r.URL.Path)) || isModelCatalogPath(r.URL.Path) || strings.Contains(r.URL.Path, "listExperiments") || strings.Contains(r.URL.Path, "fetchConfig")
	if needBuffer && r.Body != nil && r.Body != http.NoBody {
		raw, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
		if err != nil {
			http.Error(w, "failed to read request body", http.StatusBadRequest)
			return
		}
		if int64(len(raw)) > limit {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		if r.Method == http.MethodPost && isGenerationPassthroughPath(r.URL.Path) {
			sanitized, strippedEnc, modified := cloudcode.SanitizeRequestBody(raw, r.Header.Get("Content-Encoding"))
			if modified {
				raw = sanitized
				if strippedEnc {
					r.Header.Del("Content-Encoding")
				}
			}
		}
		cachedBody = raw
		hasCachedBody = true
	}

	makeReq := func() *http.Request {
		if !hasCachedBody {
			return r
		}
		cloned := r.Clone(r.Context())
		cloned.Body = io.NopCloser(bytes.NewReader(cachedBody))
		cloned.ContentLength = int64(len(cachedBody))
		cloned.Header.Del("Content-Length")
		return cloned
	}

	adminTok := os.Getenv("ARG_LUNA_ADMIN_TOKEN")
	doWithFallback := func() (*http.Response, string, error) {
		var lastUp string
		var lastErr error
		for i, up := range upstreams {
			proxy := cloudcode.Proxy{
				Upstream:             up,
				Client:               client,
				Config:               cfg,
				ForwardAuth:          true,
				AllowTestAuthForward: allowTestAuth,
				AllowLoopbackHTTP:    allowTestAuth,
				SkipAdminToken:       adminTok,
			}
			resp, reqErr := proxy.Do(makeReq())
			if reqErr != nil {
				lastErr = reqErr
				lastUp = up
				continue
			}
			if i+1 < len(upstreams) && shouldRetryCloudUpstream(resp.StatusCode) {
				resp.Body.Close()
				lastUp = up
				continue
			}
			return resp, up, nil
		}
		if lastErr != nil {
			return nil, lastUp, lastErr
		}
		return nil, "", fmt.Errorf("no upstream available")
	}

	if isModelCatalogPath(r.URL.Path) {
		s.proxyCloudJSON(w, r, cfg, limit, doWithFallback, func(body []byte, cfg config.Config, upstream string, status int) ([]byte, error) {
			out, injected, native, trErr := cloudcode.TransformJSONWithStats(body, cfg)
			if trErr == nil {
				s.cloudDiag.recordCatalog(upstream, status, injected, native, "")
			} else {
				s.cloudDiag.recordCatalog(upstream, status, 0, 0, trErr.Error())
			}
			return out, trErr
		})
		return
	}
	if strings.Contains(r.URL.Path, "listExperiments") {
		s.proxyCloudJSON(w, r, cfg, limit, doWithFallback, func(body []byte, cfg config.Config, _ string, _ int) ([]byte, error) {
			return cloudcode.TransformExperiments(body, cfg)
		})
		return
	}
	if strings.Contains(r.URL.Path, "fetchConfig") {
		s.proxyCloudJSON(w, r, cfg, limit, doWithFallback, func(body []byte, cfg config.Config, _ string, _ int) ([]byte, error) {
			return cloudcode.TransformConfig(body, cfg)
		})
		return
	}

	resp, _, err := doWithFallback()
	if err != nil {
		http.Error(w, "Cloud Code upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	cloudcode.CopyResponseHeaders(w, resp)
	w.WriteHeader(resp.StatusCode)
	_ = cloudcode.CopyStream(w, r.Context(), resp.Body, limit)
	cloudcode.CopyResponseTrailers(w, resp)
}

func (s *Server) proxyCloudJSON(
	w http.ResponseWriter,
	r *http.Request,
	cfg config.Config,
	limit int64,
	do func() (*http.Response, string, error),
	transform func([]byte, config.Config, string, int) ([]byte, error),
) {
	resp, up, err := do()
	if err != nil {
		if isModelCatalogPath(r.URL.Path) {
			s.cloudDiag.recordCatalog(up, http.StatusBadGateway, 0, 0, err.Error())
		}
		http.Error(w, "Cloud Code upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	rawBody, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		http.Error(w, "invalid catalog response", http.StatusBadGateway)
		return
	}
	if int64(len(rawBody)) > limit {
		http.Error(w, fmt.Sprintf("Cloud Code response exceeds %d bytes", limit), http.StatusBadGateway)
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if isModelCatalogPath(r.URL.Path) {
			s.cloudDiag.recordCatalog(up, resp.StatusCode, 0, 0, fmt.Sprintf("upstream HTTP %d", resp.StatusCode))
		}
		cloudcode.CopyResponseHeaders(w, resp)
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(rawBody)
		return
	}

	plainBody, _, err := cloudcode.DecompressIfGzip(rawBody, resp.Header.Get("Content-Encoding"), limit)
	if err != nil {
		if strings.Contains(err.Error(), "exceeds") {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		http.Error(w, "invalid catalog response", http.StatusBadGateway)
		return
	}

	out, err := transform(plainBody, cfg, up, resp.StatusCode)
	if err != nil {
		http.Error(w, "invalid catalog response", http.StatusBadGateway)
		return
	}
	cloudcode.CopyResponseHeaders(w, resp)
	// The transformed body no longer matches upstream body framing or encoding.
	w.Header().Del("Content-Length")
	w.Header().Del("Content-Encoding")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(out)
}
