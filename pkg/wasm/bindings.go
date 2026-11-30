package wasm

type HeaderMutation struct {
	Key   string
	Value string
	Op    string // SET, REMOVE, APPEND
}

type FilterResult struct {
	StatusCode int
	Mutations  []HeaderMutation
}
