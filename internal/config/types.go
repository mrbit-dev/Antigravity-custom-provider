package config

import "time"

type Config struct {
	SchemaVersion int               `json:"schemaVersion"`
	Server        ServerConfig      `json:"server"`
	Providers     []ProviderConfig  `json:"providers"`
	Routing       RoutingConfig     `json:"routing"`
	Guardrails    GuardrailConfig   `json:"guardrails"`
	Accounts      AccountPoolConfig `json:"accounts,omitempty"`
	Antigravity   AntigravityConfig `json:"antigravity,omitempty"`
	UpdatedAt     time.Time         `json:"updatedAt,omitempty"`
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
	ID            string   `json:"id"`
	Alias         string   `json:"alias,omitempty"`
	Name          string   `json:"name,omitempty"`
	Enabled       bool     `json:"enabled"`
	SupportsTools bool     `json:"supportsTools,omitempty"`
	Reasoning     bool     `json:"reasoning,omitempty"`
	Inputs        []string `json:"inputs,omitempty"`
	ContextWindow int      `json:"contextWindow,omitempty"`
	MaxTokens     int      `json:"maxTokens,omitempty"`
	Hidden        bool     `json:"hidden,omitempty"`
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

type AccountPoolConfig struct {
	Strategy       string               `json:"strategy,omitempty"`
	StickySec      int                  `json:"stickySec,omitempty"`
	CooldownSec    int                  `json:"cooldownSec,omitempty"`
	StorageBackend string               `json:"storageBackend,omitempty"`
	Accounts       []AccountMetadata    `json:"accounts,omitempty"`
	OAuthProfiles  []OAuthProfileConfig `json:"oauthProfiles,omitempty"`
}

// AccountMetadata stores non-secret account descriptors in config.json.
// Raw access/refresh tokens are read from TokenEnv or encrypted TokenStoreKey.
type AccountMetadata struct {
	ID            string `json:"id"`
	Provider      string `json:"provider"`
	Label         string `json:"label,omitempty"`
	Email         string `json:"email,omitempty"`
	Plan          string `json:"plan,omitempty"`
	Priority      int    `json:"priority,omitempty"`
	Enabled       bool   `json:"enabled"`
	TokenEnv      string `json:"tokenEnv,omitempty"`
	TokenStoreKey string `json:"tokenStoreKey,omitempty"`
}

type OAuthProfileConfig struct {
	Name          string   `json:"name"`
	Provider      string   `json:"provider,omitempty"`
	Authorization string   `json:"authorizationEndpoint"`
	Token         string   `json:"tokenEndpoint"`
	JWKS          string   `json:"jwksURL,omitempty"`
	Issuer        string   `json:"issuer,omitempty"`
	Audience      string   `json:"audience,omitempty"`
	ClientID      string   `json:"clientID"`
	RedirectURI   string   `json:"redirectURI"`
	Scopes        []string `json:"scopes,omitempty"`
}

type AntigravityConfig struct {
	OrchestratorModel   string            `json:"orchestratorModel,omitempty"`
	ExecutorModel       string            `json:"executorModel,omitempty"`
	SwarmModel          string            `json:"swarmModel,omitempty"`
	SubagentModels      map[string]string `json:"subagentModels,omitempty"`
	EnableRoleMapping   bool              `json:"enableRoleMapping,omitempty"`
	UnlockOrchestrator  bool              `json:"unlockOrchestrator,omitempty"`
	GatewayMode         bool              `json:"gatewayMode,omitempty"`
	IntegrationDisabled bool              `json:"integrationDisabled,omitempty"`
	ExtraOrchestrators  []string          `json:"extraOrchestrators,omitempty"`
}

func (c Config) normalizeDefaults() Config {
	if c.Server.Host == "" {
		c.Server.Host = "127.0.0.1"
	}
	if c.Server.Port == 0 {
		c.Server.Port = 27128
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
	if c.Accounts.Strategy == "" {
		c.Accounts.Strategy = "fill-first"
	}
	if c.Accounts.CooldownSec == 0 {
		c.Accounts.CooldownSec = 60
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
	return Config{
		SchemaVersion: 1,
		Server:        ServerConfig{Host: "127.0.0.1", Port: 27128, MaxBodyBytes: 32 << 20, UpstreamTimeoutSec: 120},
		Routing:       RoutingConfig{FallbackEnabled: true},
		Guardrails:    GuardrailConfig{MaxRequestsPerMinute: 120, MaxConcurrent: 16, BreakerFailureLimit: 3, BreakerCooldownSec: 20, MaxRetries: 1},
		Accounts:      AccountPoolConfig{Strategy: "fill-first", CooldownSec: 60},
	}
}
