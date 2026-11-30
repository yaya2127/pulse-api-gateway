package ebpf

import "testing"

func TestPacketFilter_Init(t *testing.T) {
	cfg := TCFilterConfig{InterfaceName: "eth0", MaxRPS: 50000, BlockDuration: 60}
	filter := NewPacketFilter(cfg)
	if !filter.active {
		t.Fatal("expected filter to be active")
	}
}
