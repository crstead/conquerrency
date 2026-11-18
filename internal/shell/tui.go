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

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// Run runs the session shell. On a terminal it uses an inline Bubble Tea
// input box (Enter sends, Shift+Enter or Alt+Enter inserts a new line);
// otherwise it reads plain lines from in, which is handy for scripting.
func Run(ctx context.Context, s *Session, in io.Reader, out io.Writer, interactive bool) error {
	if interactive {
		// Style and size the text before the first lesson card, which
		// may be printed before the input box starts.
		s.SetStyled(true)
		if f, ok := out.(interface{ Fd() uintptr }); ok {
			if w, _, err := term.GetSize(f.Fd()); err == nil {
				s.SetWidth(w)
			}
		}
	}
	PrintSplash(out)
	fmt.Fprintln(out)
	s.Resumed(out)
	if !interactive {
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

	m := newModel(ctx, s)
	p := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out))
	m.prog.Store(p)
	_, err := p.Run()
	if err == tea.ErrProgramKilled && ctx.Err() != nil {
		return nil
	}
	return err
}

// progRef lets commands running in goroutines print through the program.
type progRef struct {
	mu sync.Mutex
	p  *tea.Program
}

func (r *progRef) Store(p *tea.Program) { r.mu.Lock(); r.p = p; r.mu.Unlock() }
func (r *progRef) Load() *tea.Program   { r.mu.Lock(); defer r.mu.Unlock(); return r.p }

// lineWriter prints each complete line above the input box as it arrives,
// so long-running output (like /run) streams.
type lineWriter struct {
	prog *progRef
	buf  bytes.Buffer
}

func (w *lineWriter) Write(b []byte) (int, error) {
	w.buf.Write(b)
	for {
		i := bytes.IndexByte(w.buf.Bytes(), '\n')
		if i < 0 {
			return len(b), nil
		}
		line := strings.TrimSuffix(string(w.buf.Next(i+1)), "\n")
		if line == "" {
			line = " " // Println drops empty lines, and with them paragraph breaks
		}
		w.prog.Load().Println(line)
	}
}

func (w *lineWriter) Flush() {
	if w.buf.Len() > 0 {
		w.prog.Load().Println(w.buf.String())
		w.buf.Reset()
	}
}

type model struct {
	ctx    context.Context
	s      *Session
	prog   *progRef
	input  textarea.Model
	busy   bool
	cancel context.CancelFunc // cancels the running command
	width  int

	// Refreshed between commands, never while one runs.
	status  []StatusPart
	actions []Action

	menu     bool // the action menu has the focus
	menuSel  int
	slashSel int // selected entry of the slash menu
}

type doneMsg struct{ quit bool }

type editorMsg struct {
	text string
	err  error
}

var (
	promptStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Bold(true)
	echoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	busyStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	barStyle     = lipgloss.NewStyle().Background(lipgloss.Color("237")).Foreground(lipgloss.Color("252"))
	barStrong    = barStyle.Bold(true).Foreground(lipgloss.Color("231"))
	barGood      = barStyle.Foreground(lipgloss.Color("114")).Bold(true)
	barBad       = barStyle.Foreground(lipgloss.Color("210")).Bold(true)
	barSep       = barStyle.Foreground(lipgloss.Color("244"))
	menuStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	menuSelStyle = lipgloss.NewStyle().Background(lipgloss.Color("111")).Foreground(lipgloss.Color("234")).Bold(true)
	hintStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
)

func newModel(ctx context.Context, s *Session) *model {
	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.DynamicHeight = true
	ta.MinHeight = 1
	ta.MaxHeight = 12
	ta.CharLimit = 0
	ta.Placeholder = "message the Tutor · / for commands · tab for the menu"
	ta.KeyMap.InsertNewline.SetKeys("shift+enter", "alt+enter", "ctrl+j")
	styles := textarea.DefaultDarkStyles()
	styles.Focused.CursorLine = lipgloss.NewStyle()
	ta.SetStyles(styles)
	ta.Focus()
	m := &model{ctx: ctx, s: s, prog: &progRef{}, input: ta, width: 80}
	m.refresh()
	m.setPrompt()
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

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.s.SetWidth(msg.Width)
		m.input.SetWidth(msg.Width)
		return m, nil

	case doneMsg:
		m.busy, m.cancel = false, nil
		if msg.quit {
			return m, tea.Quit
		}
		m.refresh()
		m.setPrompt()
		return m, m.input.Focus()

	case editorMsg:
		if msg.err != nil {
			return m, tea.Println("/edit: ", msg.err)
		}
		m.input.SetValue(strings.TrimRight(msg.text, "\n"))
		return m, nil

	case tea.KeyPressMsg:
		if !m.busy {
			if m.menu {
				return m, m.menuKey(msg)
			}
			if cmd, ok := m.slashKey(msg); ok {
				return m, cmd
			}
		}
		switch msg.String() {
		case "tab":
			if !m.busy {
				m.menu, m.menuSel = true, 0
				m.input.Blur()
				return m, nil
			}
		case "ctrl+c":
			if m.busy && m.cancel != nil {
				m.cancel()
				return m, nil
			}
			if m.input.Value() != "" {
				m.input.Reset()
				return m, nil
			}
			return m, m.quit()
		case "ctrl+d":
			if !m.busy && m.input.Value() == "" {
				return m, m.quit()
			}
		case "enter":
			if m.busy {
				return m, nil
			}
			return m, m.submit()
		}
		if m.busy {
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *model) quit() tea.Cmd {
	m.busy = true
	return m.exec("/quit")
}

func (m *model) submit() tea.Cmd {
	text := m.input.Value()
	m.input.Reset()
	if strings.TrimSpace(text) == "" {
		return nil
	}
	echo := tea.Println(echoStyle.Render(m.s.Prompt() + strings.ReplaceAll(text, "\n", "\n"+strings.Repeat(" ", len([]rune(m.s.Prompt()))))))
	if strings.TrimSpace(text) == "/edit" {
		return tea.Sequence(echo, m.editor())
	}
	m.busy = true
	m.input.Blur()
	return tea.Sequence(echo, m.exec(text))
}

// exec runs one line through the session in the background, streaming its
// output above the input box.
func (m *model) exec(line string) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	return func() tea.Msg {
		defer cancel()
		w := &lineWriter{prog: m.prog}
		quit := m.s.Handle(ctx, line, w)
		w.Flush()
		return doneMsg{quit: quit}
	}
}

// editor opens $EDITOR (or vi) on a temporary file and puts the result in
// the input box, ready to send.
func (m *model) editor() tea.Cmd {
	f, err := os.CreateTemp("", "conq-message-*.md")
	if err != nil {
		return func() tea.Msg { return editorMsg{err: err} }
	}
	f.WriteString(m.input.Value())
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

// refresh reloads the status bar and the actions; only between commands.
func (m *model) refresh() {
	m.status = m.s.StatusParts()
	m.actions = m.s.Actions()
	m.menuSel = min(m.menuSel, max(len(m.actions)-1, 0))
}

// menuKey handles a key while the action menu has the focus.
func (m *model) menuKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "left", "h", "shift+tab":
		m.menuSel = (m.menuSel + len(m.actions) - 1) % len(m.actions)
	case "right", "l", "tab":
		m.menuSel = (m.menuSel + 1) % len(m.actions)
	case "esc", "ctrl+c":
		m.menu = false
		return m.input.Focus()
	case "enter", "space":
		a := m.actions[m.menuSel]
		m.menu = false
		if a.Arg {
			m.input.SetValue(a.Line + " ")
			m.input.CursorEnd()
			return m.input.Focus()
		}
		m.input.SetValue(a.Line)
		return m.submit()
	}
	return nil
}

// slashMatches are the commands matching the input while it's a lone
// slash word, for the slash menu.
func (m *model) slashMatches() []command {
	v := m.input.Value()
	if !strings.HasPrefix(v, "/") || strings.ContainsAny(v, " \n") {
		return nil
	}
	return matchCommands(v)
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
		if c.arg != "" {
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

// statusBar renders the status as a full-width bar.
func (m *model) statusBar() string {
	var b strings.Builder
	b.WriteString(barStyle.Render(" "))
	for i, p := range m.status {
		if i > 0 {
			b.WriteString(barSep.Render(" · "))
		}
		st := barStyle
		switch p.Tone {
		case Strong:
			st = barStrong
		case Good:
			st = barGood
		case Bad:
			st = barBad
		}
		b.WriteString(st.Render(p.Text))
	}
	line := ansi.Truncate(b.String(), max(m.width-1, 10), "…")
	if pad := m.width - 1 - ansi.StringWidth(line); pad > 0 {
		line += barStyle.Render(strings.Repeat(" ", pad))
	}
	return line
}

// menuBar renders the actions, highlighting the selection when the menu
// has the focus.
func (m *model) menuBar() string {
	var items []string
	for i, a := range m.actions {
		if m.menu && i == m.menuSel {
			items = append(items, menuSelStyle.Render(" "+a.Label+" "))
		} else {
			items = append(items, menuStyle.Render(" "+a.Label+" "))
		}
	}
	hint := "  tab: menu"
	if m.menu {
		hint = "  ←/→ choose · enter run · esc back"
	}
	return ansi.Truncate(strings.Join(items, hintStyle.Render("│"))+hintStyle.Render(hint), max(m.width-1, 10), "…")
}

// slashMenu renders the commands matching the input.
func (m *model) slashMenu(ms []command) string {
	var lines []string
	for i, c := range ms {
		name := c.name
		if c.arg != "" {
			name += " " + c.arg
		}
		line := fmt.Sprintf(" %-26s %s ", name, c.desc)
		if i == min(m.slashSel, len(ms)-1) {
			lines = append(lines, menuSelStyle.Render(line))
		} else {
			lines = append(lines, menuStyle.Render(line))
		}
	}
	lines = append(lines, hintStyle.Render("  ↑/↓ choose · tab complete · enter run"))
	return strings.Join(lines, "\n")
}

func (m *model) View() tea.View {
	if m.busy {
		return tea.NewView(m.statusBar() + "\n" + busyStyle.Render("  working… (ctrl+c cancels)"))
	}
	below := m.menuBar()
	if ms := m.slashMatches(); len(ms) > 0 && !m.menu {
		below = m.slashMenu(ms)
	}
	return tea.NewView(m.statusBar() + "\n" + m.input.View() + "\n" + below)
}
