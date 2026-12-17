package main

import "fmt"

func ToggleShadowMirror(route string, percent int) {
	fmt.Printf("Shadow mirroring on '%s' configured at %d%% sample rate
", route, percent)
}
