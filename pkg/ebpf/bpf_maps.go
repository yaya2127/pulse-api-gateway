package ebpf

import "sync"

type BPFMapManager struct {
	mu        sync.RWMutex
	blacklist map[string]uint64
}

func NewBPFMapManager() *BPFMapManager {
	return &BPFMapManager{
		blacklist: make(map[string]uint64),
	}
}

func (m *BPFMapManager) AddIP(ip string, expiryEpoch uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.blacklist[ip] = expiryEpoch
}
