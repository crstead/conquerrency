package shell

import (
	"strings"
	"testing"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/schedule"
)

const seedConcept = "buffered-vs-unbuffered"

// record records a graded Attempt at a seed exercise, as if just done.
func (e *env) record(o attempts.Outcome) {
	e.t.Helper()
	ex := e.cat.ForConcept(seedConcept)[0]
	if err := e.log.Append(attempts.Attempt{Exercise: ex.ID, Concept: seedConcept, Outcome: o,
		Started: e.now.Add(-time.Hour), Ended: e.now.Add(-time.Hour)}); err != nil {
		e.t.Fatal(err)
	}
}

func TestResetAsksFirstAndKeepsTheHistory(t *testing.T) {
	e := newEnv(t)
	e.must("/reset", "Usage: /reset <concept>")
	e.must("/reset nothing-like-this", "No Concept matches")
	e.must("/reset "+seedConcept, "nothing to reset")
	if e.s.Prompt() != "conq> " {
		t.Fatalf("prompt %q after nothing to reset", e.s.Prompt())
	}

	e.record(attempts.Fail)
	e.record(attempts.Pass) // Mastery 2
	e.must("/reset buffered", "Reset Buffered vs unbuffered blocking: Mastery ●●○○○ 2/5 goes back to not started; your history is kept.", "[y]es / [n]o")
	if p := e.s.Prompt(); p != resetPrompt {
		t.Fatalf("prompt %q, want %q", p, resetPrompt)
	}
	if a := e.s.Actions(); len(a) != 2 || a[0].Line != "y" || a[1].Line != "n" {
		t.Fatalf("actions %+v, want y and n", a)
	}
	e.must("n", "Not reset")
	e.must("/reset "+seedConcept, "[y]es / [n]o")
	e.must("/next", "Not reset") // anything else cancels, and doesn't run
	if e.s.active != nil || len(e.attempts()) != 2 {
		t.Fatal("a cancelled reset changed something")
	}

	e.must("/reset "+seedConcept, "[y]es / [n]o")
	e.must("y", "Buffered vs unbuffered blocking is not started again")
	all := e.attempts()
	if len(all) != 3 || all[2].Outcome != attempts.Reset || all[2].Concept != seedConcept || !all[2].Ended.Equal(e.now) {
		t.Fatalf("log %+v, want the two Attempts then a reset marker", all)
	}
	if _, started := schedule.Masteries(all)[seedConcept]; started {
		t.Fatal("still started after the reset")
	}
	e.must("/reset "+seedConcept, "nothing to reset")

	// History-based stats still count what came before; the marker
	// isn't an Attempt.
	if out := e.must("/stats", "No Concepts started yet (22 to go)", "Most missed Concepts", "1 of the last 2 Attempts failed"); strings.Contains(out, "first exercise") {
		t.Error("/stats calls the next exercise the first, after a reset")
	}
	if o := e.s.overview(); o != "22 of 22 Concepts not started." {
		t.Errorf("overview %q", o)
	}
	e.do("/next")
	if e.s.active == nil || e.s.active.ex.Concept != seedConcept {
		t.Fatal("/next doesn't bring the reset Concept back as new")
	}
	e.mustCard("Mastery not set yet")
}

func TestResetRefusedWhileAnExerciseIsActive(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.must("/reset "+seedConcept, "still active")
	if e.s.Prompt() == resetPrompt {
		t.Fatal("asked to confirm with an exercise active")
	}
}

func TestResetRefusedWhileARepIsActive(t *testing.T) {
	e := drillEnv(t)
	e.record(attempts.Pass)
	e.do("/drill")
	if e.s.rep == nil {
		t.Fatal("no Rep")
	}
	e.must("/reset "+seedConcept, "Rep")
	if e.s.Prompt() == resetPrompt {
		t.Fatal("asked to confirm with a Rep active")
	}
}

func TestResetCompletesStartedConcepts(t *testing.T) {
	e := newEnv(t)
	if got := e.s.argChoices("/reset", ""); len(got) != 0 {
		t.Fatalf("nothing started: got %v", got)
	}
	e.record(attempts.Pass)
	got := e.s.argChoices("/reset", "bufunb")
	if len(got) != 1 || got[0].name != "/reset "+seedConcept {
		t.Fatalf("got %v, want just the started Concept", got)
	}
	if got := e.s.argChoices("/reset", "closing"); len(got) != 0 {
		t.Errorf("a Concept not started: got %v", got)
	}
}

func TestResetConfirmationPlaceholder(t *testing.T) {
	e := newEnv(t)
	e.record(attempts.Pass)
	u := newTUI(t, e)
	u.send("/reset " + seedConcept)
	if p := u.m.input.Placeholder; p != "type y to reset, anything else cancels" {
		t.Errorf("placeholder %q", p)
	}
}
