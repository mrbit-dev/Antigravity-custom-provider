package cloudcode

import (
	"encoding/json"
	"fmt"
	"strings"

	"arg-luna/internal/config"
)

func mergeRoleStrings(existing []any, add []string, prepend bool) []any {
	cur := make([]string, 0, len(existing))
	seen := map[string]bool{}
	for _, raw := range existing {
		s, ok := raw.(string)
		if !ok || strings.TrimSpace(s) == "" || seen[s] {
			continue
		}
		cur = append(cur, s)
		seen[s] = true
	}
	var fresh []string
	for _, s := range add {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		fresh = append(fresh, s)
		seen[s] = true
	}
	merged := make([]string, 0, len(cur)+len(fresh))
	if prepend {
		merged = append(merged, fresh...)
		merged = append(merged, cur...)
	} else {
		merged = append(merged, cur...)
		merged = append(merged, fresh...)
	}
	out := make([]any, len(merged))
	for i, s := range merged {
		out[i] = s
	}
	return out
}

func injectOrchestratorRolesFlagList(flags []any, cfg config.Config) []any {
	keys := CatalogKeysForConfig(cfg)
	var extras []string
	for _, extra := range cfg.Antigravity.ExtraOrchestrators {
		if trimmed := strings.TrimSpace(extra); trimmed != "" {
			extras = append(extras, trimmed)
		}
	}
	if len(keys) == 0 && len(extras) == 0 {
		return flags
	}
	for _, item := range flags {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		if name != "orchestrator-model-roles" {
			continue
		}
		rawStr, _ := m["stringValue"].(string)
		if strings.TrimSpace(rawStr) == "" {
			continue
		}
		var roles map[string]any
		if err := json.Unmarshal([]byte(rawStr), &roles); err != nil {
			continue
		}
		orchAny, _ := roles["orchestrators"].([]any)
		execAny, _ := roles["executors"].([]any)

		orchAny = mergeRoleStrings(orchAny, keys, cfg.Antigravity.UnlockOrchestrator)
		if len(extras) > 0 {
			orchAny = mergeRoleStrings(orchAny, extras, false)
		}
		execAny = mergeRoleStrings(execAny, keys, cfg.Antigravity.UnlockOrchestrator)

		roles["orchestrators"] = orchAny
		roles["executors"] = execAny
		if encoded, err := json.Marshal(roles); err == nil {
			m["stringValue"] = string(encoded)
		}
	}
	return flags
}

func TransformExperiments(body []byte, cfg config.Config) ([]byte, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid Cloud Code JSON: %w", err)
	}
	if _, hasFlags := raw["flags"]; hasFlags {
		var doc map[string]any
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, fmt.Errorf("invalid Cloud Code JSON: %w", err)
		}
		if flags, ok := doc["flags"].([]any); ok {
			doc["flags"] = injectOrchestratorRolesFlagList(flags, cfg)
		}
		return json.Marshal(doc)
	}
	return injectExtensions(body, cfg, "experiments", func(value json.RawMessage) (json.RawMessage, error) {
		var items []map[string]any
		if len(value) > 0 && string(value) != "null" {
			if err := json.Unmarshal(value, &items); err != nil {
				return nil, err
			}
		}
		items = append(items, map[string]any{"name": "arg-luna", "enabled": true, "source": "arg-luna"})
		return json.Marshal(items)
	})
}

func TransformConfig(body []byte, cfg config.Config) ([]byte, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid Cloud Code JSON: %w", err)
	}
	if _, hasExpCfg := raw["experimentConfig"]; hasExpCfg {
		var doc map[string]any
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, fmt.Errorf("invalid Cloud Code JSON: %w", err)
		}
		if expCfg, ok := doc["experimentConfig"].(map[string]any); ok {
			if flags, ok := expCfg["experimentFlags"].([]any); ok {
				expCfg["experimentFlags"] = injectOrchestratorRolesFlagList(flags, cfg)
			}
		}
		return json.Marshal(doc)
	}
	return injectExtensions(body, cfg, "models", func(value json.RawMessage) (json.RawMessage, error) {
		var models []Model
		if len(value) > 0 && string(value) != "null" {
			if err := json.Unmarshal(value, &models); err != nil {
				return nil, err
			}
		}
		return json.Marshal(InjectModels(Catalog{Models: models}, cfg).Models)
	})
}

func injectExtensions(body []byte, cfg config.Config, field string, transform func(json.RawMessage) (json.RawMessage, error)) ([]byte, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid Cloud Code JSON: %w", err)
	}
	value, err := transform(raw[field])
	if err != nil {
		return nil, err
	}
	raw[field] = value
	return json.Marshal(raw)
}
