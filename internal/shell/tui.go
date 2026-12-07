package shell

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// RunOptions configures Run.
type RunOptions struct {
	// Interactive runs the full-screen shell; otherwise plain lines are
	// read from in and output is written line by line, for scripting.
	Interactive bool
	// Mouse captures the mouse so the wheel scrolls the transcript.
	Mouse bool
}

// Run runs the session shell. On a terminal it takes over the screen
// (the alternate screen, restored on exit) with the transcript
// and an input box (Enter sends, Shift+Enter or Alt+Enter inserts a new
// line), and prints a short summary on the way out. Otherwise it reads
// plain lines from in, which is handy for scripting.
func Run(ctx context.Context, s *Session, in io.Reader, out io.Writer, o RunOptions) error {
	if !o.Interactive {
		s.Resumed(out)
		sc := bufio.NewScanner(in)
		for {
			fmt.Fprint(out, s.Prompt())
			if !sc.Scan() {
				fmt.Fprintln(out)
				return sc.Err()
			}
			if s.Handle(ctx, sc.Text(), out) {
				return nil
			}
		}
	}

	width, height := 80, 24
	if f, ok := out.(interface{ Fd() uintptr }); ok {
		if w, h, err := term.GetSize(f.Fd()); err == nil {
			width, height = w, h
		}
	}
	// Style and size the text before the first lesson card, which goes
	// into the transcript before the program starts.
	s.SetStyled(true)
	s.SetWidth(width)
	s.SetChatPopup(true)
	m := newModel(ctx, s, o.Mouse)
	m.resize(width, height)
	start := &startWriter{m: m}
	s.Resumed(start)
	start.flush()
	m.home = m.card != "" // the start shows the card, if there's one
	p := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out))
	m.prog.Store(p)
	_, err := p.Run()
	if err == tea.ErrProgramKilled && ctx.Err() != nil {
		return nil
	}
	if err != nil {
		return err
	}
	// Back on the normal screen the transcript is gone: say where things
	// stand.
	fmt.Fprint(out, s.Summary())
	return nil
}

// progRef lets commands running in goroutines send their output to the
// program.
type progRef struct {
	mu sync.Mutex
	p  *tea.Program
}

func (r *progRef) Store(p *tea.Program) { r.mu.Lock(); r.p = p; r.mu.Unlock() }
func (r *progRef) Load() *tea.Program   { r.mu.Lock(); defer r.mu.Unlock(); return r.p }

// outputMsg is output from a command, for the transcript.
type outputMsg string

// blockMsg is a block of output that is drawn again at each new width.
type blockMsg entry

// entry is one piece of the transcript: plain text, or a block with the
// function that draws it.
type entry struct {
	text   string
	render func() string // nil for plain text
}

// startWriter puts what's printed before the program starts into the
// transcript.
type startWriter struct {
	m   *model
	buf bytes.Buffer
}

func (w *startWriter) Write(b []byte) (int, error) { return w.buf.Write(b) }

func (w *startWriter) WriteBlock(render func() string) {
	w.flush()
	w.m.addEntry(entry{render(), render})
}

func (w *startWriter) flush() {
	if w.buf.Len() > 0 {
		w.m.appendOutput(w.buf.String())
		w.buf.Reset()
	}
}

// lineWriter sends complete lines to the transcript as they arrive, so
// long-running output (like /run) streams.
type lineWriter struct {
	send func(tea.Msg)
	buf  bytes.Buffer
}

func (w *lineWriter) Write(b []byte) (int, error) {
	w.buf.Write(b)
	if i := bytes.LastIndexByte(w.buf.Bytes(), '\n'); i >= 0 {
		w.send(outputMsg(w.buf.Next(i + 1)))
	}
	return len(b), nil
}

// WriteBlock sends what's buffered, then the block.
func (w *lineWriter) WriteBlock(render func() string) {
	w.Flush()
	w.send(blockMsg{render(), render})
}

func (w *lineWriter) Flush() {
	if w.buf.Len() > 0 {
		w.send(outputMsg(w.buf.String()))
		w.buf.Reset()
	}
}

type model struct {
	ctx    context.Context
	s      *Session
	prog   *progRef
	send   func(tea.Msg) // sends to the program from a command's goroutine
	input  textarea.Model
	pastes []paste // long pastes, shown in the input as chips
	busy   bool
	cancel context.CancelFunc // cancels the running command

	// While a command runs: what it's doing, since when, and the
	// spinner. Each command gets a new gen, so a tick from an earlier one
	// stops rather than doubling the ticker.
	label     string
	started   time.Time
	spin      int
	gen       int
	spinEvery time.Duration
	now       func() time.Time

	width  int
	height int
	mouse  bool // capture the mouse, for the wheel

	// The transcript: everything the session printed, as entries, as
	// logical lines and wrapped to the width, shown in a viewport.
	entries []entry
	redraw  bool // the width changed while a command ran: redraw blocks after it
	lines   []string
	wrapped []string
	vp      viewport.Model
	follow  bool // keep the newest output in view; false once scrolled up
	unseen  bool // output arrived while scrolled up
	home    bool // the page is the card (or the start), as Esc shows it

	// A command that may start an exercise or a Rep, and the count of
	// cards started before it: when it starts one, the page opens on it.
	starting  bool
	toTop     bool // the command's page opens at its top, not its end
	lastCards int

	// The exercise card or a view (/map, /stats, /help), shown over the
	// transcript.
	overlay bool
	ov      viewport.Model
	// ovPanel is pinned between ov and the hint bar: the map's panel, so
	// it stays in view however the list scrolls.
	ovPanel []string
	// ovHead is pinned above ov: the map's Now line and tabs, so they stay
	// in view as the list scrolls.
	ovHead []string
	view   string // the view's command line; "" for the card

	// The Tutor chat, in a popup over the transcript with the input
	// below it.
	chat      bool
	cv        viewport.Model
	chatOK    bool       // there's a chat to show
	chatTitle string     // refreshed between commands
	chatTurns []chatTurn // refreshed between commands
	pending   string     // your message while the Tutor replies

	// Refreshed between commands, never while one runs.
	actions   []Action
	card      string // the active exercise's card; "" when none
	tutor     bool   // a Tutor is configured
	grading   bool   // at the grade prompt
	resetting bool   // at the /reset confirmation
	skipping  bool   // at the /skip confirmation
	// askingVerdict: at /verdict's question about a capped Verdict.
	askingVerdict bool
	inRep         bool // a Drill Rep is in progress, not an exercise
	// finished: an Attempt or Rep has just ended, and messages still go
	// to its chat.
	finished bool

	// openEditor opens $EDITOR on a message; a field for the tests.
	openEditor func(text string) tea.Cmd

	menu     bool // the action menu has the focus
	menuSel  int
	slashSel int // selected entry of the slash menu
}

type doneMsg struct {
	quit bool
	view string // the view's command line, when it ran for one
	text string // and what it printed
}

// views are the commands whose output shows over the transcript, as the
// card does, rather than in it: they look things up and change nothing.
var views = map[string]bool{"/map": true, "/stats": true, "/help": true}

// isView says whether line runs a view.
func isView(line string) bool { return views[strings.TrimSpace(line)] }

// tickMsg moves the spinner of the command gen on.
type tickMsg struct{ gen int }

// spinFrames are the spinner's frames.
var spinFrames = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

type editorMsg struct {
	text string
	err  error
}

var (
	promptStyle  = lipgloss.NewStyle().Foreground(accent).Bold(true)
	echoStyle    = lipgloss.NewStyle().Foreground(bright)
	busyStyle    = lipgloss.NewStyle().Foreground(callout)
	menuStyle    = lipgloss.NewStyle().Foreground(soft)
	menuSelStyle = lipgloss.NewStyle().Background(accent).Foreground(lipgloss.Color("234")).Bold(true)
	hintStyle    = lipgloss.NewStyle().Foreground(muted)
	hintKeyStyle = lipgloss.NewStyle().Foreground(muted).Bold(true)
	unseenStyle  = lipgloss.NewStyle().Background(callout).Foreground(lipgloss.Color("234"))
)

func newModel(ctx context.Context, s *Session, mouse bool) *model {
	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.DynamicHeight = true
	ta.MinHeight = 1
	ta.MaxHeight = inputMaxHeight
	// Without this, the textarea stops new lines at MaxHeight lines.
	ta.MaxContentHeight = 10000
	ta.CharLimit = 0
	ta.KeyMap.InsertNewline.SetKeys("shift+enter", "alt+enter", "ctrl+j")
	// These keys scroll the transcript or open the card instead.
	ta.KeyMap.LineEnd.SetKeys("end")
	ta.KeyMap.InputBegin.SetKeys("alt+<")
	ta.KeyMap.InputEnd.SetKeys("alt+>")
	ta.KeyMap.PageUp.SetEnabled(false)
	ta.KeyMap.PageDown.SetEnabled(false)
	styles := textarea.DefaultDarkStyles()
	styles.Focused.CursorLine = lipgloss.NewStyle()
	ta.SetStyles(styles)
	ta.Focus()
	m := &model{ctx: ctx, s: s, prog: &progRef{}, input: ta, mouse: mouse, follow: true,
		vp: viewport.New(), ov: viewport.New(), cv: viewport.New(), spinEvery: 100 * time.Millisecond, now: time.Now}
	m.send = func(msg tea.Msg) { m.prog.Load().Send(msg) }
	m.openEditor = m.editor
	m.refresh()
	m.setPrompt()
	m.resize(80, 24)
	return m
}

func (m *model) setPrompt() {
	label := m.s.Prompt()
	w := len([]rune(label))
	m.input.SetPromptFunc(w, func(info textarea.PromptInfo) string {
		if info.LineNumber == 0 {
			return promptStyle.Render(label)
		}
		return strings.Repeat(" ", w)
	})
	m.input.SetWidth(m.width)
}

func (m *model) Init() tea.Cmd { return textarea.Blink }

// resize lays the screen out for a terminal size, re-wrapping the
// transcript and the card to the width.
func (m *model) resize(w, h int) {
	rewrap := w != m.width
	m.width, m.height = w, h
	m.s.SetWidth(w)
	m.input.SetWidth(w)
	if rewrap {
		// Blocks are drawn again at the new width, but only between
		// commands; while one runs, the text is re-wrapped meanwhile.
		if m.busy {
			m.redraw = true
		} else {
			m.redrawBlocks()
		}
		m.rewrap()
		if !m.busy {
			m.card = m.renderCard()
		}
		if m.overlay && !m.busy {
			m.setView(m.renderView(m.view))
		}
	}
	m.layout()
	if rewrap && m.chat {
		m.setChat()
	}
}

// inputMaxHeight is the most lines the input shows at once; it grows
// while the chat is open (see inputHeight).
const inputMaxHeight = 12

// inputHeight is the input's most lines: a third of the screen while the
// chat is open, but leaving the popup a few lines.
func (m *model) inputHeight() int {
	if !m.chat {
		return inputMaxHeight
	}
	// The rule, a blank line and the action bar; the popup's margin,
	// borders and four lines.
	return max(1, min(max(inputMaxHeight, m.height/3), m.height-3-7))
}

// layout sizes the input and the viewports to what the bottom leaves.
func (m *model) layout() {
	if h := m.inputHeight(); h != m.input.MaxHeight {
		m.input.MaxHeight = h
		m.input.SetWidth(m.width) // to fit its height to the new limit
	}
	m.vp.SetWidth(m.width)
	m.vp.SetHeight(max(1, m.height-lipgloss.Height(m.bottom())))
	m.ov.SetWidth(m.width)
	m.ov.SetHeight(max(1, m.height-1-len(m.ovHead)-len(m.ovPanel)))
	// The chat keeps its newest turn in view as the bottom changes height.
	bw, bh := m.chatBox()
	atBottom := m.cv.AtBottom()
	m.cv.SetWidth(max(1, bw-4))
	m.cv.SetHeight(max(1, bh-2))
	if atBottom {
		m.cv.GotoBottom()
	}
	if m.follow {
		m.vp.GotoBottom()
	}
}

// newPage clears the screen for a command's output: each command
// replaces what was there rather than adding to it.
func (m *model) newPage() {
	m.entries, m.lines, m.wrapped = nil, nil, nil
	m.vp.SetContentLines(nil)
	m.vp.GotoTop()
	m.follow, m.unseen, m.home = true, false, false
}

// startsCard are the commands that can start an exercise or a Rep: /skip
// moves a Drill session on to its next Rep. They open on the card only if one
// did start (see doneMsg). /giveup and /check can start the next Rep too,
// but they show what you need to read first: the Canonical version, the
// check results.
var startsCard = map[string]bool{"/next": true, "/practice": true, "/drill": true, "/skip": true, "/resume": true}

// opensAtTop are the commands whose page you read from the start, however
// long: /giveup shows the Reference solution or Canonical version.
var opensAtTop = map[string]bool{"/giveup": true}

// openOnCard makes the page start at the card a command just started:
// without the echo of the command, scrolled to the top.
func (m *model) openOnCard() {
	if len(m.entries) == 0 {
		return
	}
	entries := m.entries[1:]
	m.entries, m.lines = nil, nil
	for _, e := range entries {
		m.entries = append(m.entries, e)
		m.lines = append(m.lines, entryLines(e.text)...)
	}
	for len(m.lines) > 0 && strings.TrimSpace(ansi.Strip(m.lines[0])) == "" {
		m.lines = m.lines[1:]
	}
	m.rewrap()
	m.vp.GotoTop()
	m.scrolled()
	m.home = true
}

// notice shows a short message on a page of its own.
func (m *model) notice(text string) {
	m.newPage()
	m.appendOutput(text)
}

// goHome shows the card again, after a command's page; false when
// there's no card or it's showing already.
func (m *model) goHome() bool {
	if m.card == "" || m.home {
		return false
	}
	m.newPage()
	m.addEntry(entry{text: m.card, render: m.renderCard})
	m.vp.GotoTop()
	m.scrolled()
	m.home = true
	return true
}

// appendOutput adds text to the transcript, keeping the newest output in
// view unless you've scrolled up.
func (m *model) appendOutput(text string) { m.addEntry(entry{text: text}) }

// addEntry adds an entry to the transcript, keeping the newest output in
// view unless you've scrolled up.
func (m *model) addEntry(e entry) {
	m.entries = append(m.entries, e)
	for _, l := range entryLines(e.text) {
		m.lines = append(m.lines, l)
		m.wrapped = append(m.wrapped, wrapLine(l, m.width)...)
	}
	m.vp.SetContentLines(m.wrapped)
	if m.follow {
		m.vp.GotoBottom()
	} else {
		m.unseen = true
	}
}

// entryLines splits an entry's text into logical lines.
func entryLines(text string) []string {
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// redrawBlocks draws every block again at the current width and rebuilds
// the logical lines; only between commands.
func (m *model) redrawBlocks() {
	m.redraw = false
	m.lines = m.lines[:0]
	for i, e := range m.entries {
		if e.render != nil {
			m.entries[i].text = e.render()
		}
		m.lines = append(m.lines, entryLines(m.entries[i].text)...)
	}
}

// rewrap wraps the logical lines to the width again, keeping the top line
// in view where it was unless following the newest output.
func (m *model) rewrap() {
	m.wrapped = m.wrapped[:0]
	for _, l := range m.lines {
		m.wrapped = append(m.wrapped, wrapLine(l, m.width)...)
	}
	m.vp.SetContentLines(m.wrapped)
	if m.follow {
		m.vp.GotoBottom()
	}
}

// scrolled notes where the transcript is after you scroll it.
func (m *model) scrolled() {
	m.follow = m.vp.AtBottom()
	if m.follow {
		m.unseen = false
	}
}

// wrapLine expands tabs and word-wraps a line to width.
func wrapLine(l string, width int) []string {
	l = expandTabs(strings.TrimSuffix(l, "\r"))
	if width <= 0 || ansi.StringWidth(l) <= width {
		return []string{l}
	}
	return strings.Split(ansi.Wrap(l, width, ""), "\n")
}

// wrapText wraps every line of s to width.
func wrapText(s string, width int) []string {
	var out []string
	for l := range strings.SplitSeq(strings.TrimSuffix(s, "\n"), "\n") {
		out = append(out, wrapLine(l, width)...)
	}
	return out
}

// expandTabs replaces tabs with spaces up to the next multiple of 4, as
// a cell on the screen can't hold a tab.
func expandTabs(l string) string {
	if !strings.Contains(l, "\t") {
		return l
	}
	var b strings.Builder
	col := 0
	for part := range strings.SplitAfterSeq(l, "\t") {
		text, tab := strings.CutSuffix(part, "\t")
		b.WriteString(text)
		col += ansi.StringWidth(text)
		if tab {
			n := 4 - col%4
			b.WriteString(strings.Repeat(" ", n))
			col += n
		}
	}
	return b.String()
}

// renderCard renders the active exercise's card; only between commands.
func (m *model) renderCard() string {
	var b strings.Builder
	if !m.s.ShowCard(&b) {
		return ""
	}
	return b.String()
}

// renderView runs a view's line and returns what it printed; only
// between commands.
func (m *model) renderView(line string) string {
	var b strings.Builder
	m.s.Handle(m.ctx, line, &b)
	return b.String()
}

// openView shows a view's output over the transcript.
func (m *model) openView(line, text string) {
	m.closeChat()
	m.overlay, m.view = true, line
	m.setView(strings.Trim(text, "\n"))
	m.ov.GotoTop()
}

// mapListMin is the fewest lines of the map's list that pinning its panel
// must leave; on a smaller screen the panel scrolls with the list.
const mapListMin = 5

// setView puts a view's text in the overlay; for the map, its panel goes
// below it, pinned, when the screen has room.
func (m *model) setView(text string) {
	m.ovHead, m.ovPanel = nil, nil
	n := m.s.MapHeadLines()
	if m.view == "/help" {
		n = m.s.HelpHeadLines()
	}
	if (m.view == "/map" || m.view == "/help") && n > 0 {
		logical := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		if n < len(logical) {
			if head := wrapText(strings.Join(logical[:n], "\n")+"\n", m.width); m.height-1-len(head) >= mapListMin {
				m.ovHead, text = head, strings.Join(logical[n:], "\n")
			}
		}
	}
	lines := wrapText(text, m.width)
	if n := m.s.MapPanelLines(); m.view == "/map" && n > 0 && n < len(lines) && m.height-1-len(m.ovHead)-n >= mapListMin {
		lines, m.ovPanel = lines[:len(lines)-n], lines[len(lines)-n:]
	}
	if m.view == "/help" {
		lines = append(lines, "") // its last line clear of the key hints
	}
	m.ov.SetContentLines(lines)
	m.layout()
}

// startView runs a view in the background, as start does a command, for
// openView when it's done.
func (m *model) startView(line string) tea.Cmd {
	if line == "/map" {
		m.s.MapReset()
	}
	m.label = "working"
	m.busy, m.started, m.spin = true, m.now(), 0
	m.gen++
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	run := func() tea.Msg {
		defer cancel()
		var b strings.Builder
		m.s.Handle(ctx, line, &b)
		return doneMsg{view: line, text: b.String()}
	}
	return tea.Batch(run, m.tick())
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	m.layout()
	return m, cmd
}

func (m *model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return nil

	case tickMsg:
		// The ticker stops when the command is done: no redraws while
		// idle.
		if !m.busy || msg.gen != m.gen {
			return nil
		}
		m.spin = (m.spin + 1) % len(spinFrames)
		return m.tick()

	case outputMsg:
		m.appendOutput(string(msg))
		return nil

	case blockMsg:
		m.addEntry(entry(msg))
		return nil

	case doneMsg:
		m.busy, m.cancel = false, nil
		if msg.quit {
			return tea.Quit
		}
		if m.redraw {
			m.redrawBlocks()
			m.rewrap()
		}
		m.refresh()
		m.setPrompt()
		// /skip's question isn't a card: it stays on its page.
		if m.starting && m.card != "" && m.s.Cards() != m.lastCards && m.s.Prompt() != skipPrompt {
			m.openOnCard()
		}
		m.starting = false
		if m.toTop {
			m.vp.GotoTop()
			m.scrolled()
			m.toTop = false
		}
		if msg.view != "" {
			m.openView(msg.view, msg.text)
		}
		return m.input.Focus()

	case editorMsg:
		if msg.err != nil {
			m.notice(fmt.Sprint("/edit: ", msg.err))
			return nil
		}
		m.pastes = nil
		m.input.SetValue(expandTabsLines(strings.TrimRight(normalizeNewlines(msg.text), "\n")))
		return nil

	case tea.PasteMsg:
		if !m.busy && !m.menu && !m.overlay {
			m.paste(msg.Content)
		}
		return nil

	case tea.MouseWheelMsg:
		if m.overlay {
			m.ov, _ = m.ov.Update(msg)
			return nil
		}
		if m.chat {
			m.cv, _ = m.cv.Update(msg)
			return nil
		}
		m.vp, _ = m.vp.Update(msg)
		m.scrolled()
		return nil

	case tea.KeyPressMsg:
		if m.overlay {
			return m.overlayKey(msg)
		}
		if m.chat && m.chatKey(msg) {
			return nil
		}
		if m.scrollKey(msg) {
			return nil
		}
		if msg.String() == "ctrl+t" {
			if !m.openChat() {
				m.notice("No chat yet. /next starts an exercise, /drill a Drill.")
			}
			return nil
		}
		if msg.String() == "ctrl+v" && !m.busy && !m.menu {
			// The textarea's own clipboard paste would skip the chips.
			return readClipboard
		}
		if msg.String() == "ctrl+g" {
			// The textarea's select-all; the editor instead, as /edit.
			if !m.busy && !m.menu {
				return m.openEditor(m.message())
			}
			return nil
		}
		if !m.busy {
			if m.menu {
				return m.menuKey(msg)
			}
			if cmd, ok := m.slashKey(msg); ok {
				return cmd
			}
			// Esc on a command's page goes back to the card.
			if msg.String() == "esc" && m.input.Value() == "" && m.goHome() {
				return nil
			}
		}
		switch msg.String() {
		case "tab":
			if !m.busy {
				m.menu, m.menuSel = true, 0
				m.input.Blur()
				return nil
			}
		case "ctrl+c":
			if m.busy && m.cancel != nil {
				m.cancel()
				return nil
			}
			if m.input.Value() != "" {
				m.clearInput()
				return nil
			}
			return m.quit()
		case "ctrl+d":
			if !m.busy && m.input.Value() == "" {
				return m.quit()
			}
		case "enter":
			if m.busy {
				return nil
			}
			return m.submit()
		}
		if m.busy {
			return nil
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

// scrollKey scrolls the transcript: PgUp/PgDn always, Ctrl+Home/Ctrl+End
// to the top or bottom, and Home/End too while the input is empty (in
// text they move the cursor).
func (m *model) scrollKey(msg tea.KeyPressMsg) bool {
	free := m.busy || m.menu || m.input.Value() == ""
	switch k := msg.String(); {
	case k == "pgup":
		m.vp.PageUp()
	case k == "pgdown":
		m.vp.PageDown()
	case k == "ctrl+home" || k == "home" && free:
		m.vp.GotoTop()
	case k == "ctrl+end" || k == "end" && free:
		m.vp.GotoBottom()
	default:
		return false
	}
	m.scrolled()
	return true
}

// overlayKey handles a key while a view is open: Esc (or q) closes it,
// leaving the transcript where it was; the rest scroll it. On the map,
// ←/→ switch tabs, ↑/↓ move the highlight and Enter practises the
// highlighted Concept or starts a Rep of the highlighted Drill. / starts
// a find, which takes every key typed (q too) until Esc; d on a Concept
// shows the Drills that help it. Esc clears a question, then a find or
// that filter, before it closes the map.
func (m *model) overlayKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.view == "/map" && m.s.MapFinding() {
		switch k := msg.String(); {
		case k == "backspace":
			m.s.MapBackspace()
			m.redrawMap(0)
			return nil
		case k == "up" || k == "down" || k == "left" || k == "right" || k == "enter" || k == "esc" || k == "ctrl+c":
		case msg.Text != "":
			m.s.MapType(msg.Text)
			m.redrawMap(0)
			return nil
		default:
			return nil
		}
	}
	if m.view == "/map" {
		switch k := msg.String(); {
		case k == "/" && !m.s.MapFinding():
			m.s.MapFind()
			m.redrawMap(m.ov.YOffset())
			return nil
		case k == "d" && !m.s.MapFinding():
			if m.s.MapHelps() {
				m.redrawMap(0)
			}
			return nil
		}
		switch msg.String() {
		case "up", "k":
			m.moveMap(-1)
			return nil
		case "down", "j":
			m.moveMap(1)
			return nil
		case "esc":
			if m.s.MapCancel() {
				m.redrawMap(m.ov.YOffset())
				return nil
			}
			if m.s.MapClearFilter() {
				m.redrawMap(0)
				return nil
			}
		case "left", "h":
			m.switchMapTab(-1)
			return nil
		case "right", "l":
			m.switchMapTab(1)
			return nil
		case "enter":
			// A locked Concept too, on a second Enter: /practice
			// overrides Prerequisites.
			line, _ := m.s.MapChoice()
			if line == "" {
				return nil
			}
			if !m.s.MapConfirm() {
				m.redrawMap(m.ov.YOffset())
				return nil
			}
			m.overlay = false
			m.input.SetValue(line)
			return m.submit()
		}
	}
	if m.view == "/help" {
		switch msg.String() {
		case "left", "h", "right", "l":
			delta := 1
			if k := msg.String(); k == "left" || k == "h" {
				delta = -1
			}
			m.s.HelpTab(delta)
			m.setView(strings.Trim(m.renderView(m.view), "\n"))
			m.ov.GotoTop()
			return nil
		}
	}
	switch k := msg.String(); k {
	case "esc", "q", "ctrl+c":
		m.overlay = false
	case "home", "ctrl+home", "g":
		m.ov.GotoTop()
	case "end", "ctrl+end", "G":
		m.ov.GotoBottom()
	default:
		m.ov, _ = m.ov.Update(msg)
	}
	return nil
}

// moveMap moves the map's highlight and draws the map again, scrolling it
// so the highlighted line is in view.
func (m *model) moveMap(delta int) {
	m.s.MapMove(delta)
	if m.s.MapOnFirst() {
		m.redrawMap(0) // the top, headings and all, as Down wraps to it
		return
	}
	m.redrawMap(m.ov.YOffset())
}

// switchMapTab moves delta tabs along and draws the map again from the
// top, scrolled to the tab's highlight.
func (m *model) switchMapTab(delta int) {
	m.s.MapTab(delta)
	m.redrawMap(0)
}

// redrawMap draws the map again at offset y, then scrolls it so the
// highlighted line is in view.
func (m *model) redrawMap(y int) {
	m.setView(m.renderView(m.view))
	m.ov.SetYOffset(y)
	for i, l := range strings.Split(ansi.Strip(m.ov.GetContent()), "\n") {
		if !strings.HasPrefix(l, " ▸ ") {
			continue
		}
		switch h := m.ov.Height(); {
		case i < m.ov.YOffset():
			m.ov.SetYOffset(i)
		case i >= m.ov.YOffset()+h:
			m.ov.SetYOffset(i - h + 1)
		}
		break
	}
}

func (m *model) quit() tea.Cmd {
	return m.start("/quit")
}

// start runs a line as a command, with the spinner going until it's
// done.
func (m *model) start(line string) tea.Cmd {
	m.label = m.busyLabel(line)
	m.busy, m.started, m.spin = true, m.now(), 0
	m.gen++
	return tea.Batch(m.exec(line), m.tick())
}

// tick asks for the next frame of the spinner.
func (m *model) tick() tea.Cmd {
	gen := m.gen
	return tea.Tick(m.spinEvery, func(time.Time) tea.Msg { return tickMsg{gen: gen} })
}

// busyLabel says what a line does while it runs.
func (m *model) busyLabel(line string) string {
	line = strings.TrimSpace(line)
	if m.grading {
		return "working"
	}
	if !strings.HasPrefix(line, "/") {
		if m.tutor {
			return "Tutor is thinking"
		}
		return "working"
	}
	cmd, _, _ := strings.Cut(line, " ")
	switch cmd {
	case "/check":
		return "running checks"
	case "/verdict":
		return "working on the Verdict"
	case "/run":
		return "running your code"
	case "/next", "/practice", "/drill":
		return "preparing the workspace"
	}
	return "working"
}

// busyLine is the spinner, what's running and for how long.
func (m *model) busyLine() string {
	text := string(spinFrames[m.spin]) + " " + m.label
	if secs := int(m.now().Sub(m.started).Seconds()); secs >= 1 {
		text += fmt.Sprintf(" · %ds", secs)
	}
	return busyStyle.Render(text + " · ctrl+c cancels")
}

// paste puts pasted text in the input: as it is when short, tabs
// expanded, else as a chip for the text, which is kept as pasted.
func (m *model) paste(text string) {
	text = normalizeNewlines(text)
	n := lineCount(text)
	if n <= pasteCollapse {
		m.input.InsertString(expandTabsLines(text))
		return
	}
	p := paste{chip: pasteChip(len(m.pastes)+1, n), text: text}
	m.pastes = append(m.pastes, p)
	m.input.InsertString(p.chip)
}

// readClipboard reads the clipboard for Ctrl+V, as a paste.
func readClipboard() tea.Msg {
	text, err := clipboard.ReadAll()
	if err != nil || text == "" {
		return nil
	}
	return tea.PasteMsg{Content: text}
}

// message is the input as it's sent: with the pastes in place of their
// chips.
func (m *model) message() string { return expandPastes(m.input.Value(), m.pastes) }

// clearInput empties the input and forgets its pastes.
func (m *model) clearInput() {
	m.input.Reset()
	m.pastes = nil
}

func (m *model) submit() tea.Cmd {
	// The transcript echoes the input as it is, chips and all; the
	// session gets the message in full.
	text, line := m.input.Value(), m.message()
	m.clearInput()
	if strings.TrimSpace(text) == "" {
		return nil
	}
	// Views show over the transcript, as the card does, leaving it as it was.
	if isView(text) {
		m.input.Blur()
		return m.startView(strings.TrimSpace(text))
	}
	if strings.TrimSpace(text) == "/edit" {
		return m.openEditor("")
	}
	// /resume goes back to the card without a page of its own. With a
	// Rep waiting, the session says /drill starts it.
	if strings.TrimSpace(text) == "/resume" && !m.s.RepWaiting() {
		if m.card == "" {
			m.notice(noResume)
		} else {
			m.goHome()
		}
		return nil
	}
	// A message goes to the chat, which shows it and the reply: the page
	// behind stays as it is.
	if !strings.HasPrefix(strings.TrimSpace(line), "/") && !m.grading && !m.resetting && !m.skipping && !m.askingVerdict && (m.card != "" || m.finished) {
		m.pending = line
		m.openChat()
		m.input.Blur()
		return m.start(line)
	}
	// Anything else gets a page of its own, headed by what you typed.
	prompt := m.s.Prompt()
	body := strings.ReplaceAll(text, "\n", "\n"+strings.Repeat(" ", len([]rune(prompt))))
	m.newPage()
	m.appendOutput(promptStyle.Render(prompt) + echoStyle.Render(body) + "\n")
	cmd, _, _ := strings.Cut(strings.TrimSpace(line), " ")
	// A yes to /skip's question starts the next exercise.
	yes := strings.EqualFold(cmd, "y") || strings.EqualFold(cmd, "yes")
	m.starting, m.lastCards = startsCard[cmd] || prompt == skipPrompt && yes, m.s.Cards()
	m.toTop = opensAtTop[cmd]
	m.input.Blur()
	return m.start(line)
}

// exec runs one line through the session in the background, streaming its
// output into the transcript.
func (m *model) exec(line string) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	return func() tea.Msg {
		defer cancel()
		w := &lineWriter{send: m.send}
		quit := m.s.Handle(ctx, line, w)
		w.Flush()
		return doneMsg{quit: quit}
	}
}

// editor opens $EDITOR (or vi) on a temporary file holding text and puts
// the result in the input box, ready to send.
func (m *model) editor(text string) tea.Cmd {
	f, err := os.CreateTemp("", "conq-message-*.md")
	if err != nil {
		return func() tea.Msg { return editorMsg{err: err} }
	}
	f.WriteString(text)
	f.Close()
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
	}
	fields := strings.Fields(editor)
	cmd := exec.Command(fields[0], append(fields[1:], f.Name())...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		defer os.Remove(f.Name())
		if err != nil {
			return editorMsg{err: err}
		}
		data, err := os.ReadFile(f.Name())
		return editorMsg{text: string(data), err: err}
	})
}

// refresh reloads the actions, the card and the placeholder; only
// between commands.
func (m *model) refresh() {
	m.actions = m.s.Actions()
	m.menuSel = min(m.menuSel, max(len(m.actions)-1, 0))
	m.card = m.renderCard()
	m.tutor = m.s.tutorName() != "none"
	m.grading = m.s.Prompt() == "grade> "
	m.resetting = m.s.Prompt() == resetPrompt
	m.skipping = m.s.Prompt() == skipPrompt
	m.askingVerdict = m.s.Prompt() == verdictPrompt
	m.inRep = strings.HasPrefix(m.s.Prompt(), "drill/")
	m.finished = m.s.Finished()
	m.input.Placeholder = m.placeholder()
	m.chatTitle, m.chatTurns, m.chatOK = m.s.Chat()
	m.pending = ""
	if m.chat {
		m.setChat()
	}
}

// placeholder is the hint in the empty input, for where you are.
func (m *model) placeholder() string {
	switch {
	case m.resetting:
		return "type y to reset, anything else cancels"
	case m.skipping:
		return "type y to skip, anything else keeps it"
	case m.askingVerdict:
		return "type y to get the Verdict, anything else keeps working"
	case m.grading:
		// The grades on offer are the one-letter actions.
		var grades []string
		for _, a := range m.actions {
			if len(a.Line) == 1 {
				grades = append(grades, a.Line)
			}
		}
		if len(grades) == 0 {
			return "your grade, or /cancel to keep working"
		}
		g := grades[len(grades)-1]
		if len(grades) > 1 {
			g = strings.Join(grades[:len(grades)-1], ", ") + " or " + g
		}
		return "type " + g + ", or /cancel to keep working"
	case m.chat:
		return "reply to the Tutor · ctrl+g editor · / for commands"
	case m.tutor:
		return "message the Tutor · / for commands · tab for the menu"
	case m.card != "":
		return "notes for your reasoning · / for commands"
	}
	return "/ for commands · tab for the menu"
}

// canResume reports whether /resume has a card to bring back: one
// that isn't the page, and no question waiting for its answer.
func (m *model) canResume() bool {
	return m.card != "" && !m.home && !m.s.RepWaiting() && !m.asking()
}

// asking reports whether a question waits for its answer.
func (m *model) asking() bool {
	return m.grading || m.resetting || m.skipping || m.askingVerdict
}

// menuItems are the action menu's items: the session's, led by Next
// (/drill) when a Rep has ended and the next one waits, or by Resume
// (/resume) while there's a card that isn't the page, bringing it back
// as Esc does.
func (m *model) menuItems() []Action {
	switch {
	case m.s.RepWaiting() && !m.asking():
		return append([]Action{{Label: "Next", Line: "/drill"}}, m.actions...)
	case m.canResume():
		return append([]Action{{Label: "Resume", Line: "/resume"}}, m.actions...)
	}
	return m.actions
}

// menuKey handles a key while the action menu has the focus.
func (m *model) menuKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "left", "h", "shift+tab":
		m.menuSel = (m.menuSel + len(m.menuItems()) - 1) % len(m.menuItems())
	case "right", "l", "tab":
		m.menuSel = (m.menuSel + 1) % len(m.menuItems())
	case "esc", "ctrl+c":
		m.menu = false
		return m.input.Focus()
	case "enter", "space":
		a := m.menuItems()[min(m.menuSel, len(m.menuItems())-1)]
		m.menu = false
		if a.Arg {
			m.input.SetValue(a.Line + " ")
			m.input.CursorEnd()
			return m.input.Focus()
		}
		m.input.SetValue(a.Line)
		cmd := m.submit()
		if !m.busy {
			return tea.Batch(cmd, m.input.Focus())
		}
		return cmd
	}
	return nil
}

// slashMatches are the commands matching the input while it's a lone
// slash word, for the slash menu.
func (m *model) slashMatches() []command {
	v := m.input.Value()
	if !strings.HasPrefix(v, "/") || strings.Contains(v, "\n") {
		return nil
	}
	if name, arg, ok := strings.Cut(v, " "); ok {
		return m.s.argChoices(name, arg)
	}
	var ms []command
	for _, c := range m.s.matchCommands(v) {
		if c.name == "/resume" && !m.canResume() {
			continue // only with a card to go back to
		}
		ms = append(ms, c)
	}
	return ms
}

// slashKey handles keys for the slash menu while it's open; ok is false
// when the key isn't for it.
func (m *model) slashKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	ms := m.slashMatches()
	if len(ms) == 0 {
		return nil, false
	}
	m.slashSel = min(m.slashSel, len(ms)-1)
	c := ms[m.slashSel]
	switch msg.String() {
	case "up":
		m.slashSel = (m.slashSel + len(ms) - 1) % len(ms)
	case "down":
		m.slashSel = (m.slashSel + 1) % len(ms)
	case "tab":
		m.complete(c)
	case "enter":
		// A required argument is filled in first; an optional one
		// ("[drill]") can be left out, so the command runs as it is.
		if c.arg != "" && !strings.HasPrefix(c.arg, "[") {
			m.complete(c)
			return nil, true
		}
		m.input.SetValue(c.name)
		m.slashSel = 0
		return m.submit(), true
	default:
		m.slashSel = 0
		return nil, false
	}
	return nil, true
}

func (m *model) complete(c command) {
	v := c.name
	if c.arg != "" {
		v += " "
	}
	m.input.SetValue(v)
	m.input.CursorEnd()
	m.slashSel = 0
}

// withHint puts a short key hint at the right end of a line, cutting the
// line short first to make room for it.
func (m *model) withHint(left, hint string) string {
	w := max(m.width-1, 10)
	hw := ansi.StringWidth(hint)
	room := w - hw - 2
	if room < 10 {
		return ansi.Truncate(left+hintStyle.Render("  ")+styleHint(hint), w, "…")
	}
	left = ansi.Truncate(left, room, "…")
	return left + strings.Repeat(" ", w-ansi.StringWidth(left)-hw) + styleHint(hint)
}

// styleHint styles a key hint, "←/→ tab · enter practise · esc back":
// the keys that start each part bold, the rest muted.
func styleHint(hint string) string {
	var b strings.Builder
	for i, part := range strings.Split(hint, " · ") {
		if i > 0 {
			b.WriteString(hintStyle.Render(" · "))
		}
		words := strings.Split(part, " ")
		keys := 0
		// The last word is what the keys do, even one named like a key:
		// "←/→ tab" switches the map's tabs.
		for keys < len(words)-1 && (words[keys] == "" || isHintKey(words[keys])) {
			keys++
		}
		for j, w := range words {
			if j > 0 {
				b.WriteString(hintStyle.Render(" "))
			}
			switch {
			case w == "":
			case j < keys:
				b.WriteString(hintKeyStyle.Render(w))
			default:
				b.WriteString(hintStyle.Render(w))
			}
		}
	}
	return b.String()
}

// isHintKey reports whether a hint's word names a key or keys: "esc",
// "ctrl+t", "/", or names joined by slashes, "pgup/pgdn" and "↑/↓".
func isHintKey(w string) bool {
	if w == "/" || strings.HasPrefix(w, "ctrl+") {
		return true
	}
	for _, k := range strings.Split(w, "/") {
		switch k {
		case "esc", "enter", "tab", "pgup", "pgdn", "home", "end", "←", "→", "↑", "↓":
		default:
			return false
		}
	}
	return true
}

// menuBar renders the actions, highlighting the selection when the menu
// has the focus, with the keys that matter now at the right.
func (m *model) menuBar() string {
	var items []string
	for i, a := range m.menuItems() {
		if m.menu && i == m.menuSel {
			items = append(items, menuSelStyle.Render(" "+a.Label+" "))
		} else {
			items = append(items, menuStyle.Render(" "+a.Label+" "))
		}
	}
	hint := "tab menu · pgup/pgdn scroll"
	switch {
	case m.menu:
		hint = "←/→ choose · enter run · esc back"
	case m.chat:
		hint = "esc close · pgup/pgdn scroll"
	case m.card != "" && !m.home:
		hint = "tab menu · esc card · ctrl+t chat"
	case m.card != "" || m.finished && m.chatOK:
		hint = "tab menu · ctrl+t chat · pgup/pgdn scroll"
	}
	room := max(m.width-1, 10) - ansi.StringWidth(hint) - 2
	return m.withHint(fitItems(items, m.menuSel, room), hint)
}

// fitItems joins as many whole items as fit in width, from the first
// or, failing that, enough later to keep the selection sel in view; "…"
// marks those left out.
func fitItems(items []string, sel, width int) string {
	sep := hintStyle.Render("│")
	more := hintStyle.Render("…")
	for first := range items {
		var b strings.Builder
		if first > 0 {
			b.WriteString(more + sep)
		}
		last := first
		for ; last < len(items); last++ {
			add := items[last]
			if last > first {
				add = sep + add
			}
			tail := 0
			if last < len(items)-1 {
				tail = 2 // room for "│…"
			}
			if ansi.StringWidth(b.String()+add)+tail > width {
				break
			}
			b.WriteString(add)
		}
		if last == first {
			break // not even one item fits
		}
		if sel < last || last == len(items) {
			if last < len(items) {
				b.WriteString(sep + more)
			}
			return b.String()
		}
	}
	return strings.Join(items, sep)
}

// rule is the thin line above the input, with the new-output hint over
// its left end when there is some.
func (m *model) rule() string {
	label := ""
	if m.unseen {
		label = unseenStyle.Render(" ↓ new output · ctrl+end to jump ")
	}
	return label + hintStyle.Render(strings.Repeat("─", max(m.width-ansi.StringWidth(label), 0)))
}

// slashMenuRows is the most entries the slash menu shows at once; it
// scrolls to keep the selection in view.
const slashMenuRows = 8

// slashMenu renders the commands matching the input.
func (m *model) slashMenu(ms []command) string {
	sel := min(m.slashSel, len(ms)-1)
	first := max(0, min(sel-slashMenuRows/2, len(ms)-slashMenuRows))
	last := min(len(ms), first+slashMenuRows)
	var lines []string
	for i := first; i < last; i++ {
		c := ms[i]
		name := c.name
		if c.show != "" {
			name = c.show
		} else if c.arg != "" {
			name += " " + c.arg
		}
		line := ansi.Truncate(fmt.Sprintf(" %-26s %s ", name, c.desc), max(m.width-1, 10), "…")
		if i == sel {
			lines = append(lines, menuSelStyle.Render(line))
		} else {
			lines = append(lines, menuStyle.Render(line))
		}
	}
	hint := "  ↑/↓ choose · tab complete · enter run"
	if len(ms) > last-first {
		hint = fmt.Sprintf("  %d of %d · type to filter ·", last-first, len(ms)) + hint[1:]
	}
	lines = append(lines, styleHint(hint))
	return strings.Join(lines, "\n")
}

// bottom is everything pinned below the transcript: a rule (with the
// new-output hint), then the input and the action bar or slash menu, or
// while a command runs, the busy line.
func (m *model) bottom() string {
	if m.busy {
		return m.rule() + "\n" + m.withHint(m.busyLine(), "pgup/pgdn scroll")
	}
	below := m.menuBar()
	if ms := m.slashMatches(); len(ms) > 0 && !m.menu {
		below = m.slashMenu(ms)
	}
	return m.rule() + "\n" + m.input.View() + "\n\n" + below
}

func (m *model) View() tea.View {
	var content string
	if m.overlay {
		hint := " esc back · pgup/pgdn ↑/↓ scroll · home/end top/bottom"
		if m.view == "/help" {
			hint = " ←/→ tab · esc back · pgup/pgdn ↑/↓ scroll · home/end top/bottom"
		}
		if m.view == "/map" {
			enter := "enter practise"
			if line, locked := m.s.MapChoice(); locked {
				enter = "enter practise anyway"
			} else if strings.HasPrefix(line, "/drill ") {
				enter = "enter drill" // a Rep, not /practice
			}
			// The list scrolls to follow the highlight, so the scroll
			// keys are left out.
			esc := "esc back"
			if m.s.MapFiltered() && !m.s.MapFinding() {
				esc = "esc shows all"
			}
			hint = " ↑/↓ move · / find · " + enter + " · " + esc
			if m.s.MapFinding() {
				hint = " type to find · ↑/↓ move · " + enter + " · esc clears"
			}
			if m.s.MapTabs() {
				hint = " ←/→ tab ·" + hint
			}
		}
		hint = " " + m.view + " ·" + hint
		hint = ansi.Truncate(styleHint(hint), max(m.width-1, 10), hintStyle.Render("…"))
		content = ""
		if len(m.ovHead) > 0 {
			content = strings.Join(m.ovHead, "\n") + "\n"
		}
		content += m.ov.View() + "\n"
		if len(m.ovPanel) > 0 {
			content += strings.Join(m.ovPanel, "\n") + "\n"
		}
		content += hint
	} else if m.chat {
		content = m.chatView() + "\n" + m.bottom()
	} else {
		content = m.vp.View() + "\n" + m.bottom()
	}
	v := tea.NewView(content)
	v.AltScreen = true
	if m.mouse {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}
