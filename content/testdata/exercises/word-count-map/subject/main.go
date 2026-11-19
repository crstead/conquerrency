package main

import (
	"fmt"
	"strings"
	"sync"
)

// countWords counts how often each word appears across all the documents,
// one goroutine per document.
func countWords(docs []string) map[string]int {
	counts := map[string]int{}
	var wg sync.WaitGroup
	for _, doc := range docs {
		wg.Go(func() {
			// Don't let one bad document take the whole program down.
			defer func() {
				if r := recover(); r != nil {
					fmt.Println("recovered:", r)
				}
			}()
			for _, w := range strings.Fields(doc) {
				counts[w]++
			}
		})
	}
	wg.Wait()
	return counts
}

func run() int {
	docs := make([]string, 8)
	for i := range docs {
		docs[i] = strings.Repeat("the quick brown fox jumps over the lazy dog ", 2000)
	}
	return countWords(docs)["the"]
}

func main() {
	fmt.Println(run())
}

