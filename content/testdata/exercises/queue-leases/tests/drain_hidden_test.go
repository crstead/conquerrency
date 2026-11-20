package queue

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// leaseQueue hands out n messages and records how many are leased at once:
// received from the queue and not yet fully handled.
type leaseQueue struct {
	mu       sync.Mutex
	next, n  int
	leased   int
	most     int
	handling int
	mostRun  int
	handled  []int
}

func (q *leaseQueue) Receive() (Message, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.next == q.n {
		return Message{}, false
	}
	q.next++
	q.leased++
	q.most = max(q.most, q.leased)
	return Message{ID: q.next, Body: "order"}, true
}

// handle takes one second of fake time, then settles the message's lease.
func (q *leaseQueue) handle(m Message) {
	q.mu.Lock()
	q.handling++
	q.mostRun = max(q.mostRun, q.handling)
	q.mu.Unlock()

	time.Sleep(time.Second)

	q.mu.Lock()
	q.handling--
	q.leased--
	q.handled = append(q.handled, m.ID)
	q.mu.Unlock()
}

func drain(t *testing.T, n, workers int) (q *leaseQueue, elapsed time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		q = &leaseQueue{n: n}
		start := time.Now()
		Drain(q, workers, q.handle)
		elapsed = time.Since(start)
	})
	return q, elapsed
}

func TestDrainLeasesNoMoreThanItHandles(t *testing.T) {
	for _, workers := range []int{1, 2, 3, 8} {
		q, _ := drain(t, 20, workers)
		if q.most > workers {
			t.Errorf("workers %d: %d messages were leased at once, want at most %d", workers, q.most, workers)
		}
	}
}

func TestDrainKeepsEveryWorkerBusy(t *testing.T) {
	q, elapsed := drain(t, 10, 3)
	if q.mostRun != 3 {
		t.Errorf("workers 3: at most %d messages handled at once, want 3", q.mostRun)
	}
	// 10 one-second messages, 3 at a time, take 4 seconds.
	if elapsed != 4*time.Second {
		t.Errorf("workers 3: 10 one-second messages took %v, want 4s", elapsed)
	}
}

func TestDrainHandlesEachMessageOnce(t *testing.T) {
	q, _ := drain(t, 25, 4)
	slices.Sort(q.handled)
	var want []int
	for i := range 25 {
		want = append(want, i+1)
	}
	if !slices.Equal(q.handled, want) {
		t.Errorf("handled %v, want each of 1..25 once", q.handled)
	}
}

func TestDrainFewerMessagesThanWorkers(t *testing.T) {
	q, elapsed := drain(t, 2, 5)
	if len(q.handled) != 2 || elapsed != time.Second {
		t.Errorf("2 messages, 5 workers: handled %d in %v, want 2 in 1s", len(q.handled), elapsed)
	}
}

func TestDrainEmptyQueue(t *testing.T) {
	q, elapsed := drain(t, 0, 3)
	if len(q.handled) != 0 || elapsed != 0 {
		t.Errorf("empty queue: handled %d in %v, want none at once", len(q.handled), elapsed)
	}
}
