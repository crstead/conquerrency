package shell

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
)

var (
	keyLeft  = tea.KeyPressMsg{Code: tea.KeyLeft}
	keyRight = tea.KeyPressMsg{Code: tea.KeyRight}
	keyDown  = tea.KeyPressMsg{Code: tea.KeyDown}
	keyUp    = tea.KeyPressMsg{Code: tea.KeyUp}
	keyEnter = tea.KeyPressMsg{Code: tea.KeyEnter}
)

// openMap is /map as newly opened.
func (e *env) openMap() string {
	e.t.Helper()
	e.s.MapReset()
	return e.do("/map")
}

// lineWith is the line of out that contains want.
func lineWith(t *testing.T, out, want string) string {
	t.Helper()
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, want) {
			return l
		}
	}
	t.Fatalf("no line with %q:\n%s", want, out)
	return ""
}

// panelOf is the map's panel: the last lines of the last map drawn.
func (e *env) panelOf(out string) string {
	e.t.Helper()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	n := e.s.MapPanelLines()
	if n == 0 || n > len(lines) {
		e.t.Fatalf("panel of %d lines in %d", n, len(lines))
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}

// drillLine is the row of the Drill on the Drills tab, by its id.
func drillLine(t *testing.T, out string, id string) string {
	t.Helper()
	title := drillTitle(t, id)
	for _, l := range strings.Split(out, "\n") {
		if p := ansi.Strip(l); strings.Contains(p, " "+title+"  ") && strings.HasPrefix(p, " ") {
			return l
		}
	}
	t.Fatalf("no row for %s:\n%s", id, out)
	return ""
}

// drillTitle is the Drill's title in the catalog.
func drillTitle(t *testing.T, id string) string {
	t.Helper()
	k, ok := catalogOf(t, "drills/").Drill(id)
	if !ok {
		t.Fatalf("no Drill %s", id)
	}
	return k.Title
}

// Idle, the map's top line sums up the tab: on Concepts the Concepts bar
// (passes, Reviews due, /next), on Drills the Drills bar. During a Rep it
// says which Drill is in progress, and during an exercise which Concept,
// never the exercise (ADR 0003).
func TestMapNowLine(t *testing.T) {
	e := drillEnv(t)
	out := e.openMap()
	first := strings.Split(out, "\n")[0]
	want := fmt.Sprintf("0 of %d passed", len(e.cat.Concepts)) // counts only: no /next
	if !strings.HasPrefix(first, " CONCEPTS  [") || !strings.HasSuffix(first, want) || strings.Contains(out, "DRILLS  [") {
		t.Errorf("idle Concepts tab's top line: %q", first)
	}
	e.s.MapTab(1)
	out = e.do("/map")
	if first := strings.Split(out, "\n")[0]; !strings.HasPrefix(first, " DRILLS  [") || !strings.HasSuffix(first, "learning") || strings.Contains(out, "CONCEPTS  [") {
		t.Errorf("idle Drills tab's top line: %q", first)
	}
	e.do("/drill")
	out = e.openMap()
	if first := strings.Split(out, "\n")[0]; first != "Now: Drill - "+e.s.rep.k.Title+" · Esc returns to it" {
		t.Errorf("top line during a Rep: %q", first)
	}
	if strings.Contains(out, "DRILLS  [") || strings.Contains(out, "CONCEPTS  [") {
		t.Error("a bar shows during a Rep")
	}
	e.do("/next") // ends the Drill session, starts an exercise
	ex := e.s.active.ex
	k, _ := e.cat.Concept(ex.Concept)
	out = e.openMap()
	if first := strings.Split(out, "\n")[0]; first != "Now: Exercise - "+k.Title+" · Esc returns to it" {
		t.Errorf("top line during an exercise: %q", first)
	}
	if strings.Contains(out, ex.ID) || strings.Contains(out, ex.Title) || strings.Contains(out, "DRILLS  [") || strings.Contains(out, "CONCEPTS  [") {
		t.Error("the map names the exercise, or shows the Drills bar, during an exercise")
	}
	if l := lineWith(t, out, "  "+k.Title); !strings.HasSuffix(l, "in progress") {
		t.Errorf("the exercise's Concept row: %q", l)
	}
	if n := strings.Count(out, "in progress"); n != 1 {
		t.Errorf("%d rows are in progress", n)
	}
}

// The map has two tabs: it opens on Concepts, or on Drills during a Rep.
func TestMapTabs(t *testing.T) {
	e := drillEnv(t)
	out := e.openMap()
	if !strings.Contains(out, "[Concepts]  Drills") || !strings.Contains(out, "1 · PRIMITIVES") || strings.Contains(out, "(wait-for-all)") {
		t.Errorf("the map doesn't open on Concepts:\n%s", out)
	}
	e.s.MapTab(1)
	out = e.do("/map")
	if !strings.Contains(out, " Concepts  [Drills]") || strings.Contains(out, "1 · PRIMITIVES") || !strings.Contains(out, "(wait-for-all)") {
		t.Errorf("the Drills tab:\n%s", out)
	}
	e.s.MapTab(1) // already the last
	if out := e.do("/map"); !strings.Contains(out, "[Drills]") {
		t.Error("moved past the last tab")
	}
	e.do("/drill")
	out = e.openMap()
	if !strings.Contains(out, "[Drills]") {
		t.Errorf("the map doesn't open on Drills during a Rep:\n%s", out)
	}
	if l := drillLine(t, out, e.s.rep.k.ID); !strings.HasPrefix(l, " ▸ ") || !strings.Contains(out, "Now: Drill") {
		t.Errorf("the active Drill's row: %q", l)
	}
	if line, _ := e.s.MapChoice(); line != "/drill "+e.s.rep.k.ID {
		t.Errorf("choice during a Rep = %q", line)
	}
	// Without Drills there are no tabs.
	if out := newEnv(t).openMap(); strings.Contains(out, "Drills]") || strings.Contains(out, "[Concepts]") {
		t.Errorf("tabs without Drills:\n%s", out)
	}
}

// The Drills tab lists every Drill in drills.toml order, under Primitives
// and Patterns.
func TestMapDrillsGrouped(t *testing.T) {
	e := drillEnv(t)
	e.s.MapReset()
	e.s.MapTab(1)
	out := e.do("/map")
	prim, pat := strings.Index(out, " PRIMITIVES "), strings.Index(out, " PATTERNS ")
	if prim < 0 || pat < prim {
		t.Fatalf("no Primitives then Patterns headings:\n%s", out)
	}
	last := map[string]int{}
	for _, k := range e.cat.Drills {
		i := strings.Index(out, " "+k.Title+"  ")
		if i < 0 {
			t.Errorf("%s isn't listed", k.ID)
			continue
		}
		if in := i > pat; in != (k.Group == exercise.GroupPattern) {
			t.Errorf("%s is under the wrong heading", k.ID)
		}
		if i < last[k.Group] {
			t.Errorf("%s is out of drills.toml order", k.ID)
		}
		last[k.Group] = i
	}
	if !strings.Contains(lineWith(t, out, " PRIMITIVES "), "0 of ") {
		t.Errorf("Primitives heading: %q", lineWith(t, out, " PRIMITIVES "))
	}
}

// drillHistory gives a Drill of each status.
func drillHistory(e *env) {
	e.addRep("wait-for-all", attempts.Pass, true, 2) // fluent at once
	e.addRep("ping-pong", attempts.GiveUp, false, 3) // learning,
	e.addRep("ping-pong", attempts.Pass, true, 1)    // clean on one day
	e.addRep("generator", attempts.Pass, true, 8)    // fluent, due yesterday
	e.addRep("detect-closed", attempts.GiveUp, false, 0)
	e.addRep("fan-in", attempts.Pass, true, 0) // fluent, today
}

// Each Drill row has a status note.
func TestMapDrillNotes(t *testing.T) {
	e := drillEnv(t)
	drillHistory(e)
	e.s.MapReset()
	e.s.MapTab(1)
	out := e.do("/map")
	for id, want := range map[string][]string{
		"wait-for-all":   {"✔", "maintenance in 5 days"},
		"ping-pong":      {"●", "clean on 1 of 3 days"},
		"generator":      {"◷", "due for maintenance"},
		"detect-closed":  {"●", "clean on 0 of 3 days · today"},
		"fan-in":         {"✔", "maintenance", "· today"},
		"buffered-queue": {"○", "new"},
	} {
		l := drillLine(t, out, id)
		for _, w := range want {
			if !strings.Contains(l, w) {
				t.Errorf("%s's row lacks %q: %q", id, w, l)
			}
		}
	}
	if l := drillLine(t, out, "ping-pong"); strings.Contains(l, "today") {
		t.Errorf("ping-pong is done today: %q", l)
	}
	// The legend explains the glyphs.
	lines := strings.Split(strings.TrimRight(out, "\n "), "\n")
	if l := lines[len(lines)-1]; !strings.Contains(l, "✔ fluent") || !strings.Contains(l, "◷ due") || !strings.Contains(l, "○ new") {
		t.Errorf("legend: %q", l)
	}
}

// The panel shows the highlighted Drill's title and, if it's fluent, its
// next maintenance. It has no status line, since the row says where the
// Drill stands, and no Concepts: a Concept's panel lists its Drills.
func TestMapDrillPanel(t *testing.T) {
	e := drillEnv(t)
	drillHistory(e)
	e.s.MapReset()
	e.s.MapTab(1)
	e.do("/map")
	sel := func(id string) string {
		e.t.Helper()
		ids := e.cat.DrillIDs()
		cur, _ := e.s.MapChoice()
		e.s.MapMove(slices.Index(ids, id) - slices.Index(ids, strings.TrimPrefix(cur, "/drill ")))
		if line, _ := e.s.MapChoice(); line != "/drill "+id {
			// Grouping reorders the rows; walk to it.
			e.s.MapMove(-len(ids))
			for range len(ids) {
				if line, _ := e.s.MapChoice(); line == "/drill "+id {
					break
				}
				e.s.MapMove(1)
			}
		}
		return e.panelOf(e.do("/map"))
	}
	p := sel("wait-for-all")
	for _, w := range []string{"Start N goroutines and wait for them (wait-for-all)", "Next maintenance: Sun 22 Nov (in 5 days)"} {
		if !strings.Contains(p, w) {
			t.Errorf("wait-for-all's panel lacks %q:\n%s", w, p)
		}
	}
	p = sel("ping-pong")
	for _, w := range []string{"(ping-pong)"} {
		if !strings.Contains(p, w) {
			t.Errorf("ping-pong's panel lacks %q:\n%s", w, p)
		}
	}
	if strings.Contains(p, "Next maintenance") {
		t.Errorf("a learning Drill's panel gives a maintenance date:\n%s", p)
	}
	p = sel("generator")
	for _, w := range []string{"Next maintenance: due now"} {
		if !strings.Contains(p, w) {
			t.Errorf("generator's panel lacks %q:\n%s", w, p)
		}
	}
	for _, id := range []string{"wait-for-all", "ping-pong", "generator", "detect-closed", "buffered-queue"} {
		p = sel(id)
		for _, w := range []string{"Fluent", "Learning", "Due for maintenance", "New", "had its Rep today", "Concepts:"} {
			if strings.Contains(p, w) {
				t.Errorf("%s's panel still has a status line (%q):\n%s", id, w, p)
			}
		}
	}
}

// ←/→ (and h/l) switch tabs, each keeping its own highlight; ↑/↓ move
// within the tab, and Enter on a Drill starts a Rep of it.
func TestMapTabKeys(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 90, Height: 40})
	u.send("/map")
	if !strings.Contains(u.screen(), "←/→ tab") || !strings.Contains(u.screen(), "enter practise") {
		t.Errorf("hint bar:\n%s", u.screen())
	}
	u.key(keyDown)
	u.key(keyDown)
	concept, _ := e.s.MapChoice()
	u.key(keyRight)
	if !strings.Contains(ansi.Strip(u.m.ov.GetContent()), " "+drillTitle(t, "wait-for-all")+"  ") {
		t.Fatal("→ didn't open the Drills tab")
	}
	u.key(keyDown)
	u.key(tea.KeyPressMsg{Code: 'j', Text: "j"})
	drill, _ := e.s.MapChoice()
	if !strings.HasPrefix(drill, "/drill ") {
		t.Fatalf("choice on the Drills tab = %q", drill)
	}
	if f := u.footer(); !strings.Contains(f, "enter drill") || strings.Contains(f, "practise") {
		t.Errorf("Drills tab footer: %q", f)
	}
	u.key(tea.KeyPressMsg{Code: 'h', Text: "h"})
	if got, _ := e.s.MapChoice(); got != concept {
		t.Errorf("back on Concepts the highlight is %q, not %q", got, concept)
	}
	if !strings.Contains(ansi.Strip(u.m.ov.GetContent()), "1 · PRIMITIVES") {
		t.Error("h didn't go back to Concepts")
	}
	u.key(keyLeft) // already the first
	u.key(tea.KeyPressMsg{Code: 'l', Text: "l"})
	if got, _ := e.s.MapChoice(); got != drill {
		t.Errorf("back on Drills the highlight is %q, not %q", got, drill)
	}
	u.key(keyEnter)
	if u.m.overlay {
		t.Fatal("Enter didn't close the map")
	}
	if e.s.rep == nil || "/drill "+e.s.rep.k.ID != drill {
		t.Fatalf("Enter didn't start a Rep of the highlighted Drill (%s)", drill)
	}
	// Opened during the Rep, the map starts on Drills, on the active one.
	u.send("/map")
	if got, _ := e.s.MapChoice(); got != drill {
		t.Errorf("during the Rep the highlight starts on %q", got)
	}
}

// No row moves as the highlight does, on either tab; on Concepts every
// level is shown in full, so crossing into one not reached yet moves
// nothing either.
func TestMapRowsAreFixed(t *testing.T) {
	e := prereqEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 100, Height: 60})
	u.send("/map")
	rows := func() string {
		return strings.ReplaceAll(ansi.Strip(u.m.ov.GetContent()), " ▸ ", "   ")
	}
	before, height := rows(), len(u.screenLines())
	if !strings.Contains(before, "2 · PATTERNS") || !strings.Contains(lineWith(t, before, "2 · PATTERNS"), "12 Concepts") {
		t.Fatalf("no level 2:\n%s", before)
	}
	for i := range 8 { // into level 2, which isn't reached
		u.key(keyDown)
		if after := rows(); after != before {
			t.Fatalf("rows moved after %d down:\n%s\nthen\n%s", i+1, before, after)
		}
		if len(u.screenLines()) != height {
			t.Fatal("the screen changed height")
		}
	}
	if !strings.HasPrefix(ansi.Strip(u.m.ov.GetContent())[strings.Index(ansi.Strip(u.m.ov.GetContent()), " ▸ "):], " ▸ ") {
		t.Fatal("no highlight")
	}
	id, _ := e.s.MapChoice()
	k, _ := e.cat.Concept(strings.TrimPrefix(id, "/practice "))
	if k.Level != 2 {
		t.Errorf("the highlight is on level %d, not 2", k.Level)
	}

	d := drillEnv(t)
	drillHistory(d)
	u = newTUI(t, d)
	u.update(tea.WindowSizeMsg{Width: 100, Height: 30})
	u.send("/map")
	u.key(keyRight)
	before, height = rows(), len(u.screenLines())
	panel := strings.Join(u.m.ovPanel, "\n")
	if panel == "" {
		t.Fatal("the Drills tab's panel isn't pinned")
	}
	for i := range len(d.cat.Drills) {
		u.key(keyDown)
		if after := rows(); after != before {
			t.Fatalf("Drill rows moved after %d down", i+1)
		}
		if len(u.screenLines()) != height {
			t.Fatal("the screen changed height")
		}
	}
	if !strings.Contains(u.screen(), "▸") {
		t.Errorf("the highlight is off screen:\n%s", u.screen())
	}
}

// Green means passed: a started Concept without a pass since its latest
// Reset has a grey ●, and on the Drills tab only fluent Drills are green.
func TestMapGreenMeansPassed(t *testing.T) {
	e := drillEnv(t)
	e.s.text.styled.Store(true)
	e.do("/practice channels")
	e.do("/giveup") // buffered-vs-unbuffered started, not passed
	e.add(e.cat.ForConcept("waitgroup-fan-in")[0], attempts.Pass, 1, 0)
	drillHistory(e)
	out := e.openMap()
	grey, green := mutedStyle.Render(glyphActive), goodStyle.Render(glyphActive)
	if l := lineWith(t, out, "Buffered vs unbuffered blocking"); !strings.Contains(l, grey) || strings.Contains(l, green) {
		t.Errorf("started, not passed: %q", l)
	}
	if l := lineWith(t, out, "WaitGroup fan-in with close"); !strings.Contains(l, green) {
		t.Errorf("passed: %q", l)
	}
	if l := lineWith(t, out, "top Mastery"); !strings.Contains(l, green+faintStyle.Render(" passed")) || !strings.Contains(l, grey+faintStyle.Render(" not passed yet")) {
		t.Errorf("legend: %q", l)
	}
	e.s.MapTab(1)
	out = e.do("/map")
	if l := drillLine(t, out, "wait-for-all"); !strings.Contains(l, goodStyle.Render(glyphTop)) {
		t.Errorf("fluent Drill: %q", l)
	}
	if l := drillLine(t, out, "ping-pong"); !strings.Contains(l, grey) || strings.Contains(l, green) {
		t.Errorf("learning Drill: %q", l)
	}
}

// The tabs stay at the top of the map, with the line above them, however
// far the list scrolls.
func TestMapTabsStayAtTheTop(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.send("/map")
	// A blank line parts the tabs from the first level's heading.
	lines := u.screenLines()
	i := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "[Concepts]") })
	if i < 0 || i+2 >= len(lines) || strings.TrimSpace(lines[i+1]) != "" || !strings.Contains(lines[i+2], "1 · PRIMITIVES") {
		t.Errorf("no blank line between the tabs and the first heading:\n%s", u.screen())
	}
	for _, tab := range []string{"Concepts", "Drills"} {
		if tab == "Drills" {
			u.key(keyRight)
		}
		u.key(keyUp) // from the top, Up wraps to the bottom
		if u.m.ov.YOffset() == 0 {
			t.Fatalf("%s: the list didn't scroll", tab)
		}
		top := strings.Join(u.screenLines()[:4], "\n")
		if !strings.Contains(top, "Concepts") || !strings.Contains(top, "Drills") {
			t.Errorf("%s: scrolled, the tabs are gone from the top:\n%s", tab, u.screen())
		}
		if c := ansi.Strip(u.m.ov.GetContent()); strings.Contains(c, "[Concepts]") || strings.Contains(c, "[Drills]") {
			t.Errorf("%s: the tabs scroll with the list", tab)
		}
	}
}

// skipped reports whether the log holds a skip of exercise id.
func skipped(t *testing.T, e *env, id string) bool {
	t.Helper()
	h, err := e.log.All()
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(h, func(a attempts.Attempt) bool {
		return a.Exercise == id && a.Outcome == attempts.Skip
	})
}

// switchedFrom reports whether exercise id was recorded as a Skip marked
// switched: left for a pick from the map, not declined.
func switchedFrom(t *testing.T, e *env, id string) bool {
	t.Helper()
	h, err := e.log.All()
	if err != nil {
		t.Fatal(err)
	}
	return slices.ContainsFunc(h, func(a attempts.Attempt) bool {
		return a.Exercise == id && a.Outcome == attempts.Skip && a.Switched
	})
}

// With an exercise /next offered open, a first Enter on a Drill only
// asks: the map stays open, nothing changes, and the panel says a second
// Enter pauses the exercise; moving on clears it. A second Enter pauses
// the exercise, recording nothing, and starts the Rep.
func TestMapDrillPausesTheExerciseOnSecondEnter(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.send("/next")
	id := e.s.active.ex.ID
	u.send("/map")
	u.key(keyRight)
	u.key(keyEnter)
	if !u.m.overlay {
		t.Fatal("the first Enter closed the map")
	}
	if e.s.rep != nil || e.s.active == nil || e.s.active.ex.ID != id {
		t.Fatal("the first Enter changed what's in progress")
	}
	ask := "Enter again to pause " + id + " and start this · Esc cancels"
	if panel := strings.Join(u.m.ovPanel, "\n"); !strings.Contains(panel, ask) {
		t.Errorf("the panel doesn't ask:\n%s", panel)
	}
	u.key(keyDown)
	if strings.Contains(strings.Join(u.m.ovPanel, "\n"), ask) {
		t.Error("moving on leaves the question")
	}
	drill := e.s.mapState.drill
	u.key(keyEnter)
	u.key(keyEnter)
	if u.m.overlay {
		t.Fatal("the second Enter left the map open")
	}
	if e.s.active != nil || e.s.rep == nil || e.s.rep.k.ID != drill {
		t.Fatalf("the second Enter didn't start a Rep of %s", drill)
	}
	if e.s.paused == nil || e.s.paused.ex.ID != id {
		t.Fatalf("%s wasn't paused", id)
	}
	if skipped(t, e, id) {
		t.Errorf("%s was recorded as a skip", id)
	}
	if !strings.Contains(u.transcript(), id+" paused; /next comes back to it.") {
		t.Errorf("no line says the exercise was paused:\n%s", u.transcript())
	}
}

// With an exercise you picked yourself open, Enter on a Concept asks the
// same way, and a second Enter skips the exercise, as a switch, and
// practises the Concept.
func TestMapConceptSkipsAPickedExerciseOnSecondEnter(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	first, _ := e.cat.Exercise("enqueue-all")
	u.send("/practice " + first.Concept)
	id := e.s.active.ex.ID
	// Another Concept with an exercise in this catalog.
	var concept string
	for _, x := range []string{"request-reply", "ping-all-hosts"} {
		if ex, ok := e.cat.Exercise(x); ok && ex.Concept != e.s.active.ex.Concept {
			concept = ex.Concept
		}
	}
	if concept == "" {
		t.Fatal("no other Concept with an exercise")
	}
	u.send("/map")
	e.s.mapState.selected = concept
	u.key(keyEnter)
	if !u.m.overlay || e.s.active == nil || e.s.active.ex.ID != id {
		t.Fatal("the first Enter didn't just ask")
	}
	// The panel is pinned, or on a short screen scrolls with the list.
	if panel := u.m.ov.GetContent() + strings.Join(u.m.ovPanel, "\n"); !strings.Contains(panel, "Enter again to skip "+id+" and start this") {
		t.Errorf("the panel doesn't ask:\n%s", panel)
	}
	u.key(keyEnter)
	if u.m.overlay {
		t.Fatal("the second Enter left the map open")
	}
	if e.s.active == nil || e.s.active.ex.Concept != concept {
		t.Fatalf("the second Enter didn't practise %s:\n%s", concept, u.transcript())
	}
	if !switchedFrom(t, e, id) {
		t.Errorf("%s wasn't recorded as a switched skip", id)
	}
	if e.s.paused != nil {
		t.Errorf("%s was paused, though you picked it yourself", id)
	}
	if !strings.Contains(u.transcript(), id+" skipped; no effect on your schedule.") {
		t.Errorf("no line says the exercise was skipped:\n%s", u.transcript())
	}
}

// Typing /practice or /drill with an exercise open is still refused: only
// the map's second Enter skips it.
func TestTypedPickStillRefusedDuringAnExercise(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.send("/next")
	id := e.s.active.ex.ID
	u.send("/practice " + e.cat.Concepts[len(e.cat.Concepts)-1].ID)
	if e.s.active == nil || e.s.active.ex.ID != id || skipped(t, e, id) {
		t.Fatal("a typed /practice skipped the exercise")
	}
}

// Up on the first row wraps to the last, scrolling it into view, and Down
// on the last wraps back to the first, on either tab.
func TestMapUpDownWrap(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.update(tea.WindowSizeMsg{Width: 80, Height: 20})
	u.send("/map")
	for _, tab := range []string{"Concepts", "Drills"} {
		order, sel := &e.s.mapState.order, &e.s.mapState.selected
		if tab == "Drills" {
			u.key(keyRight)
			order, sel = &e.s.mapState.drills, &e.s.mapState.drill
		}
		e.s.MapMove(-len(*order)) // to the first row
		u.key(keyUp)
		if last := (*order)[len(*order)-1]; *sel != last {
			t.Errorf("%s: Up on the first row went to %s, not the last, %s", tab, *sel, last)
		}
		if u.m.ov.YOffset() == 0 || !strings.Contains(u.screen(), " ▸ ") {
			t.Errorf("%s: the last row isn't scrolled into view:\n%s", tab, u.screen())
		}
		u.key(keyDown)
		if *sel != (*order)[0] {
			t.Errorf("%s: Down on the last row went to %s, not the first", tab, *sel)
		}
		if u.m.ov.YOffset() != 0 {
			t.Errorf("%s: back on the first row, the list is still scrolled", tab)
		}
	}
}

// A Concept's panel lists its tagged Drills under a header, one a line,
// indented, each with its mark as on the Drills tab, never cut short; its
// Prerequisites likewise under Unlocked by.
func TestMapConceptPanelListsItsDrills(t *testing.T) {
	e := drillEnv(t)
	drillHistory(e)
	tags := map[string][]string{}
	for _, d := range e.cat.Drills {
		for _, c := range d.Concepts {
			tags[c] = append(tags[c], d.Title)
		}
	}
	most := ""
	for _, k := range e.cat.Concepts {
		if len(tags[k.ID]) > len(tags[most]) {
			most = k.ID
		}
	}
	e.s.SetWidth(50)
	e.s.mapState.selected = most
	p := e.panelOf(e.do("/map"))
	for i, l := range strings.Split(p, "\n") {
		if i > 1 && strings.Contains(l, "…") { // the title may be cut, nothing below it
			t.Errorf("cut short: %q", l)
		}
	}
	// A header, then one Drill a line, indented below it.
	items := panelList(p, "Drills that help")
	if len(items) != len(tags[most]) {
		t.Errorf("%d Drills listed, want %d, one a line:\n%s", len(items), len(tags[most]), p)
	}
	for _, title := range tags[most] {
		if !slices.ContainsFunc(items, func(it string) bool { return strings.HasPrefix(it, title+" ") }) {
			t.Errorf("%s's list lacks %q:\n%s", most, title, p)
		}
	}
	if u := panelList(p, "Unlocked by"); len(u) == 0 {
		t.Errorf("no Unlocked by list:\n%s", p)
	}
	// Marks: wait-for-all is fluent, ping-pong learning.
	e.s.SetWidth(200)
	e.s.mapState.selected = "waitgroup-fan-in"
	if p := e.panelOf(e.do("/map")); !slices.Contains(panelList(p, "Drills that help"), "Start N goroutines and wait for them ✔") {
		t.Errorf("waitgroup-fan-in's panel lacks wait-for-all with its mark:\n%s", p)
	}
}

// A Concept's panel has three sections, Unlocked by, Drills that help and
// its status, with a blank line between each.
func TestMapConceptPanelSections(t *testing.T) {
	e := drillEnv(t)
	drillHistory(e)
	e.pass("waitgroup-fan-in")
	e.s.SetWidth(80)
	e.s.mapState.selected = "waitgroup-fan-in"
	lines := strings.Split(e.panelOf(e.do("/map")), "\n")
	at := func(prefix string) int {
		for i, l := range lines {
			if strings.HasPrefix(strings.TrimSpace(l), prefix) {
				return i
			}
		}
		t.Fatalf("no %q line:\n%s", prefix, strings.Join(lines, "\n"))
		return -1
	}
	for _, prefix := range []string{"Drills that help", "Mastery"} {
		if i := at(prefix); strings.TrimSpace(lines[i-1]) != "" {
			t.Errorf("no blank line above %q:\n%s", prefix, strings.Join(lines, "\n"))
		}
	}
}

// The panel is as tall as its row needs: the title, then the row's
// sections, a blank line before each, then a blank line and the legend,
// with no padding. So its height varies from row to row.
func TestMapPanelFitsItsRow(t *testing.T) {
	e := drillEnv(t)
	drillHistory(e)
	e.pass("waitgroup-fan-in")
	e.s.SetWidth(80)
	heights := map[int]bool{}
	for _, tab := range []int{tabConcepts, tabDrills} {
		e.s.mapState.tab = tab
		ids := []string{"waitgroup-fan-in", "race-shared-state", "buffered-vs-unbuffered"}
		if tab == tabDrills {
			ids = []string{"wait-for-all", "ping-pong", "generator"}
		}
		for _, id := range ids {
			if tab == tabDrills {
				e.s.mapState.drill = id
			} else {
				e.s.mapState.selected = id
			}
			lines := strings.Split(e.panelOf(e.do("/map")), "\n")
			heights[len(lines)] = true
			// lines: the rule, the title, then the rest; the legend last.
			if len(lines) > 3 && strings.TrimSpace(lines[2]) != "" {
				t.Errorf("%s: no blank line after the title:\n%s", id, strings.Join(lines, "\n"))
			}
			if n := len(lines); n < 4 || strings.TrimSpace(lines[n-2]) != "" || strings.TrimSpace(lines[n-3]) == "" {
				t.Errorf("%s: not one blank line above the legend:\n%s", id, strings.Join(lines, "\n"))
			}
		}
	}
	if len(heights) < 2 {
		t.Error("every panel is the same height: still padded")
	}
}

// The Unlocked by and Drills that help headers are bold.
func TestMapPanelHeadersBold(t *testing.T) {
	e := drillEnv(t)
	e.s.SetStyled(true)
	e.s.SetWidth(80)
	e.s.mapState.selected = "race-shared-state"
	p := e.panelOf(e.do("/map"))
	for _, h := range []string{"Unlocked by", "Drills that help"} {
		if !strings.Contains(p, boldStyle.Render(h)) {
			t.Errorf("%q isn't bold:\n%q", h, p)
		}
	}
}

// The Concepts bar counts passes and the Reviews due.
func TestMapConceptBarCounts(t *testing.T) {
	e := drillEnv(t)
	// A pass, then four days on, past its Review: one pass, one Review due.
	e.pass("buffered-vs-unbuffered")
	e.now = e.now.AddDate(0, 0, 4)
	e.s.SetWidth(80)
	first := strings.Split(e.openMap(), "\n")[0]
	if !strings.Contains(first, fmt.Sprintf("1 of %d passed · 1 Review due", len(e.cat.Concepts))) || strings.Contains(first, "/next") {
		t.Errorf("top line with a pass and a Review due: %q", first)
	}
	// Room for two-digit counts too.
	if w := ansi.StringWidth(first) + 2; w > 80 {
		t.Errorf("the Concepts bar is %d wide with two-digit counts, over 80: %q", w, first)
	}
}

// The Now line's label and Esc are bold, and a hyphen sets off the title.
func TestNowLineLabelIsBold(t *testing.T) {
	mark := func(style lipgloss.Style, text string) string {
		if style.GetBold() {
			return "*" + text + "*"
		}
		return text
	}
	if got, want := nowLine("Drill", "Fan-in", "", 80, mark), "*Now:* *Drill* - Fan-in · *Esc* returns to it"; got != want {
		t.Errorf("nowLine = %q, want %q", got, want)
	}
	if got, want := nowLine("Review", "", " · 1 Review due", 80, mark), "*Now:* *Review* · 1 Review due · *Esc* returns to it"; got != want {
		t.Errorf("nowLine = %q, want %q", got, want)
	}
}

// The Drill you're on reads "in progress" in the accent colour, then a
// dot and its status, styled as on any row.
func TestMapActiveDrillRowSaysInProgress(t *testing.T) {
	e := drillEnv(t)
	e.s.text.styled.Store(true)
	u := newTUI(t, e)
	u.send("/drill")
	u.send("/map")
	u.key(keyRight)
	u.key(keyDown) // the highlight's own style off the row
	found := false
	for _, l := range strings.Split(u.m.ov.GetContent(), "\n") {
		if !strings.Contains(ansi.Strip(l), "  "+e.s.rep.k.Title+"  ") {
			continue
		}
		found = true
		if !strings.HasSuffix(ansi.Strip(l), "  in progress · new") {
			t.Errorf("row = %q, want in progress, then its status", ansi.Strip(l))
		}
		if !strings.Contains(l, nowStyle.Render("in progress")) || strings.Contains(l, nowStyle.Render("in progress · ")) || !strings.Contains(l, faintStyle.Render("new")) {
			t.Errorf("styles: %q", l)
		}
	}
	if !found {
		t.Fatal("no row for the active Drill")
	}
}
