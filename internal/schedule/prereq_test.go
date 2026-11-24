package schedule

import (
	"testing"

	"github.com/crstead/conquerrency/internal/attempts"
)

// pre is c1 ← c2 ← c3 (each requires the one before) plus a free c4.
var pre = Curriculum{
	{ID: "c1", Exercises: []Exercise{{"c1-a", 1}, {"c1-b", 2}}},
	{ID: "c2", Requires: []string{"c1"}, Exercises: []Exercise{{"c2-a", 1}, {"c2-b", 2}}},
	{ID: "c3", Requires: []string{"c2"}, Exercises: []Exercise{{"c3-a", 1}}},
	{ID: "c4", Exercises: []Exercise{{"c4-a", 1}}},
}

// A new Concept waits until each of its Prerequisites has had a pass; the
// next one that qualifies comes first.
func TestNextSkipsConceptsWithUnmetPrerequisites(t *testing.T) {
	history := []attempts.Attempt{at(0, "c1", "c1-a", fail)} // started, no pass
	got, ok := Next(pre, history, on(0))
	if !ok || got.Concept != "c4" || got.Reason != NewConcept {
		t.Fatalf("got %+v, want new c4 (c2 needs a pass of c1)", got)
	}
	history = append(history, at(1, "c1", "c1-b", pass))
	if got, _ := Next(pre, history, on(1)); got.Concept != "c2" || got.Reason != NewConcept {
		t.Fatalf("after c1's pass: got %+v, want new c2", got)
	}
}

// Partly correct isn't a pass.
func TestPartlyDoesNotMeetAPrerequisite(t *testing.T) {
	history := []attempts.Attempt{at(0, "c1", "c1-a", partly), at(0, "c4", "c4-a", pass)}
	got, ok := Next(pre, history, on(0))
	if !ok || got.Concept != "c1" || got.Reason != UnmetPrerequisite {
		t.Fatalf("got %+v, want c1 again as an unmet Prerequisite", got)
	}
}

// With nothing due and no new Concept qualifying, the first unmet
// Prerequisite comes back.
func TestNextOffersTheFirstUnmetPrerequisite(t *testing.T) {
	history := []attempts.Attempt{at(0, "c1", "c1-a", fail), at(0, "c4", "c4-a", pass)}
	got, ok := Next(pre, history, on(0)) // c1 is due on day 1
	if !ok || got.Concept != "c1" || got.Reason != UnmetPrerequisite || got.For != "c2" {
		t.Fatalf("got %+v, want c1 as the unmet Prerequisite of c2", got)
	}
	if got.Exercise != "c1-b" {
		t.Errorf("exercise = %s, want c1-b: not the one just used", got.Exercise)
	}
	// A due Review still comes first.
	if got, _ := Next(pre, history, on(1)); got.Reason != DueReview || got.Concept != "c1" {
		t.Fatalf("day 1: got %+v, want c1's Review", got)
	}
}

// A pass from before the latest Reset doesn't count.
func TestResetUnmeetsAPrerequisite(t *testing.T) {
	history := []attempts.Attempt{
		at(0, "c1", "c1-a", pass),
		{Concept: "c1", Outcome: attempts.Reset, Ended: on(1)},
		at(1, "c1", "c1-b", fail),
		at(1, "c4", "c4-a", pass),
	}
	got, _ := Next(pre, history, on(1))
	if got.Concept != "c1" || got.Reason != UnmetPrerequisite {
		t.Fatalf("got %+v, want c1 again: its pass was before the Reset", got)
	}
}

func TestMet(t *testing.T) {
	history := []attempts.Attempt{at(0, "c1", "c1-a", pass), at(0, "c2", "c2-a", fail)}
	met := Met(history)
	if !met["c1"] || met["c2"] || met["c3"] {
		t.Fatalf("met = %v", met)
	}
}

// NextNew is the new Concept /next would start once no Review is due.
func TestNextNew(t *testing.T) {
	if id, ok := NextNew(pre, nil); !ok || id != "c1" {
		t.Fatalf("NextNew = %q, %v; want c1", id, ok)
	}
	history := []attempts.Attempt{at(0, "c1", "c1-a", fail)}
	if id, _ := NextNew(pre, history); id != "c4" {
		t.Fatalf("NextNew = %q, want c4", id)
	}
	history = append(history, at(0, "c4", "c4-a", pass))
	if id, ok := NextNew(pre, history); ok {
		t.Fatalf("NextNew = %q, want none", id)
	}
}

// /practice overrides Prerequisites.
func TestPracticeIgnoresPrerequisites(t *testing.T) {
	got, ok := NextIn(pre, nil, on(0), []string{"c3"})
	if !ok || got.Concept != "c3" || got.Reason != NewConcept {
		t.Fatalf("got %+v, want c3", got)
	}
}

// A Prerequisite with no exercises can't be passed, so it doesn't hold
// anything back.
func TestPrerequisiteWithoutExercisesIsMet(t *testing.T) {
	c := Curriculum{{ID: "c0"}, {ID: "c1", Requires: []string{"c0"}, Exercises: []Exercise{{"c1-a", 1}}}}
	if got, _ := Next(c, nil, on(0)); got.Concept != "c1" || got.Reason != NewConcept {
		t.Fatalf("got %+v, want new c1", got)
	}
}
