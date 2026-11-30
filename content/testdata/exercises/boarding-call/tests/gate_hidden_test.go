package gate

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
	"unsafe"
)

// boardAll starts a passenger for each name, arriving a second apart from
// now, and returns a channel that gets the time each one boarded.
func boardAll(g *Gate, names []string) <-chan time.Time {
	boarded := make(chan time.Time, len(names))
	for i, name := range names {
		go func() {
			time.Sleep(time.Duration(i) * time.Second)
			g.Board(name)
			boarded <- time.Now()
		}()
	}
	return boarded
}

func passengers(n int) []string {
	var names []string
	for i := range n {
		names = append(names, fmt.Sprintf("passenger %d", i+1))
	}
	return names
}

// Thirty passengers wait at the gate; when boarding opens, all of them
// board at once. (A passenger left waiting on the gate for ever, with
// nothing that could wake them, shows up as a deadlock of the test bubble.)
func TestEveryoneWaitingBoards(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := NewGate()
		boarded := boardAll(g, passengers(30))
		time.Sleep(time.Minute)
		if n := len(g.Boarded()); n != 0 {
			t.Fatalf("%d passengers boarded before boarding opened", n)
		}
		opened := time.Now()
		g.Open()
		for range 30 {
			if at := <-boarded; at != opened {
				t.Errorf("a passenger boarded %v after boarding opened, want at once", at.Sub(opened))
			}
		}
	})
}

// Boarding opens, is held, and opens again; passengers arriving during the
// hold wait for it to end, and arrivals while it's open board at once.
func TestHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := NewGate()
		first := boardAll(g, []string{"Ade", "Bryn"})
		time.Sleep(time.Minute)
		g.Open()
		<-first
		<-first
		g.Hold()
		held := boardAll(g, []string{"Cato", "Dita", "Emre"})
		time.Sleep(time.Minute)
		if got, want := g.Boarded(), 2; len(got) != want {
			t.Fatalf("during the hold Boarded() = %v, want only the %d who boarded before it", got, want)
		}
		resumed := time.Now()
		g.Open()
		for range 3 {
			if at := <-held; at != resumed {
				t.Errorf("a passenger boarded %v after boarding resumed, want at once", at.Sub(resumed))
			}
		}
		g.Board("Fen")
		got := g.Boarded()
		if len(got) != 6 || got[5] != "Fen" {
			t.Errorf("Boarded() = %v, want 6 passengers, Fen last", got)
		}
		if !slices.Contains(got[:2], "Ade") || !slices.Contains(got[:2], "Bryn") {
			t.Errorf("Boarded() = %v, want Ade and Bryn first", got)
		}
	})
}

// A waiting passenger can be woken when boarding isn't open: boarding may
// be held again before the woken passenger gets the lock, or the Cond may
// be broadcast for some other reason. Woken passengers must check again
// and keep waiting.
func TestWokenWhileOnHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := NewGate()
		boarded := boardAll(g, passengers(5))
		time.Sleep(time.Minute)
		c := gateCond(g)
		if c == nil {
			return // no sync.Cond in Gate: this doesn't apply
		}
		// Woken, but boarding isn't open.
		c.L.Lock()
		c.Broadcast()
		c.L.Unlock()
		synctest.Wait()
		if got := g.Boarded(); len(got) != 0 {
			t.Errorf("passengers %v boarded after being woken while boarding was on hold", got)
		}
		g.Open()
		for range 5 {
			<-boarded
		}
	})
}

// Passengers check in at the same time as the agent opens and holds
// boarding: everyone ends up on board, once.
func TestBusyGate(t *testing.T) {
	g := NewGate()
	var wg sync.WaitGroup
	for i := range 200 {
		wg.Go(func() { g.Board(fmt.Sprint(i)) })
	}
	for range 50 {
		g.Open()
		g.Hold()
	}
	g.Open()
	wg.Wait()
	got := g.Boarded()
	slices.Sort(got)
	if len(slices.Compact(got)) != 200 {
		t.Errorf("%d distinct passengers boarded, want 200", len(got))
	}
}

// gateCond returns the sync.Cond in g, or nil if it has none.
func gateCond(g *Gate) *sync.Cond {
	v := reflect.ValueOf(g).Elem()
	for i := range v.NumField() {
		f := v.Field(i)
		switch f.Type() {
		case reflect.TypeFor[*sync.Cond]():
			return *(**sync.Cond)(unsafe.Pointer(f.UnsafeAddr()))
		case reflect.TypeFor[sync.Cond]():
			return (*sync.Cond)(unsafe.Pointer(f.UnsafeAddr()))
		}
	}
	return nil
}
