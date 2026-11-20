package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
)

var errNotFound = errors.New("address not found")

// point is a position on the map.
type point struct{ lat, lng float64 }

// geocode looks up where an address is. Addresses the service doesn't know
// come back as errNotFound.
func geocode(addr string) (point, error) {
	time.Sleep(time.Millisecond)
	if strings.HasPrefix(addr, "??") {
		return point{}, errNotFound
	}
	return point{float64(len(addr)), float64(addr[0])}, nil
}

// result is the outcome for one address.
type result struct {
	addr string
	at   point
	err  error
}

// geocodeAll looks up every address with a pool of 3 workers and counts how
// many were found and how many failed.
func geocodeAll(addrs []string) (found, failed int) {
	jobs := make(chan string)
	go func() {
		for _, a := range addrs {
			jobs <- a
		}
		close(jobs)
	}()

	results := make(chan result)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for a := range jobs {
				at, err := geocode(a)
				if err != nil {
					results <- result{addr: a, err: err}
					return
				}
				results <- result{addr: a, at: at}
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.err != nil {
			failed++
		} else {
			found++
		}
	}
	return found, failed
}

func run() (found, failed, goroutines int) {
	addrs := []string{
		"1 Mill Lane",
		"22 Park Road",
		"?? Flat 3, rear",
		"7 Station Street",
		"?? c/o the corner shop",
		"40 High Street",
		"?? opposite the church",
		"3 Quay Side",
		"18 Orchard Way",
		"9 Bridge End",
	}
	found, failed = geocodeAll(addrs)
	time.Sleep(10 * time.Millisecond) // let the pool wind down
	return found, failed, runtime.NumGoroutine()
}

func main() {
	found, failed, n := run()
	fmt.Printf("found %d, failed %d\ngoroutines: %d\n", found, failed, n)
}
