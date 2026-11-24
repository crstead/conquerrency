package marketdata

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func upd(seq int) Update { return Update{Symbol: "ACME", Seq: seq, Bid: 100, Ask: 101} }

// drain reads what's in ch without waiting, and reports whether ch was
// closed after it.
func drain(ch <-chan Update) (seqs []int, closed bool) {
	for {
		select {
		case u, ok := <-ch:
			if !ok {
				return seqs, true
			}
			seqs = append(seqs, u.Seq)
		default:
			return seqs, false
		}
	}
}

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A terminal that falls behind is disconnected once its buffer is full:
// it reads what's buffered, then finds its channel closed. The others
// carry on.
func TestSlowTerminalIsDisconnected(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := New()
		slow, unsubSlow := f.Subscribe(3)
		fast, unsubFast := f.Subscribe(100)
		defer unsubFast()
		for seq := 1; seq <= 6; seq++ {
			f.Publish(upd(seq))
		}
		synctest.Wait()
		got, closed := drain(slow)
		if !equal(got, []int{1, 2, 3}) || !closed {
			t.Errorf("slow terminal read %v, closed %v; want [1 2 3], then closed", got, closed)
		}
		unsubSlow() // harmless after being disconnected
		unsubSlow()
		got, closed = drain(fast)
		if !equal(got, []int{1, 2, 3, 4, 5, 6}) || closed {
			t.Errorf("fast terminal read %v, closed %v; want [1 2 3 4 5 6], still open", got, closed)
		}
	})
}

func TestPublishNeverWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := New()
		var unsubs []func()
		for range 10 {
			_, unsub := f.Subscribe(1) // none of them reads
			unsubs = append(unsubs, unsub)
		}
		done := make(chan struct{})
		go func() {
			defer close(done)
			for seq := 1; seq <= 100; seq++ {
				f.Publish(upd(seq))
			}
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("Publish waited for terminals that weren't reading")
		}
		for _, u := range unsubs {
			u()
		}
		synctest.Wait()
	})
}

func TestUnsubscribe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := New()
		ch, unsub := f.Subscribe(10)
		f.Publish(upd(1))
		unsub()
		unsub()
		f.Publish(upd(2))
		synctest.Wait()
		got, closed := drain(ch)
		if len(got) > 1 || len(got) == 1 && got[0] != 1 || !closed {
			t.Errorf("after unsubscribe, read %v, closed %v; want at most [1], then closed", got, closed)
		}
	})
}

// A terminal that logs off while updates are being published, with its
// buffer full or not.
func TestLogOffDuringPublish(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := New()
		for range 20 {
			_, unsub := f.Subscribe(2)
			f.Publish(upd(1))
			f.Publish(upd(2))
			f.Publish(upd(3))
			unsub()
		}
		synctest.Wait()
	})
}

// Terminals connect, read for a while and log off, some falling behind,
// while the exchange publishes. Each sees updates in order.
func TestTerminalsComeAndGo(t *testing.T) {
	f := New()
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
			f.Publish(upd(seq))
			if seq%50 == 0 {
				time.Sleep(time.Millisecond)
			}
		}
	}()
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			for range 10 {
				ch, unsub := f.Subscribe(4)
				last := 0
				for range i * 3 {
					u, ok := <-ch
					if !ok {
						break // disconnected
					}
					if u.Seq <= last {
						t.Errorf("terminal read update %d after %d", u.Seq, last)
					}
					last = u.Seq
				}
				unsub()
			}
		})
	}
	wg.Wait()
	close(stop)
	<-published
}
