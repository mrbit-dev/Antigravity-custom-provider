package telemetry

import (
	"sync"
	"time"
)

type Event struct {
	At        time.Time `json:"at"`
	RequestID string    `json:"requestId"`
	Model     string    `json:"model"`
	Provider  string    `json:"provider"`
	Status    int       `json:"status"`
	LatencyMS int64     `json:"latencyMs"`
	Fallback  bool      `json:"fallback"`
}

type Stats struct {
	Total        int            `json:"total"`
	ByStatus     map[int]int    `json:"byStatus"`
	ByModel      map[string]int `json:"byModel"`
	AvgLatencyMS float64        `json:"avgLatencyMs"`
}

type Store struct {
	mu     sync.Mutex
	events []Event
}

func (s *Store) Record(e Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.events) >= 1000 {
		s.events = s.events[1:]
	}
	s.events = append(s.events, e)
}
func (s *Store) Snapshot() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}
func (s *Store) Stats() Stats {
	events := s.Snapshot()
	out := Stats{ByStatus: map[int]int{}, ByModel: map[string]int{}}
	for _, event := range events {
		out.Total++
		out.ByStatus[event.Status]++
		out.ByModel[event.Model]++
		out.AvgLatencyMS += float64(event.LatencyMS)
	}
	if out.Total > 0 {
		out.AvgLatencyMS /= float64(out.Total)
	}
	return out
}
