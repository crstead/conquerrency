package chat

// Outbox sits between the chat hub and one client's connection. It returns a
// channel that delivers every message received on in, in the same order, and
// is closed once in is closed and every message has been delivered.
//
// A send on in never waits for the client: messages the client isn't ready
// for yet are queued, however far behind it falls. Outbox uses a single
// goroutine, and while it has nothing it can do, that goroutine blocks
// without using CPU.
func Outbox(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		var queue []string
		for in != nil || len(queue) > 0 {
			// A nil channel is never ready, so a select never chooses its
			// case. With an empty queue, send stays nil and only the receive
			// can happen. next is only read if the send case is chosen, but
			// it is evaluated on every pass, so it mustn't index an empty
			// queue.
			var send chan<- string
			var next string
			if len(queue) > 0 {
				send = out
				next = queue[0]
			}
			select {
			case m, ok := <-in:
				if !ok {
					// A closed channel is always ready: turn its case off.
					in = nil
					continue
				}
				queue = append(queue, m)
			case send <- next:
				queue = queue[1:]
			}
		}
	}()
	return out
}
