package latch

// Fine when Open is called from one goroutine, but concurrent calls race on
// open (and can both close).
type Latch struct {
	ready chan struct{}
	open  bool
}

func New() *Latch {
	return &Latch{ready: make(chan struct{})}
}

func (l *Latch) Open() {
	if !l.open {
		l.open = true
		close(l.ready)
	}
}

func (l *Latch) Wait() {
	<-l.ready
}
