package spiffe

import (
	"fmt"
	"strings"
)

type WorkloadIdentity struct {
	TrustDomain string
	Namespace   string
	Service     string
	RawURI      string
}

func ParseSpiffeID(uri string) (*WorkloadIdentity, error) {
	if !strings.HasPrefix(uri, "spiffe://") {
		return nil, fmt.Errorf("invalid spiffe scheme: %s", uri)
	}
	trimmed := strings.TrimPrefix(uri, "spiffe://")
	parts := strings.Split(trimmed, "/")
	if len(parts) < 3 {
		return nil, fmt.Errorf("incomplete spiffe path: %s", uri)
	}
	return &WorkloadIdentity{
		TrustDomain: parts[0],
		Namespace:   parts[1],
		Service:     parts[2],
		RawURI:      uri,
	}, nil
}
