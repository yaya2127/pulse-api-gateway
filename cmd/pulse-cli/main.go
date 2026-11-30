package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: pulse-cli <command> [args]")
		os.Exit(1)
	}
	fmt.Printf("Pulse API Gateway CLI v1.3.0: %s
", os.Args[1])
}
