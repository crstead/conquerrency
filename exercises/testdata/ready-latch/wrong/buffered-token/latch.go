package latch

// Open no longer blocks and may be repeated, but the single token releases
// only one waiter; the rest stay blocked.
type Latch struct {
	ready chan struct{}
}

func New() *Latch {
	return &Latch{ready: make(chan struct{}, 1)}
}

func (l *Latch) Open() {
	select {
	case l.ready <- struct{}{}:
	default:
	}
}

func (l *Latch) Wait() {
	<-l.ready
}
