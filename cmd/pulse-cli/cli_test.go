package main

import "testing"

func TestCliRouting(t *testing.T) {
	HandleInspectRoutes()
	HandleCanaryAdjust(15)
}
