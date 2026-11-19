package rebuild

// Signal tells a background worker that it has work to do again, such as
// rebuilding an index after files change. Requests that arrive while the
// worker is busy, or before it starts waiting, collapse into one: the next
// Wait returns once, however many Requests came before it.
type Signal struct {
	pending chan struct{}
}

// New returns a Signal with no request pending.
func New() *Signal {
	return &Signal{pending: make(chan struct{}, 1)}
}

// Request marks a rebuild as pending. It never blocks, and it is safe to call
// from any number of goroutines at the same time.
func (s *Signal) Request() {
	s.pending <- struct{}{}
}

// Wait blocks until a rebuild is pending, then clears it.
func (s *Signal) Wait() {
	<-s.pending
}
