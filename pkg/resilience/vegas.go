package resilience

type VegasLimiter struct {
	alpha   float64
	beta    float64
	limit   float64
	baseRTT float64
}

func NewVegasLimiter(alpha, beta, initial float64) *VegasLimiter {
	return &VegasLimiter{
		alpha: alpha,
		beta:  beta,
		limit: initial,
	}
}
