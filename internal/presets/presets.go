package presets

import (
	"arg-luna/internal/config"
	"strings"
)

// Preset describes a ready-to-configure local runtime or cloud provider profile.
type Preset struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	API          string   `json:"api"`
	BaseURL      string   `json:"baseUrl"`
	APIKeyEnv    string   `json:"apiKeyEnv,omitempty"`
	RequiresKey  bool     `json:"requiresKey"`
	DefaultModel string   `json:"defaultModel,omitempty"`
	SampleModels []string `json:"sampleModels,omitempty"`
	LocalPort    int      `json:"localPort,omitempty"`
	Notes        string   `json:"notes,omitempty"`
}

var catalog = []Preset{
	{
		ID:           "openai",
		Name:         "OpenAI",
		Category:     "cloud",
		API:          "openai",
		BaseURL:      "https://api.openai.com/v1",
		APIKeyEnv:    "OPENAI_API_KEY",
		RequiresKey:  true,
		DefaultModel: "gpt-4.1",
		SampleModels: []string{"gpt-4.1", "gpt-4.1-mini", "o3-mini"},
		Notes:        "OpenAI Chat Completions API",
	},
	{
		ID:           "openai-responses",
		Name:         "OpenAI Responses",
		Category:     "cloud",
		API:          "openai-responses",
		BaseURL:      "https://api.openai.com/v1",
		APIKeyEnv:    "OPENAI_API_KEY",
		RequiresKey:  true,
		DefaultModel: "gpt-4.1",
		SampleModels: []string{"gpt-4.1", "o4-mini"},
		Notes:        "OpenAI Responses API with reasoning summary events",
	},
	{
		ID:           "anthropic",
		Name:         "Anthropic Claude",
		Category:     "cloud",
		API:          "anthropic",
		BaseURL:      "https://api.anthropic.com/v1",
		APIKeyEnv:    "ANTHROPIC_API_KEY",
		RequiresKey:  true,
		DefaultModel: "claude-sonnet-4-20250514",
		SampleModels: []string{"claude-sonnet-4-20250514", "claude-3-7-sonnet-latest"},
		Notes:        "Anthropic Messages API",
	},
	{
		ID:           "openrouter",
		Name:         "OpenRouter",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://openrouter.ai/api/v1",
		APIKeyEnv:    "OPENROUTER_API_KEY",
		RequiresKey:  true,
		DefaultModel: "anthropic/claude-sonnet-4",
		SampleModels: []string{"anthropic/claude-sonnet-4", "openai/gpt-4.1", "deepseek/deepseek-r1"},
		Notes:        "Multi-provider OpenAI-compatible router",
	},
	{
		ID:           "deepseek",
		Name:         "DeepSeek",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://api.deepseek.com/v1",
		APIKeyEnv:    "DEEPSEEK_API_KEY",
		RequiresKey:  true,
		DefaultModel: "deepseek-chat",
		SampleModels: []string{"deepseek-chat", "deepseek-reasoner"},
		Notes:        "DeepSeek chat and reasoning models",
	},
	{
		ID:           "groq",
		Name:         "Groq",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://api.groq.com/openai/v1",
		APIKeyEnv:    "GROQ_API_KEY",
		RequiresKey:  true,
		DefaultModel: "llama-3.3-70b-versatile",
		SampleModels: []string{"llama-3.3-70b-versatile", "qwen-qwq-32b"},
		Notes:        "Low-latency Groq OpenAI-compatible endpoint",
	},
	{
		ID:           "together",
		Name:         "Together AI",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://api.together.xyz/v1",
		APIKeyEnv:    "TOGETHER_API_KEY",
		RequiresKey:  true,
		DefaultModel: "meta-llama/Llama-3.3-70B-Instruct-Turbo",
		SampleModels: []string{"meta-llama/Llama-3.3-70B-Instruct-Turbo", "deepseek-ai/DeepSeek-R1"},
		Notes:        "Together serverless inference",
	},
	{
		ID:           "fireworks",
		Name:         "Fireworks AI",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://api.fireworks.ai/inference/v1",
		APIKeyEnv:    "FIREWORKS_API_KEY",
		RequiresKey:  true,
		DefaultModel: "accounts/fireworks/models/deepseek-r1",
		SampleModels: []string{"accounts/fireworks/models/deepseek-r1"},
		Notes:        "Fireworks OpenAI-compatible inference",
	},
	{
		ID:           "gemini",
		Name:         "Google Gemini (AI Studio)",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://generativelanguage.googleapis.com/v1beta/openai",
		APIKeyEnv:    "GEMINI_API_KEY",
		RequiresKey:  true,
		DefaultModel: "gemini-2.5-pro",
		SampleModels: []string{"gemini-2.5-pro", "gemini-2.5-flash"},
		Notes:        "Gemini OpenAI-compatible endpoint",
	},
	{
		ID:           "qwen",
		Name:         "Alibaba Qwen (DashScope)",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://dashscope-intl.aliyuncs.com/compatible-mode/v1",
		APIKeyEnv:    "DASHSCOPE_API_KEY",
		RequiresKey:  true,
		DefaultModel: "qwen-max",
		SampleModels: []string{"qwen-max", "qwen-plus", "qwq-32b"},
		Notes:        "DashScope international OpenAI-compatible mode",
	},
	{
		ID:           "zai",
		Name:         "Z.ai (GLM)",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://api.z.ai/api/paas/v4",
		APIKeyEnv:    "ZAI_API_KEY",
		RequiresKey:  true,
		DefaultModel: "glm-4.5",
		SampleModels: []string{"glm-4.5", "glm-4.5-air"},
		Notes:        "Z.ai GLM PaaS endpoint",
	},
	{
		ID:           "kimi",
		Name:         "Kimi (Moonshot AI)",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://api.moonshot.ai/v1",
		APIKeyEnv:    "MOONSHOT_API_KEY",
		RequiresKey:  true,
		DefaultModel: "kimi-k2-0711-preview",
		SampleModels: []string{"kimi-k2-0711-preview", "moonshot-v1-128k"},
		Notes:        "Moonshot AI / Kimi API",
	},
	{
		ID:           "kiro",
		Name:         "Kiro Event Stream",
		Category:     "cloud",
		API:          "kiro",
		BaseURL:      "https://codewhisperer.us-east-1.amazonaws.com",
		APIKeyEnv:    "KIRO_API_KEY",
		RequiresKey:  true,
		DefaultModel: "claude-sonnet-4",
		SampleModels: []string{"claude-sonnet-4"},
		Notes:        "Explicit Kiro AWS event-stream adapter",
	},
	{
		ID:           "mistral",
		Name:         "Mistral AI",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://api.mistral.ai/v1",
		APIKeyEnv:    "MISTRAL_API_KEY",
		RequiresKey:  true,
		DefaultModel: "mistral-large-latest",
		SampleModels: []string{"mistral-large-latest", "codestral-latest"},
		Notes:        "Mistral OpenAI-compatible API",
	},
	{
		ID:           "xai",
		Name:         "xAI (Grok)",
		Category:     "cloud",
		API:          "openai-compatible",
		BaseURL:      "https://api.x.ai/v1",
		APIKeyEnv:    "XAI_API_KEY",
		RequiresKey:  true,
		DefaultModel: "grok-3",
		SampleModels: []string{"grok-3", "grok-3-mini"},
		Notes:        "xAI Grok API",
	},
	{
		ID:           "ollama",
		Name:         "Ollama (Local)",
		Category:     "local",
		API:          "openai",
		BaseURL:      "http://127.0.0.1:11434/v1",
		RequiresKey:  false,
		DefaultModel: "llama3.2",
		SampleModels: []string{"llama3.2", "qwen2.5-coder"},
		LocalPort:    11434,
		Notes:        "Local Ollama server",
	},
	{
		ID:           "lmstudio",
		Name:         "LM Studio (Local)",
		Category:     "local",
		API:          "openai",
		BaseURL:      "http://127.0.0.1:1234/v1",
		RequiresKey:  false,
		DefaultModel: "local-model",
		LocalPort:    1234,
		Notes:        "Local LM Studio server",
	},
	{
		ID:           "vllm",
		Name:         "vLLM (Local)",
		Category:     "local",
		API:          "openai",
		BaseURL:      "http://127.0.0.1:8000/v1",
		RequiresKey:  false,
		DefaultModel: "local-model",
		LocalPort:    8000,
		Notes:        "Local vLLM OpenAI-compatible server",
	},
	{
		ID:           "llamacpp",
		Name:         "llama.cpp (Local)",
		Category:     "local",
		API:          "openai",
		BaseURL:      "http://127.0.0.1:8080/v1",
		RequiresKey:  false,
		DefaultModel: "local-model",
		LocalPort:    8080,
		Notes:        "Local llama.cpp llama-server",
	},
}

func clonePreset(p Preset) Preset {
	if len(p.SampleModels) > 0 {
		p.SampleModels = append([]string(nil), p.SampleModels...)
	}
	return p
}

// All returns a copy of the built-in provider preset catalog.
func All() []Preset {
	out := make([]Preset, len(catalog))
	for i, p := range catalog {
		out[i] = clonePreset(p)
	}
	return out
}

// Find looks up a preset by ID case-insensitively.
func Find(id string) (Preset, bool) {
	needle := strings.ToLower(strings.TrimSpace(id))
	if needle == "" {
		return Preset{}, false
	}
	for _, p := range catalog {
		if strings.ToLower(p.ID) == needle {
			return clonePreset(p), true
		}
	}
	return Preset{}, false
}

// ToProviderConfig converts a preset and optional overrides into a ProviderConfig.
func ToProviderConfig(p Preset, models []string, apiKeyEnvOverride, baseURLOverride string) config.ProviderConfig {
	baseURL := strings.TrimSpace(baseURLOverride)
	if baseURL == "" {
		baseURL = p.BaseURL
	}
	apiKeyEnv := strings.TrimSpace(apiKeyEnvOverride)
	if apiKeyEnv == "" {
		apiKeyEnv = p.APIKeyEnv
	}
	var modelIDs []string
	seen := map[string]bool{}
	for _, m := range models {
		trimmed := strings.TrimSpace(m)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		modelIDs = append(modelIDs, trimmed)
	}
	if len(modelIDs) == 0 {
		if p.DefaultModel != "" {
			modelIDs = append(modelIDs, p.DefaultModel)
		} else if len(p.SampleModels) > 0 {
			modelIDs = append(modelIDs, p.SampleModels[0])
		}
	}
	var modelConfigs []config.ModelConfig
	for _, id := range modelIDs {
		modelConfigs = append(modelConfigs, config.ModelConfig{
			ID:      id,
			Enabled: true,
		})
	}
	return config.ProviderConfig{
		ID:        p.ID,
		Name:      p.Name,
		API:       p.API,
		BaseURL:   baseURL,
		APIKeyEnv: apiKeyEnv,
		Models:    modelConfigs,
		Enabled:   true,
	}
}

// UpsertProvider replaces an existing provider with the same ID or appends it,
// and populates Routing.DefaultModel if currently unset.
func UpsertProvider(cfg config.Config, prov config.ProviderConfig) config.Config {
	out := cfg
	out.Providers = make([]config.ProviderConfig, len(cfg.Providers))
	copy(out.Providers, cfg.Providers)

	replaced := false
	for i, existing := range out.Providers {
		if existing.ID == prov.ID {
			out.Providers[i] = prov
			replaced = true
			break
		}
	}
	if !replaced {
		out.Providers = append(out.Providers, prov)
	}
	if out.Routing.DefaultModel == "" && prov.Enabled {
		for _, m := range prov.Models {
			if !m.Enabled {
				continue
			}
			if m.Alias != "" {
				out.Routing.DefaultModel = m.Alias
			} else {
				out.Routing.DefaultModel = m.ID
			}
			break
		}
	}
	return out
}
