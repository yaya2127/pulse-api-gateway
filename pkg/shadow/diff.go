package shadow

type ResponseDiff struct {
	StatusMatch bool
	PrimaryCode int
	ShadowCode  int
	LatencyDeltaMs int64
}

func CompareResponses(primaryCode, shadowCode int, primaryMs, shadowMs int64) ResponseDiff {
	return ResponseDiff{
		StatusMatch:    primaryCode == shadowCode,
		PrimaryCode:    primaryCode,
		ShadowCode:     shadowCode,
		LatencyDeltaMs: shadowMs - primaryMs,
	}
}
