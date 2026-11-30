package wasm

type WasmPlugin struct {
	Name    string
	Bytecode []byte
	Active  bool
}

type WasmEngine struct {
	plugins map[string]*WasmPlugin
}

func NewWasmEngine() *WasmEngine {
	return &WasmEngine{
		plugins: make(map[string]*WasmPlugin),
	}
}
