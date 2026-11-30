package ratelimit

import (
	"testing"
	"time"
)

func TestSlidingWindowLimiter_Allow(t *testing.T) {
	limiter := NewSlidingWindowLimiter(5, time.Second, 10)
	if limiter.limit != 5 {
		t.Fatalf("expected limit 5, got %d", limiter.limit)
	}
	if limiter.windowSize != time.Second {
		t.Fatalf("expected 1s window, got %v", limiter.windowSize)
	}
}
