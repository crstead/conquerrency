package export

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// cursor hands out tickets 1..n (or endlessly if n is 0), each read taking
// the given fake time, and counts the reads.
type cursor struct {
	mu    sync.Mutex
	n     int
	delay time.Duration
	read  int
}

func (c *cursor) next() (Ticket, bool) {
	time.Sleep(c.delay)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n > 0 && c.read == c.n {
		return Ticket{}, false
	}
	c.read++
	return Ticket{c.read, fmt.Sprintf("ticket %d from bob@example.com", c.read)}, true
}

// redactor redacts email addresses, taking the given fake time, and records
// how many redactions ran at once.
type redactor struct {
	mu       sync.Mutex
	delay    time.Duration
	inFlight int
	most     int
}

func (r *redactor) redact(t Ticket) Ticket {
	r.mu.Lock()
	r.inFlight++
	r.most = max(r.most, r.inFlight)
	r.mu.Unlock()

	time.Sleep(r.delay)

	r.mu.Lock()
	r.inFlight--
	r.mu.Unlock()
	t.Body = strings.ReplaceAll(t.Body, "bob@example.com", "[email]")
	return t
}

// settle lets everything the test started finish; synctest then fails if
// anything is still blocked.
func settle() {
	time.Sleep(time.Hour)
	synctest.Wait()
}

func TestRedactAllWithAFixedPool(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &cursor{n: 12}
		r := &redactor{delay: time.Second}
		start := time.Now()
		var got []int
		for tk := range Redact(context.Background(), c.next, 3, r.redact) {
			if strings.Contains(tk.Body, "@") {
				t.Errorf("ticket %d not redacted: %q", tk.ID, tk.Body)
			}
			got = append(got, tk.ID)
		}
		slices.Sort(got)
		var want []int
		for i := range 12 {
			want = append(want, i+1)
		}
		if !slices.Equal(got, want) {
			t.Errorf("got tickets %v, want %v", got, want)
		}
		if r.most != 3 {
			t.Errorf("at most %d redactions ran at once, want exactly 3", r.most)
		}
		// 12 one-second redactions, 3 at a time.
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("channel closed after %v, want 4s (right after the last ticket)", d)
		}
		settle()
	})
}

// The cursor is slow and redacting is quick, so the workers are idle,
// waiting for tickets, when the export is cancelled.
func TestRedactCancelWhileWorkersIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &cursor{delay: time.Second} // endless
		r := &redactor{}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		start := time.Now()
		n := 0
		var cancelledAt time.Duration
		for range Redact(ctx, c.next, 3, r.redact) {
			n++
			if n == 2 {
				cancel()
				cancelledAt = time.Since(start)
			}
		}
		// A read in progress when ctx is done may still finish (taking up
		// to a second), but nothing more.
		if d := time.Since(start); n < 2 || d > cancelledAt+time.Second {
			t.Errorf("cancelled after %v: channel closed after %v with %d tickets, want closed by %v",
				cancelledAt, d, n, cancelledAt+time.Second)
		}
		settle()
	})
}

// The caller cancels and stops receiving altogether, while the workers have
// redacted tickets to send.
func TestRedactCancelAndStopReceiving(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &cursor{n: 50}
		r := &redactor{delay: time.Second}
		ctx, cancel := context.WithCancel(context.Background())
		ch := Redact(ctx, c.next, 4, r.redact)
		if _, ok := <-ch; !ok {
			t.Fatal("channel closed before the first ticket")
		}
		cancel()
		settle()
	})
}

func TestRedactAlreadyCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &cursor{n: 5}
		r := &redactor{}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		start := time.Now()
		for range Redact(ctx, c.next, 2, r.redact) {
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("with ctx already done, the channel closed after %v, want at once", d)
		}
		settle()
	})
}

func TestRedactNoTickets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		empty := func() (Ticket, bool) { return Ticket{}, false }
		r := &redactor{}
		if tk, ok := <-Redact(context.Background(), empty, 3, r.redact); ok {
			t.Fatalf("received %v with no tickets; the channel should be closed", tk)
		}
		settle()
	})
}
