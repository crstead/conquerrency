package bookings

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errDeclined = errors.New("card declined")

// payments records who was charged. Cards of customers whose name starts
// with "declined" are declined.
type payments struct {
	mu      sync.Mutex
	charged map[string]bool
	started chan struct{} // gets a value when the first charge starts
	release chan struct{} // charges wait until it's closed
	once    sync.Once
}

func newPayments() *payments {
	return &payments{charged: map[string]bool{}, started: make(chan struct{}), release: make(chan struct{})}
}

func (p *payments) charge(customer string) error {
	p.once.Do(func() { close(p.started) })
	<-p.release
	if strings.HasPrefix(customer, "declined") {
		return errDeclined
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.charged[customer] = true
	return nil
}

// rush has n customers book at once, holds the first charge until the
// others have arrived, and returns who got a place.
func rush(t *testing.T, c *Class, p *payments, names []string) map[string]bool {
	t.Helper()
	var mu sync.Mutex
	got := map[string]bool{}
	var wg sync.WaitGroup
	for _, name := range names {
		wg.Go(func() {
			err := c.Book(name)
			switch {
			case err == nil:
				mu.Lock()
				got[name] = true
				mu.Unlock()
			case errors.Is(err, ErrFull), errors.Is(err, errDeclined):
			default:
				t.Errorf("Book(%s) = %v, want nil, ErrFull or the card error", name, err)
			}
		})
	}
	select {
	case <-p.started:
		time.Sleep(20 * time.Millisecond) // let the others arrive
	case <-time.After(time.Second):
	}
	close(p.release)
	wg.Wait()
	return got
}

func names(prefix string, n int) []string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf("%s-%d", prefix, i))
	}
	return out
}

func TestNeverOverbooked(t *testing.T) {
	p := newPayments()
	c := NewClass(20, p.charge)
	got := rush(t, c, p, names("customer", 50))
	if len(got) != 20 || c.Booked() != 20 {
		t.Errorf("%d customers got a place, Booked() = %d; want 20 and 20", len(got), c.Booked())
	}
}

func TestRefusedCustomersAreNotCharged(t *testing.T) {
	p := newPayments()
	c := NewClass(8, p.charge)
	got := rush(t, c, p, names("customer", 30))
	for name := range p.charged {
		if !got[name] {
			t.Errorf("%s was charged but didn't get a place", name)
		}
	}
	if len(p.charged) != len(got) {
		t.Errorf("%d customers charged, %d got a place; want the same", len(p.charged), len(got))
	}
}

func TestDeclinedCardFreesThePlace(t *testing.T) {
	p := newPayments()
	close(p.release)
	c := NewClass(1, p.charge)
	if err := c.Book("declined-bo"); !errors.Is(err, errDeclined) {
		t.Fatalf("Book with a declined card = %v, want the card error", err)
	}
	if n := c.Booked(); n != 0 {
		t.Errorf("Booked() after a declined card = %d, want 0", n)
	}
	if err := c.Book("ana"); err != nil {
		t.Errorf("Book(ana) after a declined card = %v, want nil: the place is free", err)
	}
	if err := c.Book("cy"); !errors.Is(err, ErrFull) {
		t.Errorf("Book(cy) = %v, want ErrFull", err)
	}
}

func TestRushWithDeclinedCards(t *testing.T) {
	p := newPayments()
	c := NewClass(10, p.charge)
	got := rush(t, c, p, append(names("declined", 15), names("customer", 15)...))
	if int64(len(got)) != c.Booked() || len(got) > 10 {
		t.Errorf("%d customers got a place, Booked() = %d; want the same, at most 10", len(got), c.Booked())
	}
	for name := range got {
		if strings.HasPrefix(name, "declined") {
			t.Errorf("%s got a place with a declined card", name)
		}
	}
}

func TestCancelFreesAPlace(t *testing.T) {
	var charges atomic.Int32
	c := NewClass(2, func(string) error { charges.Add(1); return nil })
	c.Book("ana")
	c.Book("bo")
	if err := c.Book("cy"); !errors.Is(err, ErrFull) {
		t.Fatalf("Book(cy) in a full class = %v, want ErrFull", err)
	}
	c.Cancel()
	if err := c.Book("cy"); err != nil {
		t.Errorf("Book(cy) after a cancellation = %v, want nil", err)
	}
	if c.Booked() != 2 || charges.Load() != 3 {
		t.Errorf("Booked() = %d after %d charges, want 2 after 3", c.Booked(), charges.Load())
	}
}
