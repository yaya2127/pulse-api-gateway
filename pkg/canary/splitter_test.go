package canary

import (
	"fmt"
	"testing"
)

func TestTrafficSplitter_Distribution(t *testing.T) {
	s := NewTrafficSplitter(20)
	canaryCount := 0
	total := 1000
	for i := 0; i < total; i++ {
		if s.ShouldRouteToCanary(fmt.Sprintf("user-%d", i)) {
			canaryCount++
		}
	}
	ratio := float64(canaryCount) / float64(total)
	if ratio < 0.15 || ratio > 0.25 {
		t.Fatalf("canary ratio out of expected bound: %f", ratio)
	}
}
