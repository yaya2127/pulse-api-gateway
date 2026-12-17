package shadow

import "hash/fnv"

type MirrorPolicy struct {
	TargetCluster string
	SamplePercent int
	StripHeaders  []string
}

func (mp *MirrorPolicy) ShouldMirror(requestID string) bool {
	if mp.SamplePercent <= 0 {
		return false
	}
	if mp.SamplePercent >= 100 {
		return true
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(requestID))
	return int(h.Sum32()%100) < mp.SamplePercent
}
