package server

import (
	"arg-luna/internal/agents"
	"arg-luna/internal/antigravity"
	"arg-luna/internal/buildinfo"
	"arg-luna/internal/config"
	"arg-luna/internal/discovery"
	"arg-luna/internal/plugin"
	"arg-luna/internal/presets"
	"arg-luna/internal/service"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"reflect"
	"time"
)

func (s *Server) models(w http.ResponseWriter, r *http.Request) {
	cfg, _ := s.current()
	data := make([]map[string]any, 0)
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
			data = append(data, map[string]any{"id": id, "object": "model", "owned_by": "arg-luna", "provider": p.ID})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"object": "list", "data": data})
}

func (s *Server) geminiModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, _ := s.current()
	list := make([]map[string]any, 0)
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
			display := m.Name
			if display == "" {
				display = "Luna " + id
			}
			inLim := m.ContextWindow
			if inLim <= 0 {
				inLim = 200000
			}
			outLim := m.MaxTokens
			if outLim <= 0 {
				outLim = 32768
			}
			list = append(list, map[string]any{
				"name":                       "models/" + id,
				"displayName":                display,
				"inputTokenLimit":            inLim,
				"outputTokenLimit":           outLim,
				"supportedGenerationMethods": []string{"generateContent", "streamGenerateContent", "countTokens"},
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": list})
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	cfg, rt := s.current()
	authMode := "loopback"
	if os.Getenv("ARG_LUNA_ADMIN_TOKEN") != "" {
		authMode = "token"
	}
	modelCount := 0
	for _, p := range cfg.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if m.Enabled {
				modelCount++
			}
		}
	}
	var uptimeSec int64
	if s.telemetry != nil {
		uptimeSec = s.telemetry.UptimeSeconds()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service":   "arg-luna",
		"version":   buildinfo.Version,
		"authMode":  authMode,
		"listen":    s.http.Addr,
		"routes":    rt.Status(),
		"providers": len(cfg.Providers),
		"models":    modelCount,
		"uptimeSec": uptimeSec,
		"cloudCode": s.cloudCodeStatus(),
		"winEnv":    antigravity.WindowsUserEnvStatus(),
		"plugin":    s.currentPluginStatus(),
	})
}

func (s *Server) adminConfig(w http.ResponseWriter, r *http.Request) {
	curCfg, _ := s.current()
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, curCfg)
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, curCfg.Server.MaxBodyBytes)
	defer r.Body.Close()
	var c config.Config
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid config"})
		return
	}
	c = c.Normalize()
	if err := c.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.configStore().Save(c); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "config save failed"})
		return
	}
	restartRequired, err := s.applyConfig(c)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp := map[string]any{"ok": true, "reloaded": true, "restartRequired": restartRequired}
	if (r.URL.Query().Get("sync") == "1" || r.URL.Query().Get("sync") == "true") && !c.Antigravity.IntegrationDisabled {
		if syncRes, syncErr := antigravity.SyncTargets(c, antigravity.MultiSyncOptions{
			Target:       "all",
			DryRun:       false,
			Backup:       true,
			GatewayAlive: true,
		}); syncErr == nil {
			resp["settingsChanged"] = syncRes.Changed
			resp["sync"] = syncRes
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) syncAntigravity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, _ := s.current()
	target := r.URL.Query().Get("target")
	dry := r.URL.Query().Get("dryRun") != "false"
	remove := r.URL.Query().Get("remove") == "true"

	if r.Body != nil && r.Body != http.NoBody {
		var body struct {
			Target string `json:"target"`
			DryRun *bool  `json:"dryRun"`
			Remove *bool  `json:"remove"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err == nil {
			if body.Target != "" {
				target = body.Target
			}
			if body.DryRun != nil {
				dry = *body.DryRun
			}
			if body.Remove != nil {
				remove = *body.Remove
			}
		}
		r.Body.Close()
	}
	if target == "" {
		target = "cli"
	}
	if !dry {
		if remove && !cfg.Antigravity.IntegrationDisabled {
			next := cfg
			next.Antigravity.IntegrationDisabled = true
			if _, err := s.saveAndApplyConfig(next); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			cfg = next
		} else if !remove && cfg.Antigravity.IntegrationDisabled {
			next := cfg
			next.Antigravity.IntegrationDisabled = false
			if _, err := s.saveAndApplyConfig(next); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			cfg = next
		}
	}
	res, err := antigravity.SyncTargets(cfg, antigravity.MultiSyncOptions{
		Target:       target,
		DryRun:       dry,
		Remove:       remove,
		Backup:       true,
		GatewayAlive: true,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if !dry && remove {
		// Remove all 4 integration points: settings/WinEnv (done above), OS auto-start,
		// Antigravity plugin files, and plugin/sidecar registration in ~/.gemini/config/config.json.
		_, _ = service.UninstallUserService("", false)
		_, _ = plugin.Uninstall(plugin.DefaultInstallPath(), false)
		_, _ = plugin.RegisterInAntigravityConfig("", false, false)
	} else if !dry && !remove {
		// Restore all 4 integration points symmetrically when applying integration:
		// settings/WinEnv (done above), plugin + registration, and OS auto-start descriptor.
		if _, err := plugin.Install(plugin.DefaultInstallPath(), false); err == nil {
			_, _ = plugin.RegisterInAntigravityConfig("", true, false)
		}
		if exe, err := os.Executable(); err == nil && exe != "" {
			_, _ = service.InstallUserService(exe, "", false, false, "")
		}
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) shutdownServer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.shutdownMu.Lock()
	fn := s.shutdownFn
	s.shutdownMu.Unlock()
	if fn == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "shutdown handler not configured"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "shuttingDown": true})
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	go func() {
		time.Sleep(150 * time.Millisecond)
		fn()
	}()
}

func (s *Server) agentsStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, _ := s.current()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"agents": agents.StatusAll(cfg),
	})
}

func (s *Server) syncAgent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, _ := s.current()
	var in agents.SyncOptions
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid agent sync payload"})
		return
	}
	res, err := agents.Sync(cfg, in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) detectLocal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	runtimes := discovery.Probe(r.Context(), discovery.DefaultTargets(), nil)
	found := make([]string, 0)
	for _, rt := range runtimes {
		if rt.Reachable {
			found = append(found, rt.BaseURL)
		}
	}
	resp := map[string]any{
		"providers": found,
		"runtimes":  runtimes,
	}
	if r.Method == http.MethodPost {
		var body struct {
			Add    bool   `json:"add"`
			Sync   bool   `json:"sync"`
			Target string `json:"target"`
		}
		if r.Body != nil {
			defer r.Body.Close()
			curCfg, _ := s.current()
			limited := http.MaxBytesReader(w, r.Body, curCfg.Server.MaxBodyBytes)
			raw, err := io.ReadAll(limited)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
				return
			}
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &body); err != nil {
					writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
					return
				}
			}
		}
		add := body.Add || r.URL.Query().Get("add") == "true"
		syncFlag := body.Sync || r.URL.Query().Get("sync") == "true"
		target := body.Target
		if target == "" {
			target = r.URL.Query().Get("target")
		}
		if target == "" {
			target = "all"
		}
		if add {
			curCfg, _ := s.current()
			merged, added := discovery.MergeDetected(curCfg, runtimes)
			merged = merged.Normalize()
			if err := merged.Validate(); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err := s.configStore().Save(merged); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "config save failed"})
				return
			}
			restartRequired, err := s.applyConfig(merged)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			resp["added"] = added
			resp["reloaded"] = true
			resp["restartRequired"] = restartRequired
			if syncFlag && !merged.Antigravity.IntegrationDisabled {
				syncRes, err := antigravity.SyncTargets(merged, antigravity.MultiSyncOptions{
					Target:       target,
					DryRun:       false,
					Backup:       true,
					GatewayAlive: true,
				})
				if err != nil {
					writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
					return
				}
				resp["sync"] = syncRes
			}
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) listPresets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"presets": presets.All()})
}

func (s *Server) addProviderFromPreset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	curCfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, curCfg.Server.MaxBodyBytes)
	defer r.Body.Close()
	var in struct {
		PresetID  string   `json:"presetId"`
		Models    []string `json:"models"`
		APIKeyEnv string   `json:"apiKeyEnv"`
		BaseURL   string   `json:"baseUrl"`
		APIKey    string   `json:"apiKey"`
		AutoFetch bool     `json:"autoFetch"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	preset, ok := presets.Find(in.PresetID)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown preset"})
		return
	}
	cleanEnv, cleanKey, migrated := normalizeProviderAuthInput(in.APIKeyEnv, in.APIKey)
	modelsInput := in.Models
	if in.AutoFetch && len(modelsInput) == 0 {
		probeProv := presets.ToProviderConfig(preset, nil, cleanEnv, in.BaseURL)
		if fetched, err := discovery.FetchProviderModels(r.Context(), nil, probeProv, cleanKey, s.authHook().Resolve); err == nil && len(fetched) > 0 {
			modelsInput = fetched
		}
	}
	prov := presets.ToProviderConfig(preset, modelsInput, cleanEnv, in.BaseURL)
	next := presets.UpsertProvider(curCfg, prov)
	next = s.storeInlineProviderKey(r.Context(), next, prov.ID, cleanKey).Normalize()
	if err := next.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.configStore().Save(next); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "config save failed"})
		return
	}
	restartRequired, err := s.applyConfig(next)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp := map[string]any{
		"ok":              true,
		"provider":        prov,
		"reloaded":        true,
		"restartRequired": restartRequired,
	}
	if migrated {
		resp["apiKeyMigrated"] = true
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) reload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	c, err := s.configStore().Load()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "reload failed"})
		return
	}
	curCfg, _ := s.current()
	if reflect.DeepEqual(curCfg, c) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "changed": false, "reloaded": false, "restartRequired": false})
		return
	}
	restartRequired, err := s.applyConfig(c)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "changed": true, "reloaded": true, "restartRequired": restartRequired})
}
