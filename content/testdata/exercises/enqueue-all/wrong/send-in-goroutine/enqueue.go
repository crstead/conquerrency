package queue

// Avoids the deadlock, but the goroutine leaks if a caller stops early.
func Enqueue(jobs []string) <-chan string {
	ch := make(chan string)
	go func() {
		for _, j := range jobs {
			ch <- j
		}
		close(ch)
	}()
	return ch
}
