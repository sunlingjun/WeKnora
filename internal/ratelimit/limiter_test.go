package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestLocalLimiterAllowsWithinBudget(t *testing.T) {
	l := New(nil, "test:", time.Minute, "inst")
	ctx := context.Background()
	const max = 3
	for i := 0; i < max; i++ {
		if !l.Allow(ctx, "k1", max) {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if l.Allow(ctx, "k1", max) {
		t.Fatal("request over budget should be denied")
	}
}

func TestLocalLimiterIndependentKeys(t *testing.T) {
	l := New(nil, "test:", time.Minute, "inst")
	ctx := context.Background()
	if !l.Allow(ctx, "a", 1) {
		t.Fatal("first key should be allowed")
	}
	if !l.Allow(ctx, "b", 1) {
		t.Fatal("second key should be allowed")
	}
}

func TestAllowSkipsWhenMaxZero(t *testing.T) {
	l := New(nil, "test:", time.Minute, "inst")
	for i := 0; i < 100; i++ {
		if !l.Allow(context.Background(), "k", 0) {
			t.Fatal("max<=0 should always allow")
		}
	}
}

// Typed-nil UniversalClient used to pass l.redis != nil then panic inside
// Script.Run — the WeChat IM crash path on production.
func TestAllowTypedNilRedisFallsBackLocal(t *testing.T) {
	var typedNil *redis.Client
	var asUniversal redis.UniversalClient = typedNil
	if asUniversal == nil {
		t.Fatal("precondition: typed-nil interface must not compare equal to nil")
	}

	l := New(asUniversal, "test:", time.Minute, "inst")
	ctx := context.Background()
	const max = 2
	for i := 0; i < max; i++ {
		if !l.Allow(ctx, "typed-nil", max) {
			t.Fatalf("request %d should fall back to local and allow", i+1)
		}
	}
	if l.Allow(ctx, "typed-nil", max) {
		t.Fatal("over budget should still be denied via local limiter")
	}
}
