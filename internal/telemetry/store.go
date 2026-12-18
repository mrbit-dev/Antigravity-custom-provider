package telemetry

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

type Event struct {
	At           time.Time `json:"at"`
	RequestID    string    `json:"requestId"`
	Model        string    `json:"model"`
	Provider     string    `json:"provider"`
	Endpoint     string    `json:"endpoint,omitempty"`
	Stream       bool      `json:"stream,omitempty"`
	Status       int       `json:"status"`
	LatencyMS    int64     `json:"latencyMs"`
	Fallback     bool      `json:"fallback"`
	Rerouted     bool      `json:"rerouted,omitempty"`
	InputTokens  int       `json:"inputTokens,omitempty"`
	OutputTokens int       `json:"outputTokens,omitempty"`
	CachedTokens int       `json:"cachedTokens,omitempty"`
	TotalTokens  int       `json:"totalTokens,omitempty"`
	Error        string    `json:"error,omitempty"`
}

type ProviderStat struct {
	Requests     int     `json:"requests"`
	Errors       int     `json:"errors"`
	TotalTokens  int     `json:"totalTokens"`
	CachedTokens int     `json:"cachedTokens"`
	InputTokens  int     `json:"inputTokens"`
	OutputTokens int     `json:"outputTokens"`
	AvgLatencyMS float64 `json:"avgLatencyMs"`
}

type TimeBucket struct {
	Label    string `json:"label"`
	Requests int    `json:"requests"`
	Cached   int    `json:"cached"`
	Errors   int    `json:"errors"`
	Tokens   int    `json:"tokens"`
}

type Stats struct {
	Total             int                     `json:"total"`
	ByStatus          map[int]int             `json:"byStatus"`
	ByModel           map[string]int          `json:"byModel"`
	ByProvider        map[string]int          `json:"byProvider"`
	ByEndpoint        map[string]int          `json:"byEndpoint"`
	ProviderStats     map[string]ProviderStat `json:"providerStats,omitempty"`
	ErrorCount        int                     `json:"errorCount"`
	TotalInputTokens  int                     `json:"totalInputTokens"`
	TotalOutputTokens int                     `json:"totalOutputTokens"`
	TotalCachedTokens int                     `json:"totalCachedTokens"`
	TotalTokens       int                     `json:"totalTokens"`
	CacheHitRate      float64                 `json:"cacheHitRate"`
	AvgLatencyMS      float64                 `json:"avgLatencyMs"`
	P50LatencyMS      int64                   `json:"p50LatencyMs"`
	P95LatencyMS      int64                   `json:"p95LatencyMs"`
	UptimeSec         int64                   `json:"uptimeSec"`
}

type Store struct {
	mu        sync.Mutex
	startedAt time.Time
	events    []Event
}

func (s *Store) ensureStartedLocked() {
	if s.startedAt.IsZero() {
		s.startedAt = time.Now()
	}
}

func (s *Store) UptimeSeconds() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureStartedLocked()
	sec := int64(time.Since(s.startedAt).Seconds())
	if sec < 0 {
		sec = 0
	}
	return sec
}

func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureStartedLocked()
	s.events = nil
}

func (s *Store) Record(e Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureStartedLocked()
	if len(s.events) >= 1000 {
		s.events = s.events[1:]
	}
	s.events = append(s.events, e)
}

func (s *Store) Snapshot() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureStartedLocked()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}

func (s *Store) Stats() Stats {
	events := s.Snapshot()
	out := Stats{
		ByStatus:      map[int]int{},
		ByModel:       map[string]int{},
		ByProvider:    map[string]int{},
		ByEndpoint:    map[string]int{},
		ProviderStats: map[string]ProviderStat{},
		UptimeSec:     s.UptimeSeconds(),
	}
	provLatSum := map[string]int64{}
	latencies := make([]int64, 0, len(events))
	for _, event := range events {
		out.Total++
		out.ByStatus[event.Status]++
		if event.Model != "" {
			out.ByModel[event.Model]++
		}
		if event.Provider != "" {
			out.ByProvider[event.Provider]++
		}
		if event.Endpoint != "" {
			out.ByEndpoint[event.Endpoint]++
		}
		isErr := event.Status >= 400 || event.Error != ""
		if isErr {
			out.ErrorCount++
		}
		out.TotalInputTokens += event.InputTokens
		out.TotalOutputTokens += event.OutputTokens
		out.TotalCachedTokens += event.CachedTokens
		totalTok := event.TotalTokens
		if totalTok == 0 {
			totalTok = event.InputTokens + event.OutputTokens
		}
		out.TotalTokens += totalTok
		out.AvgLatencyMS += float64(event.LatencyMS)
		latencies = append(latencies, event.LatencyMS)

		if event.Provider != "" {
			ps := out.ProviderStats[event.Provider]
			ps.Requests++
			if isErr {
				ps.Errors++
			}
			ps.InputTokens += event.InputTokens
			ps.OutputTokens += event.OutputTokens
			ps.CachedTokens += event.CachedTokens
			ps.TotalTokens += totalTok
			provLatSum[event.Provider] += event.LatencyMS
			out.ProviderStats[event.Provider] = ps
		}
	}
	for k, ps := range out.ProviderStats {
		if ps.Requests > 0 {
			ps.AvgLatencyMS = float64(provLatSum[k]) / float64(ps.Requests)
			out.ProviderStats[k] = ps
		}
	}
	if out.Total > 0 {
		out.AvgLatencyMS /= float64(out.Total)
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		out.P50LatencyMS = percentile(latencies, 0.50)
		out.P95LatencyMS = percentile(latencies, 0.95)
	}
	if out.TotalInputTokens > 0 && out.TotalCachedTokens > 0 {
		rate := float64(out.TotalCachedTokens) / float64(out.TotalInputTokens)
		if rate > 1 {
			rate = 1
		}
		out.CacheHitRate = math.Round(rate*1000) / 10
	}
	return out
}

// Series aggregates recorded telemetry into hourly (24h) or daily (14d) buckets.
func (s *Store) Series(rangeName string) []TimeBucket {
	events := s.Snapshot()
	now := time.Now()
	daily := strings.EqualFold(strings.TrimSpace(rangeName), "daily")

	var keys []time.Time
	var buckets []TimeBucket
	indexByKey := map[int64]int{}

	if daily {
		base := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		buckets = make([]TimeBucket, 14)
		keys = make([]time.Time, 14)
		for i := 0; i < 14; i++ {
			t := base.AddDate(0, 0, -(13 - i))
			keys[i] = t
			buckets[i] = TimeBucket{Label: t.Format("01-02")}
			indexByKey[t.Unix()] = i
		}
	} else {
		base := now.Truncate(time.Hour)
		buckets = make([]TimeBucket, 24)
		keys = make([]time.Time, 24)
		for i := 0; i < 24; i++ {
			t := base.Add(-time.Duration(23-i) * time.Hour)
			keys[i] = t
			buckets[i] = TimeBucket{Label: t.Format("15:00")}
			indexByKey[t.Unix()] = i
		}
	}

	for _, ev := range events {
		at := ev.At
		if at.IsZero() {
			continue
		}
		var bucketTime time.Time
		if daily {
			local := at.In(now.Location())
			bucketTime = time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, now.Location())
		} else {
			bucketTime = at.Truncate(time.Hour)
		}
		idx, ok := indexByKey[bucketTime.Unix()]
		if !ok {
			continue
		}
		buckets[idx].Requests++
		if ev.CachedTokens > 0 {
			buckets[idx].Cached++
		}
		if ev.Status >= 400 || ev.Error != "" {
			buckets[idx].Errors++
		}
		tok := ev.TotalTokens
		if tok == 0 {
			tok = ev.InputTokens + ev.OutputTokens
		}
		buckets[idx].Tokens += tok
	}
	return buckets
}

func percentile(sorted []int64, p float64) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(float64(len(sorted))*p)) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
