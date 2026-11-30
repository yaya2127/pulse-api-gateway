package telemetry

import "fmt"

type TraceParent struct {
	Version  string
	TraceID  string
	ParentID string
	Flags    string
}

func ParseTraceParent(header string) (*TraceParent, error) {
	if len(header) < 55 {
		return nil, fmt.Errorf("invalid traceparent header length")
	}
	return &TraceParent{
		Version:  header[0:2],
		TraceID:  header[3:35],
		ParentID: header[36:52],
		Flags:    header[53:55],
	}, nil
}
