package chat

// Delivers everything in order and never holds up the hub, but neither select
// ever blocks: when nothing is ready, the loop goes straight round again and
// spins.
func Outbox(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		var queue []string
		for in != nil || len(queue) > 0 {
			if len(queue) > 0 {
				select {
				case out <- queue[0]:
					queue = queue[1:]
				default:
				}
			}
			if in != nil {
				select {
				case m, ok := <-in:
					if !ok {
						in = nil
						continue
					}
					queue = append(queue, m)
				default:
				}
			}
		}
	}()
	return out
}
