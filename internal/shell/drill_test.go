package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
)

// drillEnv is an env whose catalog has the seed exercises, ping-all-hosts
// (a Concept the first Drills are tagged with) and the Drills.
func drillEnv(t *testing.T) *env {
	e := newEnv(t)
	e.cat = catalogOf(t, "exercises/enqueue-all/", "exercises/request-reply/", "exercises/ping-all-hosts/", "katas/")
	os.Remove(e.stamp) // newEnv's session doesn't count
	e.s = e.open()
	return e
}

// solve writes the Canonical version of the active Drill into its workspace.
func (e *env) solve() {
	e.t.Helper()
	r := e.s.rep
	for name, data := range r.k.Canonical {
		if err := os.WriteFile(filepath.Join(r.dir, name), data, 0o644); err != nil {
			e.t.Fatal(err)
		}
	}
}

func (e *env) reps() []attempts.Rep {
	e.t.Helper()
	all, err := e.log.Reps()
	if err != nil {
		e.t.Fatal(err)
	}
	return all
}

func TestDrillSessionWithoutDrills(t *testing.T) {
	e := newEnv(t)
	e.must("/drill", "no Drills yet")
}

// /drill replaced /warmup, which is gone.
func TestWarmupIsGone(t *testing.T) {
	e := drillEnv(t)
	e.must("/warmup", "Unknown command /warmup")
	if e.s.rep != nil {
		t.Error("/warmup started a Rep")
	}
}

// Wherever a Drill's title shows, its id follows in brackets, so the ids
// /map lists can be matched to it.
func TestDrillCardShowsTitleAndID(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	e.mustCard("Start N goroutines and wait for them (wait-for-all)")
	if title, _, _ := e.s.Chat(); title != "Start N goroutines and wait for them (wait-for-all)" {
		t.Errorf("chat title = %q", title)
	}
	if s := e.s.Summary(); !strings.Contains(s, "Drill Start N goroutines and wait for them (wait-for-all) (") {
		t.Errorf("summary = %q", s)
	}
	e.solve()
	e.must("/check", "Recorded. Start N goroutines and wait for them (wait-for-all):")
}

func TestDrillSessionEndToEnd(t *testing.T) {
	e := drillEnv(t)
	out := e.must("/drill", "Drill · Start N goroutines and wait for them (wait-for-all)", "Rep 1 of 2",
		"first Rep: a clean one makes it fluent at once", "Concepts: WaitGroup fan-in with close", "YOUR TASK", "HOW TO FINISH", "No tests are provided")
	if strings.Contains(out, "one after the other") {
		t.Error("/drill says more than the card, before it")
	}
	if strings.Contains(out, "sync.WaitGroup\n") || strings.Contains(out, "CANONICAL") {
		t.Fatalf("the Canonical version showed before the first pass:\n%s", out)
	}
	if p := e.s.Prompt(); p != "drill/wait-for-all> " {
		t.Errorf("prompt = %q", p)
	}
	ws := filepath.Join(e.root, "wait-for-all")
	entries, _ := os.ReadDir(ws)
	for _, d := range entries {
		if strings.HasSuffix(d.Name(), "_test.go") {
			t.Errorf("workspace has a test: %s", d.Name())
		}
	}
	e.must("/verdict", "no Verdict")
	e.must("/next", "The Drill session comes first")
	e.must("/run", "It builds. There are no tests")
	e.must("/check", "✗", "Running checks: race detector, ")
	if _, err := os.Stat(filepath.Join(ws, ".conq", "last-check.log")); err != nil {
		t.Errorf("no check log: %v", err)
	}
	e.solve()
	// The page is about the Rep just done; the next one waits behind Esc.
	out = e.must("/check", "✓ all checks passed", "Passed, not clean: 1 /check(s) failed first",
		"Your first pass", "CANONICAL VERSION", "NOTES", "learning, clean on 0 of 3 days",
		"Next: Rep 2 of 2. Esc opens it.")
	if strings.Contains(out, "Drill · Start N goroutines and wait, with WaitGroup.Go (wait-for-all-go)") {
		t.Error("the next Rep's card follows the results")
	}
	e.mustCard("Drill · Start N goroutines and wait, with WaitGroup.Go (wait-for-all-go)", "Rep 2 of 2")
	if _, err := os.Stat(ws); !os.IsNotExist(err) {
		t.Error("first Rep's workspace not deleted")
	}
	e.must("/giveup", "CANONICAL VERSION", "Drill session done")
	if e.s.rep != nil {
		t.Fatal("Rep still active")
	}
	reps := e.reps()
	if len(reps) != 2 {
		t.Fatalf("reps = %+v", reps)
	}
	if r := reps[0]; r.Drill != "wait-for-all" || r.Outcome != attempts.Pass || r.Clean || r.Checks != 2 || r.Maintenance {
		t.Errorf("first rep = %+v", r)
	}
	if r := reps[1]; r.Drill != "wait-for-all-go" || r.Outcome != attempts.GiveUp || r.Clean {
		t.Errorf("second rep = %+v", r)
	}
	e.must("/stats", fmt.Sprintf("Drills: 0 fluent · 2 learning · %d not started · 0 due for maintenance", len(e.cat.Drills)-2))
}

func TestCleanFirstRepIsFluentAndMaintenanceComesBack(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	e.solve()
	e.must("/check", "Clean rep", "fluent now; maintenance Tue 24 Nov (in 7 days)", "Rep 2 of 2")
	e.do("/skip")
	if r := e.reps()[0]; !r.Clean || r.Checks != 1 {
		t.Fatalf("rep = %+v", r)
	}
	if len(e.reps()) != 2 || e.reps()[1].Outcome != attempts.Skip {
		t.Fatalf("reps = %+v", e.reps())
	}
	// A week later it's due: one in-play Drill, then the maintenance Rep.
	e.now = now.AddDate(0, 0, 7)
	e.must("/drill", "Start N goroutines and wait, with WaitGroup.Go (wait-for-all-go)", "Rep 1 of 2")
	e.do("/skip")
	if !strings.Contains(e.s.Prompt(), "wait-for-all>") {
		t.Fatalf("second Rep = %q, want the due Drill", e.s.Prompt())
	}
	e.mustCard("Fluent · maintenance Rep")
	e.do("/giveup")
	if r := e.reps()[3]; !r.Maintenance || r.Clean {
		t.Fatalf("maintenance rep = %+v", r)
	}
	e.must("/stats", "Drills: 0 fluent · 2 learning")
}

func TestReference(t *testing.T) {
	e := drillEnv(t)
	e.must("/reference", "No Drill to show yet")
	e.do("/drill")
	e.must("/reference", "shows once you've passed it or given up")
	e.do("/giveup")
	e.must("/reference", "WaitGroup.Go (wait-for-all-go) shows once you've passed it or given up") // the second Rep's Drill
	e.do("/giveup")
	e.must("/reference", "Start N goroutines and wait, with WaitGroup.Go (wait-for-all-go)", "CANONICAL VERSION")
}

func TestReferenceDuringARepMakesItNotClean(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	e.do("/giveup") // seen now
	e.do("/giveup")
	e.now = now.AddDate(0, 0, 1)
	e.do("/drill") // wait-for-all again: practised least recently
	if !strings.Contains(e.s.Prompt(), "wait-for-all>") {
		t.Fatalf("prompt = %q", e.s.Prompt())
	}
	e.must("/reference", "won't be clean", "CANONICAL VERSION")
	e.solve()
	e.must("/check", "Passed, not clean: you looked at the Canonical version")
}

func TestDrillSessionAndExercisesExclude(t *testing.T) {
	e := drillEnv(t)
	e.do("/next")
	e.must("/drill", "enqueue-all is still active")
	e.abandon()
	e.do("/drill")
	e.must("/next", "The Drill session comes first")
	e.must("/practice channels", "The Drill session comes first")
}

func TestTutorMessageMakesTheRepNotClean(t *testing.T) {
	b := &scripted{replies: []string{"Where does Add go?"}}
	e := drillEnv(t)
	e.b = b
	e.s = e.open()
	e.do("/drill")
	e.must("how do I wait?", "won't be clean", "tutor: Where does Add go?")
	if !strings.Contains(b.prompts[0], "package runall") {
		t.Error("the message didn't carry the workspace code")
	}
	e.solve()
	e.must("/check", "Passed, not clean: you asked the Tutor")
	if r := e.reps()[0]; r.Clean || !r.Tutored {
		t.Fatalf("rep = %+v", r)
	}
}

func TestNoTutorMessageDuringARepSendsNothing(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	e.must("help?", "nothing was sent")
	e.solve()
	e.must("/check", "Clean rep")
}

func TestRepResumesInNewSession(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	e.do("/check")
	e.s = e.open()
	if p := e.s.Prompt(); p != "drill/wait-for-all> " {
		t.Fatalf("prompt = %q", p)
	}
	var b strings.Builder
	e.s.Resumed(&b)
	if !strings.Contains(b.String(), "Resumed") || !strings.Contains(b.String(), "Rep 1 of 2") {
		t.Errorf("resumed:\n%s", b.String())
	}
	e.solve()
	e.must("/check", "Passed, not clean", "Rep 2 of 2") // the failed /check counts after resuming
}

func TestNextHoldsBackConceptsUntilTheirDrillsAreFluent(t *testing.T) {
	e := drillEnv(t)
	e.do("/next") // enqueue-all: its Concept isn't tagged
	e.do("/giveup")
	e.must("/next", "WaitGroup fan-in with close waits until its Drills are fluent",
		"Start N goroutines and wait for them (wait-for-all); Start N goroutines and wait, with WaitGroup.Go (wait-for-all-go)", "/drill")
	if e.s.active != nil {
		t.Fatal("started a held-back Concept")
	}
	e.must("/practice waitgroup-fan-in", "Ping every host") // /practice ignores holds
	e.abandon()
	// Fluent Drills release the Concept.
	e.do("/drill")
	e.solve()
	e.do("/check")
	e.solve()
	e.do("/check")
	e.must("/next", "Ping every host")
}

func TestDrillSessionHintOnTheDaysFirstSession(t *testing.T) {
	e := drillEnv(t) // this session was the day's first
	var b strings.Builder
	e.s.Resumed(&b)
	if !strings.Contains(b.String(), "2 Drills ready · /drill") {
		t.Errorf("first session:\n%s", b.String())
	}
	e.s = e.open()
	b.Reset()
	e.s.Resumed(&b)
	if strings.Contains(b.String(), "Drills ready") {
		t.Errorf("second session of the day:\n%s", b.String())
	}
	e.now = now.Add(24 * time.Hour)
	e.s = e.open()
	b.Reset()
	e.s.Resumed(&b)
	if !strings.Contains(b.String(), "2 Drills ready") {
		t.Errorf("next day:\n%s", b.String())
	}
}

func TestDrillActions(t *testing.T) {
	e := drillEnv(t)
	if a := e.s.Actions(); a[0].Line != "/drill" {
		t.Errorf("idle actions start with %q, want /drill", a[0].Line)
	}
	e.do("/drill")
	if a := e.s.Actions(); a[0].Line != "/check" {
		t.Errorf("Rep actions start with %q, want /check", a[0].Line)
	}
}
