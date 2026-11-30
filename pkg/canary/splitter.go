package canary

import (
	"hash/fnv"
)

type TrafficSplitter struct {
	canaryWeight int
}

func NewTrafficSplitter(weight int) *TrafficSplitter {
	return &TrafficSplitter{canaryWeight: weight}
}

func (s *TrafficSplitter) ShouldRouteToCanary(sessionKey string) bool {
	h := fnv.New32a()
	_, _ = h.Write([]byte(sessionKey))
	mod := int(h.Sum32() % 100)
	return mod < s.canaryWeight
}
