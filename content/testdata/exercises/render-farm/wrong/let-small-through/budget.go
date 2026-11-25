package render

import (
	"errors"
	"sync"
)

var ErrTooBig = errors.New("job needs more memory than the farm has")

// Budget shares the farm's GPU memory, in GB, between render jobs. A job
// takes the memory it needs before it starts and gives it back when it's
// done.
//
// Jobs are served in the order they ask. Without that, a big job waits for
// enough memory to come free at once, and while previews keep starting and
// finishing, it never does: each release frees a gigabyte or two, and the
// next small job takes it before the big one has enough. The big job is
// woken again and again, and starves.
type Budget struct {
	mu   sync.Mutex
	cond *sync.Cond
	size int // GB in all
	free int // GB not taken
	// Tickets: each Acquire takes the next one, and only the job holding
	// ticket serving may take memory.
	next, serving uint64
}

func NewBudget(size int) *Budget {
	b := &Budget{size: size, free: size}
	b.cond = sync.NewCond(&b.mu)
	return b
}

// Acquire waits until n GB (at least 1) are free and every job that asked
// before it has had its memory, then takes them. A job that needs more
// than the whole farm gets ErrTooBig.
func (b *Budget) Acquire(n int) error {
	if n > b.size {
		return ErrTooBig
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	// Don't make a job wait if the memory it needs is free right now.
	if b.free >= n {
		b.free -= n
		return nil
	}
	ticket := b.next
	b.next++
	for b.serving != ticket || b.free < n {
		b.cond.Wait()
	}
	b.free -= n
	b.serving++
	// The next job in line may fit in what's left.
	b.cond.Broadcast()
	return nil
}

// Release gives back n GB taken by Acquire.
func (b *Budget) Release(n int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.free += n
	b.cond.Broadcast()
}
