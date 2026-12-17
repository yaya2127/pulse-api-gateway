package chaos

import (
	"testing"
	"time"
)

func BenchmarkChaos_EvaluateFault(b *testing.B) {
	spec := FaultSpec{Enabled: true, ErrorPercent: 5, AbortStatus: 503, DelayPercent: 10, FixedDelay: 25 * time.Millisecond}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = EvaluateFault(spec, "bench-trace-id")
	}
}
