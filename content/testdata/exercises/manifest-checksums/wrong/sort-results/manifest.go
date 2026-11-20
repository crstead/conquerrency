package manifest

import (
	"slices"
	"sync"
)

// Sorting the checksums gives the same order every run, but the order of
// the checksums' own text, not of the files.
func Checksums(files []string, workers int, sum func(file string) string) []string {
	jobs := make(chan string)
	go func() {
		for _, f := range files {
			jobs <- f
		}
		close(jobs)
	}()

	results := make(chan string)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for f := range jobs {
				results <- sum(f)
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	var sums []string
	for s := range results {
		sums = append(sums, s)
	}
	slices.Sort(sums)
	return sums
}
