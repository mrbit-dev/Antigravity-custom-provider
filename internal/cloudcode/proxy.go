package cloudcode

import (
	"arg-luna/internal/config"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultDailyUpstream  = "https://daily-cloudcode-pa.googleapis.com"
	DefaultProdUpstream   = "https://cloudcode-pa.googleapis.com"
	DefaultAICodeUpstream = "https://aicode.googleapis.com"
)

type Proxy struct {
	Upstream             string
	Client               *http.Client
	Config               config.Config
	ForwardAuth          bool
	AllowTestAuthForward bool
	AllowLoopbackHTTP    bool
	SkipAdminToken       string
}

// IsOfficialGoogleHost reports whether host is an allowlisted official Google
// Cloud Code or AICode backend host safe to receive native Google OAuth headers.
func IsOfficialGoogleHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	switch h {
	case "daily-cloudcode-pa.googleapis.com",
		"cloudcode-pa.googleapis.com",
		"aicode.googleapis.com",
		"daily-cloudcode-pa.sandbox.googleapis.com":
		return true
	default:
		return false
	}
}

func isLoopbackHost(host string) bool {
	h := strings.TrimSpace(strings.Trim(host, "[]"))
	if strings.EqualFold(h, "localhost") || h == "::1" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func isHopByHopHeader(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "connection", "proxy-connection", "keep-alive", "upgrade", "transfer-encoding", "host":
		return true
	default:
		return false
	}
}

func CopyResponseHeaders(w http.ResponseWriter, resp *http.Response) {
	for k, values := range resp.Header {
		if isHopByHopHeader(k) {
			continue
		}
		for _, value := range values {
			w.Header().Add(k, value)
		}
	}
	for k := range resp.Trailer {
		w.Header().Add("Trailer", k)
	}
}

func copyResponseTrailers(w http.ResponseWriter, resp *http.Response) {
	for k, values := range resp.Trailer {
		for _, value := range values {
			w.Header().Add(k, value)
		}
	}
}

func (p Proxy) Handle(w http.ResponseWriter, r *http.Request) {
	resp, err := p.Do(r)
	if err != nil {
		http.Error(w, "Cloud Code upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	CopyResponseHeaders(w, resp)
	w.WriteHeader(resp.StatusCode)
	_ = CopyStream(w, r.Context(), resp.Body, 32<<20)
	CopyResponseTrailers(w, resp)
}

// CopyResponseTrailers forwards upstream HTTP/gRPC trailers onto w after the body finishes.
func CopyResponseTrailers(w http.ResponseWriter, resp *http.Response) {
	copyResponseTrailers(w, resp)
}

// CopyStream copies an upstream response body to w while flushing each chunk so
// streaming SSE and gRPC responses propagate without buffering delays.
func CopyStream(w http.ResponseWriter, ctx context.Context, body io.Reader, limit int64) error {
	return copyStream(w, ctx, body, limit)
}

func copyStream(w http.ResponseWriter, ctx context.Context, body io.Reader, limit int64) error {
	if limit <= 0 {
		limit = 32 << 20
	}
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 32<<10)
	var copied int64
	for copied < limit {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		want := int64(len(buf))
		if remain := limit - copied; remain < want {
			want = remain
		}
		n, err := body.Read(buf[:want])
		if n > 0 {
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				return writeErr
			}
			copied += int64(n)
			if flusher != nil {
				flusher.Flush()
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
	return fmt.Errorf("Cloud Code response exceeds limit")
}

// Do builds and sends a single Cloud Code request. By default credentials are
// stripped; only when ForwardAuth is enabled for an allowlisted Google host
// (or explicit test override) is Authorization forwarded without logging.
func (p Proxy) Do(r *http.Request) (*http.Response, error) {
	if p.Upstream == "" {
		return nil, fmt.Errorf("Cloud Code proxy disabled")
	}
	base, err := url.Parse(p.Upstream)
	if err != nil || base.Host == "" || base.User != nil {
		return nil, fmt.Errorf("invalid Cloud Code upstream")
	}
	if base.Scheme != "https" && !(base.Scheme == "http" && p.AllowLoopbackHTTP && isLoopbackHost(base.Hostname())) {
		return nil, fmt.Errorf("invalid Cloud Code upstream")
	}
	target := *base
	target.Path = strings.TrimRight(base.Path, "/") + "/" + strings.TrimLeft(r.URL.Path, "/")
	target.RawQuery = r.URL.RawQuery
	req, err := http.NewRequestWithContext(r.Context(), r.Method, target.String(), r.Body)
	if err != nil {
		return nil, err
	}
	allowAuth := p.ForwardAuth && (IsOfficialGoogleHost(base.Hostname()) || p.AllowTestAuthForward)
	for k, values := range r.Header {
		if isHopByHopHeader(k) || strings.EqualFold(k, "Cookie") || strings.Contains(strings.ToLower(k), "api-key") {
			continue
		}
		if strings.EqualFold(k, "Authorization") {
			if !allowAuth {
				continue
			}
			for _, value := range values {
				if p.SkipAdminToken != "" && value == "Bearer "+p.SkipAdminToken {
					continue
				}
				req.Header.Add(k, value)
			}
			continue
		}
		for _, value := range values {
			req.Header.Add(k, value)
		}
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: p.timeout()}
	} else {
		cloned := *client
		client = &cloned
	}
	// Cloud Code is an explicit upstream, so redirects must not silently move
	// credentials or requests to another origin.
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return client.Do(req)
}

func (p Proxy) timeout() time.Duration {
	if p.Config.Server.UpstreamTimeoutSec > 0 {
		return time.Duration(p.Config.Server.UpstreamTimeoutSec) * time.Second
	}
	return 120 * time.Second
}

func (p Proxy) Request(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	u, err := url.Parse(strings.TrimRight(p.Upstream, "/") + path)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: p.timeout()}
	} else {
		cloned := *client
		client = &cloned
	}
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return client.Do(req)
}

func ValidateUpstream(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("Cloud Code upstream must be HTTPS")
	}
	if u.User != nil {
		return fmt.Errorf("upstream credentials are not allowed")
	}
	return nil
}
