package spiffe

import (
	"testing"
	"time"
)

func TestSpiffeValidationAndRotation(t *testing.T) {
	id, err := ParseSpiffeID("spiffe://prod.pulse.internal/payments/ethiopay-switch")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	store := NewTrustBundleStore()
	store.AuthorizeDomain("prod.pulse.internal")
	if !store.IsTrusted(id) {
		t.Fatal("expected workload trust domain to be authorized")
	}

	pol := CertRotationPolicy{
		SVIDTTL:       time.Hour,
		RefreshRatio:  0.5,
		LastRotatedAt: time.Now().Add(-35 * time.Minute),
	}
	if !pol.ShouldRotate(time.Now()) {
		t.Fatal("expected rotation trigger after 50% TTL")
	}
}
