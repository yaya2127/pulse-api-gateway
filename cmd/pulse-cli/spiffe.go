package main

import "fmt"

func InspectSpiffeTrust(domain string, workloads int) {
	fmt.Printf("SPIFFE Trust Domain [%s]: %d active attested workloads
", domain, workloads)
}
