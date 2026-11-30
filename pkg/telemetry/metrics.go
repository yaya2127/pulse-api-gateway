package telemetry

type LatencyHistograms struct {
	P50Ms float64
	P90Ms float64
	P99Ms float64
}

type GatewayMetricsCollector struct {
	TotalRequests uint64
	TotalErrors   uint64
}

func NewMetricsCollector() *GatewayMetricsCollector {
	return &GatewayMetricsCollector{}
}
