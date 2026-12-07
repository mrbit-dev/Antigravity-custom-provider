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
	Email             string    `json:"email,omitempty"`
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

type Pool struct {
	mu          sync.Mutex
	accounts    []Account
	strategy    Strategy
	next        int
	sticky      time.Duration
	stickyID    string
	stickyUntil time.Time
}

func NewPool(accounts []Account, strategy Strategy, sticky time.Duration) *Pool {
	if strategy != RoundRobin {
		strategy = FillFirst
	}
	if sticky < 0 {
		sticky = 0
	}
	return &Pool{accounts: append([]Account(nil), accounts...), strategy: strategy, sticky: sticky}
}
func (p *Pool) Select(now time.Time) (Account, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stickyID != "" && now.Before(p.stickyUntil) {
		for _, a := range p.accounts {
			if a.ID == p.stickyID && a.Enabled && a.Token.Valid(now) && now.After(a.CooldownUntil) {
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
			if candidate.Enabled && candidate.Token.Valid(now) && now.After(candidate.CooldownUntil) {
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
