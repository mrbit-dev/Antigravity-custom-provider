package cloudcode

import (
	"arg-luna/internal/config"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyDoStripsBrowserCredentials(t *testing.T) {
	var gotPath, gotAuth, gotCookie, gotAPIKey, gotRequestID string
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.RequestURI()
		gotAuth = r.Header.Get("Authorization")
		gotCookie = r.Header.Get("Cookie")
		gotAPIKey = r.Header.Get("X-Api-Key")
		gotRequestID = r.Header.Get("X-Request-ID")
		w.Header().Set("X-Upstream", "yes")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer upstream.Close()

	proxy := Proxy{Upstream: upstream.URL + "/prefix", Client: upstream.Client(), Config: config.Default()}
	req := httptest.NewRequest(http.MethodPost, "/v1internal:fetchConfig?x=1", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer local")
	req.Header.Set("Cookie", "session=local")
	req.Header.Set("X-Api-Key", "local")
	req.Header.Set("X-Request-ID", "keep")
	resp, err := proxy.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if gotPath != "/prefix/v1internal:fetchConfig?x=1" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotAuth != "" || gotCookie != "" || gotAPIKey != "" || gotRequestID != "keep" {
		t.Fatalf("headers auth=%q cookie=%q api=%q requestID=%q", gotAuth, gotCookie, gotAPIKey, gotRequestID)
	}
	if resp.Header.Get("X-Upstream") != "yes" {
		t.Fatal("upstream response header was lost")
	}
}

func TestValidateUpstreamRejectsCredentialsAndPlainHTTP(t *testing.T) {
	for _, raw := range []string{"http://example.test", "https://user:pass@example.test", "https://"} {
		if err := ValidateUpstream(raw); err == nil {
			t.Fatalf("ValidateUpstream(%q) unexpectedly succeeded", raw)
		}
	}
}
