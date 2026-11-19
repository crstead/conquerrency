package chat

// Turns the send case off with a nil channel, but the value in a send case is
// evaluated on every pass, chosen or not: queue[0] panics when the queue is
// empty.
func Outbox(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		var queue []string
		for in != nil || len(queue) > 0 {
			var send chan<- string
			if len(queue) > 0 {
				send = out
			}
			select {
			case m, ok := <-in:
				if !ok {
					in = nil
					continue
				}
				queue = append(queue, m)
			case send <- queue[0]:
				queue = queue[1:]
			}
		}
	}()
	return out
}
