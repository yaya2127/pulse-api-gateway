package telemetry

import "testing"

func TestParseTraceParent(t *testing.T) {
	header := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	tp, err := ParseTraceParent(header)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tp.Version != "00" || tp.Flags != "01" {
		t.Fatalf("unexpected parsed values: %+v", tp)
	}
}
