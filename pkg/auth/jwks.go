package auth

import (
	"sync"
	"time"
)

type JWKSManager struct {
	mu         sync.RWMutex
	jwksURL    string
	keys       map[string][]byte
	lastUpdate time.Time
	ttl        time.Duration
}

func NewJWKSManager(url string, ttl time.Duration) *JWKSManager {
	return &JWKSManager{
		jwksURL: url,
		keys:    make(map[string][]byte),
		ttl:     ttl,
	}
}
