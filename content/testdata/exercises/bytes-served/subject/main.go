package main

import (
	"fmt"
	"sync"
)

// bytesServed adds up the response sizes in every access log, one
// goroutine per log.
func bytesServed(logs [][]int) int {
	total := 0
	var wg sync.WaitGroup
	for _, log := range logs {
		wg.Go(func() {
			for _, size := range log {
				total += size
			}
		})
	}
	wg.Wait()
	return total
}

func run() int {
	// Four servers' logs: 250,000 responses each, every one 1,000 bytes.
	logs := make([][]int, 4)
	for i := range logs {
		logs[i] = make([]int, 250_000)
		for j := range logs[i] {
			logs[i][j] = 1000
		}
	}
	return bytesServed(logs)
}

func main() {
	fmt.Printf("served %d bytes\n", run())
}
