// Package queue is a blocking queue of bounded size.
package queue

// Queue is a first-in, first-out queue of ints holding at most a fixed
// number of items. It is safe for concurrent use.
type Queue struct {
}

// New returns an empty Queue that holds at most capacity items
// (capacity >= 1).
func New(capacity int) *Queue {
	return &Queue{}
}

// Put adds v at the back of the queue, first waiting while it is full.
func (q *Queue) Put(v int) {
}

// Get removes and returns the item at the front of the queue, first
// waiting while it is empty.
func (q *Queue) Get() int {
	return 0
}
