package websocket

import (
	"testing"
	"time"
)

func TestWebSocket_BackpressureAndKeepalive(t *testing.T) {
	buf := NewBackpressureBuffer(1024)
	if !buf.TryReserve(512) || buf.TryReserve(600) {
		t.Fatal("backpressure reservation bounds violated")
	}
	buf.Release(512)
	if !buf.TryReserve(600) {
		t.Fatal("expected space after release")
	}

	kt := NewKeepaliveTracker(10*time.Second, 30*time.Second)
	if kt.IsStale(time.Now().Add(5 * time.Second)) {
		t.Fatal("connection should be alive")
	}
	if !kt.IsStale(time.Now().Add(35 * time.Second)) {
		t.Fatal("connection should be stale after pong timeout")
	}
}
