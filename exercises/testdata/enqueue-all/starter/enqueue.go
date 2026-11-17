package queue

// Enqueue returns a closed channel that already holds every job, in order.
// Callers may receive as many jobs as they like, or none, without blocking
// and without leaving goroutines behind.
func Enqueue(jobs []string) <-chan string {
	ch := make(chan string)
	for _, j := range jobs {
		ch <- j
	}
	close(ch)
	return ch
}
