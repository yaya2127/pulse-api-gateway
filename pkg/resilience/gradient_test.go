package resilience

import "testing"

func TestGradientLimiter(t *testing.T) {
	g := NewGradientLimiter(5, 500, 50)
	lim := g.Update(10.0)
	if lim < 5 || lim > 500 {
		t.Fatalf("unexpected limit: %f", lim)
	}
}
