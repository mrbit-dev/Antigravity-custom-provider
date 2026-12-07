package config

import "time"

type Config struct {
	SchemaVersion int              `json:"schemaVersion"`
	Server        ServerConfig     `json:"server"`
	Providers     []ProviderConfig `json:"providers"`
	Routing       RoutingConfig    `json:"routing"`
	Guardrails    GuardrailConfig  `json:"guardrails"`
	UpdatedAt     time.Time        `json:"updatedAt,omitempty"`
}

type ServerConfig struct {
	Host               string `json:"host"`
	Port               int    `json:"port"`
	MaxBodyBytes       int64  `json:"maxBodyBytes"`
	UpstreamTimeoutSec int    `json:"upstreamTimeoutSec"`
}

type ProviderConfig struct {
	ID        string        `json:"id"`
	Name      string        `json:"name,omitempty"`
	API       string        `json:"api"`
	BaseURL   string        `json:"baseUrl"`
	APIKeyEnv string        `json:"apiKeyEnv,omitempty"`
	Models    []ModelConfig `json:"models"`
	Enabled   bool          `json:"enabled"`
}

type ModelConfig struct {
	ID            string `json:"id"`
	Alias         string `json:"alias,omitempty"`
	Enabled       bool   `json:"enabled"`
	SupportsTools bool   `json:"supportsTools,omitempty"`
}

type RoutingConfig struct {
	DefaultModel    string   `json:"defaultModel"`
	FallbackEnabled bool     `json:"fallbackEnabled"`
	FallbackOrder   []string `json:"fallbackOrder,omitempty"`
}

type GuardrailConfig struct {
	MaxRequestsPerMinute int `json:"maxRequestsPerMinute"`
	MaxConcurrent        int `json:"maxConcurrent"`
	BreakerFailureLimit  int `json:"breakerFailureLimit"`
	BreakerCooldownSec   int `json:"breakerCooldownSec"`
	MaxRetries           int `json:"maxRetries"`
}

func (c Config) normalizeDefaults() Config {
	if c.Server.Host == "" {
		c.Server.Host = "127.0.0.1"
	}
	if c.Server.Port == 0 {
		c.Server.Port = 24180
	}
	if c.Server.MaxBodyBytes == 0 {
		c.Server.MaxBodyBytes = 32 << 20
	}
	if c.Server.UpstreamTimeoutSec == 0 {
		c.Server.UpstreamTimeoutSec = 120
	}
	if c.Guardrails.MaxConcurrent == 0 {
		c.Guardrails.MaxConcurrent = 16
	}
	if c.Guardrails.BreakerFailureLimit == 0 {
		c.Guardrails.BreakerFailureLimit = 3
	}
	if c.Guardrails.BreakerCooldownSec == 0 {
		c.Guardrails.BreakerCooldownSec = 20
	}
	return c
}
func (c Config) Normalize() Config         { return c.normalizeDefaults() }
func (c Config) ValidateNormalized() error { return c.normalizeDefaults().Validate() }

func (s ServerConfig) UpstreamTimeout() time.Duration {
	if s.UpstreamTimeoutSec <= 0 {
		return 120 * time.Second
	}
	return time.Duration(s.UpstreamTimeoutSec) * time.Second
}

func (c Config) UpstreamTimeout() time.Duration { return c.Server.UpstreamTimeout() }

func Default() Config {
	return Config{SchemaVersion: 1, Server: ServerConfig{Host: "127.0.0.1", Port: 24180, MaxBodyBytes: 32 << 20, UpstreamTimeoutSec: 120}, Routing: RoutingConfig{FallbackEnabled: true}, Guardrails: GuardrailConfig{MaxRequestsPerMinute: 120, MaxConcurrent: 16, BreakerFailureLimit: 3, BreakerCooldownSec: 20, MaxRetries: 1}}
}
