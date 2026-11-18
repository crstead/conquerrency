package schedule

import (
	"testing"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
)

var day0 = time.Date(2026, 11, 17, 9, 0, 0, 0, time.UTC)

func on(day int) time.Time { return day0.AddDate(0, 0, day) }

// at records an Attempt at exercise ex of concept c ending on the given day.
func at(day int, c, ex string, o attempts.Outcome) attempts.Attempt {
	return attempts.Attempt{Exercise: ex, Concept: c, Outcome: o, Started: on(day), Ended: on(day)}
}

const (
	pass   = attempts.Pass
	partly = attempts.Partly
	fail   = attempts.Fail
	skip   = attempts.Skip
	giveUp = attempts.GiveUp
)

func TestStrengthAfterOutcomes(t *testing.T) {
	tests := []struct {
		name     string
		outcomes []attempts.Outcome
		want     int // 0 = not started
	}{
		{"first pass", []attempts.Outcome{pass}, 2},
		{"first partly correct", []attempts.Outcome{partly}, 1},
		{"first fail", []attempts.Outcome{fail}, 1},
		{"only skipped", []attempts.Outcome{skip}, 0},
		{"pass then partly stays", []attempts.Outcome{pass, partly}, 2},
		{"climbs one strength per pass", []attempts.Outcome{pass, pass, pass}, 4},
		{"tops out at strength 5", []attempts.Outcome{pass, pass, pass, pass, pass, pass}, 5},
		{"fail resets", []attempts.Outcome{pass, pass, pass, fail}, 1},
		{"give up resets", []attempts.Outcome{pass, pass, giveUp}, 1},
		{"skip changes nothing", []attempts.Outcome{pass, pass, skip}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var history []attempts.Attempt
			for i, o := range tt.outcomes {
				history = append(history, at(i, "c1", "c1-a", o))
			}
			got := Strengths(history)["c1"].Strength
			if got != tt.want {
				t.Fatalf("strength = %d, want %d", got, tt.want)
			}
		})
	}
}

// cur is a two-Concept curriculum with four exercises each, Difficulty 1–3.
var cur = Curriculum{
	{ID: "c1", Exercises: []Exercise{{"c1-a", 2}, {"c1-b", 1}, {"c1-c", 3}, {"c1-d", 2}}},
	{ID: "c2", Exercises: []Exercise{{"c2-a", 1}, {"c2-b", 2}, {"c2-c", 3}, {"c2-d", 1}}},
}

func TestNextStartsWithFirstConceptAtEasiestExercise(t *testing.T) {
	got, ok := Next(cur, nil, on(0))
	if !ok {
		t.Fatal("want a pick")
	}
	if got.Exercise != "c1-b" || got.Concept != "c1" || got.Reason != NewConcept {
		t.Fatalf("got %+v, want c1-b as a new concept", got)
	}
}

func TestNotYetDueConceptLeavesRoomForNewOne(t *testing.T) {
	history := []attempts.Attempt{at(0, "c1", "c1-b", pass)} // Strength 2: due on day 3
	got, _ := Next(cur, history, on(2))
	if got.Concept != "c2" || got.Reason != NewConcept {
		t.Fatalf("day 2: got %+v, want new concept c2", got)
	}
}

func TestDueReviewComesBeforeNewConcept(t *testing.T) {
	history := []attempts.Attempt{at(0, "c1", "c1-b", pass)} // Strength 2: due on day 3
	got, _ := Next(cur, history, on(3))
	if got.Concept != "c1" || got.Reason != DueReview {
		t.Fatalf("day 3: got %+v, want a review of c1", got)
	}
}

func TestDueDatesCountCalendarDays(t *testing.T) {
	late := at(0, "c1", "c1-b", fail) // Strength 1: due the next day
	late.Ended = time.Date(2026, 11, 17, 21, 0, 0, 0, time.UTC)
	nextMorning := time.Date(2026, 11, 18, 8, 0, 0, 0, time.UTC)
	got, _ := Next(cur, []attempts.Attempt{late}, nextMorning)
	if got.Concept != "c1" || got.Reason != DueReview {
		t.Fatalf("got %+v, want a review of c1 the next morning", got)
	}
}

func TestMostOverdueReviewFirst(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-b", pass), // Strength 2: due day 3
		at(0, "c2", "c2-a", fail), // Strength 1: due day 1, so more overdue
	}
	got, _ := Next(cur, history, on(5))
	if got.Concept != "c2" || got.Reason != DueReview {
		t.Fatalf("got %+v, want a review of c2 (4 days overdue vs 2)", got)
	}
}

func TestReviewAvoidsRecentlyUsedExercises(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-b", fail),
		at(1, "c1", "c1-a", pass), // Strength 2 (target Difficulty 2), due day 4
	}
	// c1-a and c1-b were the last 2 used; of c1-c (3) and c1-d (2), c1-d is
	// closer to the target.
	got, _ := Next(cur, history, on(4))
	if got.Exercise != "c1-d" {
		t.Fatalf("got %+v, want c1-d", got)
	}
}

func TestReviewTiesGoToLeastRecentlySeen(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-d", fail),
		at(1, "c1", "c1-a", fail),
		at(2, "c1", "c1-b", pass),
		at(3, "c1", "c1-c", pass), // Strength 3 (target 2), due day 10
	}
	// c1-a and c1-d are both Difficulty 2; c1-d was seen longer ago.
	got, _ := Next(cur, history, on(10))
	if got.Exercise != "c1-d" {
		t.Fatalf("got %+v, want c1-d", got)
	}
}

func TestHighStrengthPrefersHardExercises(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-b", pass),
		at(1, "c1", "c1-a", pass),
		at(2, "c1", "c1-d", pass), // Strength 4 (target 3), due day 18
	}
	got, _ := Next(cur, history, on(18))
	if got.Exercise != "c1-c" {
		t.Fatalf("got %+v, want c1-c (Difficulty 3)", got)
	}
}

func TestSkippedExerciseCountsAsRecentlySeen(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-a", fail),
		at(0, "c1", "c1-b", skip), // Strength 1 (target 1), due day 1
	}
	// c1-b is the only Difficulty 1 exercise, but it was just skipped.
	got, _ := Next(cur, history, on(1))
	if got.Exercise == "c1-b" || got.Exercise == "c1-a" {
		t.Fatalf("got %+v, want neither recently seen exercise", got)
	}
}

func TestSkippedNewConceptIsOfferedAgain(t *testing.T) {
	history := []attempts.Attempt{at(0, "c1", "c1-b", skip)}
	got, _ := Next(cur, history, on(0))
	if got.Concept != "c1" || got.Reason != NewConcept {
		t.Fatalf("got %+v, want c1 still offered as new", got)
	}
}

func TestNothingToDoWhenAllStartedAndNoneDue(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-b", pass), // due day 3
		at(0, "c2", "c2-a", pass), // due day 3
	}
	if got, ok := Next(cur, history, on(1)); ok {
		t.Fatalf("got %+v, want nothing to do", got)
	}
}

func TestUpcomingListsStartedConceptsBySoonestDue(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-b", pass), // Strength 2: due day 3
		at(1, "c2", "c2-a", fail), // Strength 1: due day 2
		at(1, "gone", "x", fail),  // no longer in the curriculum
	}
	got := Upcoming(cur, history, time.UTC)
	want := []Due{
		{Concept: "c2", Strength: 1, At: on(2).Truncate(24 * time.Hour)},
		{Concept: "c1", Strength: 2, At: on(3).Truncate(24 * time.Hour)},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestPracticeWithinSubset(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-b", pass), // Strength 2, due day 3
		at(0, "c2", "c2-a", fail), // Strength 1, due day 1
	}
	// Restricted to c1 before it's due: still practise it, as a Review
	// that isn't due yet, at its Strength's target Difficulty.
	got, ok := NextIn(cur, history, on(1), []string{"c1"})
	if !ok || got.Concept != "c1" || got.Reason != Practice || got.Exercise != "c1-a" {
		t.Fatalf("got %+v, want early practice of c1 with c1-a", got)
	}
	// Restricted to both: the due one wins.
	got, _ = NextIn(cur, history, on(1), []string{"c1", "c2"})
	if got.Concept != "c2" || got.Reason != DueReview {
		t.Fatalf("got %+v, want due review of c2", got)
	}
	// A not-yet-started Concept in the subset is offered as new.
	got, _ = NextIn(cur, []attempts.Attempt{at(0, "c1", "c1-b", pass)}, on(1), []string{"c1", "c2"})
	if got.Concept != "c2" || got.Reason != NewConcept {
		t.Fatalf("got %+v, want c2 as new", got)
	}
}
