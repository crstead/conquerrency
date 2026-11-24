package tracking

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const grace = time.Second

func ev(seq int) Event { return Event{Parcel: "JD0146", Seq: seq, Status: "scanned"} }

// reader records when each event arrives, until the channel is closed.
type reader struct {
	mu   sync.Mutex
	seqs []int
	at   []time.Duration
	done chan struct{}
}

func read(ch <-chan Event, start time.Time) *reader {
	r := &reader{done: make(chan struct{})}
	go func() {
		defer close(r.done)
		for e := range ch {
			r.mu.Lock()
			r.seqs = append(r.seqs, e.Seq)
			r.at = append(r.at, time.Since(start))
			r.mu.Unlock()
		}
	}()
	return r
}

// A partner that isn't reading holds up nobody else: the others get each
// event as soon as it's published, and Publish takes no longer than the
// grace period.
func TestSlowPartnerDelaysNobody(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := New(grace)
		_, unsubStuck := h.Subscribe(1) // never reads
		_, unsubStuck2 := h.Subscribe(1)
		ch, unsub := h.Subscribe(10)
		start := time.Now()
		r := read(ch, start)
		for seq := 1; seq <= 4; seq++ {
			before := time.Now()
			h.Publish(ev(seq))
			if d := time.Since(before); d > grace {
				t.Errorf("Publish of event %d took %v, want at most the grace period (%v)", seq, d, grace)
			}
		}
		unsub()
		<-r.done
		unsubStuck()
		unsubStuck2()
		if len(r.seqs) != 4 {
			t.Fatalf("the reading partner got %v, want events 1 to 4", r.seqs)
		}
		// Events 1 and 2 at once; each later one when Publish is called,
		// after the grace period spent on the stuck partners.
		for i, want := range []time.Duration{0, 0, grace, 2 * grace} {
			if r.at[i] != want {
				t.Errorf("event %d reached the reading partner at %v, want %v", i+1, r.at[i], want)
			}
		}
	})
}

// A partner whose buffer is full but makes room within the grace period
// gets the event; one that doesn't, misses it.
func TestGracePeriod(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := New(grace)
		ch, unsub := h.Subscribe(1)
		h.Publish(ev(1))
		go func() {
			time.Sleep(grace / 2)
			<-ch
		}()
		h.Publish(ev(2)) // room after half the grace period
		h.Publish(ev(3)) // no room: missed after the grace period
		synctest.Wait()
		unsub()
		var got []int
		for e := range ch {
			got = append(got, e.Seq)
		}
		if len(got) != 1 || got[0] != 2 {
			t.Errorf("after reading event 1, the partner read %v, want [2]", got)
		}
	})
}

// A partner leaves while Publish is waiting for it to make room: unsubscribe
// returns at once, the channel is closed, and nothing panics.
func TestLeaveDuringGrace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := New(grace)
		ch, unsub := h.Subscribe(1)
		other, unsubOther := h.Subscribe(1)
		h.Publish(ev(1)) // both full now
		go func() { <-other }()
		published := make(chan struct{})
		go func() {
			defer close(published)
			h.Publish(ev(2))
		}()
		time.Sleep(grace / 4)
		start := time.Now()
		unsub()
		if d := time.Since(start); d != 0 {
			t.Errorf("unsubscribe during a Publish took %v, want no time", d)
		}
		n := 0
		for range ch {
			n++
		}
		if n > 2 {
			t.Errorf("read %d events after leaving, want at most 2", n)
		}
		<-published
		unsubOther()
		for range other {
		}
	})
}

// Another partner leaves while Publish is waiting for a slow one.
func TestOtherLeavesDuringGrace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := New(grace)
		_, unsubSlow := h.Subscribe(1)
		h.Publish(ev(1)) // slow is full
		ch, unsub := h.Subscribe(1)
		published := make(chan struct{})
		go func() {
			defer close(published)
			h.Publish(ev(2))
			h.Publish(ev(3))
		}()
		time.Sleep(grace / 2)
		unsub()
		unsub()
		for range ch {
		}
		<-published
		unsubSlow()
	})
}

// Partners come and go, some reading slowly, while events are published.
func TestPartnersComeAndGo(t *testing.T) {
	h := New(time.Millisecond)
	stop := make(chan struct{})
	published := make(chan struct{})
	go func() {
		defer close(published)
		for seq := 1; ; seq++ {
			select {
			case <-stop:
				return
			default:
			}
			h.Publish(ev(seq))
		}
	}()
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			for range 10 {
				ch, unsub := h.Subscribe(2)
				last := 0
				for range i {
					e := <-ch
					if e.Seq <= last {
						t.Errorf("read event %d after %d", e.Seq, last)
					}
					last = e.Seq
					if i%3 == 0 {
						time.Sleep(2 * time.Millisecond)
					}
				}
				unsub()
				unsub()
			}
		})
	}
	wg.Wait()
	close(stop)
	<-published
}
