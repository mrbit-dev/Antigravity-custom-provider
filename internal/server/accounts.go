package server

import (
	"arg-luna/internal/auth"
	"arg-luna/internal/config"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

func (s *Server) accountsStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, _ := s.current()
	strat, sticky := s.accounts.Strategy()
	profiles := make([]string, 0, len(cfg.Accounts.OAuthProfiles))
	for _, p := range cfg.Accounts.OAuthProfiles {
		profiles = append(profiles, p.Name)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts":    s.accounts.Snapshot(),
		"strategy":    strat,
		"stickySec":   int(sticky.Seconds()),
		"cooldownSec": cfg.Accounts.CooldownSec,
		"profiles":    profiles,
		"at":          time.Now().UTC(),
	})
}

func (s *Server) accountsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.accountsStatus(w, r)
	case http.MethodPost:
		s.addAccount(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) addAccount(w http.ResponseWriter, r *http.Request) {
	cfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	defer r.Body.Close()

	var in struct {
		ID           string `json:"id"`
		Provider     string `json:"provider"`
		Label        string `json:"label"`
		Email        string `json:"email"`
		Plan         string `json:"plan"`
		Priority     int    `json:"priority"`
		Enabled      *bool  `json:"enabled"`
		TokenEnv     string `json:"tokenEnv"`
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid account payload"})
		return
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	meta := config.AccountMetadata{
		ID:            strings.TrimSpace(in.ID),
		Provider:      strings.TrimSpace(in.Provider),
		Label:         strings.TrimSpace(in.Label),
		Email:         strings.TrimSpace(in.Email),
		Plan:          strings.TrimSpace(in.Plan),
		Priority:      in.Priority,
		Enabled:       enabled,
		TokenEnv:      strings.TrimSpace(in.TokenEnv),
		TokenStoreKey: strings.TrimSpace(in.ID),
	}
	tok := auth.Token{
		AccessToken:  strings.TrimSpace(in.AccessToken),
		RefreshToken: strings.TrimSpace(in.RefreshToken),
	}
	if s.persistentTokenStoreEnabled(cfg) {
		if st, err := auth.OpenDefaultTokenStore(filepath.Dir(s.configStore().Path()), cfg.Accounts.StorageBackend); err == nil {
			s.authMgr.UseStore(st)
		}
	}
	if err := s.authMgr.AddAccount(r.Context(), meta, tok); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	next := cfg
	next.Accounts.Accounts = append([]config.AccountMetadata(nil), cfg.Accounts.Accounts...)
	replaced := false
	for i, existing := range next.Accounts.Accounts {
		if existing.ID == meta.ID {
			next.Accounts.Accounts[i] = meta
			replaced = true
			break
		}
	}
	if !replaced {
		next.Accounts.Accounts = append(next.Accounts.Accounts, meta)
	}
	next = next.Normalize()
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
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"reloaded":        true,
		"restartRequired": restartRequired,
		"accounts":        s.accounts.Snapshot(),
	})
}

func (s *Server) accountByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/accounts/")
	id = strings.TrimSpace(strings.Trim(id, "/"))
	if id == "" || strings.Contains(id, "/") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "account id is required"})
		return
	}
	s.removeAccountByID(w, r, id)
}

func (s *Server) deleteAccountBody(w http.ResponseWriter, r *http.Request) {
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
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "account id is required"})
		return
	}
	s.removeAccountByID(w, r, id)
}

func (s *Server) removeAccountByID(w http.ResponseWriter, r *http.Request, id string) {
	s.authMgr.RemoveAccount(r.Context(), id)
	cfg, _ := s.current()
	next := cfg
	filtered := make([]config.AccountMetadata, 0, len(cfg.Accounts.Accounts))
	for _, a := range cfg.Accounts.Accounts {
		if a.ID != id {
			filtered = append(filtered, a)
		}
	}
	next.Accounts.Accounts = filtered
	if err := s.configStore().Save(next); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "config save failed"})
		return
	}
	restartRequired, err := s.applyConfig(next)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"deleted":         id,
		"reloaded":        true,
		"restartRequired": restartRequired,
		"accounts":        s.accounts.Snapshot(),
	})
}

func (s *Server) updateAccountStrategy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	defer r.Body.Close()
	var in struct {
		Strategy    string `json:"strategy"`
		StickySec   *int   `json:"stickySec"`
		CooldownSec *int   `json:"cooldownSec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	next := cfg
	if in.Strategy != "" {
		next.Accounts.Strategy = in.Strategy
	}
	if in.StickySec != nil {
		next.Accounts.StickySec = *in.StickySec
	}
	if in.CooldownSec != nil {
		next.Accounts.CooldownSec = *in.CooldownSec
	}
	next = next.Normalize()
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
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"strategy":        next.Accounts.Strategy,
		"stickySec":       next.Accounts.StickySec,
		"cooldownSec":     next.Accounts.CooldownSec,
		"reloaded":        true,
		"restartRequired": restartRequired,
	})
}

func (s *Server) resetAccounts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		ID string `json:"id"`
	}
	if r.Body != nil {
		defer r.Body.Close()
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in)
	}
	s.accounts.Reset(strings.TrimSpace(in.ID))
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"accounts": s.accounts.Snapshot(),
	})
}

func (s *Server) startOAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg, _ := s.current()
	r.Body = http.MaxBytesReader(w, r.Body, cfg.Server.MaxBodyBytes)
	defer r.Body.Close()
	var in struct {
		Profile string `json:"profile"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	prof, ok := s.authMgr.Profile(strings.TrimSpace(in.Profile))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "oauth profile not configured"})
		return
	}
	pkce, err := auth.NewPKCE()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "pkce generation failed"})
		return
	}
	authURL, err := prof.Start(pkce)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"profile":      prof.Name,
		"authorizeUrl": authURL,
		"state":        pkce.State,
		"redirectUri":  prof.RedirectURI,
	})
}
