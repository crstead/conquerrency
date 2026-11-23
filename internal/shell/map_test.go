package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestMap(t *testing.T) {
	e := newEnv(t)
	out := e.must("/map", "1 · PRIMITIVES", "0 of 6 started", "▶ Buffered vs unbuffered blocking", "current Concept",
		"after Buffered vs", "2 · PATTERNS", "coming later", "▶ current")
	if strings.Contains(out, "next new") || strings.Contains(out, "▶ next") {
		t.Error("still says next for the current Concept")
	}
	// Waiting only on the Concept just above goes without saying; waiting
	// on one further up is noted.
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.Contains(l, "Closing and ranging over channels") && strings.Contains(l, "after"):
			t.Errorf("notes what it follows straight after: %q", l)
		case strings.Contains(l, "WaitGroup fan-in with close") && !strings.Contains(l, "after Closing and ranging"):
			t.Errorf("doesn't note what it waits on further up: %q", l)
		}
	}
	e.do("/practice channels")
	e.do("/giveup")
	e.must("/map", "1 of 6 started", "● Buffered vs unbuffered blocking", "●○○○○", "review tomorrow")
}

// The notes line up in a column with room to read, and no row is wider
// than the screen.
func TestMapNotesColumn(t *testing.T) {
	notes := []string{"after ", "current Concept", "ready", "review ", " Kata to make", " Katas to make"}
	for _, env := range []*env{newEnv(t), kataEnv(t)} {
		for _, width := range []int{50, 64, 100} {
			u := newTUI(t, env)
			u.update(tea.WindowSizeMsg{Width: width, Height: 40})
			u.send("/map")
			col := -1 // where the notes start in the current level
			for i, l := range strings.Split(ansi.Strip(u.m.ov.GetContent()), "\n") {
				if w := ansi.StringWidth(l); w > width {
					t.Errorf("width %d: line %d is %d wide", width, i, w)
				}
				if strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "   ") {
					col = -1 // a level's heading
					continue
				}
				at := -1
				for _, n := range notes {
					if j := strings.Index(l, n); j >= 0 && (at < 0 || j < at) {
						at = j
						if n[0] == ' ' {
							at = j - 1 // the count before " Katas"
						}
					}
				}
				if at < 0 || !strings.HasPrefix(l, "   ") || strings.Contains(l, "top Mastery") {
					continue
				}
				c := ansi.StringWidth(l[:at])
				if col >= 0 && c != col {
					t.Errorf("width %d: line %d's note starts at %d, not %d", width, i, c, col)
				}
				col = c
				if room := width - c; room < 14 {
					t.Errorf("width %d: line %d leaves the note %d columns", width, i, room)
				}
			}
			if strings.Contains(u.m.ov.GetContent(), "katas") {
				t.Errorf("width %d: a lowercase \"katas\"", width)
			}
		}
	}
}

func TestPlural(t *testing.T) {
	if got := plural(1, "Kata"); got != "1 Kata" {
		t.Errorf("plural(1) = %q", got)
	}
	if got := plural(2, "Kata"); got != "2 Katas" {
		t.Errorf("plural(2) = %q", got)
	}
}
