package cloudcode

import (
	"encoding/json"
	"fmt"

	"arg-luna/internal/config"
)

func TransformExperiments(body []byte, cfg config.Config) ([]byte, error) {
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
