package schedule

import (
	"slices"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
)

// Kata is what the scheduler needs to know about a Kata.
type Kata struct {
	ID       string
	Concepts []string // Concept tags
}

// KataStatus is where a Kata stands.
type KataStatus int

const (
	KataNotStarted KataStatus = iota
	KataLearning              // being learned: offered in Warm-ups until Fluent
	KataFluent                // learned: back only for maintenance
)

func (s KataStatus) String() string {
	switch s {
	case KataLearning:
		return "learning"
	case KataFluent:
		return "fluent"
	}
	return "not started"
}

const (
	// FluentDays is how many different days need a Clean rep for Fluency.
	FluentDays = 3
	// MaxLearning is how many non-fluent Katas are introduced at once.
	MaxLearning = 2
)

// MaintenanceIntervals are the days from becoming Fluent to the first
// maintenance Rep, and from each clean maintenance Rep to the next; the
// last one repeats.
var MaintenanceIntervals = []int{7, 21, 60}

// KataState is a Kata's state, derived from its Reps. Skips count for
// nothing at all.
type KataState struct {
	ID     string
	Status KataStatus
	Reps   int       // Reps that weren't skipped
	Last   time.Time // end of the last Rep that wasn't skipped
	// CleanDays is the number of different days with a Clean rep since the
	// Kata last went into play.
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

// DueAt reports whether a Fluent Kata is due for maintenance at now.
func (s KataState) DueAt(now time.Time) bool {
	return s.Status == KataFluent && !now.Before(s.Due)
}

// KataStates replays the Reps into a state per Kata, in the given order
// (katas.toml order). Calendar days are in loc.
//
// A Kata is Fluent after Clean reps on FluentDays different days, or at
// once if its very first Rep is clean. A maintenance Rep (any Rep of a
// Fluent Kata) that's clean moves the next one further out; one that isn't
// returns the Kata to play, where it needs Clean reps on FluentDays days
// again. Started Katas that aren't Fluent are learning; then, while fewer
// than MaxLearning are, the first Katas not started yet are learning too.
func KataStates(katas []Kata, reps []attempts.Rep, loc *time.Location) []KataState {
	byID := map[string]*KataState{}
	days := map[string]map[time.Time]bool{} // clean days since going into play
	for _, r := range reps {
		if r.Outcome == attempts.Skip {
			continue
		}
		s := byID[r.Kata]
		if s == nil {
			s = &KataState{ID: r.Kata}
			byID[r.Kata] = s
		}
		first := s.Reps == 0
		s.Reps++
		s.Last = r.Ended
		s.Passed = s.Passed || r.Outcome == attempts.Pass
		s.Seen = s.Seen || r.Outcome == attempts.Pass || r.Outcome == attempts.GiveUp
		clean := r.Clean && r.Outcome == attempts.Pass

		if s.Status == KataFluent {
			if clean {
				s.level = min(s.level+1, len(MaintenanceIntervals)-1)
				s.Since = r.Ended
			} else {
				s.Status, s.level, s.Since, s.CleanDays = KataLearning, 0, time.Time{}, 0
				days[r.Kata] = nil
			}
			continue
		}
		s.Status = KataLearning
		if clean {
			if days[r.Kata] == nil {
				days[r.Kata] = map[time.Time]bool{}
			}
			days[r.Kata][startOfDay(r.Ended, loc)] = true
		}
		s.CleanDays = len(days[r.Kata])
		if first && clean || s.CleanDays >= FluentDays {
			s.Status, s.level, s.Since = KataFluent, 0, r.Ended
		}
	}

	out := make([]KataState, len(katas))
	learning := 0
	for i, k := range katas {
		if s := byID[k.ID]; s != nil {
			out[i] = *s
		} else {
			out[i] = KataState{ID: k.ID}
		}
		switch out[i].Status {
		case KataFluent:
			out[i].CleanDays = 0
			out[i].Due = startOfDay(out[i].Since, loc).AddDate(0, 0, MaintenanceIntervals[out[i].level])
		case KataLearning:
			learning++
		}
	}
	for i := range out {
		if learning >= MaxLearning {
			break
		}
		if out[i].Status == KataNotStarted {
			out[i].Status = KataLearning
			learning++
		}
	}
	return out
}

func startOfDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// RepPick is a Kata for a Rep in a Warm-up.
type RepPick struct {
	Kata        string
	Maintenance bool // a Fluent Kata due for maintenance
}

// WarmUpSize is how many Reps a Warm-up has.
const WarmUpSize = 2

// WarmUp picks the Reps of a Warm-up at now, in the order to do them: an
// in-play Kata, then a Fluent one due for maintenance; failing that, other
// in-play Katas, then other due ones; fewer if there are fewer. In-play
// Katas go least recently practised first, due ones most overdue first,
// ties in list order.
func WarmUp(states []KataState, now time.Time) []RepPick {
	var play, due []KataState
	for _, s := range states {
		switch {
		case s.Status == KataLearning:
			play = append(play, s)
		case s.DueAt(now):
			due = append(due, s)
		}
	}
	slices.SortStableFunc(play, func(a, b KataState) int { return a.Last.Compare(b.Last) })
	slices.SortStableFunc(due, func(a, b KataState) int { return a.Due.Compare(b.Due) })

	var out []RepPick
	add := func(ss []KataState, n int) []KataState {
		for len(out) < WarmUpSize && n > 0 && len(ss) > 0 {
			out = append(out, RepPick{Kata: ss[0].ID, Maintenance: ss[0].Status == KataFluent})
			ss, n = ss[1:], n-1
		}
		return ss
	}
	play = add(play, 1)
	due = add(due, 1)
	add(play, WarmUpSize)
	add(due, WarmUpSize)
	return out
}

// HeldConcepts maps each Concept with a tagged Kata that isn't Fluent to
// those Katas, in list order. /next doesn't start such a Concept yet.
func HeldConcepts(katas []Kata, states []KataState) map[string][]string {
	out := map[string][]string{}
	for i, k := range katas {
		if states[i].Status == KataFluent {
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
