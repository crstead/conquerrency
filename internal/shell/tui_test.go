package shell

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// tui drives the full-screen model without a terminal: commands run
// synchronously and their output is fed back in.
type tui struct {
	t       *testing.T
	m       *model
	pending []tea.Msg
}

func newTUI(t *testing.T, e *env) *tui {
	u := &tui{t: t, m: newModel(context.Background(), e.s, true)}
	u.m.send = func(msg tea.Msg) { u.pending = append(u.pending, msg) }
	u.m.spinEvery = 0 // key drops the ticks, so don't wait for them
	u.m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	return u
}

// update sends msg and returns the command it gave.
func (u *tui) update(msg tea.Msg) tea.Cmd {
	_, cmd := u.m.Update(msg)
	return cmd
}

// key presses a key; a command running a session line is run to the end.
func (u *tui) key(k tea.KeyPressMsg) tea.Cmd {
	cmd := u.update(k)
	if u.m.busy && cmd != nil {
		done := runDone(cmd)
		for _, msg := range u.pending {
			u.update(msg)
		}
		u.pending = nil
		return u.update(done)
	}
	return cmd
}

// runDone runs a command, or each of a batch, and returns what the
// session line gave; spinner ticks are dropped.
func runDone(cmd tea.Cmd) tea.Msg {
	var done tea.Msg
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			if c == nil {
				continue
			}
			if m := runDone(c); m != nil {
				done = m
			}
		}
	case tickMsg:
	default:
		done = msg
	}
	return done
}

// send types line and presses Enter.
func (u *tui) send(line string) tea.Cmd {
	u.m.input.SetValue(line)
	return u.key(tea.KeyPressMsg{Code: tea.KeyEnter})
}

func (u *tui) transcript() string { return ansi.Strip(strings.Join(u.m.lines, "\n")) }
func (u *tui) screen() string     { return ansi.Strip(u.m.View().Content) }

var (
	keyEsc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	keyPgUp  = tea.KeyPressMsg{Code: tea.KeyPgUp}
	keyEnd   = tea.KeyPressMsg{Code: tea.KeyEnd}
	keyCtrlE = tea.KeyPressMsg{Code: 'e', Mod: tea.ModCtrl}
	keyCtrlD = tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}
)

func TestTranscriptGetsOutput(t *testing.T) {
	u := newTUI(t, newEnv(t))
	u.send("/next")
	tr := u.transcript()
	for _, want := range []string{"Enqueue every job up front", "HOW TO FINISH"} {
		if !strings.Contains(tr, want) {
			t.Errorf("transcript lacks %q", want)
		}
	}
	if !strings.Contains(u.screen(), "enqueue-all> ") {
		t.Error("the prompt didn't follow the new exercise")
	}
	if v := u.m.View(); !v.AltScreen || v.MouseMode != tea.MouseModeCellMotion {
		t.Error("not in the alternate screen with the mouse captured")
	}
}

// Ctrl+E is gone: the card is already the page.
func TestCtrlEIsGone(t *testing.T) {
	u := newTUI(t, newEnv(t))
	u.send("/next")
	lines := len(u.m.lines)
	u.key(keyCtrlE)
	if u.m.overlay {
		t.Error("Ctrl+E still opens the card")
	}
	if len(u.m.lines) != lines {
		t.Errorf("Ctrl+E added %d lines to the transcript", len(u.m.lines)-lines)
	}
	if strings.Contains(u.screen(), "ctrl+e") {
		t.Error("ctrl+e still offered")
	}
}

// /show is gone: the card is in the transcript.
func TestShowIsGone(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	if out := e.do("/show"); strings.Contains(out, "Enqueue every job up front") {
		t.Error("/show still prints the card")
	}
	for _, a := range e.s.Actions() {
		if a.Line == "/show" {
			t.Errorf("menu still has %q", a.Label)
		}
	}
}

func TestTranscriptFollowsUnlessScrolledUp(t *testing.T) {
	u := newTUI(t, newEnv(t))
	for i := range 100 {
		u.update(outputMsg(fmt.Sprintf("line %d\n", i)))
	}
	if !u.m.vp.AtBottom() || !strings.Contains(u.screen(), "line 99") {
		t.Fatal("new output isn't in view")
	}
	u.key(keyPgUp)
	if u.m.follow || u.m.vp.AtBottom() {
		t.Fatal("PgUp didn't scroll up")
	}
	offset := u.m.vp.YOffset()
	u.update(outputMsg("more\n"))
	if u.m.vp.YOffset() != offset {
		t.Error("output moved the transcript while scrolled up")
	}
	if !u.m.unseen || !strings.Contains(u.screen(), "new output") {
		t.Error("no hint of new output")
	}

	// End moves the cursor while there's text in the input.
	u.m.input.SetValue("draft")
	u.key(keyEnd)
	if u.m.follow {
		t.Error("End scrolled with text in the input")
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyEnd, Mod: tea.ModCtrl})
	if !u.m.follow || u.m.unseen || !u.m.vp.AtBottom() {
		t.Error("Ctrl+End didn't jump back to the newest output")
	}
	u.m.input.Reset()
	u.key(tea.KeyPressMsg{Code: tea.KeyHome})
	if u.m.vp.YOffset() != 0 {
		t.Error("Home with an empty input didn't go to the top")
	}
	u.key(keyEnd)
	if !u.m.follow {
		t.Error("End with an empty input didn't go to the bottom")
	}
	u.update(tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if u.m.follow {
		t.Error("the wheel didn't scroll up")
	}
}

func TestResizeRewrapsTheTranscript(t *testing.T) {
	u := newTUI(t, newEnv(t))
	u.update(outputMsg(strings.Repeat("word ", 30) + "\n"))
	n := len(u.m.wrapped)
	u.update(tea.WindowSizeMsg{Width: 40, Height: 20})
	if len(u.m.wrapped) <= n {
		t.Errorf("narrowing kept %d wrapped lines", len(u.m.wrapped))
	}
	for _, l := range strings.Split(u.screen(), "\n") {
		if w := ansi.StringWidth(l); w > 40 {
			t.Fatalf("a line is %d wide: %q", w, l)
		}
	}
	if h := strings.Count(u.screen(), "\n") + 1; h != 20 {
		t.Errorf("screen is %d lines high, want 20", h)
	}
}

// Cards and other blocks are drawn again at a new width, not just
// re-wrapped: narrowed, no border or rule is wider than the screen, and
// widened back, the transcript is as it was.
func TestResizeRedrawsBlocks(t *testing.T) {
	e := newEnv(t)
	e.s.SetStyled(true)
	u := newTUI(t, e)
	u.send("/next")
	before := strings.Join(u.m.lines, "\n")
	u.update(tea.WindowSizeMsg{Width: 50, Height: 20})
	for _, l := range u.m.lines {
		if w := ansi.StringWidth(l); w > 50 && strings.ContainsAny(l, "─╭╮╰╯│") {
			t.Fatalf("after narrowing, a line is %d wide: %q", w, ansi.Strip(l))
		}
	}
	u.update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if after := strings.Join(u.m.lines, "\n"); after != before {
		t.Errorf("widening back didn't restore the transcript:\n%s\n---\n%s", ansi.Strip(before), ansi.Strip(after))
	}
}

// A resize while a command runs redraws the blocks once it's done.
func TestResizeWhileBusyRedrawsAfter(t *testing.T) {
	e := newEnv(t)
	e.s.SetStyled(true)
	u := newTUI(t, e)
	u.send("/next")
	u.m.busy = true
	u.update(tea.WindowSizeMsg{Width: 50, Height: 20})
	if !u.m.redraw {
		t.Fatal("no redraw pending after a resize during a command")
	}
	u.update(doneMsg{})
	if u.m.redraw {
		t.Error("redraw still pending after the command")
	}
	for _, l := range u.m.lines {
		if w := ansi.StringWidth(l); w > 50 && strings.ContainsAny(l, "─╭╮╰╯│") {
			t.Fatalf("a line is %d wide after the command: %q", w, ansi.Strip(l))
		}
	}
}

func TestQuitSummary(t *testing.T) {
	e := newEnv(t)
	if s := e.s.Summary(); !strings.Contains(s, "Nothing in progress.") {
		t.Errorf("idle summary = %q", s)
	}
	u := newTUI(t, e)
	u.send("/next")
	cmd := u.key(keyCtrlD)
	if cmd == nil {
		t.Fatal("Ctrl+D didn't quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("Ctrl+D didn't quit")
	}
	s := e.s.Summary()
	if !strings.Contains(s, "In progress: Enqueue every job up front") || !strings.Contains(s, "resumes next time") {
		t.Errorf("summary = %q", s)
	}
	if n := strings.Count(s, "\n"); n < 1 || n > 3 {
		t.Errorf("summary has %d lines:\n%s", n, s)
	}
}

// screenLines is the screen, line by line.
func (u *tui) screenLines() []string { return strings.Split(u.screen(), "\n") }

// The bottom is a rule, the input, a spacer and the action bar with a
// short hint at its right end: no separate line of key hints.
func TestBottomBar(t *testing.T) {
	u := newTUI(t, newEnv(t))
	ls := u.screenLines()
	if len(ls) != 24 {
		t.Fatalf("screen is %d lines high, want 24", len(ls))
	}
	if s := u.screen(); strings.Contains(s, "ctrl+home/end") || strings.Contains(s, "shift+drag") {
		t.Errorf("the key hints line is still there:\n%s", s)
	}
	bar := ls[23]
	if !strings.Contains(bar, "Next exercise") || !strings.HasSuffix(strings.TrimRight(bar, " "), "tab menu · pgup/pgdn scroll") {
		t.Errorf("action bar = %q", bar)
	}
	if strings.Contains(bar, "ctrl+e") {
		t.Error("ctrl+e offered with nothing active")
	}
	if strings.TrimSpace(ls[22]) != "" || !strings.HasPrefix(ls[21], "conq> ") {
		t.Errorf("the input isn't above a spacer and the bar:\n%s", strings.Join(ls[20:], "\n"))
	}
	if ls[20] != strings.Repeat("─", 80) {
		t.Errorf("no rule above the input: %q", ls[20])
	}

	u.send("/next")
	u.send("/nosuch")
	if bar := u.screenLines()[23]; !strings.Contains(bar, "esc card") {
		t.Errorf("no esc hint on a command's page: %q", bar)
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyTab})
	if bar := u.screenLines()[23]; !strings.Contains(bar, "←/→ choose · enter run · esc back") {
		t.Errorf("no menu hint in the menu: %q", bar)
	}

	// Narrow, the action items give way before the hint.
	u.key(keyEsc)
	u.update(tea.WindowSizeMsg{Width: 60, Height: 20})
	bar = u.screenLines()[19]
	if !strings.Contains(bar, "esc card") || !strings.Contains(bar, "…") || ansi.StringWidth(bar) > 60 {
		t.Errorf("narrow action bar = %q", bar)
	}
	// The selection stays in view.
	u.key(tea.KeyPressMsg{Code: tea.KeyTab})
	u.key(tea.KeyPressMsg{Code: tea.KeyLeft})
	if bar := u.screenLines()[19]; !strings.Contains(bar, " Quit ") || ansi.StringWidth(bar) > 60 {
		t.Errorf("narrow menu with the last action selected = %q", bar)
	}
}

// Scrolled up with new output below, the hint sits on the rule.
func TestNewOutputHintOnTheRule(t *testing.T) {
	u := newTUI(t, newEnv(t))
	for i := range 50 {
		u.update(outputMsg(fmt.Sprintf("line %d\n", i)))
	}
	u.key(keyPgUp)
	u.update(outputMsg("more\n"))
	ls := u.screenLines()
	if len(ls) != 24 {
		t.Fatalf("screen is %d lines high", len(ls))
	}
	rule := ls[20]
	if !strings.HasPrefix(rule, " ↓ new output · ctrl+end to jump ") || !strings.HasSuffix(rule, "──") || ansi.StringWidth(rule) != 80 {
		t.Errorf("rule with the new-output hint = %q", rule)
	}
}

// fakeClock is a clock the test moves on.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

// While a command runs, a spinner says what's happening and for how long,
// ticking only until it's done.
func TestBusyLine(t *testing.T) {
	u := newTUI(t, newEnv(t))
	clock := &fakeClock{t: now}
	u.m.now = clock.now
	u.send("/next")

	u.m.input.SetValue("/check")
	if cmd := u.update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil || !u.m.busy {
		t.Fatal("/check didn't start")
	}
	ls := u.screenLines()
	if len(ls) != 24 {
		t.Fatalf("screen is %d lines high while busy", len(ls))
	}
	busy := ls[23]
	if !strings.Contains(busy, "running checks · ctrl+c cancels") || !strings.Contains(busy, "pgup/pgdn scroll") {
		t.Errorf("busy line = %q", busy)
	}
	if ls[22] != strings.Repeat("─", 80) {
		t.Errorf("no rule above the busy line: %q", ls[22])
	}

	frame := u.m.spin
	clock.t = clock.t.Add(12 * time.Second)
	if u.update(tickMsg{gen: u.m.gen}) == nil {
		t.Error("the spinner stopped ticking while busy")
	}
	if u.m.spin == frame {
		t.Error("the spinner didn't move")
	}
	if busy := u.screenLines()[23]; !strings.Contains(busy, "running checks · 12s · ctrl+c cancels") {
		t.Errorf("busy line after 12s = %q", busy)
	}

	u.update(doneMsg{})
	frame = u.m.spin
	if u.update(tickMsg{gen: u.m.gen}) != nil || u.m.spin != frame {
		t.Error("the spinner still ticks when idle")
	}

	// A tick left over from an earlier command doesn't start a second
	// ticker in the next one.
	old := u.m.gen
	u.m.input.SetValue("/run")
	u.update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if busy := u.screenLines()[23]; !strings.Contains(busy, "running your code") {
		t.Errorf("busy line for /run = %q", busy)
	}
	if u.update(tickMsg{gen: old}) != nil {
		t.Error("a stale tick kept ticking")
	}
	u.update(doneMsg{})
}

func TestBusyLabels(t *testing.T) {
	u := newTUI(t, newEnv(t))
	for line, want := range map[string]string{
		"/check": "running checks", "/verdict": "working on the Verdict", "/run": "running your code",
		"/next": "preparing the workspace", "/practice x": "preparing the workspace", "/drill": "preparing the workspace",
		"/map": "working", "a message": "working",
	} {
		if got := u.m.busyLabel(line); got != want {
			t.Errorf("busyLabel(%q) without a Tutor = %q, want %q", line, got, want)
		}
	}
	u = newTUI(t, withTutor(t, &scripted{}))
	if got := u.m.busyLabel("why does it block?"); got != "Tutor is thinking" {
		t.Errorf("chat with a Tutor = %q", got)
	}
	if got := u.m.busyLabel("/check"); got != "running checks" {
		t.Errorf("/check with a Tutor = %q", got)
	}
}

func TestPlaceholder(t *testing.T) {
	e := newEnv(t)
	u := newTUI(t, e)
	if p := u.m.input.Placeholder; p != "/ for commands · tab for the menu" {
		t.Errorf("idle without a Tutor: %q", p)
	}
	u.send("/next")
	if p := u.m.input.Placeholder; p != "notes for your reasoning · / for commands" {
		t.Errorf("exercise without a Tutor: %q", p)
	}
	e.s.grading = &grading{}
	u.update(doneMsg{})
	if p := u.m.input.Placeholder; p != "type c or f, or /cancel to keep working" {
		t.Errorf("grade prompt: %q", p)
	}
	if got := u.m.busyLabel("c"); got != "working" {
		t.Errorf("a grade = %q", got)
	}
	e.s.grading = &grading{allowPass: true}
	u.update(doneMsg{})
	if p := u.m.input.Placeholder; p != "type p, c or f, or /cancel to keep working" {
		t.Errorf("grade prompt with pass: %q", p)
	}

	u = newTUI(t, withTutor(t, &scripted{}))
	if p := u.m.input.Placeholder; p != "message the Tutor · / for commands · tab for the menu" {
		t.Errorf("with a Tutor: %q", p)
	}
}

// /map, /stats and /help show over the transcript, as the card does, and
// leave it as it was: Esc goes back to what was there.
func TestViewsOpenOverTheTranscript(t *testing.T) {
	u := newTUI(t, newEnv(t))
	u.send("/next")
	lines := len(u.m.lines)
	for line, want := range map[string]string{"/map": "PRIMITIVES", "/stats": "No Concepts started", "/help": "WHAT IT'S FOR"} {
		u.send(line)
		if !u.m.overlay {
			t.Fatalf("%s didn't open over the transcript", line)
		}
		ov := func() string { return ansi.Strip(u.m.ov.GetContent()) }
		if !strings.Contains(ov(), want) || !strings.Contains(u.screen(), "esc back") {
			t.Errorf("%s: the overlay lacks %q or its hint", line, want)
		}
		u.update(tea.WindowSizeMsg{Width: 60, Height: 24})
		if !strings.Contains(ov(), want) {
			t.Errorf("%s: lost after a resize", line)
		}
		u.update(tea.WindowSizeMsg{Width: 80, Height: 24})
		u.key(keyEsc)
		if u.m.overlay {
			t.Fatalf("%s: Esc didn't close it", line)
		}
		if len(u.m.lines) != lines {
			t.Errorf("%s added %d lines to the transcript", line, len(u.m.lines)-lines)
		}
	}
}

// Each command replaces the page rather than adding to it, and Esc goes
// back to the card.
func TestCommandsReplaceThePage(t *testing.T) {
	u := newTUI(t, newEnv(t))
	u.send("/next")
	u.send("/nosuch")
	tr := u.transcript()
	if strings.Contains(tr, "/next") || strings.Contains(tr, "Enqueue every job up front") {
		t.Error("the page still has the command before")
	}
	if !strings.Contains(tr, "/nosuch") {
		t.Error("the page lacks the command just run")
	}
	u.key(keyEsc)
	if tr := u.transcript(); !strings.Contains(tr, "Enqueue every job up front") || strings.Contains(tr, "/nosuch") {
		t.Error("Esc didn't go back to the card")
	}
	if !u.m.home || strings.Contains(u.screenLines()[23], "esc card") {
		t.Error("the card's page still offers esc card")
	}
	// A notice gets a page of its own too.
	u.key(tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl})
	u.key(keyEsc)
	u.key(keyEsc)
	if tr := u.transcript(); strings.Count(tr, "Enqueue every job up front") != 1 {
		t.Error("the card is on the page more than once")
	}
}

// A command that starts an exercise or a Rep opens on its card: no echo
// above it, scrolled to the top, and the card's page is home.
func TestStartingOpensOnTheCard(t *testing.T) {
	for _, c := range []struct {
		name   string
		env    func(*testing.T) *env
		before []string
		line   string
	}{
		{"next", newEnv, nil, "/next"},
		{"practice", newEnv, nil, "/practice " + firstConcept(t)},
		{"drill", drillEnv, nil, "/drill"},
		{"skip to the next Rep", drillEnv, []string{"/drill"}, "/skip"},
	} {
		t.Run(c.name, func(t *testing.T) {
			u := newTUI(t, c.env(t))
			for _, l := range c.before {
				u.send(l)
			}
			u.send(c.line)
			if u.m.card == "" {
				t.Fatal("nothing started")
			}
			if strings.Contains(u.transcript(), "> "+c.line) {
				t.Error("the page echoes the command above the card")
			}
			if first := strings.TrimSpace(ansi.Strip(u.m.lines[0])); first == "" || !strings.Contains(ansi.Strip(u.m.card), first) {
				t.Error("the page doesn't open on the card")
			}
			if u.m.vp.YOffset() != 0 {
				t.Errorf("the page is scrolled to %d, not the top", u.m.vp.YOffset())
			}
			if !u.m.home {
				t.Error("the card's page isn't home")
			}
		})
	}
	// Other commands still head their page with what you typed.
	u := newTUI(t, newEnv(t))
	u.send("/next")
	u.send("/nosuch")
	if !strings.Contains(u.transcript(), "> /nosuch") {
		t.Error("an ordinary command's page lost its echo")
	}
	// Skipping the last Rep starts nothing: its page keeps the echo.
	k := newTUI(t, drillEnv(t))
	k.send("/drill")
	for range k.m.s.drills {
		k.send("/skip")
	}
	if k.m.card != "" || !strings.Contains(k.transcript(), "> /skip") {
		t.Error("skipping the last Rep lost its echo")
	}
	// Esc brings the card back at its top too.
	u.key(keyEsc)
	if !u.m.home || u.m.vp.YOffset() != 0 {
		t.Errorf("Esc brought the card back scrolled to %d, not the top", u.m.vp.YOffset())
	}
}

// firstConcept is the id of the curriculum's first Concept.
func firstConcept(t *testing.T) string {
	t.Helper()
	e := newEnv(t)
	if len(e.s.curriculum) == 0 {
		t.Fatal("no Concepts")
	}
	return e.s.curriculum[0].ID
}

// No full-screen view's hint bar has a line counter, even one taller
// than the screen; /help's has room for every key, Home/End too.
func TestOverlayHasNoCounter(t *testing.T) {
	u := newTUI(t, newEnv(t))
	u.update(tea.WindowSizeMsg{Width: 80, Height: 10})
	bar := func() string { l := u.screenLines(); return l[len(l)-1] }
	for _, view := range []string{"/help", "/stats"} {
		u.send(view)
		if u.m.ov.TotalLineCount() <= u.m.ov.Height() && view == "/help" {
			t.Fatal("/help fits: the test needs a taller one")
		}
		if strings.Contains(bar(), " of ") {
			t.Errorf("%s: bar %q has a counter", view, bar())
		}
		u.key(keyEsc)
	}
	u.send("/help")
	if b := bar(); !strings.Contains(b, "home/end top/bottom") || strings.Contains(b, "…") {
		t.Errorf("/help bar: %q", b)
	}
}

// After a Rep the next one waits behind /drill: Esc means back, so it
// leaves the results be, and the hint doesn't offer it. Esc still goes
// back to the card after a command's page.
func TestNextRepWaitsBehindDrill(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.send("/drill")
	u.send("/run")
	u.key(keyEsc)
	if !u.m.home {
		t.Fatal("Esc after /run didn't go back to the card")
	}
	u.send("/giveup")
	if s := u.transcript(); !strings.Contains(s, "CANONICAL VERSION") || !strings.Contains(s, "Next: Rep 2. /drill starts it.") || strings.Contains(s, "Rep 2 ·") {
		t.Error("the page isn't only the Rep just given up")
	}
	if bar := u.screenLines()[23]; strings.Contains(bar, "esc card") {
		t.Errorf("the hint offers Esc for the next Rep: %q", bar)
	}
	u.key(keyEsc)
	if u.m.home {
		t.Fatal("Esc opened the next Rep")
	}
	u.send("/stats")
	u.key(keyEsc) // closes the view, and that's all
	if u.m.home {
		t.Fatal("Esc from a view opened the next Rep")
	}
	u.send("/drill")
	if !u.m.home || u.m.vp.YOffset() != 0 {
		t.Fatal("/drill didn't open the next card at its top")
	}
	if first := strings.TrimSpace(u.screenLines()[0]); !strings.Contains(first, "Drill · Wait for N goroutines with WaitGroup.Go (wait-for-all-go)") || !strings.Contains(u.screen(), "Drill session · Rep 2") {
		t.Errorf("the next card isn't at the top: %q", first)
	}
	// Seen once, it's the card again: Esc goes back to it after a command.
	u.send("/run")
	u.key(keyEsc)
	if !u.m.home {
		t.Error("Esc after /run on Rep 2 didn't go back to its card")
	}
	// /skip with a Rep waiting opens the one after on its own card.
	u.send("/giveup")
	u.send("/skip")
	if !u.m.home || !strings.Contains(u.screen(), "Drill session · Rep 4") {
		t.Error("/skip with a Rep waiting didn't open the one after on its card")
	}
	u.send("/run")
	u.key(keyEsc)
	if !u.m.home {
		t.Error("Esc after /run on the Rep /skip opened didn't go back to its card")
	}
}

// /giveup opens its page at the top, however long the Reference solution
// or Canonical version is, so you read it from the start.
func TestGiveUpOpensAtTheTop(t *testing.T) {
	for _, c := range []struct {
		name  string
		env   func(*testing.T) *env
		start string
	}{
		{"exercise", newEnv, "/next"},
		{"Drill", drillEnv, "/drill"},
	} {
		t.Run(c.name, func(t *testing.T) {
			u := newTUI(t, c.env(t))
			u.send(c.start)
			u.send("/giveup")
			if len(u.m.wrapped) <= u.m.vp.Height() {
				t.Fatalf("the page fits the screen (%d lines), so it can't show the scroll", len(u.m.wrapped))
			}
			if u.m.vp.YOffset() != 0 {
				t.Errorf("the page is scrolled to %d, not the top", u.m.vp.YOffset())
			}
			if u.m.follow {
				t.Error("the page still follows new output to the bottom")
			}
		})
	}
}

// After a Rep, /drill opens the next card, and the menu offers it first
// as Next; /resume, with no card to go back to, isn't offered and points
// to /drill. On a command's page over an open card, the menu starts with
// Resume. With nothing active, /resume says so.
func TestResume(t *testing.T) {
	e := drillEnv(t)
	u := newTUI(t, e)
	u.send("/drill")
	if l := u.m.menuItems()[0].Line; l == "/resume" {
		t.Error("/resume offered with the card showing")
	}
	u.send("/giveup")
	if !strings.Contains(u.transcript(), "Next: Rep 2. /drill starts it.") {
		t.Errorf("the Rep's last line doesn't offer /drill:\n%s", u.transcript()[strings.LastIndex(u.transcript(), "Next: Rep"):])
	}
	if items := u.m.menuItems(); items[0].Label != "Next" || items[0].Line != "/drill" {
		t.Errorf("the menu doesn't start with Next: %v", items[0])
	}
	if bar := u.screenLines()[23]; !strings.Contains(bar, "Next") {
		t.Errorf("the action bar lacks Next: %q", bar)
	}
	u.m.input.SetValue("/res")
	if slices.ContainsFunc(u.m.slashMatches(), func(c command) bool { return c.name == "/resume" }) {
		t.Error("/resume offered with a Rep waiting")
	}
	u.m.input.SetValue("/dr")
	if m := u.m.slashMatches(); len(m) == 0 || m[0].name != "/drill" {
		t.Errorf("/drill isn't first in the slash menu: %v", m)
	}
	u.m.input.SetValue("")
	u.send("/resume")
	if u.m.home || !strings.Contains(u.transcript(), "The Rep is done. /drill starts the next one.") {
		t.Error("/resume with a Rep waiting didn't point to /drill")
	}
	u.key(tea.KeyPressMsg{Code: tea.KeyTab}) // the menu, on Next
	u.key(keyEnter)
	if !u.m.home || !strings.Contains(u.screen(), "Drill session · Rep 2") {
		t.Fatal("Next didn't open the next card")
	}
	if l := u.m.menuItems()[0].Line; l == "/resume" {
		t.Error("/resume still offered on the card")
	}
	u.send("/stats")
	u.key(keyEsc) // the view closes; the card is still the page
	u.send("/run")
	if items := u.m.menuItems(); items[0].Label != "Resume" || items[0].Line != "/resume" {
		t.Errorf("after /run the menu doesn't start with Resume: %v", items[0])
	}
	u.send("/resume")
	if !u.m.home {
		t.Error("/resume didn't bring the card back")
	}

	// The slash menu offers it only when there's a card to go back to.
	slash := func(u *tui) bool {
		u.m.input.SetValue("/res")
		return slices.ContainsFunc(u.m.slashMatches(), func(c command) bool { return c.name == "/resume" })
	}
	if slash(u) {
		t.Error("/resume offered with the card showing")
	}
	u.m.input.SetValue("")
	u.send("/run")
	if !slash(u) {
		t.Error("/resume not offered on a command's page")
	}
	u.m.input.SetValue("")

	u2 := newTUI(t, newEnv(t))
	if slash(u2) {
		t.Error("/resume offered with nothing active")
	}
	u2.m.input.SetValue("")
	u2.send("/resume")
	if !strings.Contains(u2.transcript(), "Nothing to resume. /next starts an exercise, /drill a Drill.") {
		t.Errorf("with nothing active: %q", u2.transcript())
	}
}

// /skip shows its question on a page of its own, with a placeholder for
// the answer; y opens the next exercise on its card, at the top.
func TestSkipQuestionThenNextCard(t *testing.T) {
	e := newEnv(t)
	u := newTUI(t, e)
	u.send("/next")
	u.send("/skip")
	if u.m.home || !strings.Contains(u.screen(), "Skip enqueue-all? Its workspace is deleted") {
		t.Fatalf("the question isn't on the page:\n%s", u.screen())
	}
	if p := u.m.input.Placeholder; p != "type y to skip, anything else keeps it" {
		t.Errorf("placeholder = %q", p)
	}
	if u.m.canResume() {
		t.Error("/resume is offered while the question waits")
	}
	u.send("y")
	if e.s.active == nil || e.s.active.ex.ID == "enqueue-all" {
		t.Fatal("y didn't skip")
	}
	if !u.m.home || u.m.vp.YOffset() != 0 || !strings.Contains(u.screen(), e.s.active.ex.Title) {
		t.Errorf("the next card didn't open at its top:\n%s", u.screen())
	}
}

// A capped /verdict asks on its page, with a placeholder for the answer,
// and y is the answer, not a message to the Tutor.
func TestVerdictQuestion(t *testing.T) {
	e := newEnv(t)
	u := newTUI(t, e)
	u.send("/next")
	u.send("/verdict")
	if !strings.Contains(u.screen(), "Get the Verdict anyway?") {
		t.Fatalf("the question isn't on the page:\n%s", u.screen())
	}
	if p := u.m.input.Placeholder; p != "type y to get the Verdict, anything else keeps working" {
		t.Errorf("placeholder = %q", p)
	}
	if u.m.canResume() {
		t.Error("/resume is offered while the question waits")
	}
	u.send("y")
	if u.m.chat || e.s.Prompt() != "grade> " {
		t.Fatalf("y didn't answer the question: chat %v, prompt %q", u.m.chat, e.s.Prompt())
	}
}
