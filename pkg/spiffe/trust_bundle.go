package spiffe

import "sync"

type TrustBundleStore struct {
	mu      sync.RWMutex
	bundles map[string]bool
}

func NewTrustBundleStore() *TrustBundleStore {
	return &TrustBundleStore{bundles: make(map[string]bool)}
}

func (tb *TrustBundleStore) AuthorizeDomain(domain string) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.bundles[domain] = true
}

func (tb *TrustBundleStore) IsTrusted(id *WorkloadIdentity) bool {
	tb.mu.RLock()
	defer tb.mu.RUnlock()
	return id != nil && tb.bundles[id.TrustDomain]
}
