package router

import (
	"testing"
	"time"
)

func TestBreakerOpensAfterFailures(t *testing.T) {
	b := newBreaker(2, time.Second)
	now := time.Now()
	if !b.allow(now) {
		t.Fatal("initial request blocked")
	}
	b.failure(now)
	if !b.allow(now) {
		t.Fatal("request should remain allowed before threshold")
	}
	b.failure(now)
	if b.allow(now) {
		t.Fatal("breaker should be open")
	}
	if !b.allow(now.Add(2 * time.Second)) {
		t.Fatal("half-open probe should be allowed")
	}
	b.success()
	if !b.allow(now.Add(2 * time.Second)) {
		t.Fatal("breaker should close after success")
	}
}
