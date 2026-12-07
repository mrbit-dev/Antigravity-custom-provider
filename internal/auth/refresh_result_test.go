package auth

import (
	"context"
	"testing"
	"time"
)

func TestRefreshResultTracksGenerationAndStatus(t *testing.T) {
	r := NewRefresher()
	result, token := r.GetResult(context.Background(), "account", 7, Token{RefreshToken: "refresh"}, func(context.Context, Token) (Token, error) {
		return Token{AccessToken: "new", RefreshToken: "rotated", ExpiresAt: time.Now().Add(time.Hour)}, nil
	})
	if result.Status != RefreshSucceeded || result.Generation != 8 || token.AccessToken != "new" {
		t.Fatalf("result=%#v token=%#v", result, token)
	}
}

func TestRefreshResultCancellationIsClassified(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := NewRefresher()
	result, token := r.GetResult(ctx, "account", 1, Token{RefreshToken: "refresh"}, func(ctx context.Context, _ Token) (Token, error) {
		return Token{}, ctx.Err()
	})
	if result.Status != RefreshCanceled || result.Err == nil || token.AccessToken != "" {
		t.Fatalf("result=%#v token=%#v", result, token)
	}
}
