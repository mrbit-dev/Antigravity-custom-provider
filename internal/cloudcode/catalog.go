package cloudcode

import (
	"encoding/json"
	"fmt"

	"arg-luna/internal/config"
)

type Model struct {
	Name        string         `json:"name"`
	DisplayName string         `json:"displayName,omitempty"`
	Description string         `json:"description,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

type Catalog struct {
	Models  []Model             `json:"models"`
	Grouped map[string][]string `json:"groupedModels,omitempty"`
}

const ModelPrefix = "arg-luna/"

func InjectModels(c Catalog, cfg config.Config) Catalog {
	out := c
	seen := map[string]bool{}
	for _, m := range out.Models {
		seen[m.Name] = true
	}
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if !m.Enabled {
				continue
			}
			id := m.ID
			if m.Alias != "" {
				id = m.Alias
			}
			name := ModelPrefix + id
			if seen[name] {
				continue
			}
			out.Models = append(out.Models, Model{
				Name:        name,
				DisplayName: "Luna " + id,
				Description: "External model routed by arg-luna",
				Metadata:    map[string]any{"source": "arg-luna", "provider": p.ID},
			})
			seen[name] = true
		}
	}
	return out
}

// TransformJSON merges arg-luna models into a Cloud Code catalog while
// retaining native model entries and unknown top-level fields.
func TransformJSON(body []byte, cfg config.Config) ([]byte, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid catalog: %w", err)
	}
	var models []Model
	if value, ok := raw["models"]; ok && len(value) > 0 && string(value) != "null" {
		if err := json.Unmarshal(value, &models); err != nil {
			return nil, fmt.Errorf("invalid catalog models: %w", err)
		}
	}
	models = InjectModels(Catalog{Models: models}, cfg).Models
	encoded, err := json.Marshal(models)
	if err != nil {
		return nil, err
	}
	raw["models"] = encoded
	return json.Marshal(raw)
}
