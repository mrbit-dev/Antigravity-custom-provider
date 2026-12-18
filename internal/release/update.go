package release

import (
	"arg-luna/internal/buildinfo"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const DefaultUpdateRepo = "mrbit-dev/Antigravity-custom-provider"

type UpdateCheckOptions struct {
	Repo           string
	CurrentVersion string
	BaseURL        string
	Client         *http.Client
	Force          bool
}

type UpdateInfo struct {
	Repo            string    `json:"repo"`
	CurrentVersion  string    `json:"currentVersion"`
	LatestVersion   string    `json:"latestVersion,omitempty"`
	UpdateAvailable bool      `json:"updateAvailable"`
	ReleaseURL      string    `json:"releaseUrl,omitempty"`
	PublishedAt     string    `json:"publishedAt,omitempty"`
	CheckedAt       time.Time `json:"checkedAt"`
	Cached          bool      `json:"cached"`
	Error           string    `json:"error,omitempty"`
}

type CachedUpdateChecker struct {
	mu    sync.Mutex
	ttl   time.Duration
	last  UpdateInfo
	has   bool
	clock func() time.Time
}

func NewCachedUpdateChecker(ttl time.Duration) *CachedUpdateChecker {
	if ttl <= 0 {
		ttl = 15 * time.Minute
	}
	return &CachedUpdateChecker{ttl: ttl, clock: time.Now}
}

func (c *CachedUpdateChecker) Check(ctx context.Context, opts UpdateCheckOptions) (UpdateInfo, error) {
	now := c.clock()
	repo := resolveRepo(opts.Repo)
	cur := opts.CurrentVersion
	if cur == "" {
		cur = buildinfo.Version
	}

	c.mu.Lock()
	if !opts.Force && c.has && c.last.Repo == repo && c.last.CurrentVersion == cur && now.Sub(c.last.CheckedAt) < c.ttl {
		cached := c.last
		cached.Cached = true
		c.mu.Unlock()
		return cached, nil
	}
	c.mu.Unlock()

	info, err := CheckUpdate(ctx, opts)
	if err != nil {
		return info, err
	}
	c.mu.Lock()
	c.last = info
	c.has = true
	c.mu.Unlock()
	return info, nil
}

func resolveRepo(repo string) string {
	r := strings.TrimSpace(repo)
	if r == "" {
		r = strings.TrimSpace(os.Getenv("ARG_LUNA_UPDATE_REPO"))
	}
	if r == "" {
		r = DefaultUpdateRepo
	}
	return r
}

func validateRepoSlug(repo string) error {
	parts := strings.Split(repo, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("invalid repository slug %q", repo)
	}
	for _, p := range parts {
		if strings.ContainsAny(p, " \t\r\n?#\\") || p == "." || p == ".." {
			return fmt.Errorf("invalid repository slug %q", repo)
		}
	}
	return nil
}

func validateUpdateBaseURL(raw string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if base == "" {
		return "https://api.github.com", nil
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || u.User != nil {
		return "", fmt.Errorf("invalid update base URL")
	}
	if u.Scheme == "https" {
		return base, nil
	}
	if u.Scheme == "http" {
		host := strings.ToLower(u.Hostname())
		ip := net.ParseIP(host)
		if host == "localhost" || host == "::1" || (ip != nil && ip.IsLoopback()) {
			return base, nil
		}
	}
	return "", fmt.Errorf("update endpoint must use HTTPS or loopback HTTP")
}

// CheckUpdate queries the GitHub Releases API for the latest tag and compares
// it with CurrentVersion.
func CheckUpdate(ctx context.Context, opts UpdateCheckOptions) (UpdateInfo, error) {
	repo := resolveRepo(opts.Repo)
	cur := opts.CurrentVersion
	if cur == "" {
		cur = buildinfo.Version
	}
	info := UpdateInfo{
		Repo:           repo,
		CurrentVersion: cur,
		CheckedAt:      time.Now().UTC(),
	}
	if err := validateRepoSlug(repo); err != nil {
		info.Error = err.Error()
		return info, err
	}
	base, err := validateUpdateBaseURL(opts.BaseURL)
	if err != nil {
		info.Error = err.Error()
		return info, err
	}
	var client http.Client
	if opts.Client != nil {
		client = *opts.Client
	}
	if client.Timeout <= 0 {
		client.Timeout = 5 * time.Second
	}
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	endpoint := fmt.Sprintf("%s/repos/%s/releases/latest", base, repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		info.Error = err.Error()
		return info, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "arg-luna/"+cur)

	resp, err := client.Do(req)
	if err != nil {
		info.Error = err.Error()
		return info, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil {
		info.Error = err.Error()
		return info, err
	}
	if len(body) > 1<<20 {
		err = fmt.Errorf("update metadata response exceeds 1 MiB")
		info.Error = err.Error()
		return info, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		err = fmt.Errorf("update check HTTP %d", resp.StatusCode)
		info.Error = err.Error()
		return info, err
	}
	var payload struct {
		TagName     string `json:"tag_name"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		info.Error = err.Error()
		return info, err
	}
	info.LatestVersion = strings.TrimPrefix(strings.TrimSpace(payload.TagName), "v")
	info.ReleaseURL = payload.HTMLURL
	info.PublishedAt = payload.PublishedAt
	if info.LatestVersion != "" {
		info.UpdateAvailable = CompareSemver(cur, info.LatestVersion) < 0
	}
	return info, nil
}

// CompareSemver compares two semantic versions (e.g. "0.1.0" vs "v0.2.0").
// Returns -1 if current < latest, 0 if equal/uncomparable, 1 if current > latest.
func CompareSemver(current, latest string) int {
	a, okA := parseSemver(current)
	b, okB := parseSemver(latest)
	if !okA || !okB {
		return 0
	}
	for i := 0; i < 3; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

func parseSemver(raw string) ([3]int, bool) {
	var parts [3]int
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(strings.TrimPrefix(s, "v"), "V")
	if idx := strings.IndexAny(s, "-+"); idx >= 0 {
		s = s[:idx]
	}
	if s == "" {
		return parts, false
	}
	segs := strings.Split(s, ".")
	if len(segs) > 3 {
		return parts, false
	}
	for i, seg := range segs {
		n, err := strconv.Atoi(seg)
		if err != nil || n < 0 {
			return parts, false
		}
		parts[i] = n
	}
	return parts, true
}
