package discovery

import "sync"

type EndpointRegistry struct {
	mu       sync.RWMutex
	services map[string][]ServiceEndpoint
}

func NewEndpointRegistry() *EndpointRegistry {
	return &EndpointRegistry{services: make(map[string][]ServiceEndpoint)}
}

func (er *EndpointRegistry) UpdateService(name string, eps []ServiceEndpoint) {
	er.mu.Lock()
	defer er.mu.Unlock()
	er.services[name] = eps
}

func (er *EndpointRegistry) ResolveHealthy(name, preferredZone string) []ServiceEndpoint {
	er.mu.RLock()
	defer er.mu.RUnlock()
	var local, remote []ServiceEndpoint
	for _, ep := range er.services[name] {
		if !ep.Healthy {
			continue
		}
		if ep.Zone == preferredZone {
			local = append(local, ep)
		} else {
			remote = append(remote, ep)
		}
	}
	return append(local, remote...)
}
