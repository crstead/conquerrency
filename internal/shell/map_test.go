package shell

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestMap(t *testing.T) {
	e := newEnv(t)
	out := e.must("/map", "1 · PRIMITIVES", "0 of 6 started", "◆  Buffered vs unbuffered blocking", "current Concept",
		"○  WaitGroup fan-in with close", "available", "2 · PATTERNS", "coming later", "◆ current", "○ available")
	if strings.Contains(out, "in line") {
		t.Error("still says in line")
	}
	if strings.Contains(out, "next new") || strings.Contains(out, "◆ next") {
		t.Error("still says next for the current Concept")
	}
	// A Concept whose Prerequisite hasn't had a pass is locked.
	if !strings.Contains(out, "🔒 Closing and ranging over channels") {
		t.Errorf("Closing and ranging over channels isn't locked:\n%s", out)
	}
	e.do("/practice channels")
	e.do("/giveup")
	out = e.must("/map", "1 of 6 started", "●  Buffered vs unbuffered blocking", "Mastery 1/5 · review tomorrow",
		"🔒 Closing and ranging over channels")
	// No Mastery meter column: its dots read as the "started" glyph.
	if strings.Contains(out, "●○○○○") {
		t.Error("still shows a Mastery meter column")
	}
	e.pass("buffered-vs-unbuffered")
	e.must("/map", "○  Closing and ranging over channels")
}

// mapPanel is the part of /map's output below the last level's heading.
// panelList is the list under a header line in a panel: the lines after
// it, indented deeper, up to the first blank line; nil if there's no
// such header.
func panelList(panel, header string) []string {
	lines := strings.Split(ansi.Strip(panel), "\n")
	indent := func(l string) int { return len(l) - len(strings.TrimLeft(l, " ")) }
	for i, l := range lines {
		// A header may end with a key's hint: "Drills that help · d shows them".
		if h, _, _ := strings.Cut(strings.TrimSpace(l), " · "); h != header {
			continue
		}
		var items []string
		for _, m := range lines[i+1:] {
			if strings.TrimSpace(m) == "" || indent(m) <= indent(l) {
				break
			}
			items = append(items, strings.TrimSpace(m))
		}
		return items
	}
	return nil
}

func mapPanel(t *testing.T, out string) string {
	t.Helper()
	i := strings.Index(out, "4 · SYSTEMS")
	if i < 0 {
		t.Fatalf("no level 4:\n%s", out)
	}
	return out[i:]
}

// The highlighted Concept's details sit on a panel below the list: its
// status and its Prerequisites, each with whether it has had a pass.
func TestMapPanel(t *testing.T) {
	e := prereqEnv(t)
	e.do("/next")
	e.do("/giveup") // buffered-vs-unbuffered, not passed
	e.do("/next")   // buffered-vs-unbuffered again: every other Concept waits on a pass of it
	e.do("/giveup")
	// Nothing is current: the highlight starts on what /next offers, the
	// unmet Prerequisite.
	p := mapPanel(t, e.must("/map"))
	if !strings.Contains(p, "Buffered vs unbuffered blocking") || !strings.Contains(p, "Mastery 1/5 · review tomorrow") || strings.Contains(p, "Unlocked by:") {
		t.Errorf("panel on buffered-vs-unbuffered:\n%s", p)
	}
	e.s.MapMove(1)
	p = mapPanel(t, e.must("/map"))
	if !strings.Contains(p, "Closing and ranging over channels") || strings.Contains(p, "Not started") ||
		!slices.Contains(panelList(p, "Unlocked by"), "Buffered vs unbuffered blocking ✗") {
		t.Errorf("panel on close-and-range:\n%s", p)
	}
	e.pass("buffered-vs-unbuffered")
	out := e.must("/map", "◆  Closing and ranging over channels")
	if p = mapPanel(t, out); !slices.Contains(panelList(p, "Unlocked by"), "Buffered vs unbuffered blocking ✓") {
		t.Errorf("panel after the pass:\n%s", p)
	}
	// The legend comes last.
	lines := strings.Split(strings.TrimRight(out, "\n "), "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, "top Mastery") || !strings.Contains(last, "🔒") {
		t.Errorf("the legend isn't last: %q", last)
	}
	// Drills aren't listed under any row, and the Concepts tab doesn't
	// point to /drill: the Drills tab's bar does.
	for _, d := range e.cat.Drills {
		if strings.Contains(out, "("+d.ID+")") {
			t.Errorf("the map lists Drill %s", d.ID)
		}
	}
	if n := strings.Count(out, "/drill"); n != 0 {
		t.Errorf("/drill is on the Concepts tab %d times", n)
	}
}

// mapLine is the line of the open map naming a Concept.
func (u *tui) mapLine(title string) string {
	u.t.Helper()
	for _, l := range strings.Split(ansi.Strip(u.m.ov.GetContent()), "\n") {
		if strings.Contains(l, title) {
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
	if strings.Contains(u.screen(), "Not started") {
		t.Errorf("the panel still has a Not started line:\n%s", u.screen())
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	u.key(tea.KeyPressMsg{Code: 'j', Text: "j"})
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	if l := u.mapLine("WaitGroup fan-in with close"); !strings.HasPrefix(l, " ▸ ○") || !strings.Contains(l, "available") {
		t.Errorf("highlighted available Concept: %q", l)
	}
	if !strings.Contains(u.screen(), "enter practise") || strings.Contains(u.screen(), "anyway") {
		t.Errorf("hint bar on an available Concept:\n%s", u.screen())
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyUp})
	u.key(tea.KeyPressMsg{Code: tea.KeyUp}) // Closing and ranging over channels
	if !slices.Contains(panelList(u.screen(), "Unlocked by"), "Buffered vs unbuffered blocking ✗") {
		t.Errorf("panel doesn't give a locked Concept's Needs:\n%s", u.screen())
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if u.m.overlay {
		t.Fatal("Enter didn't close the map")
	}
	if !strings.Contains(u.transcript(), "/practice waitgroup-fan-in") {
		t.Fatal("Enter didn't practise the highlighted Concept")
	}
	// Opening the map again starts on the current Concept.
	u.send("/map")
	if l := u.mapLine("Buffered vs unbuffered blocking"); !strings.HasPrefix(l, " ▸ ") {
		t.Errorf("the highlight doesn't start over: %q", l)
	}
}

// The panel stays put below the list as the highlight moves, so no row
// shifts; a locked Concept says what it needs, and Enter still practises
// it, as /practice overrides Prerequisites.
func TestMapPanelIsFixed(t *testing.T) {
	e := prereqEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 100, Height: 50})
	u.send("/map")
	rows := func() string {
		return strings.ReplaceAll(ansi.Strip(u.m.ov.GetContent()), " ▸ ", "   ")
	}
	before, heightBefore := rows(), len(u.screenLines())
	if strings.Contains(before, "Unlocked by") || strings.Contains(before, "Not started") {
		t.Fatalf("details between the rows:\n%s", before)
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyDown}) // close-and-range, locked
	if after := rows(); after != before {
		t.Errorf("rows moved with the highlight:\n%s\nthen\n%s", before, after)
	}
	screen := u.screen()
	if !slices.Contains(panelList(screen, "Unlocked by"), "Buffered vs unbuffered blocking ✗") {
		t.Errorf("no panel on the screen:\n%s", screen)
	}
	if len(u.screenLines()) != heightBefore {
		t.Errorf("the screen changed height")
	}
	if l := u.mapLine("Closing and ranging over channels"); !strings.HasPrefix(l, " ▸ 🔒") {
		t.Errorf("highlighted locked Concept: %q", l)
	}
	if !strings.Contains(screen, "enter practise anyway") {
		t.Errorf("hint bar on a locked Concept:\n%s", screen)
	}
	if n := strings.Count(screen, "/drill"); n != 0 {
		t.Errorf("/drill is on the screen %d times:\n%s", n, screen)
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter}) // asks first
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if u.m.overlay || e.s.active == nil || e.s.active.ex.Concept != "close-and-range" {
		t.Fatal("a second Enter didn't practise the locked Concept")
	}
}

// On a short screen the highlight stays in view.
func TestMapFollowsHighlight(t *testing.T) {
	u := newTUI(t, newEnv(t))
	u.update(tea.WindowSizeMsg{Width: 80, Height: 6})
	u.send("/map")
	for range 5 {
		u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	if !strings.Contains(u.screen(), "▸ 🔒 Data race") {
		t.Errorf("the highlight is off screen:\n%s", u.screen())
	}
}

// The notes line up in a column with room to read, and no row is wider
// than the screen.
func TestMapNotesColumn(t *testing.T) {
	notes := []string{"available", "current Concept", "Mastery ", " Drill to make", " Drills to make"}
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

// Enter on a locked Concept asks first: the panel says so and a second
// Enter practises it; moving away or closing the map cancels.
func TestMapLockedNeedsSecondEnter(t *testing.T) {
	e := newEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 90, Height: 40})
	u.send("/map")
	u.key(tea.KeyPressMsg{Code: tea.KeyDown}) // Closing and ranging over channels, locked
	if l := u.mapLine("Closing and ranging over channels"); !strings.HasPrefix(l, " ▸ 🔒") {
		t.Fatalf("not on the locked Concept: %q", l)
	}
	const ask = "Enter again to practise anyway, before it's unlocked · Esc cancels"
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !u.m.overlay || !strings.Contains(u.screen(), ask) {
		t.Fatalf("first Enter didn't ask:\n%s", u.screen())
	}
	if strings.Contains(u.transcript(), "/practice close-and-range") {
		t.Fatal("first Enter practised the locked Concept")
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !u.m.overlay {
		t.Fatal("Esc on the question closed the map")
	}
	if strings.Contains(u.screen(), ask) {
		t.Error("Esc didn't cancel the question")
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	u.key(tea.KeyPressMsg{Code: tea.KeyDown})
	u.key(tea.KeyPressMsg{Code: tea.KeyUp})
	if strings.Contains(u.screen(), ask) {
		t.Error("moving away didn't cancel the question")
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if u.m.overlay || !strings.Contains(u.transcript(), "/practice close-and-range") {
		t.Fatal("second Enter didn't practise the locked Concept")
	}
}

// A locked Concept you chose to practise stays shown as locked, not in
// progress: the Now line already says what's in progress.
func TestMapLockedInProgressStaysLocked(t *testing.T) {
	e := prereqEnv(t)
	e.do("/practice close-and-range")
	out := e.must("/map", "Now: an exercise on Closing and ranging over channels")
	if l := lineWith(t, out, "🔒 Closing and ranging over channels"); strings.Contains(l, "in progress") {
		t.Errorf("locked row shows in progress: %q", l)
	}
}

// The panel names the highlighted Concept with its id in brackets, the
// name /practice takes; the row keeps only the title.
func TestMapPanelGivesTheConceptID(t *testing.T) {
	e := prereqEnv(t)
	for _, k := range e.cat.Concepts[:3] {
		e.s.mapState.selected = k.ID
		out := e.do("/map")
		if p := mapPanel(t, out); !strings.Contains(p, k.Title+" ("+k.ID+")") {
			t.Errorf("the panel doesn't give %s's id:\n%s", k.ID, p)
		}
		if n := strings.Count(out, "("+k.ID+")"); n != 1 {
			t.Errorf("%s's id shows %d times, not once, in the panel", k.ID, n)
		}
	}
}

// On day one, with all the content, only the first Concept is open: every
// other Concept in the map is locked.
func TestMapDayOneOnlyFirstConceptOpen(t *testing.T) {
	e := newEnv(t)
	e.cat = catalogOf(t, "exercises/")
	e.s = e.open()
	out := e.do("/map")
	for _, k := range e.cat.Concepts[1:] {
		if l := lineWith(t, out, k.Title); !strings.Contains(l, "🔒") {
			t.Errorf("open on day one: %q", strings.TrimSpace(l))
		}
	}
}

// Every legend item's word starts the same distance from the start of its
// glyph, two cells, whether the glyph is one cell wide or two (🔒).
func TestMapLegendSpacing(t *testing.T) {
	e := newEnv(t)
	e.s.SetWidth(200)
	out := strings.TrimRight(e.do("/map"), "\n")
	legend := strings.TrimSpace(out[strings.LastIndex(out, "\n")+1:])
	for _, item := range strings.Split(legend, "  ") {
		item = strings.TrimSpace(item)
		i := strings.IndexFunc(item, func(r rune) bool { return r >= 'a' && r <= 'z' })
		if i < 0 {
			continue
		}
		if w := ansi.StringWidth(item[:i]); w != 2 {
			t.Errorf("%q: its word starts %d cells after its glyph, not 2", item, w)
		}
	}
}
