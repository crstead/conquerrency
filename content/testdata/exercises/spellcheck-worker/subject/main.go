package main

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"
)

var misspelt = map[string]bool{"teh": true, "borwn": true, "jumsp": true, "recieve": true}

// typos counts the misspelt words in a document.
func typos(doc string) int {
	n := 0
	for _, w := range strings.Fields(doc) {
		if misspelt[w] {
			n++
		}
	}
	return n
}

// checker is an editor's background spell-checker: it checks each document
// it receives and sends back the number of typos. It stops when ctx is
// cancelled, so closing the editor shuts it down.
func checker(ctx context.Context, docs <-chan string, results chan<- int) {
	for {
		select {
		case <-ctx.Done():
			return
		case doc := <-docs:
			results <- typos(doc)
		}
	}
}

func run() (int, int) {
	ctx, cancel := context.WithCancel(context.Background())
	docs, results := make(chan string), make(chan int)
	go checker(ctx, docs, results)

	docs <- "teh cat sat"
	first := <-results

	docs <- "a quick borwn fox jumsp" // the user keeps typing
	cancel()                          // and closes the editor before the check comes back

	time.Sleep(100 * time.Millisecond)
	return first, runtime.NumGoroutine()
}

func main() {
	first, goroutines := run()
	fmt.Println("typos:", first)
	fmt.Println("goroutines:", goroutines)
}
