package cloudcode

import (
	"arg-luna/internal/config"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Proxy struct {
	Upstream string
	Client   *http.Client
	Config   config.Config
}

func (p Proxy) Handle(w http.ResponseWriter, r *http.Request) {
	resp, err := p.Do(r)
	if err != nil {
		http.Error(w, "Cloud Code upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for k, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(k, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	copyStream(w, r.Context(), resp.Body, 32<<20)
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

// Do builds and sends a single Cloud Code request while stripping credentials
// that belong to the local gateway or browser session.
func (p Proxy) Do(r *http.Request) (*http.Response, error) {
	if p.Upstream == "" {
		return nil, fmt.Errorf("Cloud Code proxy disabled")
	}
	base, err := url.Parse(p.Upstream)
	if err != nil || base.Scheme != "https" || base.Host == "" || base.User != nil {
		return nil, fmt.Errorf("invalid Cloud Code upstream")
	}
	target := *base
	target.Path = strings.TrimRight(base.Path, "/") + "/" + strings.TrimLeft(r.URL.Path, "/")
	target.RawQuery = r.URL.RawQuery
	req, err := http.NewRequestWithContext(r.Context(), r.Method, target.String(), r.Body)
	if err != nil {
		return nil, err
	}
	for k, values := range r.Header {
		if strings.EqualFold(k, "Authorization") || strings.EqualFold(k, "Cookie") || strings.Contains(strings.ToLower(k), "api-key") {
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
	// Cloud Code is an explicit upstream, so redirects must not silently move
	// credentials or requests to another origin.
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
