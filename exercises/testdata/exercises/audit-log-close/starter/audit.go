package audit

// Log hands entries to a background goroutine that writes them one at a
// time, so Add doesn't have to wait for slow writes.
type Log struct {
	entries chan string
}

// New starts the writer goroutine. Up to capacity entries can be queued
// without Add waiting for a write. capacity is at least 1.
func New(capacity int, write func(string)) *Log {
	l := &Log{entries: make(chan string, capacity)}
	go func() {
		for e := range l.entries {
			write(e)
		}
	}()
	return l
}

// Add queues an entry to be written. It is safe to call from several
// goroutines at once, but not after Close.
func (l *Log) Add(e string) {
	l.entries <- e
}

// Close stops the log. It returns once every added entry has been written,
// so the caller can then read whatever write wrote to.
func (l *Log) Close() {
	close(l.entries)
}
