package resilience

import "math"

type GradientLimiter struct {
	minLimit   float64
	maxLimit   float64
	current    float64
	rttNoLoad  float64
	smoothing  float64
}

func NewGradientLimiter(min, max, initial float64) *GradientLimiter {
	return &GradientLimiter{
		minLimit:  min,
		maxLimit:  max,
		current:   initial,
		smoothing: 0.2,
	}
}

func (g *GradientLimiter) Update(measuredRTT float64) float64 {
	if g.rttNoLoad == 0 || measuredRTT < g.rttNoLoad {
		g.rttNoLoad = measuredRTT
	}
	gradient := math.Max(0.5, math.Min(1.0, g.rttNoLoad/measuredRTT))
	newLimit := g.current*gradient + 1.0
	g.current = (1.0-g.smoothing)*g.current + g.smoothing*newLimit
	return g.current
}
