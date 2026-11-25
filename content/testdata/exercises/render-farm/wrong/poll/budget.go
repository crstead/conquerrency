package render

import (
	"errors"
	"sync"
	"time"
)

var ErrTooBig = errors.New("job needs more memory than the farm has")

// Budget shares the farm's GPU memory, in GB, between render jobs. A job
// takes the memory it needs before it starts and gives it back when it's
// done.
type Budget struct {
	mu   sync.Mutex
	cond *sync.Cond
	size int // GB in all
	free int // GB not taken
}

func NewBudget(size int) *Budget {
	b := &Budget{size: size, free: size}
	b.cond = sync.NewCond(&b.mu)
	return b
}

// Acquire waits until n GB (at least 1) are free and takes them. A job
// that needs more than the whole farm gets ErrTooBig.
func (b *Budget) Acquire(n int) error {
	if n > b.size {
		return ErrTooBig
	}
	// Check every 50µs, without holding the lock in between.
	for {
		b.mu.Lock()
		if b.free >= n {
			b.free -= n
			b.mu.Unlock()
			return nil
		}
		b.mu.Unlock()
		time.Sleep(50 * time.Microsecond)
	}
}

// Release gives back n GB taken by Acquire.
func (b *Budget) Release(n int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.free += n
	b.cond.Broadcast()
}
