// Package lossy is a bounded queue that drops its oldest item when full.
package lossy

// Queue is a first-in, first-out queue of ints holding at most a fixed
// number of items. Put never blocks: when the queue is full, it drops the
// oldest item to make room. It is safe for concurrent use.
type Queue struct {
	items chan int
}

// New returns an empty Queue that holds at most capacity items
// (capacity >= 1).
func New(capacity int) *Queue {
	return &Queue{items: make(chan int, capacity)}
}

// Put adds v at the back of the queue without blocking. If the queue is
// full, it first drops the item at the front, and reports true.
func (q *Queue) Put(v int) (dropped bool) {
	for {
		select {
		case q.items <- v:
			return dropped
		default:
		}
		select {
		case <-q.items:
			dropped = true
		default:
		}
	}
}

// Get removes and returns the item at the front of the queue, first
// waiting while it is empty.
func (q *Queue) Get() int {
	return <-q.items
}
