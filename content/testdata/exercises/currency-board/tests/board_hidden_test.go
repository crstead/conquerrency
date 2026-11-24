package fxboard

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func rate(pair string, seq int) Rate { return Rate{Pair: pair, Price: 1 + float64(seq)/100, Seq: seq} }

// start runs b on a new feed; stop closes the feed and waits for Run.
func start(b *Board) (feed chan Rate, stop func()) {
	feed = make(chan Rate)
	done := make(chan struct{})
	go func() {
		defer close(done)
		b.Run(feed)
	}()
	return feed, func() {
		close(feed)
		<-done
	}
}

// A display that has stopped reading holds up nothing: not the feed, not
// the website's Latest, not other displays subscribing and leaving.
func TestFrozenDisplayHoldsNothingUp(t *testing.T) {
	b := New()
	feed, stop := start(b)
	frozen, unsubFrozen := b.Subscribe("EUR/GBP")
	unfreeze := func() {
		go func() {
			for range frozen {
			}
		}()
	}
	for seq := 1; seq <= 20; seq++ {
		select {
		case feed <- rate("EUR/GBP", seq):
		case <-time.After(time.Second):
			t.Errorf("with one display not reading, the feed wasn't read for 1s (rate %d)", seq)
			unfreeze()
			stop()
			unsubFrozen()
			return
		}
	}
	others := make(chan Rate)
	go func() {
		ch, unsub := b.Subscribe("EUR/USD")
		unsub()
		for range ch {
		}
		r, _ := b.Latest("EUR/GBP")
		others <- r
	}()
	select {
	case <-others:
	case <-time.After(time.Second):
		t.Error("with one display not reading, Subscribe, unsubscribe or Latest waited for 1s")
		unfreeze()
		<-others
	}
	stop()
	if r, _ := b.Latest("EUR/GBP"); r.Seq != 20 {
		t.Errorf("Latest = rate %d, want 20", r.Seq)
	}
	unsubFrozen()
}

// A display that falls behind gets the newest rate when it next reads.
func TestSlowDisplayGetsNewest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New()
		feed, stop := start(b)
		defer stop()
		ch, unsub := b.Subscribe("EUR/GBP")
		defer unsub()
		for seq := 1; seq <= 5; seq++ {
			feed <- rate("EUR/GBP", seq)
		}
		synctest.Wait()
		if r := <-ch; r.Seq != 5 {
			t.Errorf("a display that fell behind read rate %d, want the newest, 5", r.Seq)
		}
		select {
		case r := <-ch:
			t.Errorf("then read rate %d as well, want nothing more yet", r.Seq)
		default:
		}
		feed <- rate("EUR/GBP", 6)
		synctest.Wait()
		if r := <-ch; r.Seq != 6 {
			t.Errorf("next read rate %d, want 6", r.Seq)
		}
	})
}

// A display that keeps up gets every rate of its pair, in order, and none
// of the other pairs.
func TestDisplayThatKeepsUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New()
		feed, stop := start(b)
		defer stop()
		gbp, unsubGBP := b.Subscribe("EUR/GBP")
		defer unsubGBP()
		jpy, unsubJPY := b.Subscribe("USD/JPY")
		defer unsubJPY()
		for seq := 1; seq <= 10; seq++ {
			pair := "EUR/GBP"
			if seq%3 == 0 {
				pair = "USD/JPY"
			}
			feed <- rate(pair, seq)
			synctest.Wait()
			ch, other := gbp, jpy
			if pair == "USD/JPY" {
				ch, other = jpy, gbp
			}
			select {
			case r := <-ch:
				if r.Seq != seq || r.Pair != pair {
					t.Errorf("%s display got %v, want rate %d", pair, r, seq)
				}
			default:
				t.Errorf("%s display didn't get rate %d", pair, seq)
			}
			select {
			case r := <-other:
				t.Errorf("display for the other pair got %v", r)
			default:
			}
		}
		if r, ok := b.Latest("USD/JPY"); !ok || r.Seq != 9 {
			t.Errorf("Latest(USD/JPY) = %v, %v; want rate 9", r, ok)
		}
		if r, ok := b.Latest("CHF/SEK"); ok {
			t.Errorf("Latest of a pair never sent = %v, want none", r)
		}
	})
}

func TestUnsubscribe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New()
		feed, stop := start(b)
		defer stop()
		ch, unsub := b.Subscribe("EUR/GBP")
		feed <- rate("EUR/GBP", 1)
		synctest.Wait()
		unsub()
		unsub()
		feed <- rate("EUR/GBP", 2)
		synctest.Wait()
		var got []int
		for r := range ch {
			got = append(got, r.Seq)
		}
		if len(got) > 1 || len(got) == 1 && got[0] != 1 {
			t.Errorf("after unsubscribe, the display read %v, want at most rate 1", got)
		}
		ch2, unsub2 := b.Subscribe("EUR/GBP")
		defer unsub2()
		feed <- rate("EUR/GBP", 3)
		synctest.Wait()
		if r := <-ch2; r.Seq != 3 {
			t.Errorf("a new display got rate %d, want 3", r.Seq)
		}
	})
}

// Displays come and go while the feed runs, some stopping reading before
// they unsubscribe.
func TestDisplaysComeAndGo(t *testing.T) {
	b := New()
	feed, stop := start(b)
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() {
			for range 10 {
				ch, unsub := b.Subscribe("EUR/GBP")
				last := 0
				for range i % 4 {
					r := <-ch
					if r.Seq <= last {
						t.Errorf("display read rate %d after %d", r.Seq, last)
					}
					last = r.Seq
				}
				unsub()
				unsub()
			}
		})
	}
	displaysDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(displaysDone)
	}()
	for seq := 1; ; seq++ {
		select {
		case feed <- rate("EUR/GBP", seq):
			continue
		case <-displaysDone:
		case <-time.After(2 * time.Second):
			t.Error("the feed wasn't read for 2s")
		}
		break
	}
	stop()
	<-displaysDone
}
