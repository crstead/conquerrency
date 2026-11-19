package chat

// Turns the send case off correctly, but remembers that in has closed with a
// flag: the closed channel's case stays ready, so while the client works
// through the rest of the queue the loop keeps choosing it and spins.
func Outbox(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		var queue []string
		inOpen := true
		for inOpen || len(queue) > 0 {
			var send chan<- string
			var next string
			if len(queue) > 0 {
				send = out
				next = queue[0]
			}
			select {
			case m, ok := <-in:
				if !ok {
					inOpen = false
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
