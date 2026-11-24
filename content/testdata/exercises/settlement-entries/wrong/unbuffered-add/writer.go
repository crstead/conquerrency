package ledger

import "time"

// Entry is one ledger entry from a card settlement file.
type Entry struct {
	Account string
	Cents   int64
}

// Writer writes ledger entries to the accounting database in batches.
// Make one with NewWriter.
type Writer struct {
	in      chan Entry
	flushes chan chan struct{} // Flush's requests, each closed once written
	done    chan struct{}      // closed when loop returns
}

// NewWriter starts a Writer that writes entries with write, in batches of
// up to size: a batch is written when it's full, or maxWait after its
// first entry if it isn't full by then.
func NewWriter(size int, maxWait time.Duration, write func([]Entry)) *Writer {
	w := &Writer{
		in:      make(chan Entry), // unbuffered: an Add is in loop's batch before Flush can be
		flushes: make(chan chan struct{}),
		done:    make(chan struct{}),
	}
	go w.loop(size, maxWait, write)
	return w
}

// Add queues e to be written. It waits for loop to take it, including
// while a write is in progress.
func (w *Writer) Add(e Entry) {
	w.in <- e
}

// Flush returns once every entry added before it has been written.
func (w *Writer) Flush() {
	written := make(chan struct{})
	w.flushes <- written
	<-written
}

// Close writes the entries still waiting and stops the Writer. Add and
// Flush mustn't be called after Close.
func (w *Writer) Close() {
	close(w.in)
	<-w.done
}

func (w *Writer) loop(size int, maxWait time.Duration, write func([]Entry)) {
	defer close(w.done)
	t := time.NewTimer(maxWait)
	t.Stop()
	defer t.Stop()
	var batch []Entry
	send := func() {
		t.Stop()
		write(batch)
		batch = nil
	}
	for {
		select {
		case e, ok := <-w.in:
			if !ok {
				if len(batch) > 0 {
					send()
				}
				return
			}
			batch = append(batch, e)
			if len(batch) == 1 {
				t.Reset(maxWait)
			}
			if len(batch) == size {
				send()
			}
		case written := <-w.flushes:
			if len(batch) > 0 {
				send()
			}
			close(written)
		case <-t.C:
			send()
		}
	}
}
