package queue

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
)

// sliceQueue hands out the messages of a slice, one at a time.
type sliceQueue struct {
	mu   sync.Mutex
	msgs []Message
}

func (q *sliceQueue) Receive() (Message, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.msgs) == 0 {
		return Message{}, false
	}
	m := q.msgs[0]
	q.msgs = q.msgs[1:]
	return m, true
}

func TestDrainHandlesEveryMessage(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		q := &sliceQueue{msgs: []Message{{1, "a"}, {2, "b"}, {3, "c"}, {4, "d"}, {5, "e"}}}
		var mu sync.Mutex
		var got []int
		Drain(q, 2, func(m Message) {
			mu.Lock()
			got = append(got, m.ID)
			mu.Unlock()
		})
		slices.Sort(got)
		if want := []int{1, 2, 3, 4, 5}; !slices.Equal(got, want) {
			t.Errorf("handled %v, want %v", got, want)
		}
	})
}
