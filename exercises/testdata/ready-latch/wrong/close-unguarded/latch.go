package latch

// Releases every waiter, but a second Open panics: "close of closed channel".
type Latch struct {
	ready chan struct{}
}

func New() *Latch {
	return &Latch{ready: make(chan struct{})}
}

func (l *Latch) Open() {
	close(l.ready)
}

func (l *Latch) Wait() {
	<-l.ready
}
