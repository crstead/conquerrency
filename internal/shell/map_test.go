package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestMap(t *testing.T) {
	e := newEnv(t)
	out := e.must("/map", "1 · PRIMITIVES", "0 of 6 started", "▶  Buffered vs unbuffered blocking", "current Concept",
		"🔒 Closing and ranging over channels", "2 · PATTERNS", "coming later", "▶ current", "🔒 locked")
	if strings.Contains(out, "next new") || strings.Contains(out, "▶ next") {
		t.Error("still says next for the current Concept")
	}
	// A locked Concept that isn't highlighted shows only the lock.
	if strings.Contains(out, "after") {
		t.Errorf("says what a Concept waits on before it's highlighted:\n%s", out)
	}
	e.do("/practice channels")
	e.do("/giveup")
	out = e.must("/map", "1 of 6 started", "●  Buffered vs unbuffered blocking", "Mastery 1/5 · review tomorrow")
	// No Mastery meter column: its dots read as the "started" glyph.
	if strings.Contains(out, "●○○○○") {
		t.Error("still shows a Mastery meter column")
	}
}

// mapLine is the line of the open map naming a Concept, joined with its
// wrapped notes.
func (u *tui) mapLine(title string) string {
	u.t.Helper()
	lines := strings.Split(ansi.Strip(u.m.ov.GetContent()), "\n")
	for i, l := range lines {
		if strings.Contains(l, title) {
			// with the wrapped notes below it
			for _, next := range lines[i+1:] {
				if !strings.HasPrefix(next, "      ") {
					break
				}
				l += " " + strings.TrimSpace(next)
			}
			return l
		}
	}
	u.t.Fatalf("no %q on the map:\n%s", title, ansi.Strip(u.m.ov.GetContent()))
	return ""
}

// The map is a list to choose from: ↑/↓ move the highlight, which starts on
// the current Concept; a highlighted locked Concept says what unlocks it;
// Enter practises an unlocked one.
func TestMapChoose(t *testing.T) {
	e := newEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 90, Height: 40})
	u.send("/map")
	if l := u.mapLine("Buffered vs unbuffered blocking"); !strings.HasPrefix(l, " ▸ ▶") {
		t.Errorf("the highlight doesn't start on the current Concept: %q", l)
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyUp}) // already at the top
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	u.key(tea.KeyPressMsg{Code: 'j', Text: "j"})
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	l := u.mapLine("WaitGroup fan-in with close")
	if !strings.HasPrefix(l, " ▸ 🔒") || !strings.Contains(l, "unlocks after Closing and ranging over channels") {
		t.Errorf("highlighted locked Concept: %q", l)
	}
	if l := u.mapLine("Closing and ranging over channels"); strings.Contains(l, "▸") || strings.Contains(l, "after") {
		t.Errorf("a locked Concept no longer highlighted: %q", l)
	}
	if !strings.Contains(u.screen(), "locked") || strings.Contains(u.screen(), "enter practise") {
		t.Errorf("hint bar on a locked Concept:\n%s", u.screen())
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !u.m.overlay || e.s.active != nil {
		t.Fatal("Enter on a locked Concept did something")
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	if l := u.mapLine("Data race on a shared map or counter"); !strings.HasPrefix(l, " ▸ ○") {
		t.Errorf("not on the ready Concept: %q", l)
	}
	if !strings.Contains(u.screen(), "enter practise") {
		t.Errorf("no Enter hint on a ready Concept:\n%s", u.screen())
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if u.m.overlay {
		t.Fatal("Enter didn't close the map")
	}
	if !strings.Contains(u.transcript(), "/practice race-shared-state") {
		t.Fatalf("Enter didn't practise the highlighted Concept:\n%s", u.transcript())
	}
	// Opening the map again starts on the current Concept.
	u.send("/map")
	if l := u.mapLine("Buffered vs unbuffered blocking"); !strings.HasPrefix(l, " ▸ ") {
		t.Errorf("the highlight doesn't start over: %q", l)
	}
}

// A highlighted Concept held back by Katas says which.
func TestMapKataCriteria(t *testing.T) {
	u := newTUI(t, kataEnv(t))
	u.update(tea.WindowSizeMsg{Width: 120, Height: 60})
	u.send("/map")
	for range len(u.m.s.catalog.Concepts) {
		if strings.Contains(u.mapLine(" ▸ "), "unlocks when these Katas are fluent: ") {
			return
		}
		u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	t.Errorf("no highlighted Concept names the Katas it waits on:\n%s", ansi.Strip(u.m.ov.GetContent()))
}

// On a short screen the highlight stays in view.
func TestMapFollowsHighlight(t *testing.T) {
	u := newTUI(t, newEnv(t))
	u.update(tea.WindowSizeMsg{Width: 80, Height: 6})
	u.send("/map")
	for range 5 {
		u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	if !strings.Contains(u.screen(), "▸ ○  Data race") {
		t.Errorf("the highlight is off screen:\n%s", u.screen())
	}
}

// The notes line up in a column with room to read, and no row is wider
// than the screen.
func TestMapNotesColumn(t *testing.T) {
	notes := []string{"unlocks ", "current Concept", "ready", "Mastery ", " Kata to make", " Katas to make"}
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
