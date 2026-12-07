package router

import (
	"sync"
	"time"
)

type breakerState uint8

const (
	closed breakerState = iota
	open
	halfOpen
)

type breaker struct {
	mu              sync.Mutex
	state           breakerState
	failures, limit int
	cooldown        time.Duration
	openedAt        time.Time
	probe           bool
}

func newBreaker(limit int, cooldown time.Duration) *breaker {
	if limit < 1 {
		limit = 3
	}
	if cooldown <= 0 {
		cooldown = 20 * time.Second
	}
	return &breaker{limit: limit, cooldown: cooldown}
}
func (b *breaker) allow(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case closed:
		return true
	case open:
		if now.Sub(b.openedAt) < b.cooldown {
			return false
		}
		b.state = halfOpen
		b.probe = true
		return true
	case halfOpen:
		if b.probe {
			return false
		}
		b.probe = true
		return true
	}
	return false
}
func (b *breaker) success() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.state = closed
	b.failures = 0
	b.probe = false
}
func (b *breaker) failure(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.probe = false
	b.failures++
	if b.failures >= b.limit {
		b.state = open
		b.openedAt = now
	}
}
func (b *breaker) stateName() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case open:
		return "open"
	case halfOpen:
		return "half-open"
	default:
		return "closed"
	}
}
