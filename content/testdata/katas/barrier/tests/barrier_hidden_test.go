package barrier

import (
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitHoldsUntilAllArrive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 3
		b := New(n)
		var returned atomic.Int32
		var wg sync.WaitGroup
		for range n - 1 {
			wg.Go(func() {
				b.Wait()
				returned.Add(1)
			})
		}
		synctest.Wait()
		if r := returned.Load(); r != 0 {
			t.Fatalf("with New(%d), %d of the first %d callers returned from Wait before the last one arrived", n, r, n-1)
		}
		wg.Go(func() {
			b.Wait()
			returned.Add(1)
		})
		synctest.Wait()
		if r := returned.Load(); r != n {
			t.Fatalf("with New(%d), only %d of %d callers returned from Wait once all had arrived", n, r, n)
		}
		wg.Wait()
	})
}

func TestBarrierOfOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(1)
		var returned atomic.Int32
		go func() {
			for range 3 {
				b.Wait()
				returned.Add(1)
			}
		}()
		synctest.Wait()
		if r := returned.Load(); r != 3 {
			t.Fatalf("with New(1), Wait should return at once every time, but only %d of 3 calls returned", r)
		}
	})
}

func TestBarrierIsReusable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n, rounds = 4, 50
		b := New(n)
		var arrived [rounds]atomic.Int32
		var finished atomic.Int32
		var reported atomic.Bool
		for range n {
			go func() {
				for r := range rounds {
					arrived[r].Add(1)
					b.Wait()
					if a := arrived[r].Load(); a != n && !reported.Swap(true) {
						t.Errorf("round %d: Wait returned when only %d of %d goroutines had arrived", r, a, n)
					}
				}
				finished.Add(1)
			}()
		}
		synctest.Wait()
		if f := finished.Load(); f != n {
			t.Fatalf("%d goroutines using the barrier for %d rounds: %d got stuck in Wait for good. "+
				"A goroutine released from one round can call Wait for the next before the others wake up: waiters must check whether their own round is over, not the count",
				n, rounds, n-f)
		}
	})
}

func TestReleasedWhenTheLastArrives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n, rounds = 3, 5
		b := New(n)
		start := time.Now()
		var wg sync.WaitGroup
		for i := range n {
			wg.Go(func() {
				for r := range rounds {
					time.Sleep(time.Duration(i+1) * time.Second)
					b.Wait()
					// Each round lasts as long as the slowest goroutine, n seconds.
					if got, want := time.Since(start), time.Duration((r+1)*n)*time.Second; got != want {
						t.Errorf("goroutine %d (arriving %ds into each round) left round %d at %v, want %v: everyone leaves when the last arrives", i, i+1, r, got, want)
					}
				}
			})
		}
		wg.Wait()
	})
}
