package auth

import (
	"arg-luna/internal/config"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const (
	DefaultChatGPTClientID        = "app_EMoamEEZ73f0CkXaXp7hrann"
	DefaultChatGPTAuthURL         = "https://auth.openai.com/oauth/authorize"
	DefaultChatGPTTokenURL        = "https://auth.openai.com/oauth/token"
	DefaultChatGPTRedirectURI     = "http://localhost:1455/auth/callback"
	DefaultChatGPTProviderBaseURL = "https://chatgpt.com/backend-api/codex"
)

// ChatGPTAuthConfig holds OAuth PKCE endpoints and provider defaults for
// ChatGPT browser sign-in.
type ChatGPTAuthConfig struct {
	ClientID        string
	AuthURL         string
	TokenURL        string
	RedirectURI     string
	Scopes          []string
	ProviderBaseURL string
}

// DefaultChatGPTAuthConfig returns the ChatGPT OAuth PKCE configuration with
// optional ARG_LUNA_CHATGPT_* overrides for testing or custom endpoints.
func DefaultChatGPTAuthConfig() ChatGPTAuthConfig {
	cfg := ChatGPTAuthConfig{
		ClientID:        DefaultChatGPTClientID,
		AuthURL:         DefaultChatGPTAuthURL,
		TokenURL:        DefaultChatGPTTokenURL,
		RedirectURI:     DefaultChatGPTRedirectURI,
		Scopes:          []string{"openid", "profile", "email", "offline_access"},
		ProviderBaseURL: DefaultChatGPTProviderBaseURL,
	}
	if v := strings.TrimSpace(os.Getenv("ARG_LUNA_CHATGPT_CLIENT_ID")); v != "" {
		cfg.ClientID = v
	}
	if v := strings.TrimSpace(os.Getenv("ARG_LUNA_CHATGPT_AUTH_URL")); v != "" {
		cfg.AuthURL = v
	}
	if v := strings.TrimSpace(os.Getenv("ARG_LUNA_CHATGPT_TOKEN_URL")); v != "" {
		cfg.TokenURL = v
	}
	if v := strings.TrimSpace(os.Getenv("ARG_LUNA_CHATGPT_REDIRECT_URI")); v != "" {
		cfg.RedirectURI = v
	}
	return cfg
}

// ChatGPTAuthorizeURL builds the HTTPS authorization URL with PKCE S256 and
// OpenAI browser sign-in query parameters.
func ChatGPTAuthorizeURL(cfg ChatGPTAuthConfig, pkce PKCE) (string, error) {
	base, err := pkce.AuthorizeURL(cfg.AuthURL, cfg.ClientID, cfg.RedirectURI, cfg.Scopes)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("id_token_add_organizations", "true")
	q.Set("codex_cli_simplified_flow", "true")
	q.Set("originator", "codex_cli_rs")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// ParseChatGPTJWTClaims extracts email, chatgpt_account_id, and chatgpt_plan_type
// from a JWT access token without modifying or logging raw secrets.
func ParseChatGPTJWTClaims(token string) (email, accountID, plan string) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) < 2 {
		return "", "", ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		payload, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return "", "", ""
		}
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", "", ""
	}
	if v, ok := claims["email"].(string); ok {
		email = strings.TrimSpace(v)
	}
	if authMap, ok := claims["https://api.openai.com/auth"].(map[string]any); ok {
		if v, ok := authMap["chatgpt_account_id"].(string); ok {
			accountID = strings.TrimSpace(v)
		}
		if v, ok := authMap["chatgpt_plan_type"].(string); ok {
			plan = strings.TrimSpace(v)
		}
	}
	return email, accountID, plan
}

// OpenBrowser opens an HTTPS URL in the OS default browser. Non-HTTPS URLs are rejected.
func OpenBrowser(targetURL string) error {
	u, err := url.Parse(strings.TrimSpace(targetURL))
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" {
		return fmt.Errorf("browser URL must be HTTPS")
	}
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
	case "darwin":
		return exec.Command("open", targetURL).Start()
	default:
		return exec.Command("xdg-open", targetURL).Start()
	}
}

// DefaultChatGPTModels returns the default ChatGPT subscription model catalog.
func DefaultChatGPTModels() []config.ModelConfig {
	ids := []string{
		"gpt-5.2-codex",
		"gpt-5.1-codex",
		"gpt-5.1-codex-mini",
		"gpt-5",
		"gpt-5-mini",
	}
	out := make([]config.ModelConfig, 0, len(ids))
	for _, id := range ids {
		out = append(out, config.ModelConfig{
			ID:            id,
			Enabled:       true,
			SupportsTools: true,
		})
	}
	return out
}

// SanitizeChatGPTAccountID builds a stable account ID from JWT claims.
func SanitizeChatGPTAccountID(email, accountID string) string {
	seed := strings.ToLower(strings.TrimSpace(email))
	if seed == "" {
		seed = strings.ToLower(strings.TrimSpace(accountID))
	}
	if seed == "" {
		return "chatgpt-1"
	}
	var b strings.Builder
	b.WriteString("chatgpt-")
	prevDash := false
	for _, r := range seed {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > len("chatgpt-") {
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 36 {
			break
		}
	}
	out := strings.TrimRight(b.String(), "-")
	if out == "chatgpt" || out == "" {
		return "chatgpt-1"
	}
	return out
}

// ApplyChatGPTLoginConfig merges the signed-in ChatGPT account metadata, the
// chatgpt provider (if missing or disabled), and the chatgpt OAuth profile into cfg.
func ApplyChatGPTLoginConfig(cfg config.Config, authCfg ChatGPTAuthConfig, tok Token) (config.Config, config.AccountMetadata, string, string, string) {
	email, jwtAcctID, plan := ParseChatGPTJWTClaims(tok.AccessToken)
	acctID := SanitizeChatGPTAccountID(email, jwtAcctID)
	label := email
	if label == "" {
		label = "ChatGPT Account"
	}
	meta := config.AccountMetadata{
		ID:            acctID,
		Provider:      "chatgpt",
		Label:         label,
		Email:         email,
		Plan:          plan,
		Priority:      10,
		Enabled:       true,
		TokenStoreKey: acctID,
	}

	next := cfg
	next.Accounts.Accounts = append([]config.AccountMetadata(nil), cfg.Accounts.Accounts...)
	replacedAcct := false
	for i, existing := range next.Accounts.Accounts {
		if existing.ID == meta.ID {
			next.Accounts.Accounts[i] = meta
			replacedAcct = true
			break
		}
	}
	if !replacedAcct {
		next.Accounts.Accounts = append(next.Accounts.Accounts, meta)
	}

	oauthProf := config.OAuthProfileConfig{
		Name:          "chatgpt",
		Provider:      "chatgpt",
		Authorization: authCfg.AuthURL,
		Token:         authCfg.TokenURL,
		ClientID:      authCfg.ClientID,
		RedirectURI:   authCfg.RedirectURI,
		Scopes:        append([]string(nil), authCfg.Scopes...),
	}
	next.Accounts.OAuthProfiles = append([]config.OAuthProfileConfig(nil), cfg.Accounts.OAuthProfiles...)
	replacedProf := false
	for i, p := range next.Accounts.OAuthProfiles {
		if p.Name == "chatgpt" || p.Provider == "chatgpt" {
			next.Accounts.OAuthProfiles[i] = oauthProf
			replacedProf = true
			break
		}
	}
	if !replacedProf {
		next.Accounts.OAuthProfiles = append(next.Accounts.OAuthProfiles, oauthProf)
	}

	next.Providers = append([]config.ProviderConfig(nil), cfg.Providers...)
	foundProv := false
	for i, p := range next.Providers {
		if p.ID == "chatgpt" {
			p.Enabled = true
			if p.API == "" {
				p.API = "openai-responses"
			}
			if p.BaseURL == "" {
				p.BaseURL = authCfg.ProviderBaseURL
			}
			if len(p.Models) == 0 {
				p.Models = DefaultChatGPTModels()
			}
			next.Providers[i] = p
			foundProv = true
			break
		}
	}
	if !foundProv {
		next.Providers = append(next.Providers, config.ProviderConfig{
			ID:      "chatgpt",
			Name:    "ChatGPT Subscription",
			API:     "openai-responses",
			BaseURL: authCfg.ProviderBaseURL,
			Enabled: true,
			Models:  DefaultChatGPTModels(),
		})
	}
	next = next.Normalize()
	return next, meta, email, jwtAcctID, plan
}
