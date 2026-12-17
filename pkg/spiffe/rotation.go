package spiffe

import "time"

type CertRotationPolicy struct {
	SVIDTTL       time.Duration
	RefreshRatio  float64
	LastRotatedAt time.Time
}

func (p *CertRotationPolicy) ShouldRotate(now time.Time) bool {
	threshold := time.Duration(float64(p.SVIDTTL) * p.RefreshRatio)
	return now.Sub(p.LastRotatedAt) >= threshold
}
