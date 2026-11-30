package spool

import (
	"errors"
	"sync"
)

var ErrClosed = errors.New("spooler closed")

// Job is a document to print.
type Job struct {
	ID    int
	Owner string
	Doc   string
}

// Spooler queues print jobs for the office's printers.
type Spooler struct {
	mu     sync.Mutex
	cond   *sync.Cond // signalled when a job is queued, broadcast on Close
	queue  []Job
	closed bool
}

func New() *Spooler {
	s := &Spooler{}
	s.cond = sync.NewCond(&s.mu)
	return s
}

// Submit queues a job.
func (s *Spooler) Submit(j Job) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	s.queue = append(s.queue, j)
	s.mu.Unlock()
	// One new job is work for one printer.
	s.cond.Signal()
	return nil
}

// Next returns the next job, waiting while the queue is empty. Once the
// spooler is closed and the queue is empty it returns false.
func (s *Spooler) Next() (Job, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for len(s.queue) == 0 && !s.closed {
		s.cond.Wait()
	}
	if len(s.queue) == 0 {
		return Job{}, false
	}
	j := s.queue[0]
	s.queue = s.queue[1:]
	return j, true
}

// Close stops the spooler taking jobs. Printers finish the jobs already
// queued, then Next tells them to stop.
func (s *Spooler) Close() {
	// closed is set under the lock: a printer checks it and starts waiting
	// without letting go of the lock in between, so this can't land in
	// that gap and leave the printer waiting for a wake-up that came too
	// early. (It's also what keeps the read in Next from racing.)
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	// Every printer must stop, so wake them all, not just one.
	s.cond.Broadcast()
}
