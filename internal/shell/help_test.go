package shell

import (
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// /help groups the commands under headed sections, then lists the keys
// as a table, every line within the width.
func TestHelpIsGroupedAndFits(t *testing.T) {
	e := newEnv(t)
	e.s.SetWidth(80)
	e.s.HelpTab(1)
	out := e.must("/help", "PRACTICE", "WHILE WORKING", "PROGRESS", "MAP", "SHELL", "KEYS")
	for _, c := range commands {
		if c.name != "/help" && !strings.Contains(out, c.name) {
			t.Errorf("/help lacks %s", c.name)
		}
	}
	for _, l := range strings.Split(out, "\n") {
		if w := ansi.StringWidth(l); w > 80 {
			t.Errorf("line %d wide: %q", w, l)
		}
	}
	// The keys are a table: each key starts its own line.
	for _, key := range []string{"Enter", "Shift/Alt+Enter", "Ctrl+G", "Tab", "PgUp/PgDn", "Esc", "Ctrl+T", "Shift+drag"} {
		found := false
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), key) {
				found = true
			}
		}
		if !found {
			t.Errorf("no line for %s", key)
		}
	}
	if regexp.MustCompile(`Ctrl\+E\b`).MatchString(out) {
		t.Error("/help still lists Ctrl+E")
	}
	// Commands of a section line up: descriptions start in one column.
	cols := map[int]bool{}
	for _, l := range strings.Split(out, "\n") {
		pad := len(l) - len(strings.TrimLeft(l, " "))
		rest := l[pad:]
		i := strings.Index(rest, "  ")
		if !strings.HasPrefix(rest, "/") || i < 0 {
			continue
		}
		cols[pad+i+len(rest[i:])-len(strings.TrimLeft(rest[i:], " "))] = true
	}
	if len(cols) != 1 {
		t.Errorf("descriptions start in %d columns", len(cols))
	}
}

// /help opens on the Guide, which says what the app is for and how it
// works, every line within the width; the Commands tab is the reference,
// with the map's keys too. The tab chosen stays for the session.
func TestHelpTabs(t *testing.T) {
	e := newEnv(t)
	e.s.SetWidth(80)
	out := e.must("/help", "[Guide]", "WHAT IT'S FOR", "A SESSION", "CONCEPTS", "EXERCISES",
		"THE TUTOR AND VERDICTS", "MASTERY AND REVIEWS", "DRILLS", "SKIP, GIVE UP, RESET", "WHERE THINGS LIVE")
	if strings.Contains(out, "WHILE WORKING") {
		t.Error("the Guide tab shows the commands")
	}
	// The Rep results don't say that /next ends a Drill session, so the Guide does.
	if flat := strings.Join(strings.Fields(out), " "); !strings.Contains(flat, "`/drill` again starts the next, and `/next` ends the session") {
		t.Error("the Guide doesn't say /next ends a Drill session")
	}
	for _, l := range strings.Split(out, "\n") {
		if w := ansi.StringWidth(l); w > 80 {
			t.Errorf("guide line %d wide: %q", w, l)
		}
	}
	if e.s.HelpHeadLines() != 2 {
		t.Errorf("head of %d lines, want the tabs and a blank", e.s.HelpHeadLines())
	}
	e.s.HelpTab(1)
	out = e.must("/help", "[Commands]", "WHILE WORKING", "MAP")
	for _, key := range []string{"/", "d", "Esc"} {
		if !strings.Contains(out, "\n  "+key+" ") {
			t.Errorf("the Map section lacks %s:\n%s", key, out)
		}
	}
	if out := e.do("/help"); !strings.Contains(out, "[Commands]") {
		t.Error("the next /help went back to the Guide")
	}
	e.s.HelpTab(-1)
	e.must("/help", "[Guide]")
	e.s.HelpTab(-1) // already the first
	e.must("/help", "[Guide]")
}

// Scrolled to its end, /help leaves a blank line between its last line
// and the key hints, on both tabs.
func TestHelpEndsWithABlankLine(t *testing.T) {
	for _, tab := range []int{0, 1} {
		e := newEnv(t)
		e.s.HelpTab(tab)
		u := newTUI(t, e)
		u.send("/help")
		if !u.m.overlay {
			t.Fatal("/help didn't open")
		}
		u.key(keyEnd)
		lines := u.screenLines()
		last := len(lines) - 1
		for last > 0 && !strings.Contains(lines[last], "esc") {
			last--
		}
		if strings.TrimSpace(lines[last-1]) != "" || strings.TrimSpace(lines[last-2]) == "" {
			t.Errorf("tab %d: the end of /help isn't one blank line above the hints:\n%s", tab, strings.Join(lines[last-3:last+1], "\n"))
		}
	}
}
