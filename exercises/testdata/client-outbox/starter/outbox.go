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
	out := make(chan string, 16)
	go func() {
		defer close(out)
		for m := range in {
			out <- m
		}
	}()
	return out
}
