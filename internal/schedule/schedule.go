// Package schedule decides what to practise next: a Mastery per Concept
// (its Leitner box), due Reviews, exercise rotation and curriculum order
// (ADR 0002). It's pure: everything is derived from the Attempt history and
// the time passed in.
package schedule

import (
	"slices"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
)

// MaxMastery is the highest Mastery.
const MaxMastery = 5

// State is where a started Concept sits in the schedule.
type State struct {
	Mastery int       // 1..MaxMastery
	Last    time.Time // end of the last Attempt that moved or kept the Mastery
}

// Intervals are the days until a Concept at each Mastery is due again.
var Intervals = [MaxMastery + 1]int{1: 1, 2: 3, 3: 7, 4: 16, 5: 35}

// Due is the start of the calendar day (in loc) on which the Concept is due
// for Review.
func (s State) Due(loc *time.Location) time.Time {
	y, m, d := s.Last.In(loc).Date()
	return time.Date(y, m, d+Intervals[s.Mastery], 0, 0, 0, 0, loc)
}

// Masteries replays the history into a State per started Concept. A Concept's
// first graded Attempt places it at Mastery 1 before applying the outcome; a
// Skip has no effect at all. A Reset makes the Concept not started again, so
// only the Attempts after its latest Reset count.
func Masteries(history []attempts.Attempt) map[string]State {
	out := map[string]State{}
	for _, a := range history {
		if a.Outcome == attempts.Reset {
			delete(out, a.Concept)
			continue
		}
		if !a.Outcome.Graded() {
			continue
		}
		s, ok := out[a.Concept]
		if !ok {
			s.Mastery = 1
		}
		switch a.Outcome {
		case attempts.Pass:
			s.Mastery = min(s.Mastery+1, MaxMastery)
		case attempts.Fail, attempts.GiveUp:
			s.Mastery = 1
		}
		s.Last = a.Ended
		out[a.Concept] = s
	}
	return out
}

// Exercise is what the scheduler needs to know about an exercise.
type Exercise struct {
	ID         string
	Difficulty int
}

// ConceptExercises is a Concept with its exercises.
type ConceptExercises struct {
	ID        string
	Exercises []Exercise
}

// Curriculum lists Concepts in curriculum order: prerequisites first.
type Curriculum []ConceptExercises

// Reason says why an exercise was picked.
type Reason string

const (
	DueReview  Reason = "review"
	NewConcept Reason = "new concept"
	Practice   Reason = "practice" // chosen by the learner, not yet due
)

// Pick is the exercise to practise next.
type Pick struct {
	Exercise string
	Concept  string
	Reason   Reason
}

// Next picks what to practise at time now. ok is false when nothing is due
// and every Concept has been started.
func Next(cur Curriculum, history []attempts.Attempt, now time.Time) (p Pick, ok bool) {
	masteries := Masteries(history)
	var review *ConceptExercises
	var reviewDue time.Time
	for i, c := range cur {
		s, started := masteries[c.ID]
		if !started || len(c.Exercises) == 0 {
			continue
		}
		due := s.Due(now.Location())
		if !now.Before(due) && (review == nil || due.Before(reviewDue)) {
			review, reviewDue = &cur[i], due
		}
	}
	if review != nil {
		return Pick{Exercise: choose(*review, masteries[review.ID].Mastery, history), Concept: review.ID, Reason: DueReview}, true
	}
	for _, c := range cur {
		if _, started := masteries[c.ID]; !started && len(c.Exercises) > 0 {
			return Pick{Exercise: choose(c, 1, history), Concept: c.ID, Reason: NewConcept}, true
		}
	}
	return Pick{}, false
}

// NextIn is Next restricted to the given Concepts, for /practice. When
// none of them is due or new, it picks the soonest due anyway.
func NextIn(cur Curriculum, history []attempts.Attempt, now time.Time, concepts []string) (Pick, bool) {
	var sub Curriculum
	for _, c := range cur {
		if slices.Contains(concepts, c.ID) && len(c.Exercises) > 0 {
			sub = append(sub, c)
		}
	}
	if p, ok := Next(sub, history, now); ok {
		return p, true
	}
	up := Upcoming(sub, history, now.Location())
	if len(up) == 0 {
		return Pick{}, false
	}
	i := slices.IndexFunc(sub, func(c ConceptExercises) bool { return c.ID == up[0].Concept })
	return Pick{Exercise: choose(sub[i], up[0].Mastery, history), Concept: up[0].Concept, Reason: Practice}, true
}

// targetDifficulty is the preferred Difficulty for a Concept at the given Mastery.
func targetDifficulty(mastery int) int {
	switch {
	case mastery <= 1:
		return 1
	case mastery <= 3:
		return 2
	default:
		return 3
	}
}

// choose picks an exercise of c for a Concept at the given Mastery: it
// leaves out the exercises used in the Concept's last ⌊n/2⌋ Attempts (Skips
// included), then prefers the Difficulty closest to the Mastery's target, then the least
// recently seen, then the lowest id. It sees the whole history, Resets or
// not, so a Concept started over gets exercises it hasn't seen recently.
func choose(c ConceptExercises, mastery int, history []attempts.Attempt) string {
	lastSeen := map[string]int{} // exercise → index in history; absent = never
	var used []string            // this Concept's exercises, oldest first
	for i, a := range history {
		if a.Concept == c.ID && a.Outcome != attempts.Reset {
			lastSeen[a.Exercise] = i
			used = append(used, a.Exercise)
		}
	}
	recent := map[string]bool{}
	for _, id := range used[max(len(used)-len(c.Exercises)/2, 0):] {
		recent[id] = true
	}
	seen := func(id string) int {
		if i, ok := lastSeen[id]; ok {
			return i
		}
		return -1
	}

	target := targetDifficulty(mastery)
	var best *Exercise
	for i, e := range c.Exercises {
		if recent[e.ID] {
			continue
		}
		if best == nil {
			best = &c.Exercises[i]
			continue
		}
		d, bd := abs(e.Difficulty-target), abs(best.Difficulty-target)
		switch {
		case d != bd:
			if d < bd {
				best = &c.Exercises[i]
			}
		case seen(e.ID) != seen(best.ID):
			if seen(e.ID) < seen(best.ID) {
				best = &c.Exercises[i]
			}
		case e.ID < best.ID:
			best = &c.Exercises[i]
		}
	}
	return best.ID
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Due is when a started Concept is next due for Review.
type Due struct {
	Concept string
	Mastery int
	At      time.Time // start of the due day
}

// Upcoming lists the started Concepts in the curriculum, soonest due first
// (ties in curriculum order). Dates are calendar days in loc.
func Upcoming(cur Curriculum, history []attempts.Attempt, loc *time.Location) []Due {
	masteries := Masteries(history)
	var out []Due
	for _, c := range cur {
		if s, ok := masteries[c.ID]; ok {
			out = append(out, Due{Concept: c.ID, Mastery: s.Mastery, At: s.Due(loc)})
		}
	}
	slices.SortStableFunc(out, func(a, b Due) int { return a.At.Compare(b.At) })
	return out
}
