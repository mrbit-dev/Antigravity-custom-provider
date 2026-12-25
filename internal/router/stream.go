package router

import (
	"arg-luna/internal/protocol"
	"arg-luna/internal/provider"
	"context"
	"fmt"
	"sync"
	"time"
)

type heldStream struct {
	inner   provider.Stream
	release func()
	once    sync.Once
}

func (s *heldStream) Recv() (protocol.StreamEvent, error) {
	e, err := s.inner.Recv()
	if err != nil {
		s.close()
	}
	return e, err
}
func (s *heldStream) Close() error { s.close(); return s.inner.Close() }
func (s *heldStream) close() {
	s.once.Do(s.release)
}
func now() time.Time { return time.Now() }
func (r *Router) Stream(ctx context.Context, req protocol.ChatRequest) (provider.Stream, error) {
	if err := r.acquire(ctx); err != nil {
		return nil, err
	}
	model := r.ResolveModel(req.Model)
	candidates := r.candidates(model)
	if !replaySafe(req) && len(candidates) > 1 {
		candidates = candidates[:1]
	}
	if len(candidates) == 0 {
		r.release()
		return nil, fmt.Errorf("no configured provider for model %q", model)
	}
	var last error
	for _, t := range candidates {
		if !t.b.allow(now()) {
			last = fmt.Errorf("provider %s circuit is open", t.p.ID())
			continue
		}
		sp, ok := t.p.(provider.StreamingProvider)
		if !ok {
			continue
		}
		up := req
		up.Model = t.model
		st, err := sp.Stream(ctx, up)
		if err == nil {
			return &heldStream{inner: st, release: r.release}, nil
		}
		last = err
		if !retryable(err) {
			t.b.success()
			break
		}
		t.b.failure(now())
	}
	r.release()
	if last != nil {
		return nil, last
	}
	return nil, fmt.Errorf("no streaming-capable provider available for model %q", model)
}
