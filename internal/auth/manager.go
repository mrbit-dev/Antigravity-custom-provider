package auth

import (
	"arg-luna/internal/config"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Manager coordinates the live Account Pool, persistent TokenStore, single-flight
// token refresh, and 429 cooldown state.
type Manager struct {
	mu              sync.RWMutex
	pool            *Pool
	store           TokenStore
	refresher       *Refresher
	httpClient      *http.Client
	defaultCooldown time.Duration
	profiles        map[string]OAuthProfile
	storeKeys       map[string]string
	clock           func() time.Time
}

func NewManager(store TokenStore, defaultCooldown time.Duration) *Manager {
	if store == nil {
		store = NewMemoryStore()
	}
	if defaultCooldown <= 0 {
		defaultCooldown = 60 * time.Second
	}
	return &Manager{
		pool:            NewPool(nil, FillFirst, 0),
		store:           store,
		refresher:       NewRefresher(),
		httpClient:      &http.Client{Timeout: 30 * time.Second},
		defaultCooldown: defaultCooldown,
		profiles:        map[string]OAuthProfile{},
		storeKeys:       map[string]string{},
		clock:           time.Now,
	}
}

func (m *Manager) Pool() *Pool { return m.pool }

// UseStore switches the backing TokenStore (e.g., when upgrading from memory to encrypted storage).
func (m *Manager) UseStore(store TokenStore) {
	if store == nil {
		return
	}
	m.mu.Lock()
	m.store = store
	m.mu.Unlock()
}

// SyncFromConfig reconciles configured account metadata and OAuth profiles into
// the live pool while preserving active cooldowns and refreshed tokens.
func (m *Manager) SyncFromConfig(ctx context.Context, cfg config.AccountPoolConfig) {
	strategy := FillFirst
	if cfg.Strategy == string(RoundRobin) {
		strategy = RoundRobin
	}
	m.pool.SetStrategy(strategy, time.Duration(cfg.StickySec)*time.Second)

	m.mu.Lock()
	if cfg.CooldownSec > 0 {
		m.defaultCooldown = time.Duration(cfg.CooldownSec) * time.Second
	}
	nextProfiles := map[string]OAuthProfile{}
	for _, p := range cfg.OAuthProfiles {
		prof := OAuthProfile{
			Name:          p.Name,
			Authorization: p.Authorization,
			Token:         p.Token,
			JWKS:          p.JWKS,
			Issuer:        p.Issuer,
			Audience:      p.Audience,
			ClientID:      p.ClientID,
			RedirectURI:   p.RedirectURI,
			Scopes:        append([]string(nil), p.Scopes...),
		}
		nextProfiles[p.Name] = prof
		if p.Provider != "" {
			nextProfiles[p.Provider] = prof
		}
	}
	m.profiles = nextProfiles
	m.mu.Unlock()

	existing := map[string]Account{}
	for _, a := range m.pool.Snapshot() {
		existing[a.ID] = a
	}
	configuredIDs := map[string]bool{}
	for _, meta := range cfg.Accounts {
		configuredIDs[meta.ID] = true
		storeKey := meta.TokenStoreKey
		if storeKey == "" {
			storeKey = meta.ID
		}
		m.mu.Lock()
		m.storeKeys[meta.ID] = storeKey
		m.mu.Unlock()

		var tok Token
		if meta.TokenEnv != "" {
			if raw := strings.TrimSpace(os.Getenv(meta.TokenEnv)); raw != "" {
				tok = Token{AccessToken: raw}
			}
		}
		if tok.AccessToken == "" {
			if loaded, err := m.store.Load(ctx, storeKey); err == nil {
				tok = loaded
			}
		}

		acc := Account{
			ID:       meta.ID,
			Provider: meta.Provider,
			Label:    meta.Label,
			Email:    meta.Email,
			Plan:     meta.Plan,
			Priority: meta.Priority,
			Enabled:  meta.Enabled,
			Token:    tok,
		}
		if prev, ok := existing[meta.ID]; ok {
			acc.CooldownUntil = prev.CooldownUntil
			acc.CooldownReason = prev.CooldownReason
			acc.Failures = prev.Failures
			acc.Generation = prev.Generation
			acc.LastRefreshAt = prev.LastRefreshAt
			acc.LastRefreshStatus = prev.LastRefreshStatus
			acc.QuotaRemaining = prev.QuotaRemaining
			acc.QuotaResetAt = prev.QuotaResetAt
		}
		m.pool.Upsert(acc)
	}
	for id := range existing {
		if !configuredIDs[id] {
			m.pool.Delete(id)
		}
	}
}

func (m *Manager) AddAccount(ctx context.Context, meta config.AccountMetadata, tok Token) error {
	if strings.TrimSpace(meta.ID) == "" || strings.TrimSpace(meta.Provider) == "" {
		return fmt.Errorf("account id and provider are required")
	}
	storeKey := meta.TokenStoreKey
	if storeKey == "" {
		storeKey = meta.ID
	}
	if tok.AccessToken != "" {
		if err := m.store.Save(ctx, storeKey, tok); err != nil {
			return err
		}
	}
	m.mu.Lock()
	m.storeKeys[meta.ID] = storeKey
	m.mu.Unlock()
	m.pool.Upsert(Account{
		ID:       meta.ID,
		Provider: meta.Provider,
		Label:    meta.Label,
		Email:    meta.Email,
		Plan:     meta.Plan,
		Priority: meta.Priority,
		Enabled:  meta.Enabled,
		Token:    tok,
	})
	return nil
}

func (m *Manager) RemoveAccount(ctx context.Context, id string) bool {
	m.mu.Lock()
	storeKey := m.storeKeys[id]
	delete(m.storeKeys, id)
	m.mu.Unlock()
	if storeKey == "" {
		storeKey = id
	}
	_ = m.store.Delete(ctx, storeKey)
	return m.pool.Delete(id)
}

func (m *Manager) ResolveBearer(ctx context.Context, providerID string) (string, string, bool) {
	now := m.clock()
	canRefresh := func(a Account) bool {
		_, ok := m.profileFor(a.Provider)
		return ok
	}
	for attempt := 0; attempt < 3; attempt++ {
		acc, err := m.pool.SelectForProvider(providerID, now, canRefresh)
		if err != nil {
			return "", "", false
		}
		if acc.Token.Valid(now) {
			return acc.ID, acc.Token.AccessToken, true
		}
		prof, ok := m.profileFor(acc.Provider)
		if !ok || acc.Token.RefreshToken == "" {
			return "", "", false
		}
		res, nextTok := m.refresher.GetResult(ctx, acc.ID, acc.Generation, acc.Token, func(rCtx context.Context, cur Token) (Token, error) {
			return RefreshAccessToken(rCtx, m.httpClient, prof.Token, prof.ClientID, cur.RefreshToken)
		})
		if res.Status == RefreshSucceeded && nextTok.AccessToken != "" {
			if nextTok.RefreshToken == "" {
				nextTok.RefreshToken = acc.Token.RefreshToken
			}
			_ = m.pool.UpdateToken(acc.ID, nextTok)
			_ = m.pool.MarkRefresh(acc.ID, string(RefreshSucceeded), res.At, true)
			m.mu.RLock()
			storeKey := m.storeKeys[acc.ID]
			m.mu.RUnlock()
			if storeKey == "" {
				storeKey = acc.ID
			}
			_ = m.store.Save(ctx, storeKey, nextTok)
			return acc.ID, nextTok.AccessToken, true
		}
		_ = m.pool.MarkRefresh(acc.ID, string(res.Status), res.At, false)
		m.RecordRateLimit(acc.ID, 0)
	}
	return "", "", false
}

func (m *Manager) profileFor(key string) (OAuthProfile, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.profiles[key]
	return p, ok
}

func (m *Manager) Profile(name string) (OAuthProfile, bool) {
	return m.profileFor(name)
}

func (m *Manager) RecordRateLimit(accountID string, retryAfter time.Duration) {
	if accountID == "" {
		return
	}
	m.mu.RLock()
	cd := m.defaultCooldown
	m.mu.RUnlock()
	if retryAfter > 0 {
		cd = retryAfter
	}
	m.pool.Cooldown(accountID, cd, m.clock())
}

func (m *Manager) UpdateQuota(accountID string, remaining *int64, resetAt time.Time) {
	if accountID == "" {
		return
	}
	m.pool.SetQuota(accountID, remaining, resetAt)
}

// ImportAuthJSON reads an explicit user-selected auth JSON file (refusing symlinks
// and files >1 MiB) and extracts access/refresh tokens.
func ImportAuthJSON(path string) (Token, error) {
	if strings.TrimSpace(path) == "" {
		return Token{}, fmt.Errorf("auth file path is required")
	}
	if st, err := os.Lstat(path); err != nil {
		return Token{}, err
	} else if st.Mode()&os.ModeSymlink != 0 {
		return Token{}, fmt.Errorf("refusing symlink auth file")
	}
	f, err := os.Open(path)
	if err != nil {
		return Token{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return Token{}, err
	}
	if len(data) > 1<<20 {
		return Token{}, fmt.Errorf("auth file exceeds 1 MiB limit")
	}
	var payload struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresAt    string `json:"expires_at"`
		Tokens       *struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			TokenType    string `json:"token_type"`
			ExpiresAt    string `json:"expires_at"`
		} `json:"tokens"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return Token{}, fmt.Errorf("parse auth json: %w", err)
	}
	tok := Token{
		AccessToken:  payload.AccessToken,
		RefreshToken: payload.RefreshToken,
		TokenType:    payload.TokenType,
	}
	exp := payload.ExpiresAt
	if tok.AccessToken == "" && payload.Tokens != nil {
		tok.AccessToken = payload.Tokens.AccessToken
		tok.RefreshToken = payload.Tokens.RefreshToken
		tok.TokenType = payload.Tokens.TokenType
		if exp == "" {
			exp = payload.Tokens.ExpiresAt
		}
	}
	if exp != "" {
		if parsed, err := time.Parse(time.RFC3339, exp); err == nil {
			tok.ExpiresAt = parsed
		}
	}
	if strings.TrimSpace(tok.AccessToken) == "" {
		return Token{}, fmt.Errorf("auth file contains no access_token")
	}
	return tok, nil
}
