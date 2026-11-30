package resilience

import "testing"

func BenchmarkGradientLimiter_Update(b *testing.B) {
	g := NewGradientLimiter(5, 500, 50)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.Update(12.5)
	}
}
