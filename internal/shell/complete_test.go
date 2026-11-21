package shell

import (
	"slices"
	"testing"

	"github.com/crstead/conquerrency/internal/exercise"
)

func TestFuzzy(t *testing.T) {
	for _, c := range []struct {
		q, s string
		ok   bool
	}{
		{"close", "close-and-range", true},
		{"CLOSE", "close-and-range", true},
		{"wgfan", "waitgroup-fan-in", true},
		{"wait fan", "WaitGroup fan-in with close", true},
		{"xyz", "close-and-range", false},
		{"rangeclose", "close-and-range", false}, // order matters
		{"", "anything", true},
	} {
		if _, ok := fuzzy(c.q, c.s); ok != c.ok {
			t.Errorf("fuzzy(%q, %q) = %v, want %v", c.q, c.s, ok, c.ok)
		}
	}
	rank := func(q string, better, worse string) {
		t.Helper()
		b, _ := fuzzy(q, better)
		w, _ := fuzzy(q, worse)
		if b <= w {
			t.Errorf("fuzzy(%q): %q (%d) should beat %q (%d)", q, better, b, worse, w)
		}
	}
	rank("se", "select-default-nil", "close-and-range")        // prefix beats substring
	rank("range", "close-and-range", "buffered-vs-unbuffered") // word start beats scatter
	rank("lk", "leak-abandoned-send", "close-and-range")       // only one matches
}

func TestArgChoices(t *testing.T) {
	s := newEnv(t).open()
	all := s.argChoices("/practice", "")
	if len(all) == 0 {
		t.Fatal("no suggestions for /practice")
	}
	got := s.argChoices("/practice", "wgfan")
	if len(got) == 0 || got[0].name != "/practice waitgroup-fan-in" {
		t.Fatalf("wgfan: got %v, want waitgroup-fan-in first", got)
	}
	if got := s.argChoices("/practice", "zzzz"); len(got) != 0 {
		t.Errorf("zzzz: got %v, want nothing", got)
	}
	if got := s.argChoices("/tutor", "cl"); len(got) != 1 || got[0].name != "/tutor claude" {
		t.Errorf("/tutor cl: got %v", got)
	}
	if s.argChoices("/next", "") != nil {
		t.Error("/next has no argument suggestions")
	}
}

// The slash menu lists what's likely next first, and what would only
// refuse last.
func TestSlashMenuOrderFollowsTheContext(t *testing.T) {
	names := func(cs []command) []string {
		var out []string
		for _, c := range cs {
			out = append(out, c.name)
		}
		return out
	}
	starts := func(t *testing.T, got []string, want ...string) {
		t.Helper()
		if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
			t.Errorf("menu starts %v, want %v first", got, want)
		}
	}
	ends := func(t *testing.T, got []string, want ...string) {
		t.Helper()
		tail := got[len(got)-len(want):]
		for _, w := range want {
			if !slices.Contains(tail, w) {
				t.Errorf("menu %v: %s isn't among the last %d", got, w, len(want))
			}
		}
	}

	e := kataEnv(t)
	all := e.s.matchCommands("/")
	if len(all) != len(commands) {
		t.Fatalf("idle: %d commands, want all %d", len(all), len(commands))
	}
	starts(t, names(all), "/next", "/warmup", "/practice", "/map", "/stats")
	ends(t, names(all), "/check", "/run", "/verdict", "/skip", "/giveup")
	if got := names(e.s.matchCommands("/s")); !slices.Equal(got, []string{"/stats", "/skip"}) {
		t.Errorf("idle /s: %v", got)
	}

	e.do("/warmup")
	if e.s.rep == nil {
		t.Fatal("no Rep")
	}
	rep := names(e.s.matchCommands("/"))
	starts(t, rep, "/check", "/run", "/skip", "/giveup")
	ends(t, rep, "/next", "/practice", "/warmup", "/verdict")
	if rep[len(rep)-1] != "/verdict" {
		t.Errorf("in a Rep, /verdict should be last: %v", rep)
	}

	e = newEnv(t)
	e.do("/next")
	for i := 0; e.s.active == nil || e.s.active.ex.Kind != exercise.Construction; i++ {
		if i == 20 {
			t.Fatal("no Construction exercise")
		}
		e.do("/skip")
		if e.s.active == nil {
			e.do("/next")
		}
	}
	ex := names(e.s.matchCommands("/"))
	starts(t, ex, "/check", "/run", "/verdict", "/skip", "/giveup")
	ends(t, ex, "/next", "/practice", "/warmup")
}
