package server

import (
	"arg-luna/internal/antigravity"
	"arg-luna/internal/auth"
	"arg-luna/internal/buildinfo"
	"arg-luna/internal/config"
	"arg-luna/internal/discovery"
	"arg-luna/internal/presets"
	"arg-luna/internal/protocol"
	"arg-luna/internal/release"
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func isValidEnvVarName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlpha := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isAlpha {
			return false
		}
		if !isAlpha && !isDigit {
			return false
		}
	}
	return true
}

// normalizeProviderAuthInput prevents users from accidentally persisting a raw
// API key inside apiKeyEnv by moving non-identifier values into the encrypted
// inline apiKey slot.
func normalizeProviderAuthInput(apiKeyEnv, apiKey string) (cleanEnv, cleanKey string, migrated bool) {
	envVal := strings.TrimSpace(apiKeyEnv)
	keyVal := strings.TrimSpace(apiKey)
	if strings.HasPrefix(envVal, "$") && isValidEnvVarName(strings.TrimPrefix(envVal, "$")) {
		envVal = strings.TrimPrefix(envVal, "$")
	}
	if keyVal == "" && envVal != "" && !isValidEnvVarName(envVal) {
		return "", envVal, true
	}
	return envVal, keyVal, false
}

func (s *Server) saveAndApplyConfig(next config.Config) (bool, error) {
	next = next.Normalize()
	if err := next.Validate(); err != nil {
		return false, err
	}
	if err := s.configStore().Save(next); err != nil {
		return false, err
	}
	return s.applyConfig(next)
}

func (s *Server) storeInlineProviderKey(ctx context.Context, cfg config.Config, providerID, apiKey string) config.Config {
	key := strings.TrimSpace(apiKey)
	if key == "" || strings.TrimSpace(providerID) == "" || s.authMgr == nil {
		return cfg
	}
	if s.persistentTokenStoreEnabled(cfg) {
		if st, err := auth.OpenDefaultTokenStore(filepath.Dir(s.configStore().Path()), cfg.Accounts.StorageBackend); err == nil {
			s.authMgr.UseStore(st)
		}
	}
	acctID := providerID + "-key"
	meta := config.AccountMetadata{
		ID:            acctID,
		Provider:      providerID,
		Label:         providerID + " key",
		Priority:      10,
		Enabled:       true,
		TokenStoreKey: acctID,
	}
	if err := s.authMgr.AddAccount(ctx, meta, auth.Token{AccessToken: key}); err != nil {
		return cfg
	}
	out := cfg
	out.Accounts.Accounts = append([]config.AccountMetadata(nil), cfg.Accounts.Accounts...)
	for i, existing := range out.Accounts.Accounts {
		if existing.ID == acctID {
			out.Accounts.Accounts[i] = meta
			return out
		}
	}
	out.Accounts.Accounts = append(out.Accounts.Accounts, meta)
	return out
}

func (s *Server) upsertProvider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curCfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, curCfg.Server.MaxBodyBytes)
	defer r.Body.Close()

	var in struct {
		ID        string               `json:"id"`
		Name      string               `json:"name"`
		API       string               `json:"api"`
		BaseURL   string               `json:"baseUrl"`
		APIKeyEnv string               `json:"apiKeyEnv"`
		Models    []config.ModelConfig `json:"models"`
		Enabled   *bool                `json:"enabled"`
		AutoFetch *bool                `json:"autoFetch"`
		APIKey    string               `json:"apiKey"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid provider payload"})
		return
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	cleanEnv, cleanKey, migrated := normalizeProviderAuthInput(in.APIKeyEnv, in.APIKey)
	prov := config.ProviderConfig{
		ID:        strings.TrimSpace(in.ID),
		Name:      strings.TrimSpace(in.Name),
		API:       strings.TrimSpace(in.API),
		BaseURL:   strings.TrimSpace(in.BaseURL),
		APIKeyEnv: cleanEnv,
		Models:    in.Models,
		Enabled:   enabled,
	}

	var fetched []string
	var fetchErr string
	shouldFetch := len(prov.Models) == 0 || (in.AutoFetch != nil && *in.AutoFetch)
	if shouldFetch {
		models, err := discovery.FetchProviderModels(r.Context(), nil, prov, cleanKey, s.authHook().Resolve)
		if err != nil {
			fetchErr = protocol.SanitizeErrorMessage(err.Error())
		} else {
			fetched = models
			prov, _ = discovery.MergeProviderModels(prov, models)
		}
	}

	next := presets.UpsertProvider(curCfg, prov)
	next = s.storeInlineProviderKey(r.Context(), next, prov.ID, cleanKey)
	restartRequired, err := s.saveAndApplyConfig(next)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp := map[string]any{
		"ok":              true,
		"provider":        prov,
		"fetchedCount":    len(fetched),
		"reloaded":        true,
		"restartRequired": restartRequired,
	}
	if migrated {
		resp["apiKeyMigrated"] = true
	}
	if fetchErr != "" {
		resp["fetchError"] = fetchErr
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) fetchProviderModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curCfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, curCfg.Server.MaxBodyBytes)
	defer r.Body.Close()

	var in struct {
		ProviderID string `json:"providerId"`
		API        string `json:"api"`
		BaseURL    string `json:"baseUrl"`
		APIKeyEnv  string `json:"apiKeyEnv"`
		APIKey     string `json:"apiKey"`
		Save       *bool  `json:"save"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	prov := config.ProviderConfig{
		ID:        strings.TrimSpace(in.ProviderID),
		API:       strings.TrimSpace(in.API),
		BaseURL:   strings.TrimSpace(in.BaseURL),
		APIKeyEnv: strings.TrimSpace(in.APIKeyEnv),
		Enabled:   true,
	}
	existingIdx := -1
	for i, p := range curCfg.Providers {
		if p.ID == prov.ID {
			existingIdx = i
			if prov.API == "" {
				prov.API = p.API
			}
			if prov.BaseURL == "" {
				prov.BaseURL = p.BaseURL
			}
			if prov.APIKeyEnv == "" {
				prov.APIKeyEnv = p.APIKeyEnv
			}
			break
		}
	}
	if prov.BaseURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "providerId or baseUrl is required"})
		return
	}
	models, err := discovery.FetchProviderModels(r.Context(), nil, prov, in.APIKey, s.authHook().Resolve)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":         false,
			"providerId": prov.ID,
			"error":      protocol.SanitizeErrorMessage(err.Error()),
		})
		return
	}

	shouldSave := existingIdx >= 0
	if in.Save != nil {
		shouldSave = *in.Save && existingIdx >= 0
	}
	addedCount := 0
	if shouldSave {
		next := curCfg
		next.Providers = append([]config.ProviderConfig(nil), curCfg.Providers...)
		merged, added := discovery.MergeProviderModels(next.Providers[existingIdx], models)
		addedCount = added
		next.Providers[existingIdx] = merged
		next.Routing.DefaultModel = pickValidDefaultModel(next)
		if _, saveErr := s.saveAndApplyConfig(next); saveErr != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": saveErr.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"providerId": prov.ID,
		"models":     models,
		"addedCount": addedCount,
		"saved":      shouldSave,
	})
}

func (s *Server) providerByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimSpace(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v1/providers/"), "/"))
	if id == "" || strings.Contains(id, "/") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "provider id is required"})
		return
	}
	s.removeProviderByID(w, id)
}

func (s *Server) deleteProviderBody(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	defer r.Body.Close()
	id := strings.TrimSpace(in.ID)
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "provider id is required"})
		return
	}
	s.removeProviderByID(w, id)
}

func (s *Server) removeProviderByID(w http.ResponseWriter, id string) {
	curCfg, _ := s.current()
	next := curCfg
	filtered := make([]config.ProviderConfig, 0, len(curCfg.Providers))
	removed := false
	for _, p := range curCfg.Providers {
		if p.ID == id {
			removed = true
			continue
		}
		filtered = append(filtered, p)
	}
	if !removed {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "provider not found"})
		return
	}
	next.Providers = filtered
	next.Routing.DefaultModel = pickValidDefaultModel(next)
	restartRequired, err := s.saveAndApplyConfig(next)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"deleted":         id,
		"reloaded":        true,
		"restartRequired": restartRequired,
	})
}

func pickValidDefaultModel(cfg config.Config) string {
	var first string
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if !m.Enabled {
				continue
			}
			name := m.ID
			if m.Alias != "" {
				name = m.Alias
			}
			if name == cfg.Routing.DefaultModel {
				return name
			}
			if first == "" {
				first = name
			}
		}
	}
	return first
}

func (s *Server) toggleModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curCfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, curCfg.Server.MaxBodyBytes)
	defer r.Body.Close()

	var in struct {
		ProviderID    string   `json:"providerId"`
		ModelID       string   `json:"modelId"`
		ModelIDs      []string `json:"modelIds"`
		Enabled       *bool    `json:"enabled"`
		Alias         *string  `json:"alias"`
		SupportsTools *bool    `json:"supportsTools"`
		Delete        bool     `json:"delete"`
		Upsert        bool     `json:"upsert"`
		SetDefault    bool     `json:"setDefault"`
		Bulk          bool     `json:"bulk"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid model payload"})
		return
	}
	in.ProviderID = strings.TrimSpace(in.ProviderID)
	in.ModelID = strings.TrimSpace(in.ModelID)
	if in.Bulk {
		if in.ProviderID == "" || in.Enabled == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "providerId and enabled are required for bulk toggle"})
			return
		}
	} else if in.ProviderID == "" || in.ModelID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "providerId and modelId are required"})
		return
	}

	next := curCfg
	next.Providers = append([]config.ProviderConfig(nil), curCfg.Providers...)
	pIdx := -1
	for i := range next.Providers {
		if next.Providers[i].ID == in.ProviderID {
			pIdx = i
			break
		}
	}
	if pIdx < 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "provider not found"})
		return
	}
	prov := next.Providers[pIdx]
	prov.Models = append([]config.ModelConfig(nil), prov.Models...)

	if in.Bulk {
		var filter map[string]bool
		if len(in.ModelIDs) > 0 {
			filter = make(map[string]bool, len(in.ModelIDs))
			for _, id := range in.ModelIDs {
				id = strings.TrimSpace(id)
				if id != "" {
					filter[id] = true
				}
			}
		}
		updated := 0
		for i := range prov.Models {
			if filter == nil || filter[prov.Models[i].ID] {
				prov.Models[i].Enabled = *in.Enabled
				updated++
			}
		}
		next.Providers[pIdx] = prov
		next.Routing.DefaultModel = pickValidDefaultModel(next)
		restartRequired, err := s.saveAndApplyConfig(next)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"providerId":      in.ProviderID,
			"enabled":         *in.Enabled,
			"updated":         updated,
			"total":           len(prov.Models),
			"reloaded":        true,
			"restartRequired": restartRequired,
			"defaultModel":    next.Routing.DefaultModel,
		})
		return
	}

	mIdx := -1
	for i := range prov.Models {
		if prov.Models[i].ID == in.ModelID {
			mIdx = i
			break
		}
	}

	if in.Delete {
		if mIdx < 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "model not found"})
			return
		}
		prov.Models = append(prov.Models[:mIdx], prov.Models[mIdx+1:]...)
	} else if mIdx < 0 {
		if !in.Upsert {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "model not found"})
			return
		}
		enabled := true
		if in.Enabled != nil {
			enabled = *in.Enabled
		}
		mc := config.ModelConfig{ID: in.ModelID, Enabled: enabled}
		if in.Alias != nil {
			mc.Alias = strings.TrimSpace(*in.Alias)
		}
		if in.SupportsTools != nil {
			mc.SupportsTools = *in.SupportsTools
		}
		prov.Models = append(prov.Models, mc)
		mIdx = len(prov.Models) - 1
	} else {
		mc := prov.Models[mIdx]
		if in.Enabled != nil {
			mc.Enabled = *in.Enabled
		}
		if in.Alias != nil {
			mc.Alias = strings.TrimSpace(*in.Alias)
		}
		if in.SupportsTools != nil {
			mc.SupportsTools = *in.SupportsTools
		}
		prov.Models[mIdx] = mc
	}
	next.Providers[pIdx] = prov
	if in.SetDefault && !in.Delete && mIdx >= 0 {
		def := prov.Models[mIdx].ID
		if prov.Models[mIdx].Alias != "" {
			def = prov.Models[mIdx].Alias
		}
		next.Routing.DefaultModel = def
	} else {
		next.Routing.DefaultModel = pickValidDefaultModel(next)
	}

	restartRequired, err := s.saveAndApplyConfig(next)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"reloaded":        true,
		"restartRequired": restartRequired,
		"defaultModel":    next.Routing.DefaultModel,
	})
}

func (s *Server) updateRouting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curCfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, curCfg.Server.MaxBodyBytes)
	defer r.Body.Close()

	var in struct {
		Routing     *config.RoutingConfig     `json:"routing"`
		Guardrails  *config.GuardrailConfig   `json:"guardrails"`
		Antigravity *config.AntigravityConfig `json:"antigravity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid routing payload"})
		return
	}
	next := curCfg
	if in.Routing != nil {
		next.Routing = *in.Routing
	}
	if in.Guardrails != nil {
		next.Guardrails = *in.Guardrails
	}
	if in.Antigravity != nil {
		next.Antigravity = *in.Antigravity
	}
	restartRequired, err := s.saveAndApplyConfig(next)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	updatedCfg, _ := s.current()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"reloaded":        true,
		"restartRequired": restartRequired,
		"routing":         updatedCfg.Routing,
		"guardrails":      updatedCfg.Guardrails,
		"antigravity":     updatedCfg.Antigravity,
	})
}

func (s *Server) probeModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, rt := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	defer r.Body.Close()

	var in struct {
		Model string `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	model := rt.ResolveModel(strings.TrimSpace(in.Model))
	if model == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "model is required"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	start := time.Now()
	provID := rt.ProviderFor(model)
	resp, err := rt.Complete(ctx, protocol.ChatRequest{
		Model:     model,
		MaxTokens: 16,
		Messages:  []protocol.Message{{Role: "user", Content: []protocol.ContentPart{{Type: "text", Text: "Reply with ok."}}}},
	})
	latency := time.Since(start).Milliseconds()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":        false,
			"model":     model,
			"provider":  provID,
			"latencyMs": latency,
			"error":     protocol.SanitizeErrorMessage(err.Error()),
		})
		return
	}
	reply := ""
	if len(resp.Choices) > 0 {
		for _, p := range resp.Choices[0].Message.Content {
			if p.Type == "text" {
				reply += p.Text
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"model":     model,
		"provider":  provID,
		"latencyMs": latency,
		"reply":     reply,
		"usage":     resp.Usage,
	})
}

func (s *Server) toolTestModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, rt := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	defer r.Body.Close()

	var in struct {
		Model string `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	model := rt.ResolveModel(strings.TrimSpace(in.Model))
	if model == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "model is required"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	start := time.Now()
	provID := rt.ProviderFor(model)
	resp, err := rt.Complete(ctx, protocol.ChatRequest{
		Model:     model,
		MaxTokens: 64,
		Messages:  []protocol.Message{{Role: "user", Content: []protocol.ContentPart{{Type: "text", Text: "Call ping_tool with echo='hello'."}}}},
		Tools: []protocol.Tool{{
			Type: "function",
			Function: protocol.FunctionSchema{
				Name:        "ping_tool",
				Description: "Echo test tool",
				Parameters:  map[string]any{"type": "object", "properties": map[string]any{"echo": map[string]any{"type": "string"}}, "required": []string{"echo"}},
			},
		}},
	})
	latency := time.Since(start).Milliseconds()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":        false,
			"supported": false,
			"model":     model,
			"provider":  provID,
			"latencyMs": latency,
			"error":     protocol.SanitizeErrorMessage(err.Error()),
		})
		return
	}
	var toolCalls []protocol.ToolCall
	if len(resp.Choices) > 0 {
		toolCalls = resp.Choices[0].Message.ToolCalls
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"supported": len(toolCalls) > 0,
		"model":     model,
		"provider":  provID,
		"toolCalls": toolCalls,
		"latencyMs": latency,
	})
}

func (s *Server) exportUsage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" && r.Method == http.MethodPost && r.Body != nil {
		var body struct {
			Format string `json:"format"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body)
		r.Body.Close()
		format = strings.ToLower(strings.TrimSpace(body.Format))
	}
	events := s.telemetry.Snapshot()
	stats := s.telemetry.Stats()
	if format == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="arg-luna-usage.csv"`)
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"at", "requestId", "endpoint", "model", "provider", "stream", "status", "latencyMs", "inputTokens", "outputTokens", "totalTokens", "error"})
		for _, ev := range events {
			_ = cw.Write([]string{
				ev.At.UTC().Format(time.RFC3339Nano),
				ev.RequestID,
				ev.Endpoint,
				ev.Model,
				ev.Provider,
				strconv.FormatBool(ev.Stream),
				strconv.Itoa(ev.Status),
				strconv.FormatInt(ev.LatencyMS, 10),
				strconv.Itoa(ev.InputTokens),
				strconv.Itoa(ev.OutputTokens),
				strconv.Itoa(ev.TotalTokens),
				ev.Error,
			})
		}
		cw.Flush()
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="arg-luna-usage.json"`)
	writeJSON(w, http.StatusOK, map[string]any{
		"stats":  stats,
		"events": events,
	})
}

func (s *Server) usageSeries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rangeName := strings.TrimSpace(r.URL.Query().Get("range"))
	if rangeName == "" && r.Method == http.MethodPost && r.Body != nil {
		var body struct {
			Range string `json:"range"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body)
		r.Body.Close()
		rangeName = strings.TrimSpace(body.Range)
	}
	if rangeName == "" {
		rangeName = "hourly"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"range":   rangeName,
		"buckets": s.telemetry.Series(rangeName),
	})
}

func (s *Server) resetMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.telemetry != nil {
		s.telemetry.Reset()
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) resetBreakers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, rt := s.current()
	reset := rt.ResetBreakers()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "reset": reset})
}

func (s *Server) configExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curCfg, _ := s.current()
	// AccountMetadata never holds raw secrets; export providers/routing/guardrails/antigravity cleanly.
	exportCfg := curCfg
	pretty, err := json.MarshalIndent(exportCfg, "", "  ")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "export failed"})
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" && strings.HasSuffix(r.URL.Path, "/base64") {
		format = "base64"
	}
	if format == "base64" {
		writeJSON(w, http.StatusOK, map[string]any{
			"format": "base64",
			"data":   base64.StdEncoding.EncodeToString(pretty),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"format": "json",
		"data":   string(pretty),
		"config": exportCfg,
	})
}

func decodeImportPayload(rawData string) (config.Config, error) {
	s := strings.TrimSpace(rawData)
	if s == "" {
		return config.Config{}, http.ErrBodyNotAllowed
	}
	var cfg config.Config
	if strings.HasPrefix(s, "{") {
		if err := json.Unmarshal([]byte(s), &cfg); err != nil {
			return cfg, err
		}
		return cfg, nil
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if decoded, err := enc.DecodeString(s); err == nil {
			if err := json.Unmarshal(decoded, &cfg); err == nil {
				return cfg, nil
			}
		}
	}
	if err := json.Unmarshal([]byte(s), &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (s *Server) configImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curCfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, curCfg.Server.MaxBodyBytes)
	defer r.Body.Close()

	var in struct {
		Data string `json:"data"`
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid import payload"})
		return
	}
	imported, err := decodeImportPayload(in.Data)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unparseable configuration data"})
		return
	}
	mode := strings.ToLower(strings.TrimSpace(in.Mode))
	if mode == "" {
		mode = "merge"
	}

	next := curCfg
	switch mode {
	case "merge":
		for _, p := range imported.Providers {
			next = presets.UpsertProvider(next, p)
		}
		if imported.Routing.DefaultModel != "" || len(imported.Routing.FallbackOrder) > 0 {
			next.Routing = imported.Routing
		}
		if imported.Guardrails.MaxConcurrent > 0 {
			next.Guardrails = imported.Guardrails
		}
		if imported.Antigravity.OrchestratorModel != "" || imported.Antigravity.ExecutorModel != "" || imported.Antigravity.SwarmModel != "" || imported.Antigravity.UnlockOrchestrator || imported.Antigravity.GatewayMode || imported.Antigravity.EnableRoleMapping {
			next.Antigravity = imported.Antigravity
		}
	case "replace":
		next = imported
		if next.SchemaVersion == 0 {
			next.SchemaVersion = 1
		}
		if next.Server.Host == "" {
			next.Server = curCfg.Server
		}
		provIDs := map[string]bool{}
		for _, p := range next.Providers {
			provIDs[p.ID] = true
		}
		var keptAccts []config.AccountMetadata
		for _, a := range curCfg.Accounts.Accounts {
			if provIDs[a.Provider] {
				keptAccts = append(keptAccts, a)
			}
		}
		next.Accounts.Accounts = keptAccts
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "mode must be merge or replace"})
		return
	}

	next.Routing.DefaultModel = pickValidDefaultModel(next)
	restartRequired, err := s.saveAndApplyConfig(next)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	settingsChanged := false
	if !next.Antigravity.IntegrationDisabled {
		if syncRes, syncErr := antigravity.SyncTargets(next.Normalize(), antigravity.MultiSyncOptions{
			Target:       "all",
			DryRun:       false,
			Backup:       true,
			GatewayAlive: true,
		}); syncErr == nil {
			settingsChanged = syncRes.Changed
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"mode":            mode,
		"reloaded":        true,
		"restartRequired": restartRequired,
		"settingsChanged": settingsChanged,
	})
}

func (s *Server) antigravityStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, _ := s.current()
	models := antigravity.BuildModels(cfg)
	if models == nil {
		models = []map[string]any{}
	}
	snippetDoc := map[string]any{
		"customModelsConfig": map[string]any{
			"customModels": models,
		},
	}
	snippetBytes, _ := json.MarshalIndent(snippetDoc, "", "  ")

	pathExists := func(p string) bool {
		_, err := os.Stat(p)
		return err == nil
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"cloudCode": s.cloudCodeStatus(),
		"winEnv":    antigravity.WindowsUserEnvStatus(),
		"plugin":    s.currentPluginStatus(),
		"targets": map[string]any{
			"cli":     map[string]any{"path": antigravity.DefaultSettingsPath(), "exists": pathExists(antigravity.DefaultSettingsPath())},
			"hub":     map[string]any{"path": antigravity.DefaultHubPath(), "exists": pathExists(antigravity.DefaultHubPath())},
			"app":     map[string]any{"path": antigravity.DefaultAppPath(), "exists": pathExists(antigravity.DefaultAppPath())},
			"ide":     map[string]any{"path": antigravity.DefaultIDEPath(), "exists": pathExists(antigravity.DefaultIDEPath())},
			"gateway": map[string]any{"path": antigravity.DefaultGatewayConfigPath(), "exists": pathExists(antigravity.DefaultGatewayConfigPath()), "enabled": cfg.Antigravity.GatewayMode},
		},
		"snippet": string(snippetBytes),
	})
}

func (s *Server) checkUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	force := r.URL.Query().Get("force") == "true"
	info, _ := s.updateChecker.Check(r.Context(), release.UpdateCheckOptions{
		CurrentVersion: buildinfo.Version,
		Force:          force,
	})
	writeJSON(w, http.StatusOK, info)
}
