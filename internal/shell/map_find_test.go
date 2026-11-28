package shell

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var keyBackspace = tea.KeyPressMsg{Code: tea.KeyBackspace}

// typeKeys types text into the TUI a key at a time.
func (u *tui) typeKeys(text string) {
	for _, r := range text {
		u.key(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

// mapList is the map's list as shown, without the pinned head and panel.
func (u *tui) mapList() string { return ansi.Strip(u.m.ov.GetContent()) }

// mapHead is the map's pinned head: the Now line, the tabs and the find line.
func (u *tui) mapHead() string { return ansi.Strip(strings.Join(u.m.ovHead, "\n")) }

// footer is the hint bar, the screen's last line.
func (u *tui) footer() string { l := u.screenLines(); return l[len(l)-1] }

// / starts a find: each key typed narrows the tab to the rows whose title
// or id matches, the highlight on the best match; ↑/↓ and Enter work as
// before; letters that are keys elsewhere on the map (q, j, h) are typed.
// Esc clears the find and keeps the highlight; a second Esc closes the map.
func TestMapFind(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 90, Height: 40})
	u.send("/map")
	if !strings.Contains(u.footer(), "/ find") {
		t.Errorf("footer lacks / find: %q", u.footer())
	}
	target := e.cat.Concepts[2]
	other := e.cat.Concepts[0]
	u.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	if !strings.Contains(u.mapHead(), "Find:") {
		t.Fatalf("no find line in the head:\n%s", u.mapHead())
	}
	if !strings.Contains(u.footer(), "type to find") || !strings.Contains(u.footer(), "esc clears") {
		t.Errorf("find footer: %q", u.footer())
	}
	u.typeKeys(target.Title)
	if !strings.Contains(u.mapHead(), "Find: "+target.Title) {
		t.Errorf("the find line doesn't show the query:\n%s", u.mapHead())
	}
	if !strings.Contains(u.mapList(), target.Title) || strings.Contains(u.mapList(), other.Title) {
		t.Errorf("the list isn't narrowed to %q:\n%s", target.Title, u.mapList())
	}
	if got, _ := e.s.MapChoice(); got != "/practice "+target.ID {
		t.Errorf("highlight on %q, want the match", got)
	}
	if !u.m.overlay {
		t.Fatal("typing closed the map")
	}
	u.key(keyBackspace)
	if !strings.Contains(u.mapHead(), "Find: "+target.Title[:len(target.Title)-1]) {
		t.Errorf("backspace didn't delete:\n%s", u.mapHead())
	}
	u.key(keyEsc)
	if !u.m.overlay {
		t.Fatal("the first Esc closed the map")
	}
	if strings.Contains(u.mapHead(), "Find:") || !strings.Contains(u.mapList(), other.Title) {
		t.Errorf("Esc didn't clear the find:\n%s\n%s", u.mapHead(), u.mapList())
	}
	if got, _ := e.s.MapChoice(); got != "/practice "+target.ID {
		t.Errorf("after Esc the highlight is %q, not the match", got)
	}
	u.key(keyEsc)
	if u.m.overlay {
		t.Error("the second Esc didn't close the map")
	}
}

// Enter on a match starts it; with no match Enter does nothing, and the
// find line says so, and how many the other tab has.
func TestMapFindEnterAndNoMatches(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 90, Height: 40})
	u.send("/map")
	u.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	u.typeKeys("zqxzqx")
	if !strings.Contains(u.mapHead(), "no matches") {
		t.Errorf("no 'no matches':\n%s", u.mapHead())
	}
	u.key(keyEnter)
	if !u.m.overlay {
		t.Fatal("Enter with no match closed the map")
	}
	for range 6 {
		u.key(keyBackspace)
	}
	// A Drill's id: on Concepts nothing matches, and the line points to Drills.
	u.typeKeys("wait-for-all")
	if h := u.mapHead(); !strings.Contains(h, "no matches") || !strings.Contains(h, "on Drills") {
		t.Errorf("no pointer to the Drills tab:\n%s", h)
	}
	u.key(keyRight) // the find carries over
	if got, _ := e.s.MapChoice(); got != "/drill wait-for-all" {
		t.Fatalf("on Drills the highlight is %q", got)
	}
	u.key(keyEnter)
	if u.m.overlay || e.s.rep == nil || e.s.rep.k.ID != "wait-for-all" {
		t.Error("Enter didn't start the match")
	}
}

// On a Concept, d opens the Drills tab showing only the Drills that help
// it, the head naming the Concept; Esc shows every Drill again, and a
// second Esc closes the map. The panel says d does it, and a Concept
// without Drills ignores d.
func TestMapDrillsThatHelp(t *testing.T) {
	e := drillEnv(t)
	drillHistory(e)
	tags := map[string][]string{}
	for _, d := range e.cat.Drills {
		for _, c := range d.Concepts {
			tags[c] = append(tags[c], d.ID)
		}
	}
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 90, Height: 60})
	u.send("/map")
	e.s.mapState.selected = "waitgroup-fan-in"
	u.key(keyEsc) // nothing to clear: closes
	u.send("/map")
	e.s.mapState.selected = "waitgroup-fan-in"
	u.m.redrawMap(0)
	if p := ansi.Strip(strings.Join(u.m.ovPanel, "\n")); !strings.Contains(p, "Drills that help · d shows them") {
		t.Errorf("the panel doesn't say what d does:\n%s", p)
	}
	u.key(tea.KeyPressMsg{Code: 'd', Text: "d"})
	k, _ := e.cat.Concept("waitgroup-fan-in")
	if h := u.mapHead(); !strings.Contains(h, "Drills that help: "+k.Title) || !strings.Contains(h, "esc shows all") {
		t.Errorf("head:\n%s", h)
	}
	if !strings.Contains(u.footer(), "esc shows all") {
		t.Errorf("footer: %q", u.footer())
	}
	if e.s.mapState.tab != tabDrills {
		t.Fatal("d didn't open the Drills tab")
	}
	if got := e.s.mapState.drills; !slices.Equal(got, tags["waitgroup-fan-in"]) {
		t.Errorf("Drills shown %v, want %v", got, tags["waitgroup-fan-in"])
	}
	for _, d := range e.cat.Drills {
		if shown := strings.Contains(u.mapList(), " "+d.Title+"  "); shown != slices.Contains(tags["waitgroup-fan-in"], d.ID) {
			t.Errorf("%s shown = %v", d.ID, shown)
		}
	}
	u.key(keyEsc)
	if !u.m.overlay || len(e.s.mapState.drills) != len(e.cat.Drills) {
		t.Fatalf("Esc didn't show every Drill (%d shown)", len(e.s.mapState.drills))
	}
	u.key(keyEsc)
	if u.m.overlay {
		t.Error("the second Esc didn't close the map")
	}

	// A Concept no Drill helps: d does nothing, and the panel doesn't offer it.
	none := ""
	for _, c := range e.cat.Concepts {
		if len(tags[c.ID]) == 0 {
			none = c.ID
			break
		}
	}
	if none == "" {
		t.Skip("every Concept has a Drill")
	}
	u.send("/map")
	e.s.mapState.selected = none
	u.key(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if e.s.mapState.tab != tabConcepts {
		t.Error("d on a Concept without Drills switched tabs")
	}
}

// Leaving the Drills tab drops the Concept's filter.
func TestMapDrillsThatHelpDroppedOnLeaving(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 90, Height: 60})
	u.send("/map")
	e.s.mapState.selected = "waitgroup-fan-in"
	u.key(tea.KeyPressMsg{Code: 'd', Text: "d"})
	u.key(keyLeft)
	u.key(keyRight)
	if len(e.s.mapState.drills) != len(e.cat.Drills) || strings.Contains(u.mapHead(), "Drills that help") {
		t.Error("the filter outlived leaving the tab")
	}
}

// The map's footer has no line counter: its list scrolls to follow the
// highlight.
func TestMapFooterHasNoCounter(t *testing.T) {
	u := newTUI(t, drillEnv(t))
	u.update(tea.WindowSizeMsg{Width: 80, Height: 20})
	u.send("/map")
	if f := u.footer(); strings.Contains(f, " of ") {
		t.Errorf("footer %q has a counter", f)
	}
}

// The map's find matches a row only on a run of letters (a prefix, a
// word's start or anywhere) or on the starts of its words in order, never
// on letters scattered through it; a query with spaces needs every word.
func TestMapMatchIsStrict(t *testing.T) {
	for _, c := range []struct {
		query, s string
		want     bool
	}{
		{"chan", "A nil channel to disable a select case", true},
		{"chan", "Hot-swap a config with atomic.Pointer", false},
		{"chan", "Cancel with a cause and context.Cause", false},
		{"wfa", "wait-for-all", true},
		{"WFA", "wait-for-all", true},
		{"shared map", "Data race on a shared map or counter", true},
		{"map race", "Data race on a shared map or counter", true},
		{"map zebra", "Data race on a shared map or counter", false},
		{"zzz", "wait-for-all", false},
	} {
		if _, got := mapMatch(c.query, c.s); got != c.want {
			t.Errorf("mapMatch(%q, %q) = %v, want %v", c.query, c.s, got, c.want)
		}
	}
	// A run beats initials, and a prefix beats a run.
	run, _ := mapMatch("for", "wait-for-all")
	ini, _ := mapMatch("wfa", "wait-for-all")
	pre, _ := mapMatch("wait", "wait-for-all")
	if pre <= run || run <= ini {
		t.Errorf("scores: prefix %d, run %d, initials %d", pre, run, ini)
	}
}

// In the hint bars each key is bold and what it does isn't: the map's
// footer, a view's and the main screen's.
func TestHintKeysBold(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 100, Height: 40})
	raw := func() string { l := strings.Split(u.m.View().Content, "\n"); return l[len(l)-1] }
	for _, k := range []string{"tab", "pgup/pgdn"} {
		if !strings.Contains(raw(), hintKeyStyle.Render(k)) {
			t.Errorf("main bar: %q isn't bold: %q", k, raw())
		}
	}
	u.send("/map")
	for _, k := range []string{"←/→", "↑/↓", "/", "enter", "esc"} {
		if !strings.Contains(raw(), hintKeyStyle.Render(k)) {
			t.Errorf("map footer: %q isn't bold: %q", k, raw())
		}
	}
	for _, word := range []string{"practise", "back", "/map"} {
		if strings.Contains(raw(), hintKeyStyle.Render(word)) {
			t.Errorf("map footer: %q is bold: %q", word, raw())
		}
	}
	u.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	if strings.Contains(raw(), hintKeyStyle.Render("type")) {
		t.Errorf("'type to find' has no key, yet: %q", raw())
	}
	u.key(keyEsc)
	u.key(keyEsc)
	u.send("/stats")
	for _, k := range []string{"esc", "pgup/pgdn", "↑/↓", "home/end"} {
		if !strings.Contains(raw(), hintKeyStyle.Render(k)) {
			t.Errorf("/help footer: %q isn't bold: %q", k, raw())
		}
	}
}

// The slash menu's hint bolds its keys too.
func TestSlashMenuHintKeysBold(t *testing.T) {
	u := newTUI(t, drillEnv(t))
	u.m.input.SetValue("/")
	u.update(tea.WindowSizeMsg{Width: 100, Height: 40})
	if v := u.m.View().Content; !strings.Contains(v, hintKeyStyle.Render("tab")) || !strings.Contains(v, hintStyle.Render("complete")) {
		t.Errorf("slash menu hint: %q", v)
	}
}

// A part's last word is what its keys do, even when it's a key's name:
// in "←/→ tab" the tab is the map's, not the Tab key.
func TestHintLastWordIsNeverAKey(t *testing.T) {
	got := styleHint("←/→ tab · tab menu · pgup/pgdn ↑/↓ scroll")
	want := hintKeyStyle.Render("←/→") + hintStyle.Render(" ") + hintStyle.Render("tab") + hintStyle.Render(" · ") +
		hintKeyStyle.Render("tab") + hintStyle.Render(" ") + hintStyle.Render("menu") + hintStyle.Render(" · ") +
		hintKeyStyle.Render("pgup/pgdn") + hintStyle.Render(" ") + hintKeyStyle.Render("↑/↓") + hintStyle.Render(" ") + hintStyle.Render("scroll")
	if got != want {
		t.Errorf("styleHint:\n got %q\nwant %q", got, want)
	}
}

// On /help, ←/→ (and h/l) switch between the Guide and Commands, the tabs
// stay pinned on top, and the footer says so and fits 80 columns.
func TestHelpTabKeys(t *testing.T) {
	e := newEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 80, Height: 20})
	u.send("/help")
	if !strings.Contains(u.mapHead(), "Guide") || !strings.Contains(u.mapList(), "WHAT IT'S FOR") {
		t.Fatalf("head:\n%s\nlist:\n%s", u.mapHead(), u.mapList())
	}
	if f := u.footer(); !strings.Contains(f, "←/→ tab") || strings.Contains(f, "…") {
		t.Errorf("footer: %q", f)
	}
	u.key(keyRight)
	if !strings.Contains(u.mapList(), "WHILE WORKING") || u.m.ov.YOffset() != 0 {
		t.Error("→ didn't open Commands at the top")
	}
	u.key(tea.KeyPressMsg{Code: 'h', Text: "h"})
	if !strings.Contains(u.mapList(), "WHAT IT'S FOR") {
		t.Error("h didn't go back to the Guide")
	}
}
