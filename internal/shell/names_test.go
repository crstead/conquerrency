package shell

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/crstead/conquerrency/internal/attempts"
)

// nameLimit is the most a Concept or Drill title may take: it leaves a
// map row at 80 columns room for the longest note.
const nameLimit = 40

// Every Concept and Drill title is short enough to show in full.
func TestNamesAreShort(t *testing.T) {
	e := statsEnv(t)
	for _, k := range e.cat.Concepts {
		if n := utf8.RuneCountInString(k.Title); n > nameLimit {
			t.Errorf("Concept %s: title is %d characters, over %d", k.ID, n, nameLimit)
		}
	}
	for _, d := range e.cat.Drills {
		if n := utf8.RuneCountInString(d.Title); n > nameLimit {
			t.Errorf("Drill %s: title is %d characters, over %d", d.ID, n, nameLimit)
		}
	}
}

// At 80 columns the map cuts nothing, on either tab, with the longest
// notes there are: Reviews dated a week ahead, a Drill learning and one
// fluent with Reps today, and the longest names in the Now line.
func TestMapCutsNothingAt80(t *testing.T) {
	e := statsEnv(t)
	longest := func(titles map[string]string) string {
		ids := make([]string, 0, len(titles))
		for id := range titles {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		best := ids[0]
		for _, id := range ids {
			if utf8.RuneCountInString(titles[id]) > utf8.RuneCountInString(titles[best]) {
				best = id
			}
		}
		return best
	}
	concepts, drills := map[string]string{}, map[string]string{}
	for _, k := range e.cat.Concepts {
		concepts[k.ID] = k.Title
	}
	for _, d := range e.cat.Drills {
		drills[d.ID] = d.Title
	}
	for _, k := range e.cat.Concepts[:4] {
		e.addAt(k.ID, attempts.Pass, 12)
		e.addAt(k.ID, attempts.Pass, 0) // Mastery 3, a Review days ahead
	}
	ld := longest(drills)
	e.addRep(ld, attempts.Pass, true, 1)
	e.addRep(ld, attempts.Pass, false, 0) // learning, with a Rep today
	e.addRep("barrier", attempts.Pass, true, 0) // fluent, with a Rep today

	check := func(what, out string) {
		t.Helper()
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "…") {
				t.Errorf("%s: a line is cut: %q", what, l)
			}
		}
	}
	e.s.MapReset()
	check("Concepts", e.do("/map"))
	e.s.MapTab(1)
	check("Drills", e.do("/map"))

	e.do("/practice " + longest(concepts))
	e.s.MapReset()
	check("Concepts, an exercise open", e.do("/map"))
	e.do("/skip")

	e.do("/drill " + ld)
	e.s.MapReset()
	check("Drills, a Rep open", e.do("/map"))
}
