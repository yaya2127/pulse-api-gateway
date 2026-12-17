package chaos

import "hash/fnv"

func EvaluateFault(spec FaultSpec, correlationID string) FaultDecision {
	if !spec.Enabled {
		return FaultDecision{}
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(correlationID))
	bucket := int(h.Sum32() % 100)

	dec := FaultDecision{}
	if bucket < spec.ErrorPercent {
		dec.InjectAbort = true
		dec.StatusCode = spec.AbortStatus
	} else if bucket < spec.ErrorPercent+spec.DelayPercent {
		dec.InjectDelay = spec.FixedDelay
	}
	return dec
}
