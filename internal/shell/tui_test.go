package shell

import (
	"context"
	"fmt"
	"strings"
	"testing"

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
		done := cmd()
		for _, msg := range u.pending {
			u.update(msg)
		}
		u.pending = nil
		return u.update(done)
	}
	return cmd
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
	for _, want := range []string{"conq> /next", "Enqueue every job up front", "HOW TO FINISH"} {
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

func TestShowOpensTheCardWithoutAppending(t *testing.T) {
	u := newTUI(t, newEnv(t))
	if u.send("/show"); u.m.overlay {
		t.Fatal("/show opened a card with nothing active")
	}
	if !strings.Contains(u.transcript(), "No active exercise") {
		t.Error("/show with nothing active says nothing")
	}
	u.send("/next")
	for range 30 {
		u.update(outputMsg("filler\n"))
	}
	u.key(keyPgUp)
	lines, offset := len(u.m.lines), u.m.vp.YOffset()

	if cmd := u.send("/show"); cmd != nil && u.m.busy {
		t.Fatal("/show ran as a command")
	}
	if !u.m.overlay {
		t.Fatal("/show didn't open the card")
	}
	if len(u.m.lines) != lines {
		t.Errorf("/show added %d lines to the transcript", len(u.m.lines)-lines)
	}
	if s := u.screen(); !strings.Contains(s, "Enqueue every job up front") || !strings.Contains(s, "esc back") {
		t.Errorf("the overlay doesn't show the card:\n%s", s)
	}
	u.key(keyEsc)
	if u.m.overlay {
		t.Fatal("Esc didn't close the card")
	}
	if u.m.vp.YOffset() != offset {
		t.Errorf("transcript moved from %d to %d", offset, u.m.vp.YOffset())
	}

	u.key(keyCtrlE)
	if !u.m.overlay {
		t.Fatal("Ctrl+E didn't open the card")
	}
	u.key(keyEsc)
	if len(u.m.lines) != lines {
		t.Error("Ctrl+E added to the transcript")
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
