package schedule

import (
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
		{"no reps", nil, DrillNotStarted, 0, 0},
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

// A Drill is learning from its first Rep that isn't skipped; there's no
// limit on how many are.
func TestLearningFromTheFirstRep(t *testing.T) {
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
		{"fresh: none", nil, []DrillStatus{ns, ns, ns, ns}},
		{"a skip doesn't start it", []rep{{0, 0, "k2", skip, false}}, []DrillStatus{ns, ns, ns, ns}},
		{"any order, any number", []rep{
			{0, 0, "k4", pass, false}, {0, 1, "k2", giveUp, false}, {0, 2, "k3", pass, false},
		}, []DrillStatus{ns, in, in, in}},
		{"back from maintenance", []rep{{0, 0, "k1", pass, true}, {7, 0, "k1", pass, false}}, []DrillStatus{in, ns, ns, ns}},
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
	m := func(id string) RepPick { return RepPick{Drill: id, Maintenance: true} }
	n := func(id string) RepPick { return RepPick{Drill: id} }
	tests := []struct {
		name    string
		reps    []rep
		day     int
		since   time.Duration // after the day's start; 0 is the start
		concept string        // the next new Concept
		want    []RepPick
	}{
		{"fresh: new ones in list order", nil, 0, 0, "", []RepPick{n("k1"), n("k2"), n("k3"), n("k4")}},
		{"new ones tagged with the next Concept first", nil, 0, 0, "c2", []RepPick{n("k1"), n("k3"), n("k2"), n("k4")}},
		{"due for maintenance, then learning, then new", []rep{{0, 0, "k1", pass, true}, {0, 1, "k3", pass, false}}, 7, 0, "",
			[]RepPick{m("k1"), n("k3"), n("k2"), n("k4")}},
		{"learning: least recently practised first", []rep{{0, 0, "k3", pass, false}, {1, 0, "k1", pass, false}}, 2, 0, "",
			[]RepPick{n("k3"), n("k1"), n("k2"), n("k4")}},
		{"most overdue first", []rep{{0, 0, "k2", pass, true}, {1, 0, "k1", pass, true}}, 9, 0, "",
			[]RepPick{m("k2"), m("k1"), n("k3"), n("k4")}},
		{"fluent and not due: not offered", []rep{{0, 0, "k1", pass, true}}, 3, 0, "", []RepPick{n("k2"), n("k3"), n("k4")}},
		{"a Rep today: not again today", []rep{{0, 0, "k2", pass, false}}, 0, 0, "", []RepPick{n("k1"), n("k3"), n("k4")}},
		{"the next day: again", []rep{{0, 0, "k2", pass, false}}, 1, 0, "", []RepPick{n("k2"), n("k1"), n("k3"), n("k4")}},
		{"skipped today: not again today", []rep{{0, 0, "k1", skip, false}}, 0, 0, "", []RepPick{n("k2"), n("k3"), n("k4")}},
		{"skipped before since: offered", []rep{{0, 0, "k1", skip, false}}, 0, 9*time.Hour + 30*time.Minute, "",
			[]RepPick{n("k1"), n("k2"), n("k3"), n("k4")}},
		{"nothing left today", []rep{
			{0, 0, "k1", pass, true}, {0, 0, "k2", pass, true}, {0, 0, "k3", giveUp, false}, {0, 0, "k4", skip, false},
		}, 0, 0, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rs := reps(tt.reps...)
			got := DrillSession(drills, DrillStates(drills, rs, time.UTC), rs, dayStart(tt.day).Add(10*time.Hour), dayStart(tt.day).Add(tt.since), tt.concept)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DrillSession = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnfluentTagged(t *testing.T) {
	states := DrillStates(drills, reps(rep{0, 0, "k1", pass, true}), time.UTC)
	if got := UnfluentTagged(drills, states, "c2"); !slices.Equal(got, []string{"k3"}) {
		t.Fatalf("UnfluentTagged = %v, want k3: k1 is fluent", got)
	}
	if got := UnfluentTagged(drills, states, "c1"); len(got) != 0 {
		t.Fatalf("UnfluentTagged(c1) = %v, want none", got)
	}
}

// A Drill picked by hand may have a second Rep the same day, but Fluency
// counts at most one Clean rep per day: a second clean maintenance Rep
// that day doesn't move the next maintenance further out.
func TestDrillOneCleanRepPerDay(t *testing.T) {
	const pass = attempts.Pass
	// Fluent at once on day 0; a second clean Rep that day changes nothing.
	if s := stateOf(t, reps(rep{0, 0, "k1", pass, true}, rep{0, 2, "k1", pass, true}), "k1"); s.Status != DrillFluent || !s.Due.Equal(dayStart(7)) {
		t.Errorf("after two clean Reps on day 0: %v, due %v; want fluent, due day 7", s.Status, s.Due)
	}
	// A clean maintenance Rep on day 7 moves it to day 28; another that day doesn't.
	s := stateOf(t, reps(rep{0, 0, "k1", pass, true}, rep{7, 0, "k1", pass, true}, rep{7, 1, "k1", pass, true}), "k1")
	if s.Status != DrillFluent || !s.Due.Equal(dayStart(28)) {
		t.Errorf("after two clean maintenance Reps on day 7: %v, due %v; want fluent, due day 28", s.Status, s.Due)
	}
	// One that isn't clean still returns it to play, the same day or not.
	if s := stateOf(t, reps(rep{0, 0, "k1", pass, true}, rep{0, 1, "k1", pass, false}), "k1"); s.Status != DrillLearning {
		t.Errorf("after a Rep that isn't clean: %v, want learning", s.Status)
	}
}

// A skip because you switched to another Drill isn't a decline: the
// Drill is still offered.
func TestDrillSessionSwitchedSkip(t *testing.T) {
	drills := []Drill{{ID: "k1"}, {ID: "k2"}}
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	rs := []attempts.Rep{{Drill: "k1", Outcome: attempts.Skip, Switched: true, Started: now.Add(-time.Hour), Ended: now.Add(-time.Minute)}}
	got := DrillSession(drills, DrillStates(drills, rs, time.UTC), rs, now, now.Add(-2*time.Hour), "")
	if len(got) != 2 || got[0].Drill != "k1" {
		t.Errorf("DrillSession = %v, want k1 still offered first", got)
	}
}
