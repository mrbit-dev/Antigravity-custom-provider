package provider

import (
	"arg-luna/internal/protocol"
	"context"
	"sync"
)

// Fake is intentionally small and deterministic for router/server tests.
type Fake struct {
	ProviderID string
	Response   protocol.ChatResponse
	Err        error
	Calls      int
	mu         sync.Mutex
}

func (f *Fake) ID() string { return f.ProviderID }
func (f *Fake) Complete(ctx context.Context, req protocol.ChatRequest) (protocol.ChatResponse, error) {
	f.mu.Lock()
	f.Calls++
	f.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return protocol.ChatResponse{}, err
	}
	if f.Err != nil {
		return protocol.ChatResponse{}, f.Err
	}
	return f.Response, nil
}
func (f *Fake) CallCount() int { f.mu.Lock(); defer f.mu.Unlock(); return f.Calls }
