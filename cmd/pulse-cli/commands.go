package main

import "fmt"

func HandleInspectRoutes() {
	fmt.Println("Routes: /api/v1 -> cluster-upstream [Weight: 100%]")
}

func HandleCanaryAdjust(weight int) {
	fmt.Printf("Canary traffic adjusted to %d%%
", weight)
}
