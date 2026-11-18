package chat

// Moves the limit instead of removing it: once the client is 1024 messages
// behind, the hub waits for it again.
func Outbox(in <-chan string) <-chan string {
	out := make(chan string, 1024)
	go func() {
		defer close(out)
		for m := range in {
			out <- m
		}
	}()
	return out
}
