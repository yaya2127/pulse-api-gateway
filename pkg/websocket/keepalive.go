package websocket

import "time"

type KeepaliveTracker struct {
	PingInterval time.Duration
	PongTimeout  time.Duration
	LastPongAt   time.Time
}

func NewKeepaliveTracker(interval, timeout time.Duration) *KeepaliveTracker {
	return &KeepaliveTracker{
		PingInterval: interval,
		PongTimeout:  timeout,
		LastPongAt:   time.Now(),
	}
}

func (k *KeepaliveTracker) IsStale(now time.Time) bool {
	return now.Sub(k.LastPongAt) > k.PongTimeout
}
