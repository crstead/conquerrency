package stock

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type journal struct {
	mu      sync.Mutex
	entries []int
}

// write takes 10ms, like a write to disk.
func (j *journal) write(sku string, left int) {
	time.Sleep(10 * time.Millisecond)
	j.mu.Lock()
	j.entries = append(j.entries, left)
	j.mu.Unlock()
}

func TestNoUnitSoldTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := &journal{}
		s := New(map[string]int{"lamp": 50}, j.write)
		defer s.Close()
		var mu sync.Mutex
		ok, out := 0, 0
		var wg sync.WaitGroup
		for range 80 {
			wg.Go(func() {
				_, err := s.Reserve(context.Background(), "lamp", 1)
				mu.Lock()
				defer mu.Unlock()
				switch {
				case err == nil:
					ok++
				case errors.Is(err, ErrOutOfStock):
					out++
				default:
					t.Errorf("Reserve(lamp, 1) = %v, want nil or ErrOutOfStock", err)
				}
			})
		}
		wg.Wait()
		if ok != 50 || out != 30 {
			t.Errorf("%d reservations succeeded and %d were out of stock, want 50 and 30", ok, out)
		}
		if len(j.entries) != 50 {
			t.Errorf("%d journal entries, want 50", len(j.entries))
		}
		if left, err := s.Left(context.Background(), "lamp"); left != 0 || err != nil {
			t.Errorf("Left = %d, %v, want 0, nil", left, err)
		}
	})
}

func TestCallerThatGivesUpHoldsUpNoOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := &journal{}
		s := New(map[string]int{"sofa": 5}, j.write)
		defer s.Close()

		// A checkout page with a short deadline: the journal write takes
		// longer, so it gives up waiting.
		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
		defer cancel()
		if _, err := s.Reserve(ctx, "sofa", 2); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("impatient Reserve = %v, want DeadlineExceeded", err)
		}
		if took := time.Since(start); took != 5*time.Millisecond {
			t.Errorf("impatient Reserve returned after %v, want 5ms", took)
		}

		// The next customer must still be served.
		left, err := s.Reserve(context.Background(), "sofa", 1)
		if err != nil || left != 2 {
			t.Errorf("next Reserve = %d, %v, want 2, nil (the first reservation went through)", left, err)
		}
		if took := time.Since(start); took != 20*time.Millisecond {
			t.Errorf("next Reserve finished at %v, want 20ms (after both journal writes)", took)
		}
	})
}

func TestManyImpatientCallersThenClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := &journal{}
		s := New(map[string]int{"chair": 1000}, j.write)
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				ctx, cancel := context.WithTimeout(context.Background(), time.Duration(1+i%7)*time.Millisecond)
				defer cancel()
				s.Reserve(ctx, "chair", 1)
			})
		}
		wg.Wait()
		// Everyone has given up; the store must still answer and stop.
		if _, err := s.Left(context.Background(), "chair"); err != nil {
			t.Errorf("Left = %v, want nil", err)
		}
		s.Close()
	})
}

func TestClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New(map[string]int{"rug": 2}, (&journal{}).write)
		s.Close()
		if _, err := s.Reserve(context.Background(), "rug", 1); !errors.Is(err, ErrClosed) {
			t.Errorf("Reserve after Close = %v, want ErrClosed", err)
		}
	})
}
