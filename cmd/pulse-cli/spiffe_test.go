package main

import "testing"

func TestPulseCli_SpiffeAndShadow(t *testing.T) {
	InspectSpiffeTrust("prod.pulse.internal", 18)
	ToggleShadowMirror("/v1/transfers", 15)
}
