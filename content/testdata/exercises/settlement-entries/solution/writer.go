package ledger

import "time"

// Entry is one ledger entry from a card settlement file.
type Entry struct {
	Account string
	Cents   int64
}

// op is what Add and Flush queue for loop: an entry, or a flush request
// (written is closed once everything queued before it has been written).
type op struct {
	entry   Entry
	written chan struct{}
}

// Writer writes ledger entries to the accounting database in batches.
// Make one with NewWriter.
type Writer struct {
	in   chan op       // entries and flush requests, in the order they came
	done chan struct{} // closed when loop returns
}

// NewWriter starts a Writer that writes entries with write, in batches of
// up to size: a batch is written when it's full, or maxWait after its
// first entry if it isn't full by then.
func NewWriter(size int, maxWait time.Duration, write func([]Entry)) *Writer {
	w := &Writer{
		in:   make(chan op, 64),
		done: make(chan struct{}),
	}
	go w.loop(size, maxWait, write)
	return w
}

// Add queues e to be written.
func (w *Writer) Add(e Entry) {
	w.in <- op{entry: e}
}

// Flush returns once every entry added before it has been written.
func (w *Writer) Flush() {
	// The request goes in the same queue as the entries, behind every entry
	// added before it, so loop has them all in its batch when it gets here.
	written := make(chan struct{})
	w.in <- op{written: written}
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
		case o, ok := <-w.in:
			if !ok {
				if len(batch) > 0 {
					send()
				}
				return
			}
			if o.written != nil {
				if len(batch) > 0 {
					send()
				}
				close(o.written)
				continue
			}
			batch = append(batch, o.entry)
			if len(batch) == 1 {
				t.Reset(maxWait)
			}
			if len(batch) == size {
				send()
			}
		case <-t.C:
			send()
		}
	}
}
