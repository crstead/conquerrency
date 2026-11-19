// Package sem is a counting semaphore.
package sem

// Semaphore lets at most n holders in at once.
type Semaphore struct {
	slots chan struct{}
}

// New returns a Semaphore with n slots; n is at least 1.
func New(n int) *Semaphore {
	return &Semaphore{slots: make(chan struct{}, n)}
}

// Acquire takes a slot, blocking while all of them are taken.
func (s *Semaphore) Acquire() {
	s.slots <- struct{}{}
}

// Release gives back a slot taken by Acquire.
func (s *Semaphore) Release() {
	<-s.slots
}
