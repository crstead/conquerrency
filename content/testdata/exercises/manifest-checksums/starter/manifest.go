package manifest

import "sync"

// Checksums returns the checksum of every file, computed by sum, with
// sums[i] the checksum of files[i]. It computes at most `workers` checksums
// at once. workers is at least 1.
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
	return sums
}
