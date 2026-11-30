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

// FluentDays is how many different days need a Clean rep for Fluency.
const FluentDays = 3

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
// (drills.toml order). Calendar days are in loc.
//
// A Drill is Fluent after Clean reps on FluentDays different days, or at
// once if its very first Rep is clean. A maintenance Rep (any Rep of a
// Fluent Drill) that's clean moves the next one further out, at most once
// a day; one that isn't returns the Drill to play, where it needs Clean
// reps on FluentDays days again. Started Drills that aren't Fluent are learning, however many.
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
			switch {
			case clean && startOfDay(r.Ended, loc).Equal(startOfDay(s.Since, loc)):
				// At most one clean Rep a day counts: a second one the
				// same day (a Drill picked by hand) changes nothing.
			case clean:
				s.level = min(s.level+1, len(MaintenanceIntervals)-1)
				s.Since = r.Ended
			default:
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
	for i, k := range drills {
		if s := byID[k.ID]; s != nil {
			out[i] = *s
		} else {
			out[i] = DrillState{ID: k.ID}
		}
		if out[i].Status == DrillFluent {
			out[i].CleanDays = 0
			out[i].Due = startOfDay(out[i].Since, loc).AddDate(0, 0, MaintenanceIntervals[out[i].level])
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

// DrillSession lists the Drills a Drill session offers at now, in the
// order to do them: Fluent ones due for maintenance (most overdue first),
// then learning ones (least recently practised first), then new ones
// (those tagged with concept, the next new Concept, first), ties in list
// order. A Drill that has had a Rep today isn't offered again: a second
// Rep the same day doesn't help Fluency. Nor is one skipped today at or
// after since (a session that re-offers the day's skipped Drills passes
// its own start), unless the skip was a switch to another Drill: that
// isn't declining it. Calendar days are in now's location.
func DrillSession(drills []Drill, states []DrillState, reps []attempts.Rep, now, since time.Time, concept string) []RepPick {
	today := startOfDay(now, now.Location())
	skipped := map[string]bool{}
	for _, r := range reps {
		if r.Outcome == attempts.Skip && !r.Switched && !r.Ended.Before(today) && !r.Ended.Before(since) {
			skipped[r.Drill] = true
		}
	}
	var due, play, tagged, fresh []DrillState
	for i, s := range states {
		if skipped[s.ID] || !s.Last.Before(today) {
			continue
		}
		switch {
		case s.DueAt(now):
			due = append(due, s)
		case s.Status == DrillLearning:
			play = append(play, s)
		case s.Status == DrillNotStarted && concept != "" && slices.Contains(drills[i].Concepts, concept):
			tagged = append(tagged, s)
		case s.Status == DrillNotStarted:
			fresh = append(fresh, s)
		}
	}
	slices.SortStableFunc(due, func(a, b DrillState) int { return a.Due.Compare(b.Due) })
	slices.SortStableFunc(play, func(a, b DrillState) int { return a.Last.Compare(b.Last) })
	var out []RepPick
	for _, s := range slices.Concat(due, play, tagged, fresh) {
		out = append(out, RepPick{Drill: s.ID, Maintenance: s.Status == DrillFluent})
	}
	return out
}

// UnfluentTagged lists the Drills tagged with the Concept that aren't
// Fluent, in list order. Tags only hint (ADR 0007): /next names these.
func UnfluentTagged(drills []Drill, states []DrillState, concept string) []string {
	var out []string
	for i, d := range drills {
		if states[i].Status != DrillFluent && slices.Contains(d.Concepts, concept) {
			out = append(out, d.ID)
		}
	}
	return out
}
