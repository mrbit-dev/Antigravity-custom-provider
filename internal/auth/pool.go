package auth

import (
	"fmt"
	"sync"
	"time"
)

type Strategy string

const (
	FillFirst  Strategy = "fill-first"
	RoundRobin Strategy = "round-robin"
)

type Account struct {
	ID                string    `json:"id"`
	Provider          string    `json:"provider,omitempty"`
	Label             string    `json:"label,omitempty"`
	Email             string    `json:"email,omitempty"`
	Plan              string    `json:"plan,omitempty"`
	Priority          int       `json:"priority,omitempty"`
	Enabled           bool      `json:"enabled"`
	Token             Token     `json:"-"`
	QuotaRemaining    *int64    `json:"quotaRemaining,omitempty"`
	QuotaResetAt      time.Time `json:"quotaResetAt,omitempty"`
	CooldownUntil     time.Time `json:"cooldownUntil,omitempty"`
	CooldownReason    string    `json:"cooldownReason,omitempty"`
	Failures          int       `json:"failures,omitempty"`
	Generation        uint64    `json:"generation,omitempty"`
	LastRefreshAt     time.Time `json:"lastRefreshAt,omitempty"`
	LastRefreshStatus string    `json:"lastRefreshStatus,omitempty"`
}

type stickyEntry struct {
	id    string
	until time.Time
}

type Pool struct {
	mu               sync.Mutex
	accounts         []Account
	strategy         Strategy
	next             int
	nextByProvider   map[string]int
	sticky           time.Duration
	stickyID         string
	stickyUntil      time.Time
	stickyByProvider map[string]stickyEntry
}

func NewPool(accounts []Account, strategy Strategy, sticky time.Duration) *Pool {
	if strategy != RoundRobin {
		strategy = FillFirst
	}
	if sticky < 0 {
		sticky = 0
	}
	return &Pool{
		accounts:         append([]Account(nil), accounts...),
		strategy:         strategy,
		sticky:           sticky,
		nextByProvider:   map[string]int{},
		stickyByProvider: map[string]stickyEntry{},
	}
}

func (p *Pool) Strategy() (Strategy, time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.strategy, p.sticky
}

func (p *Pool) SetStrategy(strategy Strategy, sticky time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if strategy != RoundRobin {
		strategy = FillFirst
	}
	if sticky < 0 {
		sticky = 0
	}
	p.strategy = strategy
	p.sticky = sticky
}

func (p *Pool) Select(now time.Time) (Account, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stickyID != "" && now.Before(p.stickyUntil) {
		for _, a := range p.accounts {
			if a.ID == p.stickyID && a.Enabled && a.Token.Valid(now) && !now.Before(a.CooldownUntil) {
				return a, nil
			}
		}
	}
	var best *Account
	for i := range p.accounts {
		a := &p.accounts[i]
		if !a.Enabled || !a.Token.Valid(now) || now.Before(a.CooldownUntil) {
			continue
		}
		if best == nil || a.Priority > best.Priority {
			best = a
		}
		if p.strategy == RoundRobin {
			idx := (p.next + i) % len(p.accounts)
			candidate := &p.accounts[idx]
			if candidate.Enabled && candidate.Token.Valid(now) && !now.Before(candidate.CooldownUntil) {
				best = candidate
				p.next = (idx + 1) % len(p.accounts)
				break
			}
		}
	}
	if best == nil {
		return Account{}, fmt.Errorf("account pool exhausted")
	}
	if p.sticky > 0 {
		p.stickyID = best.ID
		p.stickyUntil = now.Add(p.sticky)
	}
	return *best, nil
}

// SelectForProvider selects an eligible account matching providerID (or any provider if empty).
// When canRefresh returns true for an account with an expired token and refresh token, that account
// remains eligible so the caller can perform a single-flight refresh.
func (p *Pool) SelectForProvider(providerID string, now time.Time, canRefresh func(Account) bool) (Account, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	eligible := func(a Account) bool {
		if !a.Enabled || now.Before(a.CooldownUntil) {
			return false
		}
		if providerID != "" && a.Provider != providerID {
			return false
		}
		if a.Token.Valid(now) {
			return true
		}
		return a.Token.RefreshToken != "" && canRefresh != nil && canRefresh(a)
	}
	if p.sticky > 0 {
		if entry, ok := p.stickyByProvider[providerID]; ok && entry.id != "" && now.Before(entry.until) {
			for _, a := range p.accounts {
				if a.ID == entry.id && eligible(a) {
					return a, nil
				}
			}
		}
	}
	var matching []int
	for i, a := range p.accounts {
		if eligible(a) {
			matching = append(matching, i)
		}
	}
	if len(matching) == 0 {
		return Account{}, fmt.Errorf("account pool exhausted for provider %q", providerID)
	}
	var chosenIdx int
	if p.strategy == RoundRobin {
		cursor := p.nextByProvider[providerID] % len(matching)
		chosenIdx = matching[cursor]
		p.nextByProvider[providerID] = (cursor + 1) % len(matching)
	} else {
		chosenIdx = matching[0]
		for _, idx := range matching[1:] {
			if p.accounts[idx].Priority > p.accounts[chosenIdx].Priority {
				chosenIdx = idx
			}
		}
	}
	chosen := p.accounts[chosenIdx]
	if p.sticky > 0 {
		p.stickyByProvider[providerID] = stickyEntry{id: chosen.ID, until: now.Add(p.sticky)}
	}
	return chosen, nil
}

func (p *Pool) Upsert(acc Account) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.accounts {
		if p.accounts[i].ID == acc.ID {
			p.accounts[i] = acc
			return
		}
	}
	p.accounts = append(p.accounts, acc)
}

func (p *Pool) Delete(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.accounts {
		if p.accounts[i].ID == id {
			p.accounts = append(p.accounts[:i], p.accounts[i+1:]...)
			if p.stickyID == id {
				p.stickyID = ""
				p.stickyUntil = time.Time{}
			}
			for prov, entry := range p.stickyByProvider {
				if entry.id == id {
					delete(p.stickyByProvider, prov)
				}
			}
			return true
		}
	}
	return false
}

func (p *Pool) UpdateToken(id string, tok Token) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.accounts {
		if p.accounts[i].ID == id {
			p.accounts[i].Token = tok
			return nil
		}
	}
	return fmt.Errorf("account %q not found", id)
}

func (p *Pool) SetQuota(id string, remaining *int64, resetAt time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.accounts {
		if p.accounts[i].ID == id {
			if remaining != nil {
				v := *remaining
				p.accounts[i].QuotaRemaining = &v
			}
			if !resetAt.IsZero() {
				p.accounts[i].QuotaResetAt = resetAt
			}
			return
		}
	}
}

func (p *Pool) Cooldown(id string, d time.Duration, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.accounts {
		if p.accounts[i].ID == id {
			p.accounts[i].Failures++
			if d < 0 {
				d = 0
			}
			p.accounts[i].CooldownUntil = now.Add(d)
			p.accounts[i].CooldownReason = "provider-cooldown"
		}
	}
}

func (p *Pool) Reset(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.accounts {
		if id == "" || p.accounts[i].ID == id {
			p.accounts[i].Failures = 0
			p.accounts[i].CooldownUntil = time.Time{}
			p.accounts[i].CooldownReason = ""
		}
	}
}

func (p *Pool) MarkRefresh(id, status string, at time.Time, success bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i := range p.accounts {
		if p.accounts[i].ID == id {
			p.accounts[i].LastRefreshAt = at
			p.accounts[i].LastRefreshStatus = status
			if success {
				p.accounts[i].Generation++
			}
			return nil
		}
	}
	return fmt.Errorf("account %q not found", id)
}

func (p *Pool) Snapshot() []Account {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]Account, len(p.accounts))
	copy(out, p.accounts)
	for i := range out {
		out[i].Token = Token{}
	}
	return out
}
