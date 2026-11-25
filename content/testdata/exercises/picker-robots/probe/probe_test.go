package main

import (
	"io"
	"math/rand/v2"
	"strings"
	"testing"
)

// The program's own run.
func TestRun(t *testing.T) {
	var b strings.Builder
	simulate(&b, [2]rule{polite, polite}, 6)
	if !strings.HasSuffix(b.String(), "still face to face after 6 ticks\n") {
		t.Fatalf("got:\n%s", b.String())
	}
}

// More ticks don't help: every two ticks both robots are back where they
// started, so it repeats for ever.
func TestPoliteRobotsNeverPass(t *testing.T) {
	a, b, passed := simulate(io.Discard, [2]rule{polite, polite}, 10_000)
	if passed {
		t.Fatal("two polite robots got past each other")
	}
	if a.X != 0 || a.Lane != 0 || b.X != 1 || b.Lane != 0 {
		t.Fatalf("after 10,000 ticks: A at %d lane %d, B at %d lane %d; want back at the start", a.X, a.Lane, b.X, b.Lane)
	}
	for _, n := range []int{1, 3, 999} {
		a, b, _ := simulate(io.Discard, [2]rule{polite, polite}, n)
		if a.X != 0 || b.X != 1 || a.Lane != 1 || b.Lane != 1 {
			t.Fatalf("after %d ticks: A at %d lane %d, B at %d lane %d; want both in lane 1, not moved along", n, a.X, a.Lane, b.X, b.Lane)
		}
	}
}

// The symmetry breaks if only one of them gives way, chosen by a fixed
// rule both robots apply the same way: the one whose name sorts later
// sidesteps, the other waits.
func byName(me, other Robot) Move {
	if other.Lane == me.Lane && other.X == me.X+me.Head {
		if me.Name > other.Name {
			return Sidestep
		}
		return Wait
	}
	return Forward
}

func TestOneGivesWay(t *testing.T) {
	var out strings.Builder
	_, _, passed := simulate(&out, [2]rule{byName, byName}, 2)
	if !passed {
		t.Fatalf("with one robot giving way, they didn't pass in 2 ticks:\n%s", out.String())
	}
	// A robot that never gives way facing a polite one also works.
	waits := func(me, other Robot) Move {
		if other.Lane == me.Lane && other.X == me.X+me.Head {
			return Wait
		}
		return Forward
	}
	if _, _, passed := simulate(io.Discard, [2]rule{polite, waits}, 2); !passed {
		t.Fatal("polite A and a B that waits didn't pass in 2 ticks")
	}
}

// Randomness also breaks it, but only with some probability each tick:
// here each blocked robot sidesteps with probability 1/2, so a tick
// resolves it half the time. Over 200 tries, each passes within 60 ticks
// (failing that has probability about 2^-59), and not all in 2.
func TestRandomGivingWay(t *testing.T) {
	coin := func(me, other Robot) Move {
		if other.Lane == me.Lane && other.X == me.X+me.Head {
			if rand.N(2) == 0 {
				return Sidestep
			}
			return Wait
		}
		return Forward
	}
	slow := 0
	for range 200 {
		if _, _, passed := simulate(io.Discard, [2]rule{coin, coin}, 60); !passed {
			t.Fatal("robots giving way at random didn't pass in 60 ticks")
		}
		if _, _, passed := simulate(io.Discard, [2]rule{coin, coin}, 2); !passed {
			slow++
		}
	}
	if slow == 0 {
		t.Fatal("robots giving way at random always passed within 2 ticks")
	}
}
