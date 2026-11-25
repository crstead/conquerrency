package lab

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
)

// queues returns buffered channels already holding nStat stat samples
// (s1, s2, ...) and nRoutine routine ones (r1, r2, ...).
func queues(nStat, nRoutine int) (chan Sample, chan Sample) {
	stat := make(chan Sample, 64)
	routine := make(chan Sample, 64)
	for i := 1; i <= nStat; i++ {
		stat <- Sample{ID: fmt.Sprintf("s%d", i), Stat: true}
	}
	for i := 1; i <= nRoutine; i++ {
		routine <- Sample{ID: fmt.Sprintf("r%d", i)}
	}
	return stat, routine
}

func run(r *Router, n int) string {
	var ids []string
	for range n {
		ids = append(ids, r.Next().ID)
	}
	return strings.Join(ids, " ")
}

// A backlog of stat samples must not hold up the routine ones for ever:
// every fourth sample is routine while both kinds are waiting.
func TestBusyEvening(t *testing.T) {
	stat, routine := queues(10, 3)
	r := NewRouter(stat, routine)
	got := run(r, 13)
	want := "s1 s2 s3 r1 s4 s5 s6 r2 s7 s8 s9 r3 s10"
	if got != want {
		t.Fatalf("10 stat and 3 routine samples waiting ran in the order\n  %s\nwant\n  %s", got, want)
	}
}

// The count of stat samples in a row starts again after each routine one,
// however that routine sample came to be chosen.
func TestRunStartsAgainAfterRoutine(t *testing.T) {
	stat, routine := queues(0, 1)
	r := NewRouter(stat, routine)
	if got := run(r, 1); got != "r1" {
		t.Fatalf("with only r1 waiting, Next returned %s", got)
	}
	for i := 1; i <= 5; i++ {
		stat <- Sample{ID: fmt.Sprintf("s%d", i), Stat: true}
	}
	routine <- Sample{ID: "r2"}
	routine <- Sample{ID: "r3"}
	got := run(r, 7)
	want := "s1 s2 s3 r2 s4 s5 r3"
	if got != want {
		t.Fatalf("after a routine sample, then 5 stat and 2 routine waiting: ran\n  %s\nwant\n  %s", got, want)
	}
}

// With fewer than 3 stat samples in a row, stat still goes first.
func TestStatStillFirst(t *testing.T) {
	stat, routine := queues(2, 3)
	r := NewRouter(stat, routine)
	got := run(r, 5)
	want := "s1 s2 r1 r2 r3"
	if got != want {
		t.Fatalf("2 stat and 3 routine waiting ran in the order %s, want %s", got, want)
	}
}

// Stat samples that ran while no routine one was waiting still count.
func TestQuietStatCounts(t *testing.T) {
	stat, routine := queues(4, 0)
	r := NewRouter(stat, routine)
	if got := run(r, 3); got != "s1 s2 s3" {
		t.Fatalf("with only stat samples waiting, ran %s", got)
	}
	routine <- Sample{ID: "r1"}
	if got := run(r, 2); got != "r1 s4" {
		t.Fatalf("after 3 stat samples in a row, with s4 and r1 waiting, ran %s; want r1 s4", got)
	}
}

// Only stat samples: they all run, with no routine one to make way for.
func TestOnlyStat(t *testing.T) {
	stat, routine := queues(8, 0)
	r := NewRouter(stat, routine)
	if got, want := run(r, 8), "s1 s2 s3 s4 s5 s6 s7 s8"; got != want {
		t.Fatalf("8 stat samples ran as %s", got)
	}
}

// With nothing waiting, Next waits for the first sample of either kind,
// including after a run of stat samples.
func TestWaitsForEither(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stat, routine := queues(3, 0)
		r := NewRouter(stat, routine)
		run(r, 3)
		for i, ch := range []chan Sample{routine, stat, stat, routine} {
			got := make(chan Sample)
			go func() { got <- r.Next() }()
			synctest.Wait()
			select {
			case s := <-got:
				t.Fatalf("call %d: Next returned %s with nothing waiting", i+1, s.ID)
			default:
			}
			want := Sample{ID: fmt.Sprintf("late%d", i), Stat: ch == stat}
			ch <- want
			if s := <-got; s != want {
				t.Fatalf("call %d: Next returned %v, want %v", i+1, s, want)
			}
		}
	})
}
