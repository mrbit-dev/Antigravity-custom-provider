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
	mu               sync.RWMutex
	targets          map[string][]target
	qualifiedTargets map[string][]target
	defaultModel     string
	fallback         bool
	fallbackOrder    []string
	maxRetries       int
	sem              chan struct{}
	muRate           sync.Mutex
	rateWindow       time.Time
	rateCount        int
	maxRPM           int
}

func New(cfg config.Config) (*Router, error) {
	return NewWithAuth(cfg, nil)
}

func NewWithAuth(cfg config.Config, authHook *provider.AuthHook) (*Router, error) {
	maxConcurrent := cfg.Guardrails.MaxConcurrent
	if maxConcurrent <= 0 {
		maxConcurrent = 16
	}
	r := &Router{
		targets:          map[string][]target{},
		qualifiedTargets: map[string][]target{},
		defaultModel:     cfg.Routing.DefaultModel,
		fallback:         cfg.Routing.FallbackEnabled,
		fallbackOrder:    append([]string(nil), cfg.Routing.FallbackOrder...),
		maxRetries:       cfg.Guardrails.MaxRetries,
		sem:              make(chan struct{}, maxConcurrent),
		maxRPM:           cfg.Guardrails.MaxRequestsPerMinute,
	}
	if r.maxRetries < 0 {
		r.maxRetries = 0
	}
	factory := provider.Factory{Auth: authHook}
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
			t := target{model: m.ID, p: p, b: breakers[pc.ID]}
			r.targets[name] = append(r.targets[name], t)
			r.qualifiedTargets[pc.ID+"/"+m.ID] = append(r.qualifiedTargets[pc.ID+"/"+m.ID], t)
			if m.Alias != "" && m.Alias != m.ID {
				r.qualifiedTargets[pc.ID+"/"+m.Alias] = append(r.qualifiedTargets[pc.ID+"/"+m.Alias], t)
			}
		}
	}
	bindSlot := func(alias, targetName string) {
		if alias == "" || targetName == "" {
			return
		}
		if ts := r.targets[targetName]; len(ts) > 0 {
			r.targets[alias] = append(r.targets[alias], ts...)
		} else if ts := r.qualifiedTargets[targetName]; len(ts) > 0 {
			r.targets[alias] = append(r.targets[alias], ts...)
		}
	}
	bindSlot("luna-orchestrator", cfg.Antigravity.OrchestratorModel)
	bindSlot("orchestrator", cfg.Antigravity.OrchestratorModel)
	bindSlot("luna-executor", cfg.Antigravity.ExecutorModel)
	bindSlot("executor", cfg.Antigravity.ExecutorModel)
	bindSlot("luna-swarm", cfg.Antigravity.SwarmModel)
	bindSlot("swarm", cfg.Antigravity.SwarmModel)
	for role, targetName := range cfg.Antigravity.SubagentModels {
		cleanRole := strings.ToLower(strings.TrimSpace(role))
		if cleanRole == "" {
			continue
		}
		bindSlot("luna-subagent-"+cleanRole, targetName)
		bindSlot("subagent:"+cleanRole, targetName)
	}
	return r, nil
}

// ParseModelSpec normalizes Antigravity wire prefixes ("models/", "arg-luna/",
// "byom/") and extracts an optional thinking effort suffix ("@minimal",
// "@low", "@medium", "@high", "@xhigh", "@max", "@ultra").
func ParseModelSpec(raw string) (model string, effort string) {
	s := strings.TrimSpace(raw)
	for {
		switch {
		case strings.HasPrefix(s, "models/"):
			s = strings.TrimPrefix(s, "models/")
		case strings.HasPrefix(s, "arg-luna/"):
			s = strings.TrimPrefix(s, "arg-luna/")
		case strings.HasPrefix(s, "byom/"):
			s = strings.TrimPrefix(s, "byom/")
		default:
			goto donePrefix
		}
	}
donePrefix:
	if idx := strings.LastIndex(s, "@"); idx > 0 {
		cand := strings.ToLower(strings.TrimSpace(s[idx+1:]))
		switch cand {
		case "minimal", "low", "medium", "high", "xhigh", "max", "ultra":
			return s[:idx], cand
		}
	}
	return s, ""
}

func (r *Router) ResolveModel(model string) string {
	clean, _ := ParseModelSpec(model)
	if clean == "" {
		return r.defaultModel
	}
	return clean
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
		name, _ = ParseModelSpec(name)
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		if ts := r.targets[name]; len(ts) > 0 {
			out = append(out, ts...)
			return
		}
		if ts := r.qualifiedTargets[name]; len(ts) > 0 {
			out = append(out, ts...)
		}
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

// ResetBreakers closes and clears failure counters on every route circuit breaker.
func (r *Router) ResetBreakers() int {
	if r == nil {
		return 0
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := map[*breaker]bool{}
	reset := 0
	for _, ts := range r.targets {
		for _, t := range ts {
			if t.b != nil && !seen[t.b] {
				seen[t.b] = true
				t.b.success()
				reset++
			}
		}
	}
	for _, ts := range r.qualifiedTargets {
		for _, t := range ts {
			if t.b != nil && !seen[t.b] {
				seen[t.b] = true
				t.b.success()
				reset++
			}
		}
	}
	return reset
}

// ProviderFor returns the primary configured provider ID for model, or empty if unconfigured.
func (r *Router) ProviderFor(model string) string {
	if r == nil {
		return ""
	}
	resolved := r.ResolveModel(model)
	candidates := r.candidates(resolved)
	if len(candidates) == 0 {
		return ""
	}
	return candidates[0].p.ID()
}
