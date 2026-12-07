package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pauseForDrill opens the exercise /next offers, writes into it and tells
// the Tutor something, then leaves it for a Drill picked on the map. It
// returns the exercise's id and the file written.
func pauseForDrill(t *testing.T, e *env, u *tui) (id, file string) {
	t.Helper()
	u.send("/next")
	id = e.s.active.ex.ID
	file = filepath.Join(e.s.active.dir, "my-notes.go")
	if err := os.WriteFile(file, []byte("package main\n// half done\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.do("my reasoning so far")
	u.send("/map")
	u.key(keyRight)
	u.key(keyEnter)
	u.key(keyEnter)
	if e.s.paused == nil || e.s.paused.ex.ID != id || e.s.rep == nil {
		t.Fatalf("%s wasn't paused for a Rep", id)
	}
	return id, file
}

// /next after a pause comes back to the same exercise, its code and chat
// as you left them, and nothing was recorded for it.
func TestNextComesBackToThePausedExercise(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	id, file := pauseForDrill(t, e, u)
	out := e.do("/next")
	if e.s.active == nil || e.s.active.ex.ID != id {
		t.Fatalf("/next didn't come back to %s:\n%s", id, out)
	}
	if e.s.paused != nil {
		t.Error("the exercise is still marked paused")
	}
	if !strings.Contains(out, "Paused · started") {
		t.Errorf("the card doesn't say it was paused:\n%s", out)
	}
	if data, err := os.ReadFile(file); err != nil || !strings.Contains(string(data), "half done") {
		t.Errorf("the code wasn't kept: %v", err)
	}
	if !e.s.hasReasoning() {
		t.Error("the chat wasn't kept")
	}
	if skipped(t, e, id) {
		t.Errorf("%s was recorded as a skip", id)
	}
}

// A paused exercise is kept across a restart, and doesn't open by itself:
// /next comes back to it.
func TestPausedExerciseSurvivesRestart(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	id, _ := pauseForDrill(t, e, u)
	e.do("/quit")
	e.s = e.open()
	if e.s.active != nil {
		t.Fatal("the paused exercise opened by itself")
	}
	if e.s.paused == nil || e.s.paused.ex.ID != id {
		t.Fatalf("%s isn't paused after a restart", id)
	}
	e.do("/next")
	if e.s.active == nil || e.s.active.ex.ID != id {
		t.Fatalf("/next didn't come back to %s", id)
	}
}

// The overview and the map say an exercise is paused.
func TestPausedExerciseIsShown(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	id, _ := pauseForDrill(t, e, u)
	if o := e.s.overview(); !strings.Contains(o, "An exercise is paused (/next comes back to it)") {
		t.Errorf("the overview doesn't say so: %q", o)
	}
	u.send("/map")
	k, _ := e.cat.Concept(e.s.paused.ex.Concept)
	if head := u.mapHead(); !strings.Contains(head, "Paused: Exercise - "+k.Title+" · /next comes back to it") {
		t.Errorf("the map doesn't say %s is paused:\n%s", id, head)
	}
}

// /resume with nothing else open comes back to the paused exercise too.
func TestResumeComesBackToThePausedExercise(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	id, _ := pauseForDrill(t, e, u)
	e.do("/giveup")
	e.s.nextRep = nil // as if the Drill session had ended
	e.do("/resume")
	if e.s.active == nil || e.s.active.ex.ID != id {
		t.Fatalf("/resume didn't come back to %s", id)
	}
}

// Practising the paused exercise's own Concept from the map, when the
// pick is that very exercise, resumes it rather than failing to make its
// workspace again.
func TestPickOfThePausedExerciseResumesIt(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.send("/next")
	id, concept := e.s.active.ex.ID, e.s.active.ex.Concept
	u.send("/map")
	e.s.mapState.selected = concept
	u.key(keyEnter)
	u.key(keyEnter)
	if strings.Contains(u.transcript(), "Can't create the workspace") {
		t.Fatalf("the pick failed:\n%s", u.transcript())
	}
	if e.s.active == nil {
		t.Fatal("nothing is open after the pick")
	}
	if e.s.active.ex.ID == id && e.s.paused != nil {
		t.Errorf("%s is both open and paused", id)
	}
}
