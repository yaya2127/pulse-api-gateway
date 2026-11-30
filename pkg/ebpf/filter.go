package ebpf

type FilterAction uint32

const (
	ActionPass FilterAction = 0
	ActionDrop FilterAction = 1
)

type TCFilterConfig struct {
	InterfaceName string
	MaxRPS        uint32
	BlockDuration uint32
}

type PacketFilter struct {
	config TCFilterConfig
	active bool
}

func NewPacketFilter(cfg TCFilterConfig) *PacketFilter {
	return &PacketFilter{config: cfg, active: true}
}
