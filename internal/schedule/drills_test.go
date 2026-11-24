package schedule

import (
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
)

var drills = []Drill{{ID: "k1", Concepts: []string{"c2"}}, {ID: "k2"}, {ID: "k3", Concepts: []string{"c2"}}, {ID: "k4"}}

// rep is a Rep of drill ending the given number of hours after 09:00 on
// the given day.
type rep struct {
	day, hour int
	drill     string
	o         attempts.Outcome
	clean     bool
}

func reps(rs ...rep) []attempts.Rep {
	var out []attempts.Rep
	for _, r := range rs {
		at := day0.AddDate(0, 0, r.day).Add(time.Duration(r.hour) * time.Hour)
		out = append(out, attempts.Rep{Drill: r.drill, Outcome: r.o, Clean: r.clean, Started: at, Ended: at})
	}
	return out
}

// dayStart is the start of the given day after day0, in UTC.
func dayStart(day int) time.Time {
	return time.Date(2026, 11, 17+day, 0, 0, 0, 0, time.UTC)
}

func stateOf(t *testing.T, rs []attempts.Rep, id string) DrillState {
	t.Helper()
	for _, s := range DrillStates(drills, rs, time.UTC) {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("no state for %s", id)
	return DrillState{}
}

func TestDrillStatus(t *testing.T) {
	const (
		in    = DrillLearning
		fl    = DrillFluent
		clean = true
		dirty = false
	)
	tests := []struct {
		name      string
		reps      []rep
		want      DrillStatus
		cleanDays int
		due       int // Fluent: day maintenance falls due
	}{
		{"no reps", nil, in, 0, 0}, // k1 is first in the list, so learning
		{"clean first rep tests out", []rep{{0, 0, "k1", pass, clean}}, fl, 0, 7},
		{"skip first, then clean, still tests out", []rep{{0, 0, "k1", skip, false}, {0, 1, "k1", pass, clean}}, fl, 0, 7},
		{"dirty first rep", []rep{{0, 0, "k1", pass, dirty}}, in, 0, 0},
		{"give up first", []rep{{0, 0, "k1", giveUp, false}}, in, 0, 0},
		{"give up recorded clean isn't clean", []rep{{0, 0, "k1", giveUp, clean}}, in, 0, 0},
		{"two clean days", []rep{{0, 0, "k1", pass, dirty}, {1, 0, "k1", pass, clean}, {2, 0, "k1", pass, clean}}, in, 2, 0},
		{"clean reps on one day count once", []rep{
			{0, 0, "k1", pass, dirty}, {1, 0, "k1", pass, clean}, {1, 1, "k1", pass, clean}, {1, 2, "k1", pass, clean},
		}, in, 1, 0},
		{"three clean days, not consecutive, with dirty reps between", []rep{
			{0, 0, "k1", giveUp, false}, {1, 0, "k1", pass, clean}, {2, 0, "k1", pass, dirty},
			{4, 0, "k1", pass, clean}, {9, 0, "k1", pass, clean},
		}, fl, 0, 16},
		{"skips change nothing", []rep{
			{0, 0, "k1", pass, dirty}, {1, 0, "k1", skip, clean}, {2, 0, "k1", skip, clean}, {3, 0, "k1", skip, clean},
		}, in, 0, 0},
		{"clean maintenance moves to 21 days", []rep{{0, 0, "k1", pass, clean}, {7, 0, "k1", pass, clean}}, fl, 0, 28},
		{"then 60 days", []rep{{0, 0, "k1", pass, clean}, {7, 0, "k1", pass, clean}, {28, 0, "k1", pass, clean}}, fl, 0, 88},
		{"and 60 thereafter", []rep{
			{0, 0, "k1", pass, clean}, {7, 0, "k1", pass, clean}, {28, 0, "k1", pass, clean}, {88, 0, "k1", pass, clean},
		}, fl, 0, 148},
		{"late maintenance counts from when it was done", []rep{{0, 0, "k1", pass, clean}, {10, 0, "k1", pass, clean}}, fl, 0, 31},
		{"skipped maintenance changes nothing", []rep{{0, 0, "k1", pass, clean}, {7, 0, "k1", skip, false}}, fl, 0, 7},
		{"dirty maintenance returns it to play", []rep{{0, 0, "k1", pass, clean}, {7, 0, "k1", pass, dirty}}, in, 0, 0},
		{"given-up maintenance returns it to play", []rep{{0, 0, "k1", pass, clean}, {7, 0, "k1", giveUp, false}}, in, 0, 0},
		{"back to learning needs three new clean days", []rep{
			{0, 0, "k1", pass, clean}, {7, 0, "k1", pass, dirty}, {8, 0, "k1", pass, clean}, {9, 0, "k1", pass, clean},
		}, in, 2, 0},
		{"no testing out after the first rep", []rep{
			{0, 0, "k1", pass, clean}, {7, 0, "k1", pass, dirty}, {8, 0, "k1", pass, clean},
		}, in, 1, 0},
		{"fluent again restarts maintenance at 7 days", []rep{
			{0, 0, "k1", pass, clean}, {7, 0, "k1", pass, clean}, {28, 0, "k1", pass, dirty},
			{29, 0, "k1", pass, clean}, {30, 0, "k1", pass, clean}, {31, 0, "k1", pass, clean},
		}, fl, 0, 38},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := stateOf(t, reps(tt.reps...), "k1")
			if s.Status != tt.want || s.CleanDays != tt.cleanDays {
				t.Fatalf("status %v with %d clean days, want %v with %d", s.Status, s.CleanDays, tt.want, tt.cleanDays)
			}
			if tt.want == DrillFluent && !s.Due.Equal(dayStart(tt.due)) {
				t.Fatalf("due %s, want %s", s.Due, dayStart(tt.due))
			}
			if tt.want != DrillFluent && !s.Due.IsZero() {
				t.Fatalf("due %s for a Drill that isn't fluent", s.Due)
			}
		})
	}
}

func TestDueAtIsByCalendarDay(t *testing.T) {
	s := stateOf(t, reps(rep{0, 14, "k1", pass, true}), "k1") // 23:00 on day 0
	if s.DueAt(dayStart(7).Add(-time.Minute)) {
		t.Error("due before day 7")
	}
	if !s.DueAt(dayStart(7)) {
		t.Error("not due at the start of day 7")
	}
}

func statuses(rs []attempts.Rep) []DrillStatus {
	var out []DrillStatus
	for _, s := range DrillStates(drills, rs, time.UTC) {
		out = append(out, s.Status)
	}
	return out
}

func TestAtMostTwoLearningInListOrder(t *testing.T) {
	const (
		ns = DrillNotStarted
		in = DrillLearning
		fl = DrillFluent
	)
	tests := []struct {
		name string
		reps []rep
		want []DrillStatus
	}{
		{"fresh: the first two", nil, []DrillStatus{in, in, ns, ns}},
		{"first fluent: the third comes in", []rep{{0, 0, "k1", pass, true}}, []DrillStatus{fl, in, in, ns}},
		{"a skipped Drill isn't started but stays learning", []rep{{0, 0, "k2", skip, false}}, []DrillStatus{in, in, ns, ns}},
		{"started out of order still counts", []rep{{0, 0, "k4", pass, false}}, []DrillStatus{in, ns, ns, in}},
		{"back from maintenance can make three", []rep{
			{0, 0, "k1", pass, true}, {0, 1, "k2", pass, false}, {0, 2, "k3", pass, false}, {7, 0, "k1", pass, false},
		}, []DrillStatus{in, in, in, ns}},
		{"all fluent", []rep{
			{0, 0, "k1", pass, true}, {0, 0, "k2", pass, true}, {0, 0, "k3", pass, true}, {0, 0, "k4", pass, true},
		}, []DrillStatus{fl, fl, fl, fl}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statuses(reps(tt.reps...)); !slices.Equal(got, tt.want) {
				t.Fatalf("statuses = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSeenAndPassed(t *testing.T) {
	s := stateOf(t, reps(rep{0, 0, "k1", skip, false}), "k1")
	if s.Seen || s.Passed || s.Reps != 0 {
		t.Errorf("after a skip: %+v", s)
	}
	s = stateOf(t, reps(rep{0, 0, "k1", giveUp, false}), "k1")
	if !s.Seen || s.Passed || s.Reps != 1 {
		t.Errorf("after a give up: %+v", s)
	}
	s = stateOf(t, reps(rep{0, 0, "k1", pass, false}), "k1")
	if !s.Seen || !s.Passed {
		t.Errorf("after a pass: %+v", s)
	}
}

func TestDrillSession(t *testing.T) {
	type p = RepPick
	tests := []struct {
		name string
		reps []rep
		day  int
		want []RepPick
	}{
		{"fresh: two learning", nil, 0, []p{{"k1", false}, {"k2", false}}},
		{"least recently practised first", []rep{{0, 0, "k1", pass, false}}, 1, []p{{"k2", false}, {"k1", false}}},
		{"learning, then due for maintenance", []rep{{0, 0, "k1", pass, true}, {0, 1, "k2", pass, false}}, 7,
			[]p{{"k3", false}, {"k1", true}}},
		{"nothing due: two learning", []rep{{0, 0, "k1", pass, true}, {0, 1, "k2", pass, false}}, 6,
			[]p{{"k3", false}, {"k2", false}}},
		{"most overdue first", []rep{
			{0, 0, "k1", pass, true}, {1, 0, "k2", pass, true}, {1, 0, "k3", pass, false}, {1, 0, "k4", pass, false},
			{2, 0, "k3", pass, true}, {3, 0, "k3", pass, true}, {3, 0, "k4", pass, true}, {4, 0, "k4", pass, true}, {5, 0, "k4", pass, true},
		}, 20, []p{{"k3", false}, {"k1", true}}},
		{"all fluent: two due", []rep{
			{0, 0, "k1", pass, true}, {0, 0, "k2", pass, true}, {1, 0, "k3", pass, true}, {1, 0, "k4", pass, true},
		}, 8, []p{{"k1", true}, {"k2", true}}},
		{"all fluent, one due", []rep{
			{0, 0, "k1", pass, true}, {1, 0, "k2", pass, true}, {1, 0, "k3", pass, true}, {1, 0, "k4", pass, true},
		}, 7, []p{{"k1", true}}},
		{"nothing to do", []rep{
			{0, 0, "k1", pass, true}, {0, 0, "k2", pass, true}, {0, 0, "k3", pass, true}, {0, 0, "k4", pass, true},
		}, 3, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DrillSession(DrillStates(drills, reps(tt.reps...), time.UTC), dayStart(tt.day).Add(10*time.Hour))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DrillSession = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHeldConcepts(t *testing.T) {
	held := HeldConcepts(drills, DrillStates(drills, reps(rep{0, 0, "k1", pass, true}), time.UTC))
	if got := slices.Collect(maps.Keys(held)); !slices.Equal(got, []string{"c2"}) || !slices.Equal(held["c2"], []string{"k3"}) {
		t.Fatalf("held = %v, want c2 held by k3", held)
	}
	all := reps(rep{0, 0, "k1", pass, true}, rep{0, 0, "k3", pass, true})
	if held := HeldConcepts(drills, DrillStates(drills, all, time.UTC)); len(held) != 0 {
		t.Fatalf("held = %v once every tagged Drill is fluent", held)
	}
}

func TestNextUnheld(t *testing.T) {
	held := map[string][]string{"c1": {"k1"}}
	p, ok, heldBack := NextUnheld(cur, nil, on(0), held)
	if !ok || p.Concept != "c2" || heldBack != "c1" {
		t.Fatalf("got %+v %v, held back %q; want c2 with c1 held back", p, ok, heldBack)
	}
	// A started Concept's Reviews aren't held.
	history := []attempts.Attempt{at(0, "c1", "c1-b", fail)}
	p, _, heldBack = NextUnheld(cur, history, on(1), held)
	if p.Concept != "c1" || p.Reason != DueReview || heldBack != "" {
		t.Fatalf("got %+v, held back %q; want a c1 Review", p, heldBack)
	}
	// Nothing else to start.
	_, ok, heldBack = NextUnheld(cur[:1], nil, on(0), held)
	if ok || heldBack != "c1" {
		t.Fatalf("ok %v, held back %q; want nothing, with c1 held back", ok, heldBack)
	}
	// Nothing held.
	p, _, heldBack = NextUnheld(cur, nil, on(0), nil)
	if p.Concept != "c1" || heldBack != "" {
		t.Fatalf("got %+v, held back %q", p, heldBack)
	}
}
