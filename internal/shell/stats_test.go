package shell

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
)

// statsEnv is an env with the whole catalog, so Topics, kinds and
// Difficulties are all there.
func statsEnv(t *testing.T) *env {
	e := newEnv(t)
	e.cat = catalogOf(t, "exercises/", "drills/")
	os.Remove(e.stamp)
	e.s = e.open()
	return e
}

// exOf is an exercise of the Concept with the kind and Difficulty.
func (e *env) exOf(concept string, kind exercise.Kind, difficulty int) *exercise.Exercise {
	e.t.Helper()
	for _, x := range e.cat.ForConcept(concept) {
		if x.Kind == kind && x.Difficulty == difficulty {
			return x
		}
	}
	e.t.Fatalf("no %s exercise at Difficulty %d for %s", kind, difficulty, concept)
	return nil
}

// add records a graded Attempt at x, ending daysAgo days before now and
// lasting d.
func (e *env) add(x *exercise.Exercise, o attempts.Outcome, daysAgo int, d time.Duration) {
	e.t.Helper()
	end := e.now.AddDate(0, 0, -daysAgo)
	if err := e.log.Append(attempts.Attempt{Exercise: x.ID, Concept: x.Concept, Outcome: o, Started: end.Add(-d), Ended: end}); err != nil {
		e.t.Fatal(err)
	}
}

// addAt records a graded Attempt at the Concept's first exercise.
func (e *env) addAt(concept string, o attempts.Outcome, daysAgo int) {
	e.t.Helper()
	e.add(e.cat.ForConcept(concept)[0], o, daysAgo, 10*time.Minute)
}

// addRep records a Rep of the Drill, ending daysAgo days before now.
func (e *env) addRep(drill string, o attempts.Outcome, clean bool, daysAgo int) {
	e.t.Helper()
	end := e.now.AddDate(0, 0, -daysAgo)
	if err := e.log.AppendRep(attempts.Rep{Drill: drill, Outcome: o, Clean: clean, Started: end.Add(-5 * time.Minute), Ended: end}); err != nil {
		e.t.Fatal(err)
	}
}

// section is the part of a /stats page under the heading, up to the next.
func section(t *testing.T, page, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(page, "\n"+heading+"\n")
	if !ok && strings.HasPrefix(page, heading+"\n") {
		rest, ok = strings.TrimPrefix(page, heading+"\n"), true
	}
	if !ok {
		t.Fatalf("no %s section:\n%s", heading, page)
	}
	// A blank line can sit inside a section; the next heading is the
	// first unindented line after one.
	for i := 0; ; {
		j := strings.Index(rest[i:], "\n\n")
		if j < 0 {
			return rest
		}
		end := i + j
		for i = end + 1; i < len(rest) && rest[i] == '\n'; i++ {
		}
		if i < len(rest) && rest[i] != ' ' {
			return rest[:end]
		}
	}
}

// Progress is always there; the other sections only with something to show.
func TestStatsProgressBeforeAnything(t *testing.T) {
	e := statsEnv(t)
	out := e.do("/stats")
	p := section(t, out, "PROGRESS")
	has(t, p,
		"    Primitives   ░░░░░░░░░░░░░░░░░░\n                 0 of 36 exercises · 0 of 6 Concepts passed",
		"    Patterns     ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░\n                 0 of 72 exercises · 0 of 12 Concepts passed",
		"    Composition  ░░░░░░░░░░░░░░░░░░░░░░░░░░░\n                 0 of 54 exercises · 0 of 9 Concepts passed",
		"  Concepts\n    Primitives",
		"0 of 9 Concepts passed\n\n  Drills\n    Primitives",
		"0 of 6 Concepts passed\n\n    Patterns",
		"0 learning\n\n    Patterns",
		e.drillBar(exercise.GroupPrimitive, 0, 0),
		e.drillBar(exercise.GroupPattern, 0, 0),
		"0 learning\n\n  No Concepts started yet",
		"/next starts your first exercise.")
	lacks(t, out, "Systems", "BY TOPIC", "HOW YOU'RE DOING", "ACTIVITY", "REVIEWS AHEAD", "NEEDS WORK", "\nDRILLS")
}

// Under Concepts each level has a bar of its exercises, half a column
// each, green in whole columns for those passed since their Concept's
// latest Reset, with the exercises and Concepts passed under it; under
// Drills each group has a bar of its Drills.
func TestStatsProgressByLevel(t *testing.T) {
	e := statsEnv(t)
	e.addAt("buffered-vs-unbuffered", attempts.Pass, 3)
	e.add(e.cat.ForConcept("buffered-vs-unbuffered")[1], attempts.Pass, 3, time.Minute)
	e.addAt("close-and-range", attempts.Fail, 2)
	e.addAt("select-default-nil", attempts.Pass, 2)
	e.addAt("worker-pool", attempts.Partly, 1)
	if err := e.log.Append(attempts.ResetMarker("select-default-nil", e.now.Add(-time.Hour))); err != nil {
		t.Fatal(err)
	}
	e.addRep("wait-for-all", attempts.Pass, true, 1) // first Rep clean: fluent
	e.addRep("close-once", attempts.GiveUp, false, 1)
	out := e.do("/stats")
	p := section(t, out, "PROGRESS")
	has(t, p,
		"    Primitives   █░░░░░░░░░░░░░░░░░\n                 2 of 36 exercises · 1 of 6 Concepts passed",
		"    Patterns     ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░\n                 0 of 72 exercises · 0 of 12 Concepts passed",
		e.drillBar(exercise.GroupPrimitive, 1, 1))
	lacks(t, p, "green:", "Exercises") // the colours speak for themselves
	lacks(t, p, "/next starts")
}

// drillBar is the Progress row for a group of Drills, all of them
// learning or fluent, the fluent ones first.
func (e *env) drillBar(group string, fluent, learning int) string {
	label, n := "Patterns", e.inGroup(group)
	if group == exercise.GroupPrimitive {
		label = "Primitives"
	}
	full := 0
	if fluent > 0 {
		full = max(fluent/2, 1) // a few fluent, so one column at least
	}
	return fmt.Sprintf("    %-11s  %s%s\n%s%d of %d fluent · %d learning",
		label, strings.Repeat("█", full), strings.Repeat("░", (n+1)/2-full), strings.Repeat(" ", 17), fluent, n, learning)
}

// inGroup is how many Drills are in group.
func (e *env) inGroup(group string) int {
	n := 0
	for _, k := range e.cat.Drills {
		if k.Group == group {
			n++
		}
	}
	return n
}

// A bar takes half a column per exercise or Drill; on a terminal too
// narrow for the longest, every bar shrinks by the same factor and none
// wraps.
func TestStatsBarsScaleToFit(t *testing.T) {
	e := statsEnv(t)
	e.s.SetWidth(4 + 11 + 2 + 36)
	p := section(t, e.do("/stats"), "PROGRESS")
	has(t, p, "    Patterns     "+strings.Repeat("░", 36)+"\n", "    Primitives   "+strings.Repeat("░", 18)+"\n")
	e.s.SetWidth(4 + 11 + 2 + 18)
	p = section(t, e.do("/stats"), "PROGRESS")
	has(t, p, "    Patterns     "+strings.Repeat("░", 18)+"\n", "    Primitives   "+strings.Repeat("░", 9)+"\n")
}

// By Topic merges a Topic's blocks, in curriculum order, leaves out Topics
// not started and marks the weakest among those with 3 graded Attempts.
func TestStatsByTopic(t *testing.T) {
	e := statsEnv(t)
	// Channels: a level-1 and a level-3 Concept, 2 of 4 passed.
	e.addAt("buffered-vs-unbuffered", attempts.Pass, 5)
	e.addAt("buffered-vs-unbuffered", attempts.Pass, 4)
	e.addAt("pub-sub-fanout", attempts.Fail, 3)
	e.addAt("pub-sub-fanout", attempts.Partly, 2)
	// Coordination: 1 of 3 passed, so it's the weakest.
	e.addAt("waitgroup-fan-in", attempts.Fail, 4)
	e.addAt("waitgroup-fan-in", attempts.Pass, 3)
	e.addAt("waitgroup-fan-in", attempts.GiveUp, 2)
	// Failure modes: 0 of 1, but too few Attempts to be the weakest.
	e.addAt("race-shared-state", attempts.Fail, 1)
	out := e.do("/stats")
	topics := section(t, out, "BY TOPIC")
	n := func(topic string) int {
		for _, tp := range e.cat.Topics {
			if tp.Title == topic {
				return len(tp.Concepts)
			}
		}
		t.Fatalf("no Topic %s", topic)
		return 0
	}
	want := fmt.Sprintf("  Channels\n    2/%d started · Mastery 2.0 avg · 50%% passed\n"+
		"  Coordination  ← weakest\n    1/%d started · Mastery 1.0 avg · 33%% passed\n"+
		"  Failure modes\n    1/%d started · Mastery 1.0 avg · 0%% passed",
		n("Channels"), n("Coordination"), n("Failure modes"))
	if topics != want {
		t.Errorf("By Topic:\n%s\nwant:\n%s", topics, want)
	}
	lacks(t, topics, "Cancellation", "Resilience", "Testing")
}

// With one Topic, or every Topic alike, none is the weakest.
func TestStatsNoWeakestWithoutAContrast(t *testing.T) {
	e := statsEnv(t)
	for range 3 {
		e.addAt("buffered-vs-unbuffered", attempts.Fail, 1)
	}
	lacks(t, e.do("/stats"), "weakest")
}

// How you're doing counts the last 30 days; percentages wait for 5 graded
// Attempts in them, and the trend compares with the 30 days before.
func TestStatsHowYoureDoing(t *testing.T) {
	e := statsEnv(t)
	c := "buffered-vs-unbuffered"
	e.add(e.exOf(c, exercise.Construction, 1), attempts.Pass, 2, 10*time.Minute)
	e.add(e.exOf(c, exercise.Analysis, 2), attempts.Fail, 2, 10*time.Minute)
	e.add(e.exOf(c, exercise.Analysis, 1), attempts.Partly, 1, 10*time.Minute)
	e.add(e.exOf(c, exercise.Construction, 1), attempts.GiveUp, 1, 10*time.Minute)
	// Older than 30 days: not counted here.
	e.add(e.exOf(c, exercise.Construction, 3), attempts.Pass, 40, 10*time.Minute)
	doing := section(t, e.do("/stats"), "HOW YOU'RE DOING")
	has(t, doing,
		"Last 30 days",
		"Pass rate   1 of 4 passed",
		"By kind     Construction 1 of 2 · Analysis 0 of 2",
		"Difficulty  1: 1 of 3 · 2: 0 of 1",
		"Outcomes    1 passed · 1 partly · 1 failed · 1 gave up")
	lacks(t, doing, "%", "3:", "Unaided", "↑", "↓")

	// The fifth brings percentages, but the 30 days before have too few
	// for a trend.
	e.add(e.exOf(c, exercise.Analysis, 3), attempts.Pass, 0, 10*time.Minute)
	doing = section(t, e.do("/stats"), "HOW YOU'RE DOING")
	has(t, doing,
		"Pass rate   40% of 5 graded",
		"By kind     Construction 50% · Analysis 33%",
		"Difficulty  1: 33% · 2: 0% · 3: 100%",
		"Outcomes    2 passed · 1 partly · 1 failed · 1 gave up")
	lacks(t, doing, " of 2", "↑", "↓", "=")

	// Five in the 30 days before, at 20%: up from there.
	for i := range 4 {
		e.add(e.exOf(c, exercise.Analysis, 1), attempts.Fail, 35+i, 10*time.Minute)
	}
	has(t, section(t, e.do("/stats"), "HOW YOU'RE DOING"), "Pass rate   40% of 5 graded · ↑ from 20% the 30 days before")
}

// Unaided counts the Tutor Verdicts in the window that found the work
// independent.
func TestStatsUnaided(t *testing.T) {
	e := statsEnv(t)
	x := e.cat.ForConcept("buffered-vs-unbuffered")[0]
	for _, ind := range []string{"independent", "some help", "independent"} {
		if err := e.log.Append(attempts.Attempt{Exercise: x.ID, Concept: x.Concept, Outcome: attempts.Pass, Tutor: "codex/v1",
			Independence: ind, Started: e.now.Add(-time.Hour), Ended: e.now}); err != nil {
			t.Fatal(err)
		}
	}
	has(t, e.do("/stats"), "Unaided     2 of 3 Tutor Verdicts said independent")
}

// Activity: 28 days, today last, the streak, time this week and last, each
// Attempt or Rep capped at 2 h and skips left out, and the average Attempt.
func TestStatsActivity(t *testing.T) {
	e := statsEnv(t)
	x := e.cat.ForConcept("buffered-vs-unbuffered")[0]
	e.add(x, attempts.Pass, 0, 20*time.Minute)
	e.add(x, attempts.Pass, 1, 5*time.Hour) // counts 2 h
	e.add(x, attempts.Fail, 9, 40*time.Minute)
	e.add(x, attempts.Pass, 27, 10*time.Minute)
	e.add(x, attempts.Pass, 28, 10*time.Minute) // off the strip
	if err := e.log.Append(attempts.Attempt{Exercise: x.ID, Concept: x.Concept, Outcome: attempts.Skip,
		Started: e.now.AddDate(0, 0, -3).Add(-time.Hour), Ended: e.now.AddDate(0, 0, -3)}); err != nil {
		t.Fatal(err)
	}
	e.addRep("wait-for-all", attempts.Pass, false, 8)
	a := section(t, e.do("/stats"), "ACTIVITY")
	has(t, a,
		"▪·················▪▪······▪▪  today",
		"Streak 2 days",
		"This week: 2 h 20 min · last week: 45 min",
		"Average 40 min a graded Attempt (last 30 days)")
}

// Reviews ahead: what's due now, a week's forecast from today, and the
// next few.
func TestStatsReviewsAhead(t *testing.T) {
	e := statsEnv(t)                                      // now is a Tuesday
	e.addAt("buffered-vs-unbuffered", attempts.Partly, 2) // Mastery 1: due yesterday
	e.addAt("close-and-range", attempts.Partly, 0)        // due tomorrow
	e.addAt("select-default-nil", attempts.Pass, 0)       // Mastery 2: in 3 days
	e.addAt("waitgroup-fan-in", attempts.Pass, 1)         // in 2 days
	e.addAt("leak-abandoned-send", attempts.Pass, 1)
	e.addAt("race-shared-state", attempts.Pass, 10) // overdue
	r := section(t, e.do("/stats"), "REVIEWS AHEAD")
	has(t, r,
		"Due now      2",
		"Next 7 days  Tu 2 · We 1 · Th 2 · Fr 1 · Sa 0 · Su 0 · Mo 0",
		"due now     ●●○○○ 2/5  "+e.title("race-shared-state"))
	if n := strings.Count(r, "/5  "); n != 5 {
		t.Errorf("lists %d Reviews, want 5:\n%s", n, r)
	}
	lacks(t, r, "(in ")
}

// Needs work: the Concepts missed most, and those whose Mastery a fail or
// give-up lowered in the last 14 days.
func TestStatsNeedsWork(t *testing.T) {
	e := statsEnv(t)
	// Dropped from 3 to 1 five days ago, then passed: listed.
	e.addAt("worker-pool", attempts.Pass, 9)
	e.addAt("worker-pool", attempts.Pass, 8)
	e.addAt("worker-pool", attempts.GiveUp, 5)
	e.addAt("worker-pool", attempts.Pass, 4)
	// Dropped 20 days ago: too long ago.
	e.addAt("ordered-results", attempts.Pass, 22)
	e.addAt("ordered-results", attempts.Fail, 20)
	e.addAt("ordered-results", attempts.Pass, 19)
	e.addAt("ordered-results", attempts.Pass, 18)
	out := e.do("/stats")
	n := section(t, out, "NEEDS WORK")
	worker := e.title("worker-pool")
	has(t, n,
		worker+"\n    1 of the last 4 Attempts failed · last: pass",
		"Mastery dropped from 3/5 to 1/5 on "+e.now.AddDate(0, 0, -5).Format("Mon 2 Jan"))
	if strings.Count(n, worker) != 1 {
		t.Errorf("%s listed twice:\n%s", worker, n)
	}
	if strings.Count(n, "dropped") != 1 {
		t.Errorf("one drop, from 3 to 1 five days ago:\n%s", n)
	}

	// A fail at Mastery 1 lowers nothing.
	e = statsEnv(t)
	e.addAt("worker-pool", attempts.Fail, 1)
	e.addAt("worker-pool", attempts.Fail, 0)
	n = section(t, e.do("/stats"), "NEEDS WORK")
	lacks(t, n, "dropped")
	has(t, n, "2 of the last 2 Attempts failed · last: fail")

	// Nothing missed: no section.
	e = statsEnv(t)
	e.addAt("worker-pool", attempts.Pass, 1)
	lacks(t, e.do("/stats"), "NEEDS WORK")
}

func (e *env) title(concept string) string {
	k, _ := e.cat.Concept(concept)
	return k.Title
}

// Drills shows the ones being learned, with the days they've passed first
// try and when the next counts, then those due for maintenance.
func TestStatsDrills(t *testing.T) {
	e := statsEnv(t)
	e.addRep("wait-for-all", attempts.Pass, false, 3)
	e.addRep("wait-for-all", attempts.Pass, true, 2) // learning, 1 day
	e.addRep("close-once", attempts.GiveUp, false, 0)
	e.addRep("barrier", attempts.Pass, true, 9) // fluent at once, due after 7 days
	page := e.do("/stats")
	has(t, page, "\n\n\nACTIVITY\n", "\n\n\nDRILLS\n") // two blank lines between sections
	has(t, page, "Streak 1 day\n\n  This week:")       // the streak apart from the time spent
	lacks(t, page, "\n\n\n\n")
	d := section(t, page, "DRILLS")
	name := func(id string) string { k, _ := e.cat.Drill(id); return drillName(k) }
	has(t, d,
		name("wait-for-all")+"\n    passed first try on 1 of 3 days · next one counts today\n\n  "+name("close-once"),
		name("close-once")+"\n    passed first try on 0 of 3 days · next one counts tomorrow",
		name("barrier")+"\n    fluent, due for maintenance · /drill")
}

// A page with everything on it fits 64 columns, never shows an exercise id
// or title, and doesn't say "clean".
func TestStatsFitsAndKeepsExercisesHidden(t *testing.T) {
	e := statsEnv(t)
	for i, k := range e.cat.Concepts {
		xs := e.cat.ForConcept(k.ID)
		if len(xs) == 0 { // a Concept whose exercises aren't written yet
			continue
		}
		x := xs[0]
		e.add(x, attempts.Pass, 20, 10*time.Minute)
		e.add(x, attempts.Pass, 10, 10*time.Minute)
		e.add(x, []attempts.Outcome{attempts.Fail, attempts.GiveUp, attempts.Partly}[i%3], i%10, 10*time.Minute)
	}
	for i, k := range e.cat.Drills {
		e.addRep(k.ID, attempts.Pass, i%2 == 0, 9)
		e.addRep(k.ID, attempts.Pass, true, i%3)
	}
	out := e.do("/stats")
	for _, line := range strings.Split(out, "\n") {
		if n := utf8.RuneCountInString(line); n > 64 {
			t.Errorf("%d columns: %s", n, line)
		}
	}
	// Drill names do show, and may share words with an exercise.
	var kept []string
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasSuffix(line, ")") {
			kept = append(kept, line)
		}
	}
	notDrills := strings.Join(kept, "\n")
	for _, x := range e.cat.Exercises {
		if strings.Contains(notDrills, x.ID) || strings.Contains(notDrills, x.Title) {
			t.Fatalf("/stats shows exercise %s", x.ID) // not its text: ADR 0003
		}
	}
	if regexp.MustCompile(`(?i)\bclean\b`).MatchString(out) { // "cleanly" in a Concept title is fine
		t.Errorf("/stats says clean:\n%s", out)
	}
	for _, h := range []string{"PROGRESS", "BY TOPIC", "HOW YOU'RE DOING", "ACTIVITY", "REVIEWS AHEAD", "NEEDS WORK", "DRILLS"} {
		section(t, out, h)
	}
}

// The live flow: an Attempt and a Rep done through the shell show up.
func TestStatsAfterPractice(t *testing.T) {
	e := drillEnv(t)
	e.do("/practice channels")
	e.now = e.now.Add(20 * time.Minute)
	e.do("/giveup")
	// A Rep that doesn't pass first try.
	e.do("/drill")
	e.do("/check")
	e.solve()
	e.now = e.now.Add(10 * time.Minute)
	e.do("/check")
	e.do("/skip")

	out := e.must("/stats",
		"    Primitives   ░░\n                 0 of 3 exercises · 0 of 6 Concepts passed",
		"···························▪  today",
		"Streak 1 day",
		"This week: 30 min · last week: 0 min",
		"Outcomes    1 gave up",
		"Start N goroutines and wait for them (wait-for-all)\n    passed first try on 0 of 3 days · next one counts tomorrow",
		"1 of the last 1 Attempts failed · last: give up",
	)
	lacks(t, out, "Unaided")

	// Two days on, the streak has lapsed and the day has moved along.
	e.now = e.now.AddDate(0, 0, 2)
	e.must("/stats", "·························▪··  today", "No streak", "This week: 30 min")
}
