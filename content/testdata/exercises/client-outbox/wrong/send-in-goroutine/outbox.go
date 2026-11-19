package chat

import "sync"

// The hub never waits and nothing is lost, but the waiting goroutines are
// scheduled in no particular order, so the client gets the messages shuffled.
func Outbox(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		var wg sync.WaitGroup
		for m := range in {
			wg.Go(func() { out <- m })
		}
		wg.Wait()
		close(out)
	}()
	return out
}
