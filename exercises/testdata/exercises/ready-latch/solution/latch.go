package latch

import "sync"

// Latch lets any number of goroutines wait until something has happened,
// such as a server finishing start-up. Once open, it stays open.
type Latch struct {
	ready chan struct{}
	once  sync.Once
}

// New returns a closed latch: Wait blocks until Open is called.
func New() *Latch {
	return &Latch{ready: make(chan struct{})}
}

// Open opens the latch, releasing every goroutine blocked in Wait. It never
// blocks, and it is safe to call more than once, including from several
// goroutines at the same time.
func (l *Latch) Open() {
	// A send reaches one receiver; a close reaches all of them, now and
	// later. Closing twice panics, so make sure it happens only once.
	l.once.Do(func() { close(l.ready) })
}

// Wait blocks until the latch is open. Once it is, Wait returns at once.
func (l *Latch) Wait() {
	// A receive from a closed channel never blocks.
	<-l.ready
}
