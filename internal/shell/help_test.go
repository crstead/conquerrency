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
	out := e.must("/help", "PRACTICE", "WHILE WORKING", "PROGRESS", "SHELL", "KEYS")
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
