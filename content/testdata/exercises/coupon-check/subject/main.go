package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// valid asks the promotions service whether a coupon code can still be used.
func valid(code string) bool {
	time.Sleep(time.Millisecond)
	return code == "SPRING25"
}

// verdict is the answer for one code.
type verdict struct {
	code string
	ok   bool
}

// firstValid checks the codes with a pool of 4 workers and returns the first
// valid code it hears about, as soon as it hears about it.
func firstValid(codes []string) string {
	jobs := make(chan string)
	go func() {
		for _, c := range codes {
			jobs <- c
		}
		close(jobs)
	}()

	results := make(chan verdict)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for c := range jobs {
				results <- verdict{c, valid(c)}
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	for v := range results {
		if v.ok {
			return v.code
		}
	}
	return ""
}

func run() (string, int) {
	// A customer pasted a whole page of old codes; one of them still works.
	codes := []string{"WINTER10", "SPRING25"}
	for i := range 28 {
		codes = append(codes, fmt.Sprintf("OLD%02d", i))
	}
	code := firstValid(codes)
	time.Sleep(50 * time.Millisecond) // let the pool wind down
	return code, runtime.NumGoroutine()
}

func main() {
	code, n := run()
	fmt.Printf("first valid: %s\ngoroutines: %d\n", code, n)
}
