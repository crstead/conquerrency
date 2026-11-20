package manifest

import "sync"

// Checksums returns the checksum of every file, computed by sum, with
// sums[i] the checksum of files[i]. It computes at most `workers` checksums
// at once. workers is at least 1.
func Checksums(files []string, workers int, sum func(file string) string) []string {
	// Hand out indexes, not names: the index says where the checksum goes,
	// whenever it finishes.
	jobs := make(chan int)
	go func() {
		for i := range files {
			jobs <- i
		}
		close(jobs)
	}()

	// Each worker writes only the slots of the indexes it took, so no two
	// goroutines touch the same element, and wg.Wait orders every write
	// before the return.
	sums := make([]string, len(files))
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range jobs {
				sums[i] = sum(files[i])
			}
		})
	}
	wg.Wait()
	return sums
}
