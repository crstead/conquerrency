package main

import (
	"fmt"
	"sync"
)

// logs holds the lines of each server's log file.
var logs = map[string][]string{
	"web":   {"GET /", "GET /about"},
	"api":   {"POST /login", "GET /me", "GET /orders"},
	"queue": {"job 17 done"},
}

// merge copies every server's log into one combined log. One goroutine per
// server sends its lines, and a single writer goroutine appends them to the
// combined log. It returns the number of lines in the combined log.
func merge(servers []string) int {
	lines := make(chan string)
	var combined []string
	var wg sync.WaitGroup
	for _, s := range servers {
		wg.Go(func() {
			for _, l := range logs[s] {
				lines <- s + ": " + l
			}
		})
	}
	wg.Go(func() {
		for l := range lines {
			combined = append(combined, l)
		}
	})
	// Wait for everything to finish, then close.
	wg.Wait()
	close(lines)
	return len(combined)
}

func run() int {
	return merge([]string{"web", "api", "queue"})
}

func main() {
	fmt.Printf("merged %d lines\n", run())
}
