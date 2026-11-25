package main

import "testing"

func queued(n int) (chan Tick, chan struct{}) {
	ticks := make(chan Tick, n)
	for range n {
		ticks <- Tick{Symbol: "ACME", Price: 100}
	}
	halt := make(chan struct{}, 1)
	halt <- struct{}{}
	return ticks, halt
}

// With both channels ready, select picks one at random each time round,
// so the halt is taken on the first iteration half the time, and after k
// ticks with probability 1/2^(k+1). Over 200 runs: some check ticks first,
// none checks anywhere near all of them (checking 40 or more has
// probability about 2^-40 per run).
func TestHaltIsTakenSoon(t *testing.T) {
	most, some := 0, 0
	for range 200 {
		ticks, halt := queued(1000)
		n := watch(ticks, halt)
		most = max(most, n)
		if n > 0 {
			some++
		}
	}
	if most >= 40 {
		t.Errorf("a run checked %d ticks before halting", most)
	}
	if some == 0 || some == 200 {
		t.Errorf("%d of 200 runs checked a tick before halting; want about half", some)
	}
	t.Logf("most ticks checked before the halt: %d; runs that checked any: %d of 200", most, some)
}

// Swapping the cases makes no difference: select doesn't look at the
// order.
func TestCaseOrderDoesntMatter(t *testing.T) {
	haltFirstCase := func(ticks <-chan Tick, halt <-chan struct{}) int {
		checked := 0
		for {
			select {
			case <-halt:
				return checked
			case tk := <-ticks:
				checkLimits(tk)
				checked++
			}
		}
	}
	some := 0
	for range 200 {
		ticks, halt := queued(1000)
		if haltFirstCase(ticks, halt) > 0 {
			some++
		}
	}
	if some == 0 || some == 200 {
		t.Errorf("with the halt case first, %d of 200 runs checked a tick before halting; want about half", some)
	}
}

// The colleague's version: ticks first, both only when no tick is ready.
func ticksFirst(ticks <-chan Tick, halt <-chan struct{}) int {
	checked := 0
	for {
		select {
		case tk := <-ticks:
			checkLimits(tk)
			checked++
			continue
		default:
		}
		select {
		case tk := <-ticks:
			checkLimits(tk)
			checked++
		case <-halt:
			return checked
		}
	}
}

// It halts only once the queue is empty: after all 1,000 here, and on a
// busy day (modelled by a far longer queue) after every one of them.
func TestTicksFirstStarvesTheHalt(t *testing.T) {
	for _, n := range []int{1000, 200_000} {
		ticks, halt := queued(n)
		if got := ticksFirst(ticks, halt); got != n {
			t.Errorf("with %d ticks queued, ticks-first checked %d before halting, want all %d", n, got, n)
		}
	}
}

// The desk's version: a non-blocking look at halt first each time round.
func haltFirst(ticks <-chan Tick, halt <-chan struct{}) int {
	checked := 0
	for {
		select {
		case <-halt:
			return checked
		default:
		}
		select {
		case tk := <-ticks:
			checkLimits(tk)
			checked++
		case <-halt:
			return checked
		}
	}
}

func TestHaltFirstStopsAtOnce(t *testing.T) {
	for range 50 {
		ticks, halt := queued(1000)
		if got := haltFirst(ticks, halt); got != 0 {
			t.Fatalf("halt-first checked %d ticks with the halt already pressed, want 0", got)
		}
	}
}
