package game

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var market = map[string]int{"sword": 100, "shield": 80, "ring": 30, "gem": 30, "potion": 10}

// slowDesk's market lookups take 10ms of fake time.
func slowDesk() *Desk {
	return &Desk{Value: func(item string) int {
		time.Sleep(10 * time.Millisecond)
		return market[item]
	}}
}

// Alice and Bob each start a trade with the other at the same moment. (A
// sync.Mutex wait doesn't count as blocked for synctest, so a deadlock here
// shows up as the test binary timing out.)
func TestOppositeTrades(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := slowDesk()
		alice := NewPlayer(1, "sword", "ring")
		bob := NewPlayer(2, "shield", "gem")
		var wg sync.WaitGroup
		var errA, errB error
		wg.Go(func() { errA = d.Swap(alice, "sword", bob, "shield") })
		wg.Go(func() { errB = d.Swap(bob, "gem", alice, "ring") })
		wg.Wait()
		if errA != nil || errB != nil {
			t.Fatalf("got %v and %v, want both trades to succeed", errA, errB)
		}
		if alice.Count("shield") != 1 || alice.Count("gem") != 1 || bob.Count("sword") != 1 || bob.Count("ring") != 1 {
			t.Errorf("after both trades alice has %d shield, %d gem; bob has %d sword, %d ring; want 1 each",
				alice.Count("shield"), alice.Count("gem"), bob.Count("sword"), bob.Count("ring"))
		}
	})
}

// Whatever the timing of the market lookups, trades in opposite directions
// must not take the two players' locks in opposite orders. The test holds
// one player's lock, lets a trade run until it waits for that lock, and
// looks at whether the trade holds the other player's lock meanwhile; it
// does this for both directions. If both trades wait for one lock while
// holding the other, two of them started at once can deadlock.
func TestOppositeTradesCannotWaitOnEachOther(t *testing.T) {
	d := &Desk{Value: func(item string) int { return market[item] }}
	alice := NewPlayer(1, "sword", "ring")
	bob := NewPlayer(2, "shield", "gem")
	bobFirst := holdsWhileWaiting(t, alice, bob, func() { d.Swap(bob, "gem", alice, "ring") })
	aliceFirst := holdsWhileWaiting(t, bob, alice, func() { d.Swap(alice, "sword", bob, "shield") })
	if bobFirst && aliceFirst {
		t.Errorf("a trade from bob to alice and one from alice to bob, started at the same moment, can each wait for the other for ever, so both hang")
	}
}

// holdsWhileWaiting locks held, runs swap until it waits for a mutex, and
// reports whether other's mutex is locked at that point. Then it lets swap
// finish.
func holdsWhileWaiting(t *testing.T, held, other *Player, swap func()) bool {
	t.Helper()
	held.mu.Lock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		swap()
	}()
	locked := false
	if waitForSwapOnMutex() {
		if other.mu.TryLock() {
			other.mu.Unlock()
		} else {
			locked = true
		}
	}
	held.mu.Unlock()
	<-done
	return locked
}

// waitForSwapOnMutex waits until a goroutine running Swap is blocked locking
// a mutex. It gives up after a second (a Swap that never blocks on a lock).
func waitForSwapOnMutex() bool {
	buf := make([]byte, 1<<20)
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); {
		n := runtime.Stack(buf, true)
		for g := range strings.SplitSeq(string(buf[:n]), "\n\n") {
			header, _, _ := strings.Cut(g, "\n")
			if strings.Contains(header, "[sync.Mutex.Lock") && strings.Contains(g, ").Swap(") {
				return true
			}
		}
		time.Sleep(50 * time.Microsecond)
	}
	return false
}

// Three players trading in a ring, all at once: 1 with 2, 2 with 3, 3 with 1.
func TestTradeRing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := slowDesk()
		ps := []*Player{NewPlayer(1, "sword"), NewPlayer(2, "sword"), NewPlayer(3, "sword")}
		var wg sync.WaitGroup
		for i, p := range ps {
			q := ps[(i+1)%3]
			wg.Go(func() { d.Swap(p, "sword", q, "sword") })
		}
		wg.Wait()
		for _, p := range ps {
			if n := p.Count("sword"); n != 1 {
				t.Errorf("player %d has %d swords, want 1", p.ID, n)
			}
		}
	})
}

// Alice has one sword and offers it to Bob and to Carol at the same moment:
// exactly one trade can happen.
func TestNoDoubleSpend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := slowDesk()
		alice := NewPlayer(1, "sword")
		bob := NewPlayer(2, "shield")
		carol := NewPlayer(3, "shield")
		var wg sync.WaitGroup
		var errB, errC error
		wg.Go(func() { errB = d.Swap(alice, "sword", bob, "shield") })
		wg.Go(func() { errC = d.Swap(alice, "sword", carol, "shield") })
		wg.Wait()
		ok := 0
		for _, err := range []error{errB, errC} {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, ErrMissing):
				t.Errorf("a trade of alice's only sword returned %v, want nil or ErrMissing", err)
			}
		}
		swords := alice.Count("sword") + bob.Count("sword") + carol.Count("sword")
		shields := alice.Count("shield") + bob.Count("shield") + carol.Count("shield")
		if ok != 1 || swords != 1 || shields != 2 || alice.Count("sword") != 0 {
			t.Errorf("%d trades succeeded; %d swords and %d shields in all, alice has %d swords; want 1 trade, 1 sword (not alice's), 2 shields",
				ok, swords, shields, alice.Count("sword"))
		}
	})
}

// Trades between different players don't wait for each other: each needs
// two 10ms lookups, so both are done after 20ms.
func TestUnrelatedTradesRunTogether(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := slowDesk()
		a, b := NewPlayer(1, "sword"), NewPlayer(2, "shield")
		c, e := NewPlayer(3, "sword"), NewPlayer(4, "shield")
		start := time.Now()
		var wg sync.WaitGroup
		wg.Go(func() { d.Swap(a, "sword", b, "shield") })
		wg.Go(func() { d.Swap(c, "sword", e, "shield") })
		wg.Wait()
		if took := time.Since(start); took != 20*time.Millisecond {
			t.Errorf("two unrelated trades took %v, want 20ms", took)
		}
	})
}

func TestErrors(t *testing.T) {
	d := &Desk{Value: func(item string) int { return market[item] }}
	alice := NewPlayer(1, "sword", "potion")
	bob := NewPlayer(2, "potion")
	if err := d.Swap(alice, "shield", bob, "potion"); !errors.Is(err, ErrMissing) {
		t.Errorf("alice has no shield: got %v, want ErrMissing", err)
	}
	if err := d.Swap(alice, "potion", bob, "sword"); !errors.Is(err, ErrMissing) {
		t.Errorf("bob has no sword: got %v, want ErrMissing", err)
	}
	if err := d.Swap(alice, "sword", bob, "potion"); !errors.Is(err, ErrUnfair) {
		t.Errorf("sword for potion: got %v, want ErrUnfair", err)
	}
	if err := d.Swap(alice, "sword", alice, "potion"); !errors.Is(err, ErrSelfTrade) {
		t.Errorf("alice with herself: got %v, want ErrSelfTrade", err)
	}
	if alice.Count("sword") != 1 || alice.Count("potion") != 1 || bob.Count("potion") != 1 {
		t.Errorf("after refused trades alice has %d sword, %d potion; bob has %d potion; want 1 each, unchanged",
			alice.Count("sword"), alice.Count("potion"), bob.Count("potion"))
	}
}

// Many players trading back and forth on real goroutines: nothing hangs and
// no item is created or lost.
func TestBusyMarket(t *testing.T) {
	d := &Desk{Value: func(item string) int { return market[item] }}
	var ps []*Player
	for i := range 4 {
		ps = append(ps, NewPlayer(i+1, "sword", "shield", "sword", "shield"))
	}
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 2000 {
				p, q := ps[(g+i)%4], ps[(g+i+1+g%3)%4]
				if p != q {
					d.Swap(p, "sword", q, "shield")
				}
			}
		})
	}
	wg.Wait()
	total := map[string]int{}
	for _, p := range ps {
		for _, it := range []string{"sword", "shield"} {
			n := p.Count(it)
			if n < 0 {
				t.Errorf("player %d has %d %ss", p.ID, n, it)
			}
			total[it] += n
		}
	}
	if total["sword"] != 8 || total["shield"] != 8 {
		t.Errorf("after trading: %s, want 8 of each", fmt.Sprint(total))
	}
}
