package webhook

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var errBadGateway = errors.New("partner: 502 bad gateway")

// partner is a fake partner endpoint: each post takes delay, and the first
// failFirst posts of each event fail. It records when each post started.
type partner struct {
	delay     time.Duration
	failFirst int
	start     time.Time

	mu    sync.Mutex
	posts []time.Duration
	count map[string]int
}

func newPartner(delay time.Duration, failFirst int) *partner {
	return &partner{delay: delay, failFirst: failFirst, start: time.Now(), count: map[string]int{}}
}

func (p *partner) post(ctx context.Context, e Event) error {
	p.mu.Lock()
	p.posts = append(p.posts, time.Since(p.start))
	p.count[e.ID]++
	n := p.count[e.ID]
	p.mu.Unlock()
	if p.delay > 0 {
		select {
		case <-time.After(p.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if n <= p.failFirst {
		return errBadGateway
	}
	return nil
}

func (p *partner) starts() []time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := slices.Clone(p.posts)
	slices.Sort(s)
	return s
}

func events(n int) []Event {
	var es []Event
	for i := range n {
		es = append(es, Event{ID: fmt.Sprintf("evt_%03d", i), Body: []byte(`{}`)})
	}
	return es
}

// overLimit reports a span of one second with more than n posts in it.
func overLimit(starts []time.Duration, n int) string {
	for i := 0; i+n < len(starts); i++ {
		if starts[i+n]-starts[i] < time.Second {
			return fmt.Sprintf("%d requests started between %v and %v", n+1, starts[i], starts[i+n])
		}
	}
	return ""
}

func TestDeliversAsFastAsTheLimitAllows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPartner(0, 0)
		if err := DeliverAll(context.Background(), events(10), 5, p.post); err != nil {
			t.Fatalf("DeliverAll = %v, want nil", err)
		}
		want := []time.Duration{0, 0, 0, 0, 0, 1e9, 1e9, 1e9, 1e9, 1e9}
		if got := p.starts(); !slices.Equal(got, want) {
			t.Errorf("10 events, limit 5: posts started at %v, want %v", got, want)
		}
	})
}

func TestRetriesCountTowardsTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPartner(0, 2)
		if err := DeliverAll(context.Background(), events(10), 5, p.post); err != nil {
			t.Fatalf("DeliverAll = %v, want nil once the third post of each event succeeds", err)
		}
		starts := p.starts()
		if len(starts) != 30 {
			t.Errorf("%d posts, want 30 (3 per event)", len(starts))
		}
		if over := overLimit(starts, 5); over != "" {
			t.Errorf("limit 5 per second, first two posts of each event fail: %s", over)
		}
	})
}

func TestRetriesWithSlowPosts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPartner(700*time.Millisecond, 1)
		if err := DeliverAll(context.Background(), events(20), 4, p.post); err != nil {
			t.Fatalf("DeliverAll = %v, want nil", err)
		}
		if over := overLimit(p.starts(), 4); over != "" {
			t.Errorf("limit 4 per second, posts of 0.7s, first post of each event fails: %s", over)
		}
	})
}

func TestGivesUpAfterThreeTries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPartner(0, 10)
		err := DeliverAll(context.Background(), events(4), 5, p.post)
		if !errors.Is(err, errBadGateway) {
			t.Fatalf("DeliverAll = %v, want it to wrap the posts' error", err)
		}
		for id, n := range p.count {
			if n != 3 {
				t.Errorf("event %s posted %d times, want 3", id, n)
			}
		}
		if over := overLimit(p.starts(), 5); over != "" {
			t.Errorf("limit 5 per second: %s", over)
		}
	})
}

func TestCancelStopsDelivery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPartner(0, 10)
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(1500*time.Millisecond, cancel)
		start := time.Now()
		err := DeliverAll(ctx, events(20), 5, p.post)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("DeliverAll = %v, want context.Canceled", err)
		}
		if d := time.Since(start); d != 1500*time.Millisecond {
			t.Errorf("cancelled at 1.5s, DeliverAll returned at %v", d)
		}
		n := len(p.starts())
		time.Sleep(10 * time.Second)
		if m := len(p.starts()); m != n {
			t.Errorf("%d posts after DeliverAll returned", m-n)
		}
	})
}
