package protocol

import (
	"sync"
	"time"
)

type ReplayEntry struct {
	ThoughtSignature   string
	ReasoningText      string
	EncryptedReasoning string
	UpdatedAt          time.Time
}

// ReplayCache preserves thought signatures and reasoning blocks across multi-turn
// tool-call exchanges with bounded size and TTL.
type ReplayCache struct {
	mu      sync.Mutex
	max     int
	ttl     time.Duration
	entries map[string]ReplayEntry
	order   []string
	clock   func() time.Time
}

func NewReplayCache(maxEntries int, ttl time.Duration) *ReplayCache {
	if maxEntries <= 0 {
		maxEntries = 512
	}
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	return &ReplayCache{
		max:     maxEntries,
		ttl:     ttl,
		entries: map[string]ReplayEntry{},
		clock:   time.Now,
	}
}

func (c *ReplayCache) Put(key string, entry ReplayEntry) {
	if key == "" {
		return
	}
	now := c.clock()
	entry.UpdatedAt = now
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pruneExpiredLocked(now)
	if _, exists := c.entries[key]; !exists {
		for len(c.entries) >= c.max && len(c.order) > 0 {
			oldest := c.order[0]
			c.order = c.order[1:]
			delete(c.entries, oldest)
		}
		c.order = append(c.order, key)
	}
	c.entries[key] = entry
}

func (c *ReplayCache) Get(key string) (ReplayEntry, bool) {
	if key == "" {
		return ReplayEntry{}, false
	}
	now := c.clock()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pruneExpiredLocked(now)
	entry, ok := c.entries[key]
	return entry, ok
}

func (c *ReplayCache) pruneExpiredLocked(now time.Time) {
	if c.ttl <= 0 {
		return
	}
	var kept []string
	for _, k := range c.order {
		e, ok := c.entries[k]
		if !ok {
			continue
		}
		if now.Sub(e.UpdatedAt) > c.ttl {
			delete(c.entries, k)
			continue
		}
		kept = append(kept, k)
	}
	c.order = kept
}
