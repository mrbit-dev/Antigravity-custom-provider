package router

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"arg-luna/internal/config"
	"arg-luna/internal/protocol"
	"arg-luna/internal/provider"
)

type target struct {
	model string
	p     provider.Provider
	b     *breaker
}

type Router struct {
	mu            sync.RWMutex
	targets       map[string][]target
	defaultModel  string
	fallback      bool
	fallbackOrder []string
	maxRetries    int
	sem           chan struct{}
	muRate        sync.Mutex
	rateWindow    time.Time
	rateCount     int
	maxRPM        int
}

func New(cfg config.Config) (*Router, error) {
	maxConcurrent := cfg.Guardrails.MaxConcurrent
	if maxConcurrent <= 0 {
		maxConcurrent = 16
	}
	r := &Router{targets: map[string][]target{}, defaultModel: cfg.Routing.DefaultModel, fallback: cfg.Routing.FallbackEnabled, fallbackOrder: append([]string(nil), cfg.Routing.FallbackOrder...), maxRetries: cfg.Guardrails.MaxRetries, sem: make(chan struct{}, maxConcurrent), maxRPM: cfg.Guardrails.MaxRequestsPerMinute}
	if r.maxRetries < 0 {
		r.maxRetries = 0
	}
	factory := provider.Factory{}
	breakers := map[string]*breaker{}
	for _, pc := range cfg.Providers {
		if !pc.Enabled {
			continue
		}
		p, err := factory.Build(pc, cfg.Server.UpstreamTimeoutSec)
		if err != nil {
			return nil, err
		}
		if breakers[pc.ID] == nil {
			breakers[pc.ID] = newBreaker(cfg.Guardrails.BreakerFailureLimit, time.Duration(cfg.Guardrails.BreakerCooldownSec)*time.Second)
		}
		for _, m := range pc.Models {
			if !m.Enabled {
				continue
			}
			name := m.ID
			if m.Alias != "" {
				name = m.Alias
			}
			r.targets[name] = append(r.targets[name], target{model: m.ID, p: p, b: breakers[pc.ID]})
		}
	}
	return r, nil
}

func (r *Router) ResolveModel(model string) string {
	if model == "" {
		return r.defaultModel
	}
	return model
}

func (r *Router) acquire(ctx context.Context) error {
	select {
	case r.sem <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	if r.maxRPM > 0 {
		r.muRate.Lock()
		now := time.Now()
		if r.rateWindow.IsZero() || now.Sub(r.rateWindow) >= time.Minute {
			r.rateWindow, r.rateCount = now, 0
		}
		if r.rateCount >= r.maxRPM {
			r.muRate.Unlock()
			<-r.sem
			return fmt.Errorf("request rate limit exceeded")
		}
		r.rateCount++
		r.muRate.Unlock()
	}
	return nil
}
func (r *Router) release() { <-r.sem }

func (r *Router) candidates(model string) []target {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := map[string]bool{}
	out := make([]target, 0)
	add := func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, r.targets[name]...)
	}
	add(model)
	if r.fallback {
		for _, name := range r.fallbackOrder {
			add(name)
		}
	}
	return out
}

func replaySafe(req protocol.ChatRequest) bool {
	if len(req.Tools) > 0 {
		return false
	}
	for _, m := range req.Messages {
		if len(m.ToolCalls) > 0 || m.ToolCallID != "" {
			return false
		}
	}
	return true
}

func (r *Router) Complete(ctx context.Context, req protocol.ChatRequest) (protocol.ChatResponse, error) {
	if err := r.acquire(ctx); err != nil {
		return protocol.ChatResponse{}, err
	}
	defer r.release()
	model := r.ResolveModel(req.Model)
	candidates := r.candidates(model)
	if len(candidates) == 0 {
		return protocol.ChatResponse{}, fmt.Errorf("no configured provider for model %q", model)
	}
	replay := replaySafe(req)
	allowFallback := r.fallback && replay
	var last error
	for i, t := range candidates {
		if i > 0 && !allowFallback {
			break
		}
		if !t.b.allow(time.Now()) {
			last = fmt.Errorf("provider %s circuit is open", t.p.ID())
			continue
		}
		upstreamReq := req
		upstreamReq.Model = t.model
		attempts := 1
		if replay {
			attempts += r.maxRetries
		}
		for attempt := 0; attempt < attempts; attempt++ {
			resp, err := t.p.Complete(ctx, upstreamReq)
			if err == nil {
				t.b.success()
				return resp, nil
			}
			last = err
			if !retryable(err) || attempt+1 >= attempts {
				break
			}
			select {
			case <-ctx.Done():
				return protocol.ChatResponse{}, ctx.Err()
			case <-time.After(time.Duration(attempt+1) * 100 * time.Millisecond):
			}
		}
		if retryable(last) {
			t.b.failure(time.Now())
		} else {
			t.b.success()
		}
	}
	return protocol.ChatResponse{}, last
}

func retryable(err error) bool {
	if err == nil {
		return false
	}
	var pe *protocol.ProviderError
	if errors.As(err, &pe) {
		return pe.Retryable
	}
	var ne net.Error
	if errors.As(err, &ne) {
		return ne.Timeout() || ne.Temporary()
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "connection") || strings.Contains(text, "timeout")
}

func (r *Router) Status() map[string]string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := map[string]string{}
	for model, ts := range r.targets {
		if len(ts) > 0 {
			out[model] = ts[0].b.stateName()
		}
	}
	return out
}
