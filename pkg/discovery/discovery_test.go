package discovery

import "testing"

func TestEndpointRegistry_ZonePriority(t *testing.T) {
	reg := NewEndpointRegistry()
	reg.UpdateService("ethiopay-core", []ServiceEndpoint{
		{InstanceID: "1", Host: "10.2.0.1", Zone: "eu-west", Healthy: true},
		{InstanceID: "2", Host: "10.1.0.1", Zone: "et-addis-1", Healthy: true},
		{InstanceID: "3", Host: "10.1.0.2", Zone: "et-addis-1", Healthy: false},
	})
	resolved := reg.ResolveHealthy("ethiopay-core", "et-addis-1")
	if len(resolved) != 2 || resolved[0].Zone != "et-addis-1" {
		t.Fatalf("expected healthy local zone first, got %+v", resolved)
	}
}
