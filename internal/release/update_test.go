package release

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestCompareSemver(t *testing.T) {
	if CompareSemver("0.1.0", "v0.2.0") != -1 {
		t.Fatal("expected 0.1.0 < v0.2.0")
	}
	if CompareSemver("v1.2.3", "1.2.3") != 0 {
		t.Fatal("expected equal")
	}
	if CompareSemver("1.10.0", "1.2.9") != 1 {
		t.Fatal("expected 1.10.0 > 1.2.9")
	}
	if CompareSemver("ci", "v0.2.0") != 0 {
		t.Fatal("expected non-numeric current version to return 0")
	}
}

func TestCachedUpdateChecker(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`{"tag_name":"v0.5.0","html_url":"https://github.com/example/repo/releases/tag/v0.5.0","published_at":"2026-12-10T00:00:00Z"}`))
	}))
	defer srv.Close()

	checker := NewCachedUpdateChecker(15 * time.Minute)
	opts := UpdateCheckOptions{
		Repo:           "mrbit-dev/Antigravity-custom-provider",
		CurrentVersion: "0.2.0",
		BaseURL:        srv.URL,
	}
	info1, err := checker.Check(context.Background(), opts)
	if err != nil || !info1.UpdateAvailable || info1.LatestVersion != "0.5.0" || info1.Cached {
		t.Fatalf("unexpected first check: info=%+v err=%v", info1, err)
	}
	info2, err := checker.Check(context.Background(), opts)
	if err != nil || !info2.Cached || hits.Load() != 1 {
		t.Fatalf("expected cached hit without extra HTTP request: info=%+v hits=%d err=%v", info2, hits.Load(), err)
	}
	opts.Force = true
	info3, err := checker.Check(context.Background(), opts)
	if err != nil || info3.Cached || hits.Load() != 2 {
		t.Fatalf("expected forced refresh: info=%+v hits=%d err=%v", info3, hits.Load(), err)
	}
}
