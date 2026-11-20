package queue

import "sync"

type Message struct {
	ID   int
	Body string
}

type Queue interface {
	Receive() (m Message, ok bool)
}

// Waits for a free slot before starting each handler, which bounds the
// goroutines, but only after receiving: while every slot is busy, one more
// message sits leased in the loop, waiting for a slot.
func Drain(q Queue, workers int, handle func(Message)) {
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for {
		m, ok := q.Receive()
		if !ok {
			break
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			handle(m)
		})
	}
	wg.Wait()
}
