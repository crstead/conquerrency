package shipping

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

var standard = Quote{Cents: 495, Days: 2}

// carrier answers after took, unless its ctx is done first. It counts its
// calls and records how each one ended.
type carrier struct {
	took  time.Duration
	err   error // returned instead of a quote, if set
	calls atomic.Int32

	mu    sync.Mutex
	ended []error // ctx.Err() as each call returned
}

func (c *carrier) call(ctx context.Context, cart string) (Quote, error) {
	c.calls.Add(1)
	defer func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.ended = append(c.ended, ctx.Err())
	}()
	select {
	case <-time.After(c.took):
		if c.err != nil {
			return Quote{}, c.err
		}
		return standard, nil
	case <-ctx.Done():
		return Quote{}, ctx.Err()
	}
}

func (c *carrier) cutShort() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, err := range c.ended {
		if err != nil {
			return true
		}
	}
	return false
}

type result struct {
	q   Quote
	err error
	at  time.Duration
}

// quote calls Quote in a goroutine and returns a channel for its result.
func quote(q *Quoter, ctx context.Context, cart string) <-chan result {
	start := time.Now()
	ch := make(chan result, 1)
	go func() {
		got, err := q.Quote(ctx, cart)
		ch <- result{got, err, time.Since(start)}
	}()
	return ch
}

// The tab that started the carrier call is closed at 1s; the other tab
// still gets the quote.
func TestStarterLeavingDoesntCancelTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &carrier{took: 2 * time.Second}
		q := NewQuoter(c.call)
		ctx, closeTab := context.WithCancel(context.Background())
		first := quote(q, ctx, "cart-31")
		synctest.Wait() // the first tab's quote has started the carrier call
		second := quote(q, context.Background(), "cart-31")
		time.Sleep(time.Second)
		closeTab()

		if r := <-first; !errors.Is(r.err, context.Canceled) || r.at != time.Second {
			t.Errorf("the tab closed at 1s: Quote = %v, %v at %v; want context.Canceled at 1s", r.q, r.err, r.at)
		}
		if r := <-second; r.q != standard || r.err != nil || r.at != 2*time.Second {
			t.Errorf("the other tab, sharing the call: Quote = %v, %v at %v; want %v, nil at 2s", r.q, r.err, r.at, standard)
		}
		synctest.Wait()
		if n := c.calls.Load(); n != 1 {
			t.Errorf("two tabs called the carrier %d times, want once", n)
		}
		if c.cutShort() {
			t.Error("the carrier call was cancelled when one tab was closed, want it to run to the end")
		}
	})
}

// A tab that joined a call in flight is closed at 1s: it gets
// context.Canceled at once, and the tab that started the call still gets
// the quote.
func TestJoinerCanLeave(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &carrier{took: 2 * time.Second}
		q := NewQuoter(c.call)
		first := quote(q, context.Background(), "cart-31")
		synctest.Wait()
		ctx, closeTab := context.WithCancel(context.Background())
		second := quote(q, ctx, "cart-31")
		time.Sleep(time.Second)
		closeTab()

		if r := <-second; !errors.Is(r.err, context.Canceled) || r.at != time.Second {
			t.Errorf("a tab that joined the call, closed at 1s: Quote = %v, %v at %v; want context.Canceled at 1s", r.q, r.err, r.at)
		}
		if r := <-first; r.q != standard || r.err != nil || r.at != 2*time.Second {
			t.Errorf("the tab that started the call: Quote = %v, %v at %v; want %v, nil at 2s", r.q, r.err, r.at, standard)
		}
		synctest.Wait()
		if c.cutShort() {
			t.Error("the carrier call was cancelled when one tab was closed, want it to run to the end")
		}
	})
}

// Every tab leaves; the carrier call still finishes, and a later quote
// makes a new one.
func TestEveryoneLeaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &carrier{took: 2 * time.Second}
		q := NewQuoter(c.call)
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		var rs []<-chan result
		for range 3 {
			rs = append(rs, quote(q, ctx, "cart-7"))
		}
		for i, ch := range rs {
			if r := <-ch; !errors.Is(r.err, context.DeadlineExceeded) || r.at != 500*time.Millisecond {
				t.Errorf("caller %d with a 500ms deadline: Quote = %v, %v at %v; want context.DeadlineExceeded at 500ms", i+1, r.q, r.err, r.at)
			}
		}
		time.Sleep(5 * time.Second)
		if c.cutShort() {
			t.Error("the carrier call was cancelled when its callers left, want it to run to the end")
		}
		if r := <-quote(q, context.Background(), "cart-7"); r.q != standard || r.err != nil || c.calls.Load() != 2 {
			t.Errorf("a quote after the first call finished: Quote = %v, %v with %d carrier calls; want %v, nil from a second call", r.q, r.err, c.calls.Load(), standard)
		}
	})
}

// A carrier that never answers: the call ends at carrierTimeout, and the
// callers still waiting get its error.
func TestCarrierTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &carrier{took: time.Hour}
		q := NewQuoter(c.call)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		patient := quote(q, context.Background(), "cart-9")
		synctest.Wait()
		hurried := quote(q, ctx, "cart-9")
		if r := <-hurried; !errors.Is(r.err, context.DeadlineExceeded) || r.at != 3*time.Second {
			t.Errorf("a caller with a 3s deadline: Quote = %v, %v at %v; want context.DeadlineExceeded at 3s", r.q, r.err, r.at)
		}
		if r := <-patient; !errors.Is(r.err, context.DeadlineExceeded) || r.at != carrierTimeout {
			t.Errorf("a caller with no deadline, carrier never answers: Quote = %v, %v at %v; want the call's context.DeadlineExceeded at %v", r.q, r.err, r.at, carrierTimeout)
		}
	})
}

func TestTheErrorIsShared(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errNoService := errors.New("carrier: no service to this postcode")
		c := &carrier{took: time.Second, err: errNoService}
		q := NewQuoter(c.call)
		var rs []<-chan result
		for range 4 {
			rs = append(rs, quote(q, context.Background(), "cart-12"))
		}
		for i, ch := range rs {
			if r := <-ch; !errors.Is(r.err, errNoService) || r.at != time.Second {
				t.Errorf("caller %d of 4: Quote = %v, %v at %v; want %v at 1s", i+1, r.q, r.err, r.at, errNoService)
			}
		}
		if n := c.calls.Load(); n != 1 {
			t.Errorf("4 concurrent quotes called the carrier %d times, want once", n)
		}
		<-quote(q, context.Background(), "cart-12")
		if n := c.calls.Load(); n != 2 {
			t.Errorf("a quote after the failed call called the carrier %d times in all, want 2 (a fresh call)", n)
		}
	})
}

func TestCartsDontWaitForEachOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &carrier{took: 2 * time.Second}
		q := NewQuoter(c.call)
		carts := []string{"cart-1", "cart-2", "cart-3"}
		var rs []<-chan result
		for _, cart := range carts {
			rs = append(rs, quote(q, context.Background(), cart))
		}
		for i, ch := range rs {
			if r := <-ch; r.q != standard || r.err != nil || r.at != 2*time.Second {
				t.Errorf("Quote(%q) = %v, %v at %v; want %v, nil at 2s", carts[i], r.q, r.err, r.at, standard)
			}
		}
		if n := c.calls.Load(); n != 3 {
			t.Errorf("3 carts called the carrier %d times, want 3", n)
		}
	})
}
