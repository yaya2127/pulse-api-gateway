package ratelimit

import (
	"sync"
	"time"
)

type SlidingWindowLimiter struct {
	mu          sync.RWMutex
	limit       int64
	windowSize  time.Duration
	subWindows  int
	buckets     map[string][]bucketEntry
}

type bucketEntry struct {
	timestamp time.Time
	count     int64
}

func NewSlidingWindowLimiter(limit int64, windowSize time.Duration, subWindows int) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		limit:      limit,
		windowSize: windowSize,
		subWindows: subWindows,
		buckets:    make(map[string][]bucketEntry),
	}
}
