package ratelimit

import (
	"testing"
	"time"
)

func BenchmarkSlidingWindowLimiter(b *testing.B) {
	limiter := NewSlidingWindowLimiter(100000, time.Second, 10)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = limiter.limit
	}
}
