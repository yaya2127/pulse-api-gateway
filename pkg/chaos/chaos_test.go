package chaos

import (
	"testing"
	"time"
)

func TestChaos_FaultEvaluator(t *testing.T) {
	spec := FaultSpec{
		Enabled:      true,
		ErrorPercent: 100,
		AbortStatus:  503,
		FixedDelay:   200 * time.Millisecond,
	}
	dec := EvaluateFault(spec, "req-chaos-1")
	if !dec.InjectAbort || dec.StatusCode != 503 {
		t.Fatalf("expected 503 abort, got %+v", dec)
	}

	spec.Enabled = false
	if EvaluateFault(spec, "req-chaos-1").InjectAbort {
		t.Fatal("expected disabled chaos spec to pass through")
	}
}
