package manifest

import "sync"

// Slots keep the order, but one goroutine per file ignores workers: every
// checksum runs at once.
func Checksums(files []string, workers int, sum func(file string) string) []string {
	sums := make([]string, len(files))
	var wg sync.WaitGroup
	for i, f := range files {
		wg.Go(func() {
			sums[i] = sum(f)
		})
	}
	wg.Wait()
	return sums
}
