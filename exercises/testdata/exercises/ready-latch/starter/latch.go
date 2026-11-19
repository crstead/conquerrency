package latch

// Latch lets any number of goroutines wait until something has happened,
// such as a server finishing start-up. Once open, it stays open.
type Latch struct {
	ready chan struct{}
}

// New returns a closed latch: Wait blocks until Open is called.
func New() *Latch {
	return &Latch{ready: make(chan struct{})}
}

// Open opens the latch, releasing every goroutine blocked in Wait. It never
// blocks, and it is safe to call more than once, including from several
// goroutines at the same time.
func (l *Latch) Open() {
	l.ready <- struct{}{}
}

// Wait blocks until the latch is open. Once it is, Wait returns at once.
func (l *Latch) Wait() {
	<-l.ready
}
