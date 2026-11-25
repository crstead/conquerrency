package render

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// farm wraps a Budget and records the most memory ever held at once.
type farm struct {
	b         *Budget
	used, max atomic.Int64
}

func (f *farm) take(n int) {
	if err := f.b.Acquire(n); err != nil {
		panic(err)
	}
	u := f.used.Add(int64(n))
	for m := f.max.Load(); u > m && !f.max.CompareAndSwap(m, u); m = f.max.Load() {
	}
}

func (f *farm) give(n int) {
	f.used.Add(-int64(n))
	f.b.Release(n)
}

// Four previews of 1 GB each keep a 4 GB farm busy, starting a quarter of
// a millisecond apart and each taking 1ms. A final frame that needs all
// 4 GB asks at 0.6ms, when three previews are running: it must get the
// memory once those three are done, at 1.5ms.
func TestFinalFrameDuringPreviews(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &farm{b: NewBudget(4)}
		start := time.Now()
		var wg sync.WaitGroup
		for i := range 4 {
			wg.Go(func() {
				time.Sleep(time.Duration(i) * 250 * time.Microsecond)
				for time.Since(start) < 50*time.Millisecond {
					f.take(1)
					time.Sleep(time.Millisecond)
					f.give(1)
				}
			})
		}
		time.Sleep(600 * time.Microsecond)
		asked := time.Since(start)
		f.take(4)
		got := time.Since(start)
		time.Sleep(time.Millisecond)
		f.give(4)
		wg.Wait()
		if m := f.max.Load(); m > 4 {
			t.Errorf("jobs held %d GB at once on a 4 GB farm", m)
		}
		if got > asked+time.Millisecond {
			t.Errorf("the final frame asked for 4 GB at %v, while three 1ms previews were running, and got it at %v; want it by %v",
				asked, got, asked+time.Millisecond)
		}
	})
}

// A preview that asks after the final frame doesn't get memory ahead of
// it, even when there's enough free for the preview.
func TestLaterJobWaitsItsTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBudget(4)
		if err := b.Acquire(3); err != nil {
			t.Fatal(err)
		}
		var big, small atomic.Bool
		var wg sync.WaitGroup
		wg.Go(func() { b.Acquire(4); big.Store(true) })
		synctest.Wait()
		wg.Go(func() { b.Acquire(1); small.Store(true) })
		synctest.Wait()
		if big.Load() || small.Load() {
			t.Fatalf("with 3 of 4 GB taken: got the 4 GB job %v, the 1 GB job that asked after it %v; want neither yet", big.Load(), small.Load())
		}
		b.Release(3)
		synctest.Wait()
		if !big.Load() || small.Load() {
			t.Fatalf("after the 3 GB were released: got the 4 GB job %v, the 1 GB job %v; want only the 4 GB job", big.Load(), small.Load())
		}
		b.Release(4)
		wg.Wait()
	})
}

// One release can let several waiting jobs go ahead together.
func TestReleaseWakesAllThatFit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBudget(4)
		if err := b.Acquire(4); err != nil {
			t.Fatal(err)
		}
		var got atomic.Int32
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() { b.Acquire(2); got.Add(1) })
			synctest.Wait()
		}
		b.Release(4)
		synctest.Wait()
		if n := got.Load(); n != 2 {
			t.Fatalf("releasing 4 GB with two 2 GB jobs waiting let %d of them go ahead, want 2", n)
		}
		wg.Wait()
		b.Release(2)
		b.Release(2)
		if err := b.Acquire(4); err != nil {
			t.Fatal(err)
		}
	})
}

func TestTooBigAndFree(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBudget(4)
		if err := b.Acquire(5); !errors.Is(err, ErrTooBig) {
			t.Fatalf("Acquire(5) on a 4 GB farm: got %v, want ErrTooBig", err)
		}
		for _, n := range []int{1, 2, 1} {
			if err := b.Acquire(n); err != nil {
				t.Fatalf("Acquire(%d): %v", n, err)
			}
		}
		if err := b.Acquire(5); !errors.Is(err, ErrTooBig) {
			t.Fatalf("Acquire(5) on a full 4 GB farm: got %v, want ErrTooBig at once", err)
		}
		b.Release(4)
		if err := b.Acquire(4); err != nil {
			t.Fatal(err)
		}
	})
}

// Many jobs of mixed sizes on real goroutines: never more than the farm's
// memory at once, and every job finishes.
func TestBusyFarm(t *testing.T) {
	f := &farm{b: NewBudget(6)}
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 300 {
				n := 1 + (g+i)%4
				f.take(n)
				f.give(n)
			}
		})
	}
	wg.Wait()
	if m := f.max.Load(); m > 6 {
		t.Errorf("jobs held %d GB at once on a 6 GB farm", m)
	}
	if u := f.used.Load(); u != 0 {
		t.Errorf("%d GB still held after every job finished", u)
	}
}
