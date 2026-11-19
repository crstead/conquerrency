package rebuild

// Request never blocks, but with no buffer the send only succeeds when a
// worker is already blocked in Wait; every other request is dropped.
type Signal struct {
	pending chan struct{}
}

func New() *Signal {
	return &Signal{pending: make(chan struct{})}
}

func (s *Signal) Request() {
	select {
	case s.pending <- struct{}{}:
	default:
	}
}

func (s *Signal) Wait() {
	<-s.pending
}
