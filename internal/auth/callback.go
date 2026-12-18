package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type CallbackResult struct {
	Code  string `json:"code"`
	State string `json:"state"`
	Error string `json:"error,omitempty"`
}

// WaitForCallback listens on a loopback redirectURI and waits for a single OAuth
// callback matching expectedState.
func WaitForCallback(ctx context.Context, redirectURI, expectedState string, timeout time.Duration) (CallbackResult, error) {
	u, err := url.Parse(redirectURI)
	if err != nil || u.Scheme != "http" || u.Host == "" {
		return CallbackResult{}, fmt.Errorf("redirectURI must be http loopback")
	}
	host := strings.ToLower(u.Hostname())
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return CallbackResult{}, fmt.Errorf("callback listener must bind to loopback")
	}
	addr := net.JoinHostPort("127.0.0.1", u.Port())
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return CallbackResult{}, err
	}
	defer ln.Close()

	callbackPath := u.Path
	if callbackPath == "" {
		callbackPath = "/"
	}
	resCh := make(chan CallbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		state := q.Get("state")
		if expectedState != "" && state != expectedState {
			http.Error(w, "invalid oauth state", http.StatusBadRequest)
			return
		}
		res := CallbackResult{
			Code:  q.Get("code"),
			State: state,
			Error: q.Get("error"),
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body><h3>arg-luna authorization received. You may close this window.</h3></body></html>"))
		select {
		case resCh <- res:
		default:
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case res := <-resCh:
		if res.Error != "" {
			return res, fmt.Errorf("oauth error: %s", res.Error)
		}
		if res.Code == "" {
			return res, fmt.Errorf("oauth callback missing code")
		}
		return res, nil
	case <-timer.C:
		return CallbackResult{}, fmt.Errorf("oauth callback timed out")
	case <-ctx.Done():
		return CallbackResult{}, ctx.Err()
	}
}
