package shell

import "testing"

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
