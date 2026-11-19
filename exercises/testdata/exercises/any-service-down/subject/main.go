package main

import (
	"fmt"
	"sync"
)

// ping reports whether a service is healthy. A real one would make a
// network call; these answers are fixed.
func ping(service string) bool {
	return service != "cache" && service != "queue"
}

// checkAll pings every service concurrently. It returns each service's
// result, in order, and whether any service is down.
func checkAll(services []string) ([]bool, bool) {
	up := make([]bool, len(services))
	anyDown := false
	var wg sync.WaitGroup
	for i, s := range services {
		wg.Go(func() {
			up[i] = ping(s)
			if !up[i] {
				anyDown = true
			}
		})
	}
	wg.Wait()
	return up, anyDown
}

func main() {
	services := []string{"db", "cache", "queue", "search"}
	up, anyDown := checkAll(services)
	for i, s := range services {
		fmt.Println(s, up[i])
	}
	fmt.Println("any down:", anyDown)
}
