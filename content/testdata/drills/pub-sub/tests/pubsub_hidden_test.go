package pubsub

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

// pending returns what's waiting in ch without blocking, and whether ch
// turned out to be closed.
func pending(t *testing.T, ch <-chan int) (got []int, closed bool) {
	t.Helper()
	if ch == nil {
		t.Fatal("Subscribe returned a nil channel")
	}
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return got, true
			}
			got = append(got, v)
		default:
			return got, false
		}
	}
}

func TestEverySubscriberGetsEveryValueInOrder(t *testing.T) {
	b := New[int]()
	a, unsubA := b.Subscribe(10)
	defer unsubA()
	c, unsubC := b.Subscribe(10)
	defer unsubC()
	for v := range 3 {
		b.Publish(v + 1)
	}
	for name, ch := range map[string]<-chan int{"first": a, "second": c} {
		if got, _ := pending(t, ch); !slices.Equal(got, []int{1, 2, 3}) {
			t.Errorf("the %s subscriber received %v, want [1 2 3]", name, got)
		}
	}
}

func TestPublishDoesNotBlockOnAFullSubscriber(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New[int]()
		slow, unsubSlow := b.Subscribe(1)
		defer unsubSlow()
		fast, unsubFast := b.Subscribe(10)
		defer unsubFast()
		var done atomic.Bool
		go func() {
			for v := range 5 {
				b.Publish(v + 1)
			}
			done.Store(true)
		}()
		synctest.Wait()
		if !done.Load() {
			t.Error("Publish blocked on a subscriber whose buffer was full: it should skip that subscriber")
			for !done.Load() {
				pending(t, slow)
				synctest.Wait()
			}
			return
		}
		if got, _ := pending(t, slow); !slices.Equal(got, []int{1}) {
			t.Errorf("a subscriber with a buffer of 1 that read nothing received %v, want [1] (the rest dropped)", got)
		}
		if got, _ := pending(t, fast); !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
			t.Errorf("a subscriber with room for everything received %v, want [1 2 3 4 5]: a full subscriber mustn't stop the others getting values", got)
		}
	})
}

func TestUnsubscribeClosesAndStopsDeliveries(t *testing.T) {
	b := New[int]()
	a, unsubA := b.Subscribe(10)
	c, unsubC := b.Subscribe(10)
	defer unsubC()
	b.Publish(1)
	unsubA()
	b.Publish(2)
	got, closed := pending(t, a)
	if !slices.Equal(got, []int{1}) {
		t.Errorf("a subscriber that unsubscribed between two Publishes received %v, want [1]", got)
	}
	if !closed {
		t.Error("unsubscribe didn't close the subscriber's channel")
	}
	if got, _ := pending(t, c); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("another subscriber's unsubscribe disturbed this one: it received %v, want [1 2]", got)
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("calling unsubscribe a second time panicked (%v): it should do nothing", r)
			}
		}()
		unsubA()
	}()
	b.Publish(3)
}

func TestLateSubscriberMissesEarlierValues(t *testing.T) {
	b := New[int]()
	b.Publish(1)
	ch, unsub := b.Subscribe(10)
	defer unsub()
	b.Publish(2)
	if got, _ := pending(t, ch); !slices.Equal(got, []int{2}) {
		t.Errorf("a subscriber that joined after Publish(1) and before Publish(2) received %v, want [2]", got)
	}
}

func TestConcurrentUse(t *testing.T) {
	// The publishers keep publishing until every subscriber has
	// unsubscribed, so each unsubscribe happens while Publish is running.
	// Each value is {publisher, sequence number}.
	b := New[[2]int]()
	var stop atomic.Bool
	var publishers sync.WaitGroup
	for p := range 4 {
		publishers.Go(func() {
			for n := 0; n < 100_000 && !stop.Load(); n++ {
				b.Publish([2]int{p, n})
			}
		})
	}
	published := make(chan struct{})
	go func() {
		publishers.Wait()
		close(published)
	}()
	var subscribers sync.WaitGroup
	for range 20 {
		subscribers.Go(func() {
			ch, unsub := b.Subscribe(4)
			if ch == nil {
				return
			}
			received := make(chan struct{})
			var reader sync.WaitGroup
			reader.Go(func() {
				last := map[int]int{}
				for v := range ch {
					p, n := v[0], v[1]
					if len(last) == 0 {
						close(received)
					}
					if prev, ok := last[p]; ok && n <= prev {
						t.Errorf("a subscriber received %d after %d from the same publisher: values must arrive in the order published", n, prev)
					}
					last[p] = n
				}
			})
			select {
			case <-received: // publishing is under way
			case <-published:
			}
			unsub()
			unsub()
			reader.Wait()
		})
	}
	subscribers.Wait()
	stop.Store(true)
	<-published
}
