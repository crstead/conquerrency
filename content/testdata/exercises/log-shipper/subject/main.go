package main

import (
	"fmt"
	"strings"
	"time"
)

const batchSize = 3

// collect groups log lines into batches for the uploader. Once lines is
// closed, it sends what's left and closes out.
func collect(lines <-chan string, out chan<- []string) {
	// One buffer, reused for every batch, so collecting allocates nothing.
	batch := make([]string, 0, batchSize)
	for line := range lines {
		batch = append(batch, line)
		if len(batch) == batchSize {
			out <- batch
			batch = batch[:0]
		}
	}
	if len(batch) > 0 {
		out <- batch
	}
	close(out)
}

// upload sends each batch to the log aggregator, which takes 10ms, and
// returns what the aggregator received, one line per batch.
func upload(out <-chan []string) []string {
	var received []string
	for b := range out {
		time.Sleep(10 * time.Millisecond)
		received = append(received, strings.Join(b, " | "))
	}
	return received
}

func run() []string {
	lines := make(chan string)
	out := make(chan []string)
	go collect(lines, out)
	go func() {
		for _, l := range []string{
			"order 1001 placed", "order 1001 paid", "order 1002 placed",
			"order 1001 shipped", "order 1002 paid", "order 1003 placed",
			"order 1002 refunded",
		} {
			lines <- l
		}
		close(lines)
	}()
	return upload(out)
}

func main() {
	for _, b := range run() {
		fmt.Println(b)
	}
}
