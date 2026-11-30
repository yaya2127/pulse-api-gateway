package wasm

import "testing"

func TestWasmEngine_Init(t *testing.T) {
	engine := NewWasmEngine()
	if engine == nil {
		t.Fatal("engine should not be nil")
	}
}
