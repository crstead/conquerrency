package shell

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/crstead/conquerrency/internal/schedule"
)

func TestMap(t *testing.T) {
	e := newEnv(t)
	out := e.must("/map", "1 · PRIMITIVES", "0 of 6 started", "◆  Buffered vs unbuffered blocking", "current Concept",
		"○  Closing and ranging over channels", "in line", "2 · PATTERNS", "coming later", "◆ current", "○ in line")
	if strings.Contains(out, "next new") || strings.Contains(out, "◆ next") {
		t.Error("still says next for the current Concept")
	}
	// Prerequisites don't lock anything: /next goes in curriculum order.
	for _, l := range strings.Split(out, "\n") {
		if !strings.Contains(l, "top Mastery") && (strings.Contains(l, "🔒") || strings.Contains(l, "after")) {
			t.Errorf("locks a Concept on its prerequisites: %q", l)
		}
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
// the current Concept, and Enter practises the highlighted one.
func TestMapChoose(t *testing.T) {
	e := newEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 90, Height: 40})
	u.send("/map")
	if l := u.mapLine("Buffered vs unbuffered blocking"); !strings.HasPrefix(l, " ▸ ◆") {
		t.Errorf("the highlight doesn't start on the current Concept: %q", l)
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyUp}) // already at the top
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	u.key(tea.KeyPressMsg{Code: 'j', Text: "j"})
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	if l := u.mapLine("WaitGroup fan-in with close"); !strings.HasPrefix(l, " ▸ ○") || !strings.Contains(l, "in line") {
		t.Errorf("highlighted Concept in line: %q", l)
	}
	if !strings.Contains(u.screen(), "enter practise") || strings.Contains(u.screen(), "anyway") {
		t.Errorf("hint bar on a Concept in line:\n%s", u.screen())
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if u.m.overlay {
		t.Fatal("Enter didn't close the map")
	}
	if !strings.Contains(u.transcript(), "/practice waitgroup-fan-in") {
		t.Fatalf("Enter didn't practise the highlighted Concept:\n%s", u.transcript())
	}
	// Opening the map again starts on the current Concept.
	u.send("/map")
	if l := u.mapLine("Buffered vs unbuffered blocking"); !strings.HasPrefix(l, " ▸ ") {
		t.Errorf("the highlight doesn't start over: %q", l)
	}
}

// A Concept held back by Drills is locked: highlighted, it says which, and
// Enter still practises it, as /practice overrides the hold.
func TestMapDrillLock(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 120, Height: 60})
	u.send("/map")
	for range len(e.s.catalog.Concepts) {
		if l := u.mapLine(" ▸ "); strings.Contains(l, "🔒") {
			if !strings.Contains(l, "unlocks when these Drills are fluent:") || strings.Contains(l, "unlocks after") || strings.Contains(l, "/drill") {
				t.Errorf("highlighted locked Concept: %q", l)
			}
			// The Drills go by title with the id after it, as cards show
			// them, one to a line with where it stands.
			id, _ := e.s.MapChoice()
			for _, kid := range schedule.HeldConcepts(e.s.drills, e.drillStates())[id] {
				k, _ := e.s.catalog.Drill(kid)
				if !strings.Contains(l, "• "+k.Title+" ("+kid+") · ") {
					t.Errorf("doesn't name Drill %s as Title (id): %q", kid, l)
				}
			}
			// /drill is pointed to once on the page, in the Drills bar.
			if n := strings.Count(ansi.Strip(u.m.ov.GetContent()), "/drill"); n != 1 {
				t.Errorf("/drill is on the page %d times:\n%s", n, ansi.Strip(u.m.ov.GetContent()))
			}
			if !strings.Contains(u.screen(), "enter practise anyway") {
				t.Errorf("hint bar on a locked Concept:\n%s", u.screen())
			}
			u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			if u.m.overlay || !strings.Contains(u.transcript(), "/practice "+id) {
				t.Fatalf("Enter didn't practise the locked Concept:\n%s", u.transcript())
			}
			return
		}
		u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	t.Errorf("no Concept locked by its Drills:\n%s", ansi.Strip(u.m.ov.GetContent()))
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
	notes := []string{"in line", "current Concept", "Mastery ", " Drill to make", " Drills to make"}
	for _, env := range []*env{newEnv(t), drillEnv(t)} {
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
							at = j - 1 // the count before " Drills"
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
			if strings.Contains(strings.ToLower(u.m.ov.GetContent()), "kata") {
				t.Errorf("width %d: the map still says Kata", width)
			}
		}
	}
}

func TestPlural(t *testing.T) {
	if got := plural(1, "Drill"); got != "1 Drill" {
		t.Errorf("plural(1) = %q", got)
	}
	if got := plural(2, "Drill"); got != "2 Drills" {
		t.Errorf("plural(2) = %q", got)
	}
}

// drillStates is where each of the session's Drills stands.
func (e *env) drillStates() []schedule.DrillState {
	e.t.Helper()
	var b strings.Builder
	states, ok := e.s.drillStates(&b)
	if !ok {
		e.t.Fatal(b.String())
	}
	return states
}
