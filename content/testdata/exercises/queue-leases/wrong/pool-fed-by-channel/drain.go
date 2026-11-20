package queue

import "sync"

type Message struct {
	ID   int
	Body string
}

type Queue interface {
	Receive() (m Message, ok bool)
}

// A fixed pool fed from one receiving loop: the loop leases the next message
// and then waits, holding it, until a worker is free to take it.
func Drain(q Queue, workers int, handle func(Message)) {
	jobs := make(chan Message)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for m := range jobs {
				handle(m)
			}
		})
	}
	for {
		m, ok := q.Receive()
		if !ok {
			break
		}
		jobs <- m
	}
	close(jobs)
	wg.Wait()
}
