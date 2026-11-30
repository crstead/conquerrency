package stock

import (
	"context"
	"errors"
	"math/rand/v2"
	"runtime"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type result struct {
	err error
	at  time.Time
}

// order starts a Reserve and returns a channel that gets its result.
func order(ctx context.Context, s *Stock, sku string, n int) <-chan result {
	ch := make(chan result, 1)
	go func() {
		err := s.Reserve(ctx, sku, n)
		ch <- result{err, time.Now()}
	}()
	return ch
}

func pending(ch <-chan result) bool {
	select {
	case <-ch:
		return false
	default:
		return true
	}
}

// A backordered line whose deadline passes with no delivery: Reserve gives
// up at the deadline. (An order left waiting for ever, with nothing that
// could wake it, shows up as a deadlock of the test bubble.)
func TestDeadlinePasses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(map[string]int{"CRATE-60": 2})
		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		r := <-order(ctx, s, "CRATE-60", 5)
		if !errors.Is(r.err, context.DeadlineExceeded) {
			t.Errorf("Reserve = %v, want context.DeadlineExceeded", r.err)
		}
		if took := r.at.Sub(start); took != 30*time.Second {
			t.Errorf("Reserve returned after %v, want at the 30s deadline", took)
		}
		if n := s.Available("CRATE-60"); n != 2 {
			t.Errorf("Available = %d after the order gave up, want 2", n)
		}
	})
}

// Three orders wait for the same product; the customer who ordered last
// cancels. That order returns at once, and the other two keep waiting
// until a delivery covers them.
func TestCancelOneOfThree(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(map[string]int{"CRATE-60": 0})
		bg := context.Background()
		first := order(bg, s, "CRATE-60", 4)
		time.Sleep(time.Second)
		second := order(bg, s, "CRATE-60", 4)
		time.Sleep(time.Second)
		ctx, cancel := context.WithCancel(bg)
		third := order(ctx, s, "CRATE-60", 4)
		time.Sleep(5 * time.Second)

		cancelled := time.Now()
		cancel()
		r := <-third
		if !errors.Is(r.err, context.Canceled) {
			t.Errorf("cancelled order: Reserve = %v, want context.Canceled", r.err)
		}
		if took := r.at.Sub(cancelled); took != 0 {
			t.Errorf("cancelled order returned %v after the cancellation, want at once", took)
		}
		synctest.Wait()
		if !pending(first) || !pending(second) {
			t.Fatal("an order returned with no stock to reserve")
		}
		s.Receive("CRATE-60", 8)
		if r1, r2 := <-first, <-second; r1.err != nil || r2.err != nil {
			t.Errorf("after the delivery the waiting orders returned %v and %v, want nil", r1.err, r2.err)
		}
		if n := s.Available("CRATE-60"); n != 0 {
			t.Errorf("Available = %d, want 0", n)
		}
	})
}

// A cancelled order reserves nothing, though deliveries came while it
// waited.
func TestCancelledOrderTakesNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(map[string]int{"LID-60": 1})
		ctx, cancel := context.WithCancel(context.Background())
		ch := order(ctx, s, "LID-60", 5)
		time.Sleep(5 * time.Second)
		s.Receive("LID-60", 2)
		time.Sleep(5 * time.Second)
		cancel()
		if r := <-ch; !errors.Is(r.err, context.Canceled) {
			t.Errorf("Reserve = %v, want context.Canceled", r.err)
		}
		s.Receive("LID-60", 2)
		if n := s.Available("LID-60"); n != 5 {
			t.Errorf("Available = %d, want 5", n)
		}
	})
}

// One delivery covers every waiting order it can, and orders for other
// products or bigger amounts keep waiting.
func TestDeliveryServesEveryOrderItCan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(map[string]int{"CRATE-60": 0, "LID-60": 0})
		bg := context.Background()
		crates := order(bg, s, "CRATE-60", 5)
		small := order(bg, s, "LID-60", 2)
		medium := order(bg, s, "LID-60", 3)
		big := order(bg, s, "LID-60", 10)
		time.Sleep(5 * time.Second)

		delivered := time.Now()
		s.Receive("LID-60", 5)
		for _, ch := range []<-chan result{small, medium} {
			r := <-ch
			if r.err != nil || r.at != delivered {
				t.Errorf("order for lids returned %v, %v after the delivery; want nil, at once", r.err, r.at.Sub(delivered))
			}
		}
		synctest.Wait()
		if !pending(crates) || !pending(big) {
			t.Fatal("an order returned that the delivery couldn't cover")
		}
		time.Sleep(5 * time.Second)
		s.Receive("CRATE-60", 5)
		if r := <-crates; r.err != nil {
			t.Errorf("order for crates = %v, want nil", r.err)
		}
		s.Receive("LID-60", 10)
		if r := <-big; r.err != nil {
			t.Errorf("big order for lids = %v, want nil", r.err)
		}
	})
}

// Deliveries trickle in; the order goes through with the one that makes
// enough, at once.
func TestPartialDeliveries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(map[string]int{"PAL-EUR-1200": 0})
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		ch := order(ctx, s, "PAL-EUR-1200", 10)
		start := time.Now()
		for _, at := range []time.Duration{1234567 * time.Microsecond, 9*time.Second + 7*time.Millisecond, 26*time.Second + 3*time.Millisecond} {
			time.Sleep(start.Add(at).Sub(time.Now()))
			s.Receive("PAL-EUR-1200", 4)
		}
		r := <-ch
		if r.err != nil {
			t.Fatalf("Reserve = %v, want nil", r.err)
		}
		if took := r.at.Sub(start); took != 26*time.Second+3*time.Millisecond {
			t.Errorf("Reserve returned after %v, want with the third delivery at 26.003s", took)
		}
		if n := s.Available("PAL-EUR-1200"); n != 2 {
			t.Errorf("Available = %d, want 2", n)
		}
	})
}

func TestUnknownSKU(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(map[string]int{"CRATE-60": 0})
		if r := <-order(context.Background(), s, "CRATE-80", 1); !errors.Is(r.err, ErrUnknownSKU) {
			t.Errorf("Reserve of an unknown SKU = %v, want ErrUnknownSKU", r.err)
		}
	})
}

// A batch job reserves 200 backordered lines under one context that
// outlives them all: once they're done, nothing Reserve started is still
// running.
func TestNothingOutlivesReserve(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		s := New(map[string]int{"CRATE-60": 0})
		before := runtime.NumGoroutine()
		for range 200 {
			ch := order(ctx, s, "CRATE-60", 1)
			synctest.Wait()
			s.Receive("CRATE-60", 1)
			if r := <-ch; r.err != nil {
				t.Fatalf("Reserve = %v, want nil", r.err)
			}
		}
		synctest.Wait()
		if extra := runtime.NumGoroutine() - before; extra > 5 {
			t.Errorf("%d goroutines still running after 200 Reserve calls returned, want none", extra)
		}
	})
}

// A busy warehouse on real goroutines: orders, cancellations and
// deliveries at once. No unit is created or lost, and stock never goes
// below zero.
func TestBusyWarehouse(t *testing.T) {
	s := New(map[string]int{"A": 20, "B": 20})
	var mu sync.Mutex
	reserved := map[string]int{}
	var wg sync.WaitGroup
	for g := range 16 {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(uint64(g), 1))
			for range 100 {
				sku := []string{"A", "B"}[r.IntN(2)]
				n := 1 + r.IntN(5)
				ctx, cancel := context.WithTimeout(context.Background(), time.Duration(r.IntN(200))*time.Microsecond)
				if s.Reserve(ctx, sku, n) == nil {
					mu.Lock()
					reserved[sku] += n
					mu.Unlock()
				}
				cancel()
			}
		})
	}
	for range 300 {
		s.Receive("A", 2)
		s.Receive("B", 2)
		if s.Available("A") < 0 || s.Available("B") < 0 {
			t.Fatal("stock went below zero")
		}
	}
	wg.Wait()
	for _, sku := range []string{"A", "B"} {
		if got := reserved[sku] + s.Available(sku); got != 620 {
			t.Errorf("%s: %d reserved + %d available = %d, want the 620 received", sku, reserved[sku], s.Available(sku), got)
		}
	}
}
