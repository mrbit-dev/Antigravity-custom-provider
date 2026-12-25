package server

import (
	"arg-luna/internal/auth"
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type chatgptLoginState struct {
	Status       string `json:"status"`
	AuthorizeURL string `json:"authorizeUrl,omitempty"`
	RedirectURI  string `json:"redirectUri,omitempty"`
	State        string `json:"state,omitempty"`
	AccountID    string `json:"accountId,omitempty"`
	Email        string `json:"email,omitempty"`
	Plan         string `json:"plan,omitempty"`
	Error        string `json:"error,omitempty"`
	UpdatedAt    string `json:"updatedAt,omitempty"`
}

func (s *Server) startChatGPTLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	openBrowser := true
	if r.Body != nil {
		defer r.Body.Close()
		var in struct {
			OpenBrowser *bool `json:"openBrowser"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in); err == nil && in.OpenBrowser != nil {
			openBrowser = *in.OpenBrowser
		}
	}

	authCfg := auth.DefaultChatGPTAuthConfig()
	pkce, err := auth.NewPKCE()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "pkce generation failed"})
		return
	}
	authURL, err := auth.ChatGPTAuthorizeURL(authCfg, pkce)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	s.chatgptMu.Lock()
	if s.chatgptCancel != nil {
		s.chatgptCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	s.chatgptCancel = cancel
	s.chatgptState = chatgptLoginState{
		Status:       "pending",
		AuthorizeURL: authURL,
		RedirectURI:  authCfg.RedirectURI,
		State:        pkce.State,
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	s.chatgptMu.Unlock()

	if openBrowser {
		_ = auth.OpenBrowser(authURL)
	}

	go s.runChatGPTCallbackFlow(ctx, authCfg, pkce)

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"status":       "pending",
		"authorizeUrl": authURL,
		"redirectUri":  authCfg.RedirectURI,
		"state":        pkce.State,
	})
}

func (s *Server) runChatGPTCallbackFlow(ctx context.Context, authCfg auth.ChatGPTAuthConfig, pkce auth.PKCE) {
	defer func() {
		s.chatgptMu.Lock()
		if s.chatgptCancel != nil {
			s.chatgptCancel()
			s.chatgptCancel = nil
		}
		s.chatgptMu.Unlock()
	}()

	cb, err := auth.WaitForCallback(ctx, authCfg.RedirectURI, pkce.State, 3*time.Minute)
	if err != nil {
		s.setChatGPTLoginFailed(err.Error())
		return
	}
	client := &http.Client{Timeout: 30 * time.Second}
	tok, err := auth.ExchangeCode(ctx, client, authCfg.TokenURL, authCfg.ClientID, authCfg.RedirectURI, cb.Code, pkce)
	if err != nil {
		s.setChatGPTLoginFailed(err.Error())
		return
	}

	cfg, _ := s.current()
	fetchedModels, _ := auth.FetchChatGPTModels(ctx, client, authCfg.ProviderBaseURL, tok)
	next, meta, email, _, plan := auth.ApplyChatGPTLoginConfig(cfg, authCfg, tok, fetchedModels...)
	if s.persistentTokenStoreEnabled(next) {
		if st, err := auth.OpenDefaultTokenStore(filepath.Dir(s.configStore().Path()), next.Accounts.StorageBackend); err == nil {
			s.authMgr.UseStore(st)
		}
	}
	if err := s.authMgr.AddAccount(ctx, meta, tok); err != nil {
		s.setChatGPTLoginFailed(err.Error())
		return
	}
	if err := next.Validate(); err != nil {
		s.setChatGPTLoginFailed(err.Error())
		return
	}
	if err := s.configStore().Save(next); err != nil {
		s.setChatGPTLoginFailed("config save failed: " + err.Error())
		return
	}
	if _, err := s.applyConfig(next); err != nil {
		s.setChatGPTLoginFailed(err.Error())
		return
	}

	s.chatgptMu.Lock()
	s.chatgptState = chatgptLoginState{
		Status:    "completed",
		AccountID: meta.ID,
		Email:     email,
		Plan:      plan,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	s.chatgptMu.Unlock()
}

func (s *Server) setChatGPTLoginFailed(msg string) {
	s.chatgptMu.Lock()
	defer s.chatgptMu.Unlock()
	if strings.Contains(msg, "context canceled") && s.chatgptState.Status == "pending" {
		return
	}
	s.chatgptState.Status = "failed"
	s.chatgptState.Error = msg
	s.chatgptState.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

func (s *Server) chatGPTLoginStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.chatgptMu.Lock()
	st := s.chatgptState
	s.chatgptMu.Unlock()
	if st.Status == "" {
		st.Status = "idle"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"status":       st.Status,
		"authorizeUrl": st.AuthorizeURL,
		"redirectUri":  st.RedirectURI,
		"accountId":    st.AccountID,
		"email":        st.Email,
		"plan":         st.Plan,
		"error":        st.Error,
		"updatedAt":    st.UpdatedAt,
	})
}
