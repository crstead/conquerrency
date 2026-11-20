package queue

import "sync"

// Message is one message on the queue.
type Message struct {
	ID   int
	Body string
}

// Queue hands out messages. Receive leases the next message: from that
// moment the message must be handled before its lease runs out, or the queue
// gives it to another consumer. ok is false once the queue is empty.
// Receive is safe to call from several goroutines.
type Queue interface {
	Receive() (m Message, ok bool)
}

// Drain receives every message on q and handles it, at most `workers`
// messages at once, and returns once every message has been handled.
// workers is at least 1.
func Drain(q Queue, workers int, handle func(Message)) {
	// A fixed pool: each worker receives a message only when it is free to
	// handle it, so no message is leased while it waits for a worker.
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for {
				m, ok := q.Receive()
				if !ok {
					return
				}
				handle(m)
			}
		})
	}
	wg.Wait()
}
