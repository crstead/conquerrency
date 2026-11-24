package telemetry

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var errNoSignal = errors.New("network unreachable")

// office is a fake head office: uploads fail while the van has no signal,
// that is until upAt from start. It records when each upload was tried.
type office struct {
	start time.Time
	upAt  time.Duration
	delay time.Duration // how long each upload takes

	mu       sync.Mutex
	tries    map[int][]time.Duration // by batch Seq
	accepted []int
}

func newOffice(upAt time.Duration) *office {
	return &office{start: time.Now(), upAt: upAt, tries: map[int][]time.Duration{}}
}

// tooMany stops a van that retries without waiting, so the test can end.
const tooMany = 2000

func (o *office) send(ctx context.Context, b Batch) error {
	o.mu.Lock()
	o.tries[b.Seq] = append(o.tries[b.Seq], time.Since(o.start))
	n := len(o.tries[b.Seq])
	o.mu.Unlock()
	if o.delay > 0 {
		select {
		case <-time.After(o.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if time.Since(o.start) < o.upAt && n < tooMany {
		return errNoSignal
	}
	o.mu.Lock()
	o.accepted = append(o.accepted, b.Seq)
	o.mu.Unlock()
	return nil
}

func (o *office) of(seq int) []time.Duration {
	o.mu.Lock()
	defer o.mu.Unlock()
	return slices.Clone(o.tries[seq])
}

func feed(seqs ...int) <-chan Batch {
	ch := make(chan Batch, len(seqs))
	for _, s := range seqs {
		ch <- Batch{Van: "VN-0142", Seq: s}
	}
	close(ch)
	return ch
}

// checkWaits checks the waits between tries against the backoff schedule.
func checkWaits(t *testing.T, what string, tries []time.Duration) {
	t.Helper()
	d := base
	for i := 1; i < len(tries); i++ {
		if wait := tries[i] - tries[i-1]; wait < d/2 || wait > d {
			t.Errorf("%s: wait before retry %d was %v, want between %v and %v", what, i, wait, d/2, d)
			return
		}
		d = min(d*2, maxDelay)
	}
}

func TestOvernightWithoutSignal(t *testing.T) {
	// The van is parked overnight in an underground depot.
	synctest.Test(t, func(t *testing.T) {
		o := newOffice(10 * time.Hour)
		if err := Run(context.Background(), feed(1), o.send); err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}
		tries := o.of(1)
		if len(tries) >= tooMany {
			t.Fatalf("10 hours without signal: %d uploads tried, want at most about 250", len(tries))
		}
		checkWaits(t, "10 hours without signal", tries)
		if last := tries[len(tries)-1]; last > 10*time.Hour+5*time.Minute {
			t.Errorf("signal back at 10h, batch accepted at %v, want by 10h5m", last)
		}
	})
}

func TestEarlyWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		o := newOffice(40 * time.Minute)
		o.delay = 200 * time.Millisecond
		if err := Run(context.Background(), feed(1), o.send); err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}
		tries := o.of(1)
		// Each wait is counted from the end of the failed upload.
		for i := range tries[1:] {
			tries[i+1] -= time.Duration(i+1) * o.delay
		}
		checkWaits(t, "40 minutes without signal", tries)
	})
}

func TestWaitsAreRandom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := newOffice(time.Hour), newOffice(time.Hour)
		var wg sync.WaitGroup
		wg.Go(func() { Run(context.Background(), feed(1), a.send) })
		wg.Go(func() { Run(context.Background(), feed(1), b.send) })
		wg.Wait()
		if slices.Equal(a.of(1)[:6], b.of(1)[:6]) {
			t.Errorf("two vans out of signal together retried at the same moments: %v", a.of(1)[:6])
		}
	})
}

func TestEachBatchStartsFromBase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		o := newOffice(0)
		start := time.Now()
		fails := map[int]int{1: 12, 2: 3}
		send := func(ctx context.Context, b Batch) error {
			if fails[b.Seq] > 0 {
				fails[b.Seq]--
				o.mu.Lock()
				o.tries[b.Seq] = append(o.tries[b.Seq], time.Since(start))
				o.mu.Unlock()
				return errNoSignal
			}
			return o.send(ctx, b)
		}
		if err := Run(context.Background(), feed(1, 2, 3), send); err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}
		if !slices.Equal(o.accepted, []int{1, 2, 3}) {
			t.Errorf("batches accepted in order %v, want [1 2 3], each once", o.accepted)
		}
		checkWaits(t, "batch 2, after batch 1 had 12 failures", o.of(2))
	})
}

func TestCancelWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		o := newOffice(10 * time.Hour)
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(3*time.Hour, cancel)
		start := time.Now()
		err := Run(ctx, feed(1, 2), o.send)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Run = %v, want context.Canceled", err)
		}
		if d := time.Since(start); d != 3*time.Hour {
			t.Errorf("cancelled at 3h, Run returned at %v", d)
		}
		n := len(o.of(1)) + len(o.of(2))
		time.Sleep(time.Hour)
		if m := len(o.of(1)) + len(o.of(2)); m != n {
			t.Errorf("%d more uploads after Run returned, want none", m-n)
		}
	})
}

func TestCancelWhileIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		o := newOffice(0)
		ctx, cancel := context.WithCancel(context.Background())
		batches := make(chan Batch)
		time.AfterFunc(time.Minute, cancel)
		err := Run(ctx, batches, o.send)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Run = %v, want context.Canceled", err)
		}
	})
}
