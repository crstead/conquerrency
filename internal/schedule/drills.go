package schedule

import (
	"slices"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
)

// Drill is what the scheduler needs to know about a Drill.
type Drill struct {
	ID       string
	Concepts []string // Concept tags
}

// DrillStatus is where a Drill stands.
type DrillStatus int

const (
	DrillNotStarted DrillStatus = iota
	DrillLearning               // being learned: offered in Drill sessions until Fluent
	DrillFluent                 // learned: back only for maintenance
)

func (s DrillStatus) String() string {
	switch s {
	case DrillLearning:
		return "learning"
	case DrillFluent:
		return "fluent"
	}
	return "not started"
}

const (
	// FluentDays is how many different days need a Clean rep for Fluency.
	FluentDays = 3
	// MaxLearning is how many non-fluent Drills are introduced at once.
	MaxLearning = 2
)

// MaintenanceIntervals are the days from becoming Fluent to the first
// maintenance Rep, and from each clean maintenance Rep to the next; the
// last one repeats.
var MaintenanceIntervals = []int{7, 21, 60}

// DrillState is a Drill's state, derived from its Reps. Skips count for
// nothing at all.
type DrillState struct {
	ID     string
	Status DrillStatus
	Reps   int       // Reps that weren't skipped
	Last   time.Time // end of the last Rep that wasn't skipped
	// CleanDays is the number of different days with a Clean rep since the
	// Drill last went into play.
	CleanDays int
	Passed    bool // passed at least once
	Seen      bool // passed or given up at least once: its Canonical version was shown
	// Fluent only: Since is when it became Fluent or last had a clean
	// maintenance Rep, Due the start of the day the next maintenance Rep is
	// due.
	Since time.Time
	Due   time.Time
	level int // index into MaintenanceIntervals
}

// DueAt reports whether a Fluent Drill is due for maintenance at now.
func (s DrillState) DueAt(now time.Time) bool {
	return s.Status == DrillFluent && !now.Before(s.Due)
}

// DrillStates replays the Reps into a state per Drill, in the given order
// (katas.toml order). Calendar days are in loc.
//
// A Drill is Fluent after Clean reps on FluentDays different days, or at
// once if its very first Rep is clean. A maintenance Rep (any Rep of a
// Fluent Drill) that's clean moves the next one further out; one that isn't
// returns the Drill to play, where it needs Clean reps on FluentDays days
// again. Started Drills that aren't Fluent are learning; then, while fewer
// than MaxLearning are, the first Drills not started yet are learning too.
func DrillStates(drills []Drill, reps []attempts.Rep, loc *time.Location) []DrillState {
	byID := map[string]*DrillState{}
	days := map[string]map[time.Time]bool{} // clean days since going into play
	for _, r := range reps {
		if r.Outcome == attempts.Skip {
			continue
		}
		s := byID[r.Drill]
		if s == nil {
			s = &DrillState{ID: r.Drill}
			byID[r.Drill] = s
		}
		first := s.Reps == 0
		s.Reps++
		s.Last = r.Ended
		s.Passed = s.Passed || r.Outcome == attempts.Pass
		s.Seen = s.Seen || r.Outcome == attempts.Pass || r.Outcome == attempts.GiveUp
		clean := r.Clean && r.Outcome == attempts.Pass

		if s.Status == DrillFluent {
			if clean {
				s.level = min(s.level+1, len(MaintenanceIntervals)-1)
				s.Since = r.Ended
			} else {
				s.Status, s.level, s.Since, s.CleanDays = DrillLearning, 0, time.Time{}, 0
				days[r.Drill] = nil
			}
			continue
		}
		s.Status = DrillLearning
		if clean {
			if days[r.Drill] == nil {
				days[r.Drill] = map[time.Time]bool{}
			}
			days[r.Drill][startOfDay(r.Ended, loc)] = true
		}
		s.CleanDays = len(days[r.Drill])
		if first && clean || s.CleanDays >= FluentDays {
			s.Status, s.level, s.Since = DrillFluent, 0, r.Ended
		}
	}

	out := make([]DrillState, len(drills))
	learning := 0
	for i, k := range drills {
		if s := byID[k.ID]; s != nil {
			out[i] = *s
		} else {
			out[i] = DrillState{ID: k.ID}
		}
		switch out[i].Status {
		case DrillFluent:
			out[i].CleanDays = 0
			out[i].Due = startOfDay(out[i].Since, loc).AddDate(0, 0, MaintenanceIntervals[out[i].level])
		case DrillLearning:
			learning++
		}
	}
	for i := range out {
		if learning >= MaxLearning {
			break
		}
		if out[i].Status == DrillNotStarted {
			out[i].Status = DrillLearning
			learning++
		}
	}
	return out
}

func startOfDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// RepPick is a Drill for a Rep in a Drill session.
type RepPick struct {
	Drill       string
	Maintenance bool // a Fluent Drill due for maintenance
}

// DrillSessionSize is how many Reps a Drill session has.
const DrillSessionSize = 2

// DrillSession picks the Reps of a Drill session at now, in the order to do them: an
// in-play Drill, then a Fluent one due for maintenance; failing that, other
// in-play Drills, then other due ones; fewer if there are fewer. In-play
// Drills go least recently practised first, due ones most overdue first,
// ties in list order.
func DrillSession(states []DrillState, now time.Time) []RepPick {
	var play, due []DrillState
	for _, s := range states {
		switch {
		case s.Status == DrillLearning:
			play = append(play, s)
		case s.DueAt(now):
			due = append(due, s)
		}
	}
	slices.SortStableFunc(play, func(a, b DrillState) int { return a.Last.Compare(b.Last) })
	slices.SortStableFunc(due, func(a, b DrillState) int { return a.Due.Compare(b.Due) })

	var out []RepPick
	add := func(ss []DrillState, n int) []DrillState {
		for len(out) < DrillSessionSize && n > 0 && len(ss) > 0 {
			out = append(out, RepPick{Drill: ss[0].ID, Maintenance: ss[0].Status == DrillFluent})
			ss, n = ss[1:], n-1
		}
		return ss
	}
	play = add(play, 1)
	due = add(due, 1)
	add(play, DrillSessionSize)
	add(due, DrillSessionSize)
	return out
}

// HeldConcepts maps each Concept with a tagged Drill that isn't Fluent to
// those Drills, in list order. /next doesn't start such a Concept yet.
func HeldConcepts(drills []Drill, states []DrillState) map[string][]string {
	out := map[string][]string{}
	for i, k := range drills {
		if states[i].Status == DrillFluent {
			continue
		}
		for _, c := range k.Concepts {
			out[c] = append(out[c], k.ID)
		}
	}
	return out
}

// NextUnheld is Next, except that a Concept not started yet is held back
// while it's in held. held is the Concept that would have been picked
// instead, if one was held back.
func NextUnheld(cur Curriculum, history []attempts.Attempt, now time.Time, held map[string][]string) (p Pick, ok bool, heldBack string) {
	p, ok = Next(cur, history, now)
	if !ok || p.Reason != NewConcept || len(held[p.Concept]) == 0 {
		return p, ok, ""
	}
	masteries := Masteries(history)
	var sub Curriculum
	for _, c := range cur {
		if _, started := masteries[c.ID]; started || len(held[c.ID]) == 0 {
			sub = append(sub, c)
		}
	}
	heldBack = p.Concept
	p, ok = Next(sub, history, now)
	return p, ok, heldBack
}
