package rebuild

// Request returns at once, but every request is kept (nothing collapses), and
// the extra goroutines stay blocked until a Wait takes each of them.
type Signal struct {
	pending chan struct{}
}

func New() *Signal {
	return &Signal{pending: make(chan struct{}, 1)}
}

func (s *Signal) Request() {
	go func() { s.pending <- struct{}{} }()
}

func (s *Signal) Wait() {
	<-s.pending
}
