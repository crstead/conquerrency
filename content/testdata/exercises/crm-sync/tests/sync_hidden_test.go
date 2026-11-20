package crm

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var errRejected = errors.New("crm: 503 service unavailable")

// crm is a fake CRM. Each push takes delay (or blocks until its context is
// done if delay is 0); the first failFirst pushes of each contact fail.
type crm struct {
	delay     time.Duration
	failFirst int

	mu      sync.Mutex
	pushes  map[int]int     // pushes per contact
	started []time.Time     // when each push started
	limits  []time.Duration // the deadline each push was given, from its start
	inside  int             // pushes in progress
}

func (c *crm) push(ctx context.Context, ct Contact) error {
	c.mu.Lock()
	if c.pushes == nil {
		c.pushes = map[int]int{}
	}
	c.pushes[ct.ID]++
	n := c.pushes[ct.ID]
	c.started = append(c.started, time.Now())
	if dl, ok := ctx.Deadline(); ok {
		c.limits = append(c.limits, time.Until(dl))
	} else {
		c.limits = append(c.limits, -1)
	}
	c.mu.Unlock()

	var after <-chan time.Time
	if c.delay > 0 {
		after = time.After(c.delay)
	}
	select {
	case <-after:
	case <-ctx.Done():
		return ctx.Err()
	}
	if n <= c.failFirst {
		return errRejected
	}
	return nil
}

func contacts(ids ...int) []Contact {
	var page []Contact
	for _, id := range ids {
		page = append(page, Contact{ID: id})
	}
	return page
}

func TestSyncAllPushesEveryContactOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &crm{delay: time.Second}
		start := time.Now()
		if err := SyncAll(context.Background(), [][]Contact{contacts(1, 2, 3), contacts(4, 5)}, c.push); err != nil {
			t.Fatalf("SyncAll = %v, want nil", err)
		}
		for id := 1; id <= 5; id++ {
			if c.pushes[id] != 1 {
				t.Errorf("contact %d pushed %d times, want 1", id, c.pushes[id])
			}
		}
		if elapsed := time.Since(start); elapsed != 2*time.Second {
			t.Errorf("SyncAll took %v, want 2s (each page's pushes at the same time)", elapsed)
		}
		for _, l := range c.limits {
			if l != pushTimeout {
				t.Errorf("a push was given %v, want %v", l, pushTimeout)
			}
		}
	})
}

func TestSyncAllRetriesAfterBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &crm{delay: time.Second, failFirst: 2}
		start := time.Now()
		if err := SyncAll(context.Background(), [][]Contact{contacts(7)}, c.push); err != nil {
			t.Fatalf("SyncAll = %v, want nil after the third push succeeds", err)
		}
		if c.pushes[7] != 3 {
			t.Errorf("contact 7 pushed %d times, want 3", c.pushes[7])
		}
		if elapsed := time.Since(start); elapsed != 5*time.Second {
			t.Errorf("SyncAll took %v, want 5s (three 1s pushes, two 1s backoffs)", elapsed)
		}
	})
}

func TestSyncAllGivesUpAfterThreeTries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &crm{delay: time.Second, failFirst: 10}
		err := SyncAll(context.Background(), [][]Contact{contacts(1, 2)}, c.push)
		if !errors.Is(err, errRejected) {
			t.Fatalf("SyncAll = %v, want it to wrap the push error", err)
		}
		if c.pushes[1] != 3 || c.pushes[2] != 3 {
			t.Errorf("pushes = %v, want 3 per contact", c.pushes)
		}
	})
}

func TestEachPushStillTimesOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &crm{} // every push hangs until its context is done
		start := time.Now()
		err := SyncAll(context.Background(), [][]Contact{contacts(1)}, c.push)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("SyncAll = %v, want the pushes to time out", err)
		}
		if c.pushes[1] != 3 {
			t.Errorf("contact 1 pushed %d times, want 3", c.pushes[1])
		}
		if want := 3*pushTimeout + 2*backoff; time.Since(start) != want {
			t.Errorf("SyncAll took %v, want %v", time.Since(start), want)
		}
	})
}

func TestCancelDuringPush(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &crm{delay: 3 * time.Second}
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(time.Second, cancel)
		start := time.Now()
		err := SyncAll(ctx, [][]Contact{contacts(1, 2), contacts(3), contacts(4)}, c.push)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("SyncAll = %v, want context.Canceled", err)
		}
		if elapsed := time.Since(start); elapsed != time.Second {
			t.Errorf("SyncAll returned after %v, want 1s", elapsed)
		}
		if len(c.started) != 2 {
			t.Errorf("%d pushes started, want 2 (none after the cancel)", len(c.started))
		}
	})
}

func TestCancelDuringBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &crm{delay: time.Second, failFirst: 10}
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(1500*time.Millisecond, cancel) // half-way through the first backoff
		start := time.Now()
		err := SyncAll(ctx, [][]Contact{contacts(1, 2, 3)}, c.push)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("SyncAll = %v, want context.Canceled", err)
		}
		if elapsed := time.Since(start); elapsed != 1500*time.Millisecond {
			t.Errorf("SyncAll returned after %v, want 1.5s", elapsed)
		}
		if len(c.started) != 3 {
			t.Errorf("%d pushes started, want 3 (no retries after the cancel)", len(c.started))
		}
	})
}

func TestDeadlineReachesEveryPush(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &crm{delay: 4 * time.Second}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		start := time.Now()
		err := SyncAll(ctx, [][]Contact{contacts(1, 2), contacts(3)}, c.push)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("SyncAll = %v, want context.DeadlineExceeded", err)
		}
		if elapsed := time.Since(start); elapsed != 2*time.Second {
			t.Errorf("SyncAll returned after %v, want 2s", elapsed)
		}
		for _, l := range c.limits {
			if l != 2*time.Second {
				t.Errorf("a push was given %v, want the caller's 2s deadline", l)
			}
		}
	})
}
