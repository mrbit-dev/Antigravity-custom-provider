package config

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

func (c Config) Validate() error {
	if c.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schemaVersion %d", c.SchemaVersion)
	}
	if !isLoopbackHost(c.Server.Host) {
		return fmt.Errorf("server host must be loopback; public binding is not enabled in this MVP")
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server port out of range")
	}
	if c.Server.MaxBodyBytes < 1024 || c.Server.MaxBodyBytes > 128<<20 {
		return fmt.Errorf("maxBodyBytes must be between 1KiB and 128MiB")
	}
	if c.Server.UpstreamTimeoutSec < 1 || c.Server.UpstreamTimeoutSec > 600 {
		return fmt.Errorf("upstreamTimeoutSec must be between 1 and 600")
	}
	if c.Guardrails.MaxConcurrent < 1 || c.Guardrails.MaxConcurrent > 1024 {
		return fmt.Errorf("maxConcurrent must be between 1 and 1024")
	}
	if c.Guardrails.MaxRequestsPerMinute < 0 || c.Guardrails.MaxRequestsPerMinute > 100000 {
		return fmt.Errorf("maxRequestsPerMinute out of range")
	}
	if c.Guardrails.MaxRetries < 0 || c.Guardrails.MaxRetries > 5 {
		return fmt.Errorf("maxRetries must be between 0 and 5")
	}
	if c.Guardrails.BreakerFailureLimit < 1 || c.Guardrails.BreakerFailureLimit > 100 {
		return fmt.Errorf("breakerFailureLimit out of range")
	}
	if c.Guardrails.BreakerCooldownSec < 1 || c.Guardrails.BreakerCooldownSec > 3600 {
		return fmt.Errorf("breakerCooldownSec out of range")
	}
	if err := validateAccountPool(c.Accounts); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, p := range c.Providers {
		if p.ID == "" || seen[p.ID] {
			return fmt.Errorf("provider ids must be unique and non-empty")
		}
		seen[p.ID] = true
		if err := ValidateBaseURL(p.BaseURL); err != nil {
			return fmt.Errorf("provider %s: %w", p.ID, err)
		}
	}
	return nil
}

func validateAccountPool(pool AccountPoolConfig) error {
	switch pool.Strategy {
	case "", "fill-first", "round-robin":
	default:
		return fmt.Errorf("unsupported account strategy %q", pool.Strategy)
	}
	if pool.StickySec < 0 || pool.StickySec > 86400 {
		return fmt.Errorf("accounts.stickySec must be between 0 and 86400")
	}
	if pool.CooldownSec < 0 || pool.CooldownSec > 86400 {
		return fmt.Errorf("accounts.cooldownSec must be between 0 and 86400")
	}
	switch pool.StorageBackend {
	case "", "auto", "dpapi", "encrypted-file", "memory":
	default:
		return fmt.Errorf("unsupported accounts.storageBackend %q", pool.StorageBackend)
	}
	seenAccts := map[string]bool{}
	for _, a := range pool.Accounts {
		if strings.TrimSpace(a.ID) == "" || seenAccts[a.ID] {
			return fmt.Errorf("account ids must be unique and non-empty")
		}
		if strings.TrimSpace(a.Provider) == "" {
			return fmt.Errorf("account %s: provider is required", a.ID)
		}
		seenAccts[a.ID] = true
	}
	seenProfiles := map[string]bool{}
	for _, prof := range pool.OAuthProfiles {
		if strings.TrimSpace(prof.Name) == "" || seenProfiles[prof.Name] {
			return fmt.Errorf("oauth profile names must be unique and non-empty")
		}
		seenProfiles[prof.Name] = true
		if strings.TrimSpace(prof.ClientID) == "" || strings.TrimSpace(prof.RedirectURI) == "" {
			return fmt.Errorf("oauth profile %s: clientID and redirectURI are required", prof.Name)
		}
		if err := ValidateBaseURL(prof.Authorization); err != nil {
			return fmt.Errorf("oauth profile %s authorization: %w", prof.Name, err)
		}
		if err := ValidateBaseURL(prof.Token); err != nil {
			return fmt.Errorf("oauth profile %s token: %w", prof.Name, err)
		}
		if prof.JWKS != "" {
			if err := ValidateBaseURL(prof.JWKS); err != nil {
				return fmt.Errorf("oauth profile %s jwks: %w", prof.Name, err)
			}
		}
	}
	return nil
}

func ValidateBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("invalid base URL")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("only http and https are supported")
	}
	if u.User != nil {
		return fmt.Errorf("provider URL must not contain credentials")
	}
	host := u.Hostname()
	if u.Scheme == "http" && !isLocalHost(host) {
		return fmt.Errorf("plain HTTP is only allowed for loopback/private development endpoints")
	}
	if strings.ContainsAny(raw, "\r\n") {
		return fmt.Errorf("invalid URL characters")
	}
	return nil
}
func isLocalHost(host string) bool {
	if host == "localhost" || host == "::1" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate())
}
func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
