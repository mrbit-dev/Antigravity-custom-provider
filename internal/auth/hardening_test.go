package auth

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestValidateCallbackStateAndNonce(t *testing.T) {
	p, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateCallback(p, p.State, p.Nonce); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCallback(p, p.State, ""); err == nil {
		t.Fatal("missing nonce accepted")
	}
	if err := ValidateCallback(p, "wrong", p.Nonce); err == nil {
		t.Fatal("state mismatch accepted")
	}
	if err := ValidateCallback(p, p.State, "wrong"); err == nil {
		t.Fatal("nonce mismatch accepted")
	}
}

func TestMemoryStoreRejectsEmptyAndIsContextAware(t *testing.T) {
	store := NewMemoryStore()
	if err := store.Save(context.Background(), "", Token{AccessToken: "x"}); err == nil {
		t.Fatal("empty id accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store.Save(ctx, "a", Token{AccessToken: "x"}); err == nil {
		t.Fatal("canceled save accepted")
	}
}

func TestRefresherSingleFlight(t *testing.T) {
	refresher := NewRefresher()
	current := Token{RefreshToken: "refresh"}
	var calls atomic.Int32
	refresh := func(ctx context.Context, token Token) (Token, error) {
		calls.Add(1)
		select {
		case <-time.After(20 * time.Millisecond):
			return Token{AccessToken: "new", ExpiresAt: time.Now().Add(time.Hour)}, nil
		case <-ctx.Done():
			return Token{}, ctx.Err()
		}
	}
	var wg sync.WaitGroup
	results := make([]Token, 8)
	errs := make([]error, 8)
	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = refresher.Get(context.Background(), "account", current, refresh)
		}(i)
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("refresh calls = %d", calls.Load())
	}
	for i := range results {
		if errs[i] != nil || results[i].AccessToken != "new" {
			t.Fatalf("result[%d] = %#v err=%v", i, results[i], errs[i])
		}
	}
}
