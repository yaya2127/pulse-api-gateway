package websocket

type Opcode byte

const (
	OpText   Opcode = 0x1
	OpBinary Opcode = 0x2
	OpClose  Opcode = 0x8
	OpPing   Opcode = 0x9
	OpPong   Opcode = 0xA
)

type FrameHeader struct {
	Fin     bool
	Opcode  Opcode
	Masked  bool
	PayloadLen uint64
}
