package shell

import (
	"strings"
	"testing"

	"github.com/crstead/conquerrency/internal/attempts"
)

// /drill <id> starts a Rep of that Drill; the Drill session goes on from
// there.
func TestDrillPick(t *testing.T) {
	e := drillEnv(t)
	e.must("/drill nope", `No Drill "nope"`)
	if e.s.rep != nil {
		t.Fatal("an unknown Drill started a Rep")
	}
	e.must("/drill ping-pong", "Ping-pong over an unbuffered channel (ping-pong)", "Drill session · Rep 1")
	if e.s.rep == nil || e.s.rep.k.ID != "ping-pong" {
		t.Fatal("/drill ping-pong didn't start it")
	}
	if p := e.s.Prompt(); p != "drill/ping-pong> " {
		t.Errorf("prompt = %q", p)
	}
	e.must("/drill ping-pong", "already")
	// During a Rep, the Rep ends as a skip, with one line saying so.
	out := e.do("/drill fan-in")
	if e.s.rep == nil || e.s.rep.k.ID != "fan-in" {
		t.Fatal("/drill fan-in during a Rep didn't start it")
	}
	if !strings.Contains(out, "Ping-pong over an unbuffered channel (ping-pong) skipped; it counts for nothing.") {
		t.Errorf("no line about the skip")
	}
	if strings.Count(out, "skipped") != 1 || strings.Contains(out, "Drill session ended") {
		t.Errorf("more than one line about the skip, or the session ended")
	}
	// A pick from the map starts a session of your own: its Rep 1.
	if !strings.Contains(out, "Drill session · Rep 1") {
		t.Error("the picked Drill doesn't start a session of its own")
	}
	// The Rep switched from is a skip, marked switched: you didn't decline it.
	reps := e.reps()
	if len(reps) != 1 || reps[0].Drill != "ping-pong" || reps[0].Outcome != attempts.Skip || !reps[0].Switched {
		t.Fatalf("reps = %+v", reps)
	}
	// When the picked Rep ends, the Drill session goes on.
	e.do("/giveup")
	e.do("/resume")
	if e.s.rep == nil || e.s.rep.k.ID == "fan-in" {
		t.Fatal("the Drill session didn't go on after the picked Rep")
	}
	e.mustCard("Rep 2")
	// Plain /drill during a Rep is unchanged.
	e.must("/drill", "You're in a Drill session already")
}

// A Drill done today may be picked: you asked for it.
func TestDrillPickDoneToday(t *testing.T) {
	e := drillEnv(t)
	e.addRep("ping-pong", attempts.Pass, true, 0)
	e.must("/drill ping-pong", "(ping-pong)", "maintenance Rep")
	if e.s.rep == nil || e.s.rep.k.ID != "ping-pong" {
		t.Fatal("a Drill done today wasn't started")
	}
}

// Like /practice, /drill <id> is refused while an exercise is active.
func TestDrillPickRefusedDuringAnExercise(t *testing.T) {
	e := drillEnv(t)
	e.do("/next")
	e.must("/drill ping-pong", "still active")
	if e.s.rep != nil {
		t.Fatal("a Rep started during an exercise")
	}
}

// Tab completes Drill ids, as for /practice.
func TestDrillArgChoices(t *testing.T) {
	e := drillEnv(t)
	all := e.s.argChoices("/drill", "")
	if len(all) != len(e.cat.Drills) || all[0].name != "/drill wait-for-all" || all[0].desc != "Start N goroutines and wait for them" {
		t.Fatalf("/drill choices: %d, first %+v", len(all), all[0])
	}
	if got := e.s.argChoices("/drill", "pingp"); len(got) == 0 || got[0].name != "/drill ping-pong" {
		t.Errorf("pingp: %v", got)
	}
	if got := e.s.argChoices("/drill", "unbuffered"); len(got) == 0 || got[0].name != "/drill ping-pong" {
		t.Errorf("matching the title: %v", got)
	}
	// Enter on /drill in the slash menu still runs a plain Drill session.
	u := newTUI(t, e)
	u.m.input.SetValue("/dri")
	u.key(keyEnter)
	if e.s.rep == nil || e.s.rep.k.ID != "wait-for-all" {
		t.Fatal("Enter on /drill didn't start a Drill session")
	}
}

// After a pick from the map the session offers a Drill switched from
// again, but not one declined with /skip before the pick.
func TestDrillPickKeepsDeclinesOnly(t *testing.T) {
	e := drillEnv(t)
	e.do("/drill")
	declined := e.s.rep.k.ID
	e.do("/skip")
	switched := e.s.rep.k.ID
	pick := ""
	for _, k := range e.cat.Drills {
		if k.ID != declined && k.ID != switched {
			pick = k.ID
			break
		}
	}
	e.do("/drill " + pick)
	e.do("/giveup")
	e.do("/resume")
	if e.s.rep == nil || e.s.rep.k.ID != switched {
		t.Fatalf("after the pick the session offers %v, not %s, the Drill switched from", e.s.rep, switched)
	}
	for e.s.rep != nil {
		if e.s.rep.k.ID == declined {
			t.Fatalf("%s, declined with /skip, came back in the session", declined)
		}
		e.do("/skip")
	}
}
