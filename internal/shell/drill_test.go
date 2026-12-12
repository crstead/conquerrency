package shell

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"testing"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
)

// drillEnv is an env whose catalog has the seed exercises, ping-all-hosts
// (a Concept the first Drills are tagged with) and the Drills.
func drillEnv(t *testing.T) *env {
	e := newEnv(t)
	e.cat = catalogOf(t, "exercises/enqueue-all/", "exercises/request-reply/", "exercises/ping-all-hosts/", "drills/")
	// The first Concept's tagged Drills would open every Drill session;
	// without its tags, sessions here start in list order, at wait-for-all.
	for _, d := range e.cat.Drills {
		d.Concepts = slices.DeleteFunc(d.Concepts, func(c string) bool { return c == "buffered-vs-unbuffered" })
	}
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
	out := e.must("/drill", "Drill · Start N goroutines and wait for them (wait-for-all)", "Drill session · Rep 1",
		"New", "Concepts: WaitGroup fan-in with close", "YOUR TASK", "HOW TO FINISH", "No tests are provided")
	if strings.Contains(out, "one after the other") || strings.Contains(out, "Rep 1 of") {
		t.Error("/drill says more than the card, or counts the Reps")
	}
	if strings.Contains(out, "sync.WaitGroup\n") || strings.Contains(out, "CANONICAL") {
		t.Fatal("the Canonical version showed before the first pass")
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
	e.must("/drill", "You're in a Drill session already")
	e.must("/run", "It builds. There are no tests")
	e.must("/check", "✗", "Running checks: race detector, ")
	if _, err := os.Stat(filepath.Join(ws, ".conq", "last-check.log")); err != nil {
		t.Errorf("no check log: %v", err)
	}
	e.solve()
	// The page is about the Rep just done; the next one waits behind Esc.
	out = e.must("/check", "✓ all checks passed", "Passed, not clean: 1 /check(s) failed first",
		"Your first pass", "CANONICAL VERSION", "NOTES", "learning, clean on 0 of 3 days",
		"Next: Rep 2. /drill starts it")
	if strings.Contains(out, "Drill · Wait for N goroutines with WaitGroup.Go (wait-for-all-go)") {
		t.Error("the next Rep's card follows the results")
	}
	// /drill is the way on; /next isn't offered, since it ends the session.
	if !strings.Contains(out, "Next: Rep 2. /drill starts it.\n") || strings.Contains(out, "/next") {
		t.Errorf("the Rep's last line offers /next:\n%s", out[strings.LastIndex(out, "Next: Rep"):])
	}
	// The prompt stays on the Rep just done until /drill starts the next.
	if p := e.s.Prompt(); p != "drill/wait-for-all> " || e.s.rep != nil {
		t.Errorf("after the pass, prompt = %q, Rep = %v", p, e.s.rep)
	}
	if _, err := os.Stat(ws); !os.IsNotExist(err) {
		t.Error("first Rep's workspace not deleted")
	}
	// /resume has no card to go back to, so it points to /drill.
	e.must("/resume", "The Rep is done. /drill starts the next one.")
	if e.s.rep != nil {
		t.Fatal("/resume started the next Rep")
	}
	e.do("/drill")
	e.mustCard("Drill · Wait for N goroutines with WaitGroup.Go (wait-for-all-go)", "Rep 2")
	// Open-ended: a third Rep follows the second.
	e.must("/giveup", "CANONICAL VERSION", "Next: Rep 3. /drill starts it")
	if !e.s.RepWaiting() {
		t.Fatal("the Drill session stopped after two Reps")
	}
	e.do("/drill")
	e.mustCard("Rep 3")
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
	// No limit on learning Drills.
	e.do("/giveup")
	e.must("/stats", fmt.Sprintf("0 of %d fluent · 3 learning", e.inGroup(exercise.GroupPrimitive)))
}

// A Drill session never offers a Drill again on a day it has had a Rep,
// skipped or not.
func TestDrillSessionOffersEachDrillOnceADay(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	seen := map[string]bool{}
	for i := range 6 {
		if e.s.rep == nil {
			t.Fatalf("no Rep %d", i+1)
		}
		id := e.s.rep.k.ID
		if seen[id] {
			t.Fatalf("Rep %d offers %s again", i+1, id)
		}
		seen[id] = true
		switch i % 3 {
		case 0:
			e.solve()
			e.do("/check")
			e.do("/drill")
		case 1:
			e.do("/giveup")
			e.do("/drill")
		case 2:
			e.do("/skip")
		}
	}
	// The next day, the learning ones come back first.
	e.abandonRep()
	e.now = now.AddDate(0, 0, 1)
	e.do("/drill")
	if id := e.s.rep.k.ID; id != "wait-for-all-go" {
		t.Errorf("next day's first Rep = %s, want the learning wait-for-all-go", id)
	}
}

// New Drills tagged with the next new Concept come first.
func TestDrillSessionPutsTheNextConceptsDrillsFirst(t *testing.T) {
	e := prereqEnv(t)
	e.pass("buffered-vs-unbuffered")
	e.do("/practice close-and-range")
	e.do("/giveup") // started, no pass: the next new Concept is race-shared-state now
	var tagged []string
	for _, d := range e.cat.Drills {
		if slices.Contains(d.Concepts, "race-shared-state") {
			tagged = append(tagged, d.ID)
		}
	}
	if len(tagged) == 0 {
		t.Skip("no Drill tagged with race-shared-state")
	}
	e.do("/drill")
	if id := e.s.rep.k.ID; id != tagged[0] {
		t.Errorf("first Rep = %s, want %s", id, tagged[0])
	}
}

// /skip opens the next card at once; when nothing is left for today the
// session ends with a plain line. /drill then offers the skipped Drills
// again, in the same order; with nothing at all left, it says so.
func TestSkipUntilNothingIsLeft(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	var order []string
	var out string
	for range len(e.cat.Drills) {
		if e.s.rep == nil {
			t.Fatalf("the session ended after %d skips", len(order))
		}
		order = append(order, e.s.rep.k.ID)
		out = e.do("/skip")
		if e.s.rep != nil && e.s.rep.k.ID == order[len(order)-1] {
			t.Fatal("the session handed back the Drill just skipped")
		}
		if e.s.rep != nil && !strings.Contains(out, "Drill session · Rep") {
			t.Fatal("/skip didn't open the next card")
		}
	}
	if e.s.rep != nil {
		t.Fatalf("a Rep after skipping every Drill: %s", e.s.rep.k.ID)
	}
	if !strings.Contains(out, "That's every Drill for today. /next gives an exercise.") || strings.Contains(out, "Drill session · Rep") {
		t.Errorf("the last skip's output doesn't end the session plainly")
	}
	for _, r := range e.reps() {
		if r.Outcome != attempts.Skip {
			t.Fatalf("rep = %+v, want only skips", r)
		}
	}
	// Later that day: the skipped ones again, in the same order.
	e.now = now.Add(time.Hour)
	e.do("/drill")
	if e.s.rep == nil || e.s.rep.k.ID != order[0] {
		t.Fatal("/drill didn't offer the first skipped Drill again")
	}
	e.do("/skip")
	if e.s.rep == nil || e.s.rep.k.ID != order[1] {
		t.Fatal("the second Rep isn't the second skipped Drill")
	}
	// Nothing at all left: every Drill has had its Rep today.
	e.abandonRep()
	for _, id := range order {
		if err := e.log.AppendRep(attempts.Rep{Drill: id, Outcome: attempts.GiveUp, Started: e.now, Ended: e.now}); err != nil {
			t.Fatal(err)
		}
	}
	e.must("/drill", "Every Drill you can do today has had its Rep. /next gives an exercise.")
	if e.s.rep != nil {
		t.Fatal("/drill started a Rep with nothing left")
	}
}

// /next and /practice leave a Drill session: the Rep ends as a Skip,
// then they do as usual.
func TestNextAndPracticeLeaveTheDrillSession(t *testing.T) {
	for _, line := range []string{"/next", "/practice channels"} {
		t.Run(line, func(t *testing.T) {
			e := drillEnv(t)
			e.do("/drill")
			out := e.must(line, "Drill session ended; the Rep counted as skipped.")
			if e.s.rep != nil {
				t.Fatal("the Rep is still active")
			}
			if e.s.active == nil || e.s.active.ex.ID != "enqueue-all" {
				t.Fatalf("%s didn't start its exercise", line)
			}
			if strings.Count(out, "Drill session ended") != 1 || strings.Contains(out, "Skipped;") {
				t.Error("more than one line about leaving the session")
			}
			if reps := e.reps(); len(reps) != 1 || reps[0].Outcome != attempts.Skip || reps[0].Drill != "wait-for-all" || !reps[0].Switched {
				t.Fatalf("reps = %+v, want one switched skip", reps)
			}
			if _, err := os.Stat(filepath.Join(e.root, "wait-for-all")); !os.IsNotExist(err) {
				t.Error("the Rep's workspace is still there")
			}
		})
	}
}

func TestCleanFirstRepIsFluentAndMaintenanceComesBack(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	e.solve()
	e.must("/check", "Clean rep", "fluent now; maintenance Tue 24 Nov (in 7 days)", "Next: Rep 2")
	e.do("/skip") // the Rep waiting, unseen
	if r := e.reps()[0]; !r.Clean || r.Checks != 1 {
		t.Fatalf("rep = %+v", r)
	}
	if len(e.reps()) != 2 || e.reps()[1].Outcome != attempts.Skip {
		t.Fatalf("reps = %+v", e.reps())
	}
	// A week later it's due, and maintenance comes first.
	e.abandonRep()
	e.now = now.AddDate(0, 0, 7)
	e.do("/drill")
	if !strings.Contains(e.s.Prompt(), "wait-for-all>") {
		t.Fatalf("first Rep = %q, want the due Drill", e.s.Prompt())
	}
	e.mustCard("Fluent · maintenance Rep")
	e.do("/giveup")
	if r := e.reps()[2]; !r.Maintenance || r.Clean {
		t.Fatalf("maintenance rep = %+v", r)
	}
	e.must("/stats", fmt.Sprintf("0 of %d fluent · 1 learning", e.inGroup(exercise.GroupPrimitive)))
}

func TestReference(t *testing.T) {
	e := drillEnv(t)
	e.must("/reference", "No Drill to show yet")
	e.do("/drill")
	e.must("/reference", "shows once you've passed it or given up")
	e.do("/giveup")
	e.do("/drill")
	e.must("/reference", "WaitGroup.Go (wait-for-all-go) shows once you've passed it or given up") // the second Rep's Drill
	e.do("/giveup")
	e.do("/next") // leaves the session; the third Rep never started
	e.abandon()
	// A skipped Drill has nothing to show, so the last one is the second.
	e.must("/reference", "Wait for N goroutines with WaitGroup.Go (wait-for-all-go)", "CANONICAL VERSION")
}

func TestReferenceDuringARepMakesItNotClean(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	e.do("/giveup") // seen now
	e.do("/drill")
	e.do("/giveup")
	e.abandonRep()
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
	if !strings.Contains(b.String(), "Resumed") || !strings.Contains(b.String(), "Rep 1") {
		t.Error("resumed without saying so, or without the Rep number")
	}
	e.solve()
	e.must("/check", "Passed, not clean", "Next: Rep 2") // the failed /check counts after resuming
}

// A Rep's workspace left behind after it was recorded isn't resumed.
func TestRecordedRepIsNotResumed(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	dir := e.s.rep.dir
	restore := e.keepWorkspace(dir)
	if !e.s.endRep(attempts.GiveUp, io.Discard, false) {
		t.Fatal("Rep not recorded")
	}
	restore()
	e.s = e.open()
	if e.s.rep != nil {
		t.Fatal("resumed a Rep that is already recorded")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("workspace of the recorded Rep not deleted")
	}
}

func TestDrillSessionHintOnTheDaysFirstSession(t *testing.T) {
	e := drillEnv(t) // this session was the day's first
	ready := fmt.Sprintf("%d Drills ready · /drill", len(e.cat.Drills))
	var b strings.Builder
	e.s.Resumed(&b)
	if !strings.Contains(b.String(), ready) {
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
	if !strings.Contains(b.String(), ready) {
		t.Errorf("next day:\n%s", b.String())
	}
}

// abandonRep ends any Rep in progress, or waiting, without recording it.
func (e *env) abandonRep() {
	e.t.Helper()
	e.s.nextRep = nil // never started, so nothing to abandon
	if e.s.rep == nil {
		return
	}
	os.RemoveAll(e.s.rep.dir)
	e.s.rep = nil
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

// Map and Stats stay on the action bar during an exercise and a Rep, and
// fit on it in a narrow pane beside an editor.
func TestTaskActionsKeepMap(t *testing.T) {
	for name, start := range map[string]struct {
		env func(*testing.T) *env
		cmd string
	}{"exercise": {newEnv, "/next"}, "rep": {drillEnv, "/drill"}} {
		e := start.env(t)
		e.do(start.cmd)
		var labels []string
		for _, a := range e.s.Actions() {
			labels = append(labels, a.Label)
		}
		if !slices.Contains(labels, "Map") || !slices.Contains(labels, "Stats") {
			t.Errorf("%s: actions %v lack Map or Stats", name, labels)
		}
		u := newTUI(t, e)
		u.update(tea.WindowSizeMsg{Width: 80, Height: 30})
		bar := u.screen()
		bar = bar[strings.LastIndex(bar, "\n")+1:]
		if !strings.Contains(bar, " Map ") {
			t.Errorf("%s: Map doesn't fit on the bar at 80 columns: %q", name, bar)
		}
	}
}

// After a pass or a give-up the prompt stays on the Rep just done, and
// messages still go to the Tutor about it, with the answer no longer
// kept back; the Rep is recorded already, so they don't change it.
func TestTutorAfterTheRep(t *testing.T) {
	b := &scripted{replies: []string{"Because Wait needs the count first.", "It's the same either way."}}
	e := drillEnv(t)
	e.b = b
	e.s = e.open()
	e.do("/drill")
	e.solve()
	e.must("/check", "Clean rep", "Questions about it still go to the Tutor.", "Next: Rep 2")
	if p := e.s.Prompt(); p != "drill/wait-for-all> " {
		t.Errorf("prompt = %q", p)
	}
	e.must("why Add before go?", "tutor: Because Wait needs the count first.")
	if !strings.Contains(b.prompts[0], "<attempt_over>") || !strings.Contains(b.prompts[0], "the learner passed the checks") {
		t.Errorf("the message didn't say the Rep is over:\n%s", b.prompts[0])
	}
	if !strings.Contains(b.systems[0], "The rules that kept the answer back no longer apply") || strings.Contains(b.systems[0], "only if asked for outright") {
		t.Error("the instructions still keep the answer back")
	}
	if r := e.reps(); len(r) != 1 || !r[0].Clean || r[0].Tutored {
		t.Fatalf("reps = %+v", r)
	}
	if _, turns, _ := e.s.Chat(); len(turns) < 2 || turns[len(turns)-1].text != "Because Wait needs the count first." {
		t.Errorf("chat = %+v", turns)
	}
	// /drill moves on; the Rep after has a chat of its own.
	e.do("/drill")
	if p := e.s.Prompt(); p != "drill/wait-for-all-go> " {
		t.Errorf("prompt = %q", p)
	}
	e.must("and here?", "won't be clean", "tutor: It's the same either way.")
	if strings.Contains(b.prompts[1], "<attempt_over>") {
		t.Error("the next Rep's message said it's over")
	}
}
