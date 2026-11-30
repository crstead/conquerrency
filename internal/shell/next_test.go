package shell

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/crstead/conquerrency/internal/attempts"
)

// prereqEnv has exercises for buffered-vs-unbuffered, close-and-range
// (which requires it), waitgroup-fan-in (which requires close-and-range)
// and race-shared-state (which requires buffered-vs-unbuffered), and the
// Drills.
func prereqEnv(t *testing.T) *env {
	e := newEnv(t)
	e.cat = catalogOf(t, "exercises/enqueue-all/", "exercises/ready-latch/", "exercises/ping-all-hosts/",
		"exercises/any-service-down/", "drills/")
	os.Remove(e.stamp)
	e.s = e.open()
	return e
}

// activeConcept is the Concept of the active exercise.
func (e *env) activeConcept() string {
	e.t.Helper()
	if e.s.active == nil {
		e.t.Fatal("no active exercise")
	}
	return e.s.active.ex.Concept
}

// pass records a pass of the Concept, as if graded.
func (e *env) pass(concept string) {
	e.t.Helper()
	ex := e.cat.ForConcept(concept)[0]
	if err := e.log.Append(attempts.Attempt{Exercise: ex.ID, Concept: concept, Outcome: attempts.Pass, Started: e.now, Ended: e.now}); err != nil {
		e.t.Fatal(err)
	}
}

// /next offers a new Concept only once its Prerequisites have had a pass;
// with nothing else to do it offers the first unmet Prerequisite again.
func TestNextWaitsForPrerequisites(t *testing.T) {
	e := prereqEnv(t)
	e.do("/next")
	if c := e.activeConcept(); c != "buffered-vs-unbuffered" {
		t.Fatalf("first Concept = %s", c)
	}
	e.do("/giveup")
	// Every other Concept waits on a pass of the first.
	out := e.must("/next", "Prerequisite", "Closing and ranging over channels needs a pass of Buffered vs unbuffered blocking first.")
	if c := e.activeConcept(); c != "buffered-vs-unbuffered" {
		t.Fatalf("third Concept = %s, want the unmet Prerequisite", c)
	}
	if strings.Contains(out, "Nothing is due") {
		t.Errorf("said nothing to do:\n%s", out)
	}
	e.abandon()
	e.pass("buffered-vs-unbuffered")
	e.do("/next")
	if c := e.activeConcept(); c != "close-and-range" {
		t.Fatalf("after a pass, Concept = %s, want close-and-range", c)
	}
	e.do("/giveup")
	e.do("/next") // waitgroup-fan-in waits on a pass of close-and-range
	if c := e.activeConcept(); c != "race-shared-state" {
		t.Fatalf("next Concept = %s, want the first with its Prerequisites met", c)
	}
	e.abandon()
	e.must("/practice waitgroup-fan-in", "Ping every host") // /practice overrides Prerequisites
}

// Drill tags hold nothing back; /next names the next new Concept's Drills
// that aren't fluent and suggests /drill.
func TestNextHintsAtTheNextConceptsDrills(t *testing.T) {
	e := drillEnv(t)
	e.do("/next") // enqueue-all: its Concept isn't tagged
	e.do("/giveup")
	out := e.must("/next", "Ping every host", "/drill")
	var tagged []string
	for _, d := range e.cat.Drills {
		if slices.Contains(d.Concepts, "waitgroup-fan-in") {
			tagged = append(tagged, d.ID)
			if !strings.Contains(out, d.Title+" ("+d.ID+")") {
				t.Errorf("the hint doesn't name %s as Title (id):\n%s", d.ID, out)
			}
		}
	}
	if len(tagged) == 0 {
		t.Fatal("no Drills tagged with waitgroup-fan-in")
	}
	if strings.Contains(out, "waits until") {
		t.Errorf("still holds the Concept back:\n%s", out)
	}
	// Fluent Drills aren't named.
	e.abandon()
	for _, id := range tagged {
		if err := e.log.AppendRep(attempts.Rep{Drill: id, Outcome: attempts.Pass, Clean: true, Started: e.now, Ended: e.now}); err != nil {
			t.Fatal(err)
		}
	}
	out = e.must("/next", "Ping every host")
	if strings.Contains(out, "/drill") {
		t.Errorf("hint with every tagged Drill fluent:\n%s", out)
	}
}
