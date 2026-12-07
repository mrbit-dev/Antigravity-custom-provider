package router

import (
	"arg-luna/internal/protocol"
	"arg-luna/internal/provider"
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

type streamProvider struct {
	id     string
	stream provider.Stream
	err    error
	calls  atomic.Int32
}

func (p *streamProvider) ID() string { return p.id }
func (p *streamProvider) Complete(context.Context, protocol.ChatRequest) (protocol.ChatResponse, error) {
	return protocol.ChatResponse{}, p.err
}
func (p *streamProvider) Stream(context.Context, protocol.ChatRequest) (provider.Stream, error) {
	p.calls.Add(1)
	if p.err != nil {
		return nil, p.err
	}
	return p.stream, nil
}

type oneEventStream struct{ sent bool }

func (s *oneEventStream) Recv() (protocol.StreamEvent, error) {
	if s.sent {
		return protocol.StreamEvent{Kind: protocol.EventDone}, nil
	}
	s.sent = true
	return protocol.StreamEvent{Kind: protocol.EventTextDelta, Text: "ok"}, nil
}
func (s *oneEventStream) Close() error { return nil }

func TestStreamDoesNotFallbackAfterToolSideEffectRequest(t *testing.T) {
	first := &streamProvider{id: "first", err: &protocol.ProviderError{Code: "temporary", Message: "retry", Retryable: true}}
	second := &streamProvider{id: "second", stream: &oneEventStream{}}
	r := &Router{
		targets:       map[string][]target{"model": {{model: "model", p: first, b: newBreaker(3, 0)}, {model: "model", p: second, b: newBreaker(3, 0)}}},
		fallback:      true,
		fallbackOrder: []string{"fallback"},
		sem:           make(chan struct{}, 1),
	}
	req := protocol.ChatRequest{Model: "model", Tools: []protocol.Tool{{Type: "function", Function: protocol.FunctionSchema{Name: "lookup"}}}}
	if _, err := r.Stream(context.Background(), req); err == nil {
		t.Fatal("tool request unexpectedly fell back")
	}
	if first.calls.Load() != 1 || second.calls.Load() != 0 {
		t.Fatalf("calls first=%d second=%d", first.calls.Load(), second.calls.Load())
	}
}

func TestHeldStreamReleaseIsConcurrentSafe(t *testing.T) {
	var released atomic.Int32
	h := &heldStream{inner: &oneEventStream{}, release: func() { released.Add(1) }}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _, _ = h.Recv() }()
	go func() { defer wg.Done(); _ = h.Close() }()
	wg.Wait()
	if released.Load() != 1 {
		t.Fatalf("released=%d", released.Load())
	}
}
