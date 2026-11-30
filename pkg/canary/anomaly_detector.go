package canary

type AnomalyThresholds struct {
	MaxP99LatencyMs int64
	MaxErrorRatePct float64
}

type AnomalyDetector struct {
	thresholds AnomalyThresholds
}

func NewAnomalyDetector(th AnomalyThresholds) *AnomalyDetector {
	return &AnomalyDetector{thresholds: th}
}

func (d *AnomalyDetector) IsViolated(p99Ms int64, errRate float64) bool {
	return p99Ms > d.thresholds.MaxP99LatencyMs || errRate > d.thresholds.MaxErrorRatePct
}
