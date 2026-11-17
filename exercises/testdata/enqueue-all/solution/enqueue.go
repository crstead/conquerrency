package queue

// Enqueue returns a closed channel that already holds every job, in order.
// Callers may receive as many jobs as they like, or none, without blocking
// and without leaving goroutines behind.
func Enqueue(jobs []string) <-chan string {
	// With room for every job, no send has to wait for a receiver.
	ch := make(chan string, len(jobs))
	for _, j := range jobs {
		ch <- j
	}
	// Closing doesn't discard buffered values; receivers drain them first.
	close(ch)
	return ch
}
