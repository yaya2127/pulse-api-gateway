package auth

import (
	"testing"
	"time"
)

func TestJWKSManager_Init(t *testing.T) {
	m := NewJWKSManager("https://auth.example.com/.well-known/jwks.json", 15*time.Minute)
	if m.ttl != 15*time.Minute {
		t.Fatalf("expected ttl 15m, got %v", m.ttl)
	}
}
