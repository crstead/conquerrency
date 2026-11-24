package shell

import (
	"strings"
	"testing"
	"time"
)

// /stats gives an overview, your activity, outcomes, Drill progress, due
// Reviews and the Concepts you miss most.
func TestStatsSections(t *testing.T) {
	e := drillEnv(t)
	e.do("/practice channels")
	e.now = e.now.Add(20 * time.Minute)
	e.do("/giveup")
	// A Rep that isn't clean: the first /check fails.
	e.do("/drill")
	e.do("/check")
	e.solve()
	e.now = e.now.Add(10 * time.Minute)
	e.do("/check")
	e.do("/skip")

	out := e.must("/stats",
		"Overview",
		"Concepts   1 of 22 started · Primitives 1/6 · Patterns 0/8 · Composition 0/8",
		"Drills      0 fluent · 1 learning",
		"Exercises  1 of 3 seen",
		"Activity",
		"·············▪  today",
		"Streak 1 day",
		"This week: 1 Attempt · 1 Rep · 30 min",
		"Outcomes",
		"last 30 days",
		"give up",
		"Drills learning",
		"Start N goroutines and wait for them (wait-for-all)", "0 of 3 clean days",
		"Most missed Concepts",
		"last: give up",
	)
	if strings.Contains(out, "Tutor Verdicts") {
		t.Errorf("counts help without any Tutor Verdicts:\n%s", out)
	}

	// Two days on, the streak has lapsed and the day has moved along.
	e.now = e.now.AddDate(0, 0, 2)
	out = e.must("/stats", "···········▪··  today", "No streak")
	if strings.Contains(out, "This week: 1 Attempt · 1 Rep") == false {
		t.Errorf("this week should still count them:\n%s", out)
	}
}
