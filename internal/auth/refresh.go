package auth

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type RefreshStatus string

const (
	RefreshSucceeded RefreshStatus = "succeeded"
	RefreshFailed    RefreshStatus = "failed"
	RefreshCanceled  RefreshStatus = "canceled"
)

type RefreshResult struct {
	Status     RefreshStatus
	Generation uint64
	At         time.Time
	Err        error
}

// RefreshFunc refreshes one provider token. Implementations must not log the
// returned credentials.
type RefreshFunc func(context.Context, Token) (Token, error)

type Refresher struct {
	mu     sync.Mutex
	active map[string]*refreshCall
	clock  func() time.Time
}

type refreshCall struct {
	done   chan struct{}
	result RefreshResult
	token  Token
}

func NewRefresher() *Refresher {
	return &Refresher{active: map[string]*refreshCall{}, clock: time.Now}
}

// Get returns a still-valid token or performs one shared refresh per account
// generation, preventing duplicate use of rotating refresh tokens.
func (r *Refresher) Get(ctx context.Context, accountID string, current Token, refresh RefreshFunc) (Token, error) {
	result, token := r.GetResult(ctx, accountID, 0, current, refresh)
	return token, result.Err
}

func (r *Refresher) GetResult(ctx context.Context, accountID string, generation uint64, current Token, refresh RefreshFunc) (RefreshResult, Token) {
	if stringsTrim(accountID) == "" {
		return RefreshResult{Status: RefreshFailed, Err: fmt.Errorf("account id is required")}, Token{}
	}
	if current.Valid(r.clock()) {
		return RefreshResult{Status: RefreshSucceeded, Generation: generation, At: r.clock()}, current
	}
	if current.RefreshToken == "" {
		return RefreshResult{Status: RefreshFailed, At: r.clock(), Err: fmt.Errorf("token expired and has no refresh token")}, Token{}
	}
	if refresh == nil {
		return RefreshResult{Status: RefreshFailed, At: r.clock(), Err: fmt.Errorf("refresh function is required")}, Token{}
	}
	key := fmt.Sprintf("%s#%d", accountID, generation)
	r.mu.Lock()
	if call := r.active[key]; call != nil {
		r.mu.Unlock()
		select {
		case <-call.done:
			return call.result, call.token
		case <-ctx.Done():
			return RefreshResult{Status: RefreshCanceled, At: r.clock(), Err: ctx.Err()}, Token{}
		}
	}
	call := &refreshCall{done: make(chan struct{})}
	r.active[key] = call
	r.mu.Unlock()

	call.token, call.result.Err = refresh(ctx, current)
	call.result.At = r.clock()
	call.result.Generation = generation
	if call.result.Err != nil {
		if ctx.Err() != nil {
			call.result.Status = RefreshCanceled
		} else {
			call.result.Status = RefreshFailed
		}
	} else if call.token.AccessToken == "" {
		call.result.Status = RefreshFailed
		call.result.Err = fmt.Errorf("refresh response has no access token")
	} else {
		call.result.Status = RefreshSucceeded
		call.result.Generation++
	}
	close(call.done)
	r.mu.Lock()
	delete(r.active, key)
	r.mu.Unlock()
	return call.result, call.token
}

func stringsTrim(value string) string {
	for len(value) > 0 && (value[0] == ' ' || value[0] == '\t' || value[0] == '\n' || value[0] == '\r') {
		value = value[1:]
	}
	for len(value) > 0 && (value[len(value)-1] == ' ' || value[len(value)-1] == '\t' || value[len(value)-1] == '\n' || value[len(value)-1] == '\r') {
		value = value[:len(value)-1]
	}
	return value
}
