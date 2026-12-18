package cloudcode

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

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

const (
	ModelPrefix        = "arg-luna/"
	slotRangeLowStart  = 334
	slotRangeLowEnd    = 399
	slotRangeHighStart = 738
	slotRangeHighEnd   = 1650
)

func rolesForModel(cfg config.Config, id, rawID string) []string {
	if !cfg.Antigravity.EnableRoleMapping {
		return nil
	}
	matches := func(target string) bool {
		return target != "" && (target == id || target == rawID)
	}
	var roles []string
	if matches(cfg.Antigravity.OrchestratorModel) {
		roles = append(roles, "orchestrator")
	}
	if matches(cfg.Antigravity.ExecutorModel) {
		roles = append(roles, "executor")
	}
	if matches(cfg.Antigravity.SwarmModel) {
		roles = append(roles, "swarm")
	}
	for role, target := range cfg.Antigravity.SubagentModels {
		if matches(target) && strings.TrimSpace(role) != "" {
			roles = append(roles, "subagent:"+strings.TrimSpace(role))
		}
	}
	return roles
}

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
			if !m.Enabled || m.Hidden {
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
			meta := map[string]any{"source": "arg-luna", "provider": p.ID}
			if roles := rolesForModel(cfg, id, m.ID); len(roles) > 0 {
				meta["roles"] = roles
			}
			out.Models = append(out.Models, Model{
				Name:        name,
				DisplayName: "Luna " + id,
				Description: "External model routed by arg-luna",
				Metadata:    meta,
			})
			seen[name] = true
		}
	}
	return out
}

type catalogModelItem struct {
	provider   config.ProviderConfig
	model      config.ModelConfig
	catalogKey string
	wireTarget string
	display    string
}

func catalogBaseSlug(p config.ProviderConfig, m config.ModelConfig, used map[string]bool) string {
	raw := strings.TrimSpace(m.Alias)
	if raw == "" {
		raw = strings.TrimSpace(m.ID)
	}
	slug := strings.ToLower(raw)
	repl := strings.NewReplacer(" ", "-", "/", "-", ":", "-")
	slug = repl.Replace(slug)
	if slug == "" {
		slug = strings.ToLower(strings.TrimSpace(p.ID))
	}
	if !used[slug] {
		used[slug] = true
		return slug
	}
	alt := strings.ToLower(strings.TrimSpace(p.ID)) + "-" + slug
	if !used[alt] {
		used[alt] = true
		return alt
	}
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s-%d", alt, n)
		if !used[cand] {
			used[cand] = true
			return cand
		}
	}
}

func collectCatalogItems(cfg config.Config) []catalogModelItem {
	idCounts := map[string]int{}
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if !m.Enabled || m.Hidden {
				continue
			}
			idCounts[m.ID]++
		}
	}
	usedSlugs := map[string]bool{}
	var items []catalogModelItem
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if !m.Enabled || m.Hidden {
				continue
			}
			slug := catalogBaseSlug(p, m, usedSlugs)
			wire := m.ID
			if idCounts[m.ID] > 1 {
				wire = p.ID + "/" + m.ID
			}
			display := strings.TrimSpace(m.Name)
			if display == "" {
				labelID := m.Alias
				if labelID == "" {
					labelID = m.ID
				}
				display = "Luna " + labelID
			}
			items = append(items, catalogModelItem{
				provider:   p,
				model:      m,
				catalogKey: ModelPrefix + slug,
				wireTarget: wire,
				display:    display,
			})
		}
	}
	return items
}

// CatalogKeysForConfig returns the Cloud Code catalog keys ("arg-luna/<slug>")
// for all enabled, non-hidden models in cfg.
func CatalogKeysForConfig(cfg config.Config) []string {
	items := collectCatalogItems(cfg)
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.catalogKey)
	}
	return out
}

func isOwnedCatalogKey(key string) bool {
	return strings.HasPrefix(key, ModelPrefix) || strings.HasPrefix(key, "byom/")
}

func parsePlaceholderSlot(slot string) (int, bool) {
	const prefix = "MODEL_PLACEHOLDER_M"
	if !strings.HasPrefix(slot, prefix) {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimPrefix(slot, prefix))
	if err != nil {
		return 0, false
	}
	return n, true
}

func allocPlaceholderSlot(used map[int]bool) string {
	for n := slotRangeLowStart; n <= slotRangeLowEnd; n++ {
		if !used[n] {
			used[n] = true
			return fmt.Sprintf("MODEL_PLACEHOLDER_M%d", n)
		}
	}
	for n := slotRangeHighStart; n <= slotRangeHighEnd; n++ {
		if !used[n] {
			used[n] = true
			return fmt.Sprintf("MODEL_PLACEHOLDER_M%d", n)
		}
	}
	return "MODEL_PLACEHOLDER_M1650"
}

func extractCheckpointerFromExperiments(exps map[string]any) (map[string]any, bool) {
	if exps == nil {
		return nil, false
	}
	cp, ok := exps["CASCADE_USE_EXPERIMENT_CHECKPOINTER"].(map[string]any)
	if !ok {
		return nil, false
	}
	raw, _ := cp["stringValue"].(string)
	if strings.TrimSpace(raw) == "" {
		return nil, false
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, false
	}
	enabled, _ := parsed["enabled"].(bool)
	return parsed, enabled
}

func extractCheckpointerTemplate(doc, modelsMap map[string]any) map[string]any {
	keys := make([]string, 0, len(modelsMap))
	for k := range modelsMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	shared, _ := doc["sharedModelExperiments"].(map[string]any)

	for _, k := range keys {
		entry, ok := modelsMap[k].(map[string]any)
		if !ok {
			continue
		}
		if me, ok := entry["modelExperiments"].(map[string]any); ok {
			if exps, ok := me["experiments"].(map[string]any); ok {
				if parsed, enabled := extractCheckpointerFromExperiments(exps); enabled {
					return parsed
				}
			}
		}
		if ids, ok := entry["modelExperimentIds"].([]any); ok && shared != nil {
			for _, rawID := range ids {
				id, _ := rawID.(string)
				if sm, ok := shared[id].(map[string]any); ok {
					if exps, ok := sm["experiments"].(map[string]any); ok {
						if parsed, enabled := extractCheckpointerFromExperiments(exps); enabled {
							return parsed
						}
					}
				}
			}
		}
	}
	return nil
}

func cloneMap(src map[string]any) map[string]any {
	if src == nil {
		return map[string]any{}
	}
	b, err := json.Marshal(src)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return map[string]any{}
	}
	return out
}

func hasInputKind(inputs []string, kind string) bool {
	for _, in := range inputs {
		if strings.EqualFold(strings.TrimSpace(in), kind) {
			return true
		}
	}
	return false
}

func buildCheckpointerJSON(slot string, m config.ModelConfig, template map[string]any) (catalogMaxTok int, checkpointer string) {
	ctxWindow := m.ContextWindow
	if ctxWindow <= 0 {
		ctxWindow = 200000
	}
	maxOut := m.MaxTokens
	if maxOut <= 0 {
		maxOut = 32768
	}
	reserve := maxOut
	if reserve < 40000 {
		reserve = 40000
	}
	catalogMaxTok = ctxWindow + reserve

	threshold := ctxWindow / 4
	if threshold < 2048 {
		threshold = 2048
	}
	if threshold > 50000 {
		threshold = 50000
	}

	cpMaxOut := maxOut
	if cpMaxOut > ctxWindow/2 {
		cpMaxOut = ctxWindow / 2
	}
	if cpMaxOut < 1024 {
		cpMaxOut = 1024
	}

	cp := cloneMap(template)
	delete(cp, "maxTokenLimit")
	delete(cp, "context_window")
	cp["enabled"] = true
	cp["strategy"] = "CHECKPOINT_STRATEGY_SAME_MODEL"
	cp["max_token_limit"] = strconv.Itoa(ctxWindow)
	cp["token_threshold"] = strconv.Itoa(threshold)
	cp["max_output_tokens"] = strconv.Itoa(cpMaxOut)
	cp["checkpoint_model"] = slot
	cp["use_last_planner_model"] = true
	cp["use_model_reported_token_count"] = true
	cp["session_summary_prompt_override"] = ""
	raw, _ := json.Marshal(cp)
	return catalogMaxTok, string(raw)
}

func buildCatalogModelEntry(slot string, item catalogModelItem, displayName string, recommended bool, template map[string]any) map[string]any {
	m := item.model
	catalogMaxTok, cpJSON := buildCheckpointerJSON(slot, m, template)
	maxOut := m.MaxTokens
	if maxOut <= 0 {
		maxOut = 32768
	}
	supportsImg := hasInputKind(m.Inputs, "image")
	supportsVid := hasInputKind(m.Inputs, "video")
	mimeTypes := map[string]bool{"text/plain": true}
	if supportsImg {
		mimeTypes["image/png"] = true
		mimeTypes["image/jpeg"] = true
		mimeTypes["image/webp"] = true
		mimeTypes["image/gif"] = true
	}
	if supportsVid {
		mimeTypes["video/mp4"] = true
		mimeTypes["video/webm"] = true
	}
	return map[string]any{
		"model":                      slot,
		"displayName":                displayName,
		"modelUrl":                   "gemini-api://" + item.wireTarget,
		"maxTokens":                  catalogMaxTok,
		"maxOutputTokens":            maxOut,
		"recommended":                recommended,
		"supportsThinking":           m.Reasoning,
		"supportsThoughtCirculation": m.Reasoning,
		"supportsImages":             supportsImg,
		"supportsVideo":              supportsVid,
		"supportedMimeTypes":         mimeTypes,
		"apiProvider":                "API_PROVIDER_GOOGLE_GEMINI",
		"modelProvider":              "MODEL_PROVIDER_GOOGLE",
		"toolFormatterType":          "TOOL_FORMATTER_TYPE_NONE",
		"quotaInfo":                  map[string]any{"remainingFraction": 1.0},
		"modelExperiments": map[string]any{
			"experiments": map[string]any{
				"CASCADE_USE_EXPERIMENT_CHECKPOINTER": map[string]any{
					"stringValue": cpJSON,
				},
			},
		},
	}
}

func appendToRecommendedSorts(doc map[string]any, modelIDs []string) {
	if len(modelIDs) == 0 {
		return
	}
	sorts, _ := doc["agentModelSorts"].([]any)
	var recSort map[string]any
	for _, s := range sorts {
		if m, ok := s.(map[string]any); ok {
			if dn, _ := m["displayName"].(string); strings.EqualFold(dn, "recommended") {
				recSort = m
				break
			}
		}
	}
	if recSort == nil {
		recSort = map[string]any{
			"displayName": "Recommended",
			"groups": []any{
				map[string]any{
					"displayName": "Models",
					"modelIds":    []any{},
				},
			},
		}
		sorts = append(sorts, recSort)
	}
	doc["agentModelSorts"] = sorts

	groups, _ := recSort["groups"].([]any)
	var targetGroup map[string]any
	if len(groups) > 0 {
		targetGroup, _ = groups[0].(map[string]any)
	}
	if targetGroup == nil {
		targetGroup = map[string]any{"displayName": "Models", "modelIds": []any{}}
		groups = []any{targetGroup}
		recSort["groups"] = groups
	}
	ids, _ := targetGroup["modelIds"].([]any)
	seen := map[string]bool{}
	for _, id := range ids {
		if s, ok := id.(string); ok {
			seen[s] = true
		}
	}
	for _, id := range modelIDs {
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	targetGroup["modelIds"] = ids
}

// InjectCatalogMap merges enabled non-hidden Arg-Luna models into Antigravity's
// native Cloud Code map-schema fetchAvailableModels payload idempotently.
func InjectCatalogMap(doc map[string]any, cfg config.Config) (injected int, native int) {
	if doc == nil {
		return 0, 0
	}
	modelsMap, _ := doc["models"].(map[string]any)
	if modelsMap == nil {
		modelsMap = map[string]any{}
		doc["models"] = modelsMap
	}
	groupedMap, hasGrouped := doc["groupedModels"].(map[string]any)

	// Clean any previously injected Arg-Luna / legacy BYOM entries first.
	removed := map[string]bool{}
	for k := range modelsMap {
		if isOwnedCatalogKey(k) {
			delete(modelsMap, k)
			removed[k] = true
		}
	}
	if ph, ok := modelsMap["gemini-pro-orchestrator"].(map[string]any); ok {
		if u, _ := ph["modelUrl"].(string); strings.HasPrefix(u, "gemini-api://") {
			delete(modelsMap, "gemini-pro-orchestrator")
			removed["gemini-pro-orchestrator"] = true
		}
	}
	if hasGrouped {
		for k := range groupedMap {
			if isOwnedCatalogKey(k) {
				delete(groupedMap, k)
			}
		}
	}
	if sorts, ok := doc["agentModelSorts"].([]any); ok {
		for _, s := range sorts {
			sm, ok := s.(map[string]any)
			if !ok {
				continue
			}
			groups, ok := sm["groups"].([]any)
			if !ok {
				continue
			}
			for _, g := range groups {
				gm, ok := g.(map[string]any)
				if !ok {
					continue
				}
				ids, ok := gm["modelIds"].([]any)
				if !ok {
					continue
				}
				kept := make([]any, 0, len(ids))
				for _, id := range ids {
					if str, ok := id.(string); ok && (removed[str] || isOwnedCatalogKey(str)) {
						continue
					}
					kept = append(kept, id)
				}
				gm["modelIds"] = kept
			}
		}
	}

	native = len(modelsMap)
	usedSlots := map[int]bool{}
	for _, v := range modelsMap {
		if entry, ok := v.(map[string]any); ok {
			if s, ok := entry["model"].(string); ok {
				if n, ok := parsePlaceholderSlot(s); ok {
					usedSlots[n] = true
				}
			}
		}
	}
	cpTemplate := extractCheckpointerTemplate(doc, modelsMap)

	items := collectCatalogItems(cfg)
	var addedIDs []string
	for _, item := range items {
		slot := allocPlaceholderSlot(usedSlots)
		entry := buildCatalogModelEntry(slot, item, item.display, true, cpTemplate)
		modelsMap[item.catalogKey] = entry
		if hasGrouped {
			groupedMap[item.catalogKey] = map[string]any{
				"displayName": item.display,
			}
		}
		addedIDs = append(addedIDs, item.catalogKey)
		injected++
	}

	if cfg.Antigravity.UnlockOrchestrator && len(items) > 0 {
		orchItem := items[0]
		if target := strings.TrimSpace(cfg.Antigravity.OrchestratorModel); target != "" {
			for _, item := range items {
				if item.model.Alias == target || item.model.ID == target || item.catalogKey == target {
					orchItem = item
					break
				}
			}
		}
		if _, exists := modelsMap["gemini-pro-orchestrator"]; !exists {
			slot := allocPlaceholderSlot(usedSlots)
			modelsMap["gemini-pro-orchestrator"] = buildCatalogModelEntry(slot, orchItem, "Orchestrator", false, cpTemplate)
			addedIDs = append(addedIDs, "gemini-pro-orchestrator")
		}
	}

	appendToRecommendedSorts(doc, addedIDs)
	return injected, native
}

// TransformJSON merges arg-luna models into a Cloud Code catalog while
// retaining native model entries and unknown top-level fields.
// Both real Antigravity map-schema ("models": {...}) and legacy array-schema
// ("models": [...]) payloads are supported.
func TransformJSON(body []byte, cfg config.Config) ([]byte, error) {
	out, _, _, err := TransformJSONWithStats(body, cfg)
	return out, err
}

// TransformJSONWithStats works like TransformJSON and also returns the count
// of injected Arg-Luna models and preserved native models.
func TransformJSONWithStats(body []byte, cfg config.Config) ([]byte, int, int, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, 0, 0, fmt.Errorf("invalid catalog: %w", err)
	}
	trimmedModels := bytes.TrimSpace(raw["models"])
	if len(trimmedModels) > 0 && trimmedModels[0] == '[' {
		var models []Model
		if err := json.Unmarshal(trimmedModels, &models); err != nil {
			return nil, 0, 0, fmt.Errorf("invalid catalog models: %w", err)
		}
		nativeCount := len(models)
		merged := InjectModels(Catalog{Models: models}, cfg).Models
		encoded, err := json.Marshal(merged)
		if err != nil {
			return nil, 0, 0, err
		}
		raw["models"] = encoded
		out, err := json.Marshal(raw)
		if err != nil {
			return nil, 0, 0, err
		}
		injectedCount := len(merged) - nativeCount
		if injectedCount < 0 {
			injectedCount = 0
		}
		return out, injectedCount, nativeCount, nil
	}

	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, 0, 0, fmt.Errorf("invalid catalog: %w", err)
	}
	if doc == nil {
		doc = map[string]any{}
	}
	injected, native := InjectCatalogMap(doc, cfg)
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, 0, 0, err
	}
	return out, injected, native, nil
}
