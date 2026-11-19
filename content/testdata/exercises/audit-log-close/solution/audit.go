package audit

// Log hands entries to a background goroutine that writes them one at a
// time, so Add doesn't have to wait for slow writes.
type Log struct {
	entries chan string
	done    chan struct{}
}

// New starts the writer goroutine. Up to capacity entries can be queued
// without Add waiting for a write. capacity is at least 1.
func New(capacity int, write func(string)) *Log {
	l := &Log{
		// The buffer lets Add return before the entry is written.
		entries: make(chan string, capacity),
		done:    make(chan struct{}),
	}
	go func() {
		for e := range l.entries {
			write(e)
		}
		// Sent only after the last write has returned. Close's receive
		// completes with this send, so everything written happens before
		// Close returns.
		l.done <- struct{}{}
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
	// A completed send into the buffer, or an empty buffer, only means the
	// writer has room or has received; neither means it has written. Wait
	// for the writer itself to say it has finished.
	close(l.entries)
	<-l.done
}
