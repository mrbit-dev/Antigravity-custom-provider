package telemetry

import (
	"fmt"
	"testing"
	"time"
)

func TestStoreStatsAndPercentiles(t *testing.T) {
	var s Store
	for i := 1; i <= 100; i++ {
		status := 200
		errMsg := ""
		if i > 95 {
			status = 502
			errMsg = "upstream error"
		}
		s.Record(Event{
			At:           time.Unix(int64(i), 0),
			RequestID:    fmt.Sprintf("req-%d", i),
			Model:        "gpt-4.1",
			Provider:     "openai",
			Endpoint:     "openai",
			Status:       status,
			LatencyMS:    int64(i),
			InputTokens:  10,
			OutputTokens: 20,
			Error:        errMsg,
		})
	}
	st := s.Stats()
	if st.Total != 100 || st.ErrorCount != 5 {
		t.Fatalf("unexpected totals: %+v", st)
	}
	if st.ByProvider["openai"] != 100 || st.ByEndpoint["openai"] != 100 || st.ByModel["gpt-4.1"] != 100 {
		t.Fatalf("unexpected breakdown: %+v", st)
	}
	if st.TotalInputTokens != 1000 || st.TotalOutputTokens != 2000 || st.TotalTokens != 3000 {
		t.Fatalf("unexpected token totals: %+v", st)
	}
	if st.P50LatencyMS != 50 || st.P95LatencyMS != 95 {
		t.Fatalf("unexpected percentiles p50=%d p95=%d", st.P50LatencyMS, st.P95LatencyMS)
	}
}

func TestStoreRingBufferCap(t *testing.T) {
	var s Store
	for i := 0; i < 1200; i++ {
		s.Record(Event{RequestID: fmt.Sprintf("r-%d", i), Status: 200, LatencyMS: 1})
	}
	snap := s.Snapshot()
	if len(snap) != 1000 {
		t.Fatalf("expected 1000 events, got %d", len(snap))
	}
	if snap[0].RequestID != "r-200" {
		t.Fatalf("expected oldest retained event r-200, got %q", snap[0].RequestID)
	}
}

func TestStoreProviderStatsSeriesAndReset(t *testing.T) {
	var s Store
	now := time.Now()
	s.Record(Event{
		At:           now,
		RequestID:    "r1",
		Provider:     "proxy-router",
		Model:        "sona",
		Endpoint:     "gemini",
		Status:       200,
		LatencyMS:    40,
		InputTokens:  100,
		CachedTokens: 25,
		OutputTokens: 50,
	})
	st := s.Stats()
	if st.TotalCachedTokens != 25 || st.CacheHitRate != 25.0 || st.ProviderStats["proxy-router"].Requests != 1 {
		t.Fatalf("unexpected provider stats/cache: %+v", st)
	}
	hourly := s.Series("hourly")
	if len(hourly) != 24 || hourly[23].Requests != 1 || hourly[23].Cached != 1 {
		t.Fatalf("unexpected hourly series tail: len=%d tail=%+v", len(hourly), hourly[len(hourly)-1])
	}
	daily := s.Series("daily")
	if len(daily) != 14 || daily[13].Requests != 1 {
		t.Fatalf("unexpected daily series tail: len=%d", len(daily))
	}
	s.Reset()
	if s.Stats().Total != 0 {
		t.Fatalf("expected 0 after Reset, got %d", s.Stats().Total)
	}
}
