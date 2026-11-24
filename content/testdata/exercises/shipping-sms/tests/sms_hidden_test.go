package notify

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var errUndeliverable = errors.New("sms: number not reachable")

// provider is a fake SMS provider: each send takes delay, and texts to
// numbers in fail are rejected. It records when each send started.
type provider struct {
	delay time.Duration
	fail  map[string]bool
	start time.Time

	mu    sync.Mutex
	sent  []time.Duration
	count map[string]int
}

func newProvider(delay time.Duration) *provider {
	return &provider{delay: delay, start: time.Now(), count: map[string]int{}}
}

func (p *provider) send(ctx context.Context, m Message) error {
	p.mu.Lock()
	p.sent = append(p.sent, time.Since(p.start))
	p.count[m.To]++
	p.mu.Unlock()
	if p.delay > 0 {
		select {
		case <-time.After(p.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if p.fail[m.To] {
		return errUndeliverable
	}
	return nil
}

func (p *provider) starts() []time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := slices.Clone(p.sent)
	slices.Sort(s)
	return s
}

func messages(n int) []Message {
	var msgs []Message
	for i := range n {
		msgs = append(msgs, Message{To: fmt.Sprintf("+44 7700 900%03d", i), Text: "Your parcel is on its way"})
	}
	return msgs
}

// overLimit reports a span of one second with more than n sends in it.
func overLimit(starts []time.Duration, n int) string {
	for i := 0; i+n < len(starts); i++ {
		if starts[i+n]-starts[i] < time.Second {
			return fmt.Sprintf("%d texts started between %v and %v", n+1, starts[i], starts[i+n])
		}
	}
	return ""
}

func TestTextsGoOutAsFastAsTheLimitAllows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newProvider(0)
		if err := SendAll(context.Background(), messages(20), 5, p.send); err != nil {
			t.Fatalf("SendAll = %v, want nil", err)
		}
		var want []time.Duration
		for s := range 4 {
			for range 5 {
				want = append(want, time.Duration(s)*time.Second)
			}
		}
		if got := p.starts(); !slices.Equal(got, want) {
			t.Errorf("with a limit of 5, 20 texts started at %v, want five each at 0s, 1s, 2s and 3s", got)
		}
	})
}

func TestLimitWithSlowSends(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newProvider(2500 * time.Millisecond)
		if err := SendAll(context.Background(), messages(15), 3, p.send); err != nil {
			t.Fatalf("SendAll = %v, want nil", err)
		}
		starts := p.starts()
		if len(starts) != 15 {
			t.Fatalf("%d texts sent, want 15", len(starts))
		}
		if over := overLimit(starts, 3); over != "" {
			t.Errorf("limit 3 per second, sends taking 2.5s: %s", over)
		}
	})
}

func TestLimitWithMoreThanWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newProvider(100 * time.Millisecond)
		start := time.Now()
		if err := SendAll(context.Background(), messages(30), 10, p.send); err != nil {
			t.Fatalf("SendAll = %v, want nil", err)
		}
		starts := p.starts()
		if over := overLimit(starts, 10); over != "" {
			t.Errorf("limit 10 per second: %s", over)
		}
		if d := time.Since(start); d > 3*time.Second {
			t.Errorf("30 texts at 10 per second with sends of 0.1s took %v, want at most 3s", d)
		}
	})
}

func TestFailuresAreReportedNotResent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newProvider(0)
		msgs := messages(8)
		p.fail = map[string]bool{msgs[2].To: true, msgs[5].To: true}
		err := SendAll(context.Background(), msgs, 5, p.send)
		if !errors.Is(err, errUndeliverable) {
			t.Fatalf("SendAll = %v, want it to wrap the failed sends", err)
		}
		for _, m := range []Message{msgs[2], msgs[5]} {
			if !strings.Contains(err.Error(), m.To) {
				t.Errorf("error %q doesn't mention the failed number %s", err, m.To)
			}
		}
		for _, m := range msgs {
			if n := p.count[m.To]; n != 1 {
				t.Errorf("text to %s sent %d times, want 1", m.To, n)
			}
		}
	})
}

func TestCancelStopsSending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newProvider(0)
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(1500*time.Millisecond, cancel)
		start := time.Now()
		err := SendAll(ctx, messages(20), 5, p.send)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("SendAll = %v, want context.Canceled", err)
		}
		if d := time.Since(start); d != 1500*time.Millisecond {
			t.Errorf("cancelled at 1.5s, SendAll returned at %v", d)
		}
		time.Sleep(10 * time.Second)
		if n := len(p.starts()); n != 10 {
			t.Errorf("%d texts sent, want 10 (those at 0s and 1s)", n)
		}
	})
}
