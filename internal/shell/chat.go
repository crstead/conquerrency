package shell

import (
	"fmt"
	"io"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/check"
)

// chatTurn is one entry of the Tutor chat as the popup shows it: your
// message, the Tutor's reply, or a one-line marker for an event such as a
// /check.
type chatTurn struct {
	role string // "learner", "tutor" or "mark"
	text string
}

// chatLog is the chat of the current (or just finished) Attempt or Rep,
// for the popup. It's rebuilt from the saved transcript on resume;
// markers aren't saved, so they don't survive a /quit.
type chatLog struct {
	title string
	turns []chatTurn
}

// Chat is the chat of the current or just finished Attempt or Rep, with
// its title; false when there's been none this session. Only between
// commands.
func (s *Session) Chat() (title string, turns []chatTurn, ok bool) {
	if s.chatLog == nil {
		return "", nil, false
	}
	return s.chatLog.title, s.chatLog.turns, true
}

// SetChatPopup says the Tutor's replies are read in the chat popup, so
// the transcript only notes them.
func (s *Session) SetChatPopup(on bool) { s.chatPopup = on }

// beginChat starts the chat of a new or resumed Attempt or Rep.
func (s *Session) beginChat(title string, msgs []attempts.Message) {
	s.chatLog = &chatLog{title: title}
	for _, m := range msgs {
		s.chatLog.turns = append(s.chatLog.turns, chatTurn{role: m.Role, text: m.Text})
	}
}

func (s *Session) chatTurn(role, text string) {
	if s.chatLog != nil {
		s.chatLog.turns = append(s.chatLog.turns, chatTurn{role: role, text: text})
	}
}

// checkMark is the marker for a /check result.
func checkMark(o *check.Outcome) string {
	if o.Passed {
		return "✓ checks pass"
	}
	return "✗ " + o.Summary()
}

// chatNote tells you something about your message: in the chat as a
// marker with the popup, so nothing is added to the screen behind it,
// else printed.
func (s *Session) chatNote(out io.Writer, text string) {
	if s.chatPopup && s.chatLog != nil {
		s.chatTurn("mark", text)
		return
	}
	fmt.Fprintln(out, s.text.muted(text))
}

// tutorFailed says the Tutor couldn't reply, with what still holds.
func (s *Session) tutorFailed(out io.Writer, err error, kept string) {
	if s.chatPopup && s.chatLog != nil {
		s.chatTurn("mark", strings.TrimSpace(fmt.Sprint("The Tutor couldn't reply: ", err, ". ", kept)))
		return
	}
	fmt.Fprintln(out, "The Tutor couldn't reply:", err)
	if kept != "" {
		fmt.Fprintln(out, kept)
	}
	s.chatTurn("mark", "The Tutor couldn't reply.")
}

// tutorReply shows a Tutor reply: in full, or with the popup, nowhere
// else, as the popup shows it.
func (s *Session) tutorReply(reply string, out io.Writer) {
	if s.chatPopup {
		return
	}
	block(out, func() string { return s.text.label("tutor: ", reply, true) + "\n" })
}

// endMark is the marker for the end of an Attempt.
func endMark(o attempts.Outcome, how ending) string {
	switch {
	case how.tutor != "":
		return "Tutor Verdict: " + string(o)
	case how.selfGraded:
		return "Verdict: " + string(o) + " (self-graded)"
	}
	return "Recorded: " + string(o)
}

// chatKey handles a key while the chat is open: Esc or Ctrl+T closes it,
// and the scroll keys scroll it; the rest go to the input.
func (m *model) chatKey(msg tea.KeyPressMsg) bool {
	free := m.busy || m.input.Value() == ""
	switch k := msg.String(); {
	case k == "ctrl+t" || k == "esc" && !m.menu && len(m.slashMatches()) == 0:
		m.closeChat()
	case k == "pgup":
		m.cv.PageUp()
	case k == "pgdown":
		m.cv.PageDown()
	case k == "ctrl+home" || k == "home" && free:
		m.cv.GotoTop()
	case k == "ctrl+end" || k == "end" && free:
		m.cv.GotoBottom()
	default:
		return false
	}
	return true
}

// openChat opens the chat at its newest turn; false when there's none.
func (m *model) openChat() bool {
	if !m.chatOK {
		return false
	}
	m.chat = true
	m.layout()
	m.setChat()
	m.input.Placeholder = m.placeholder()
	return true
}

func (m *model) closeChat() {
	if m.chat {
		m.chat = false
		m.input.Placeholder = m.placeholder()
	}
}

// setChat fills the chat viewport and shows its newest turn.
func (m *model) setChat() {
	m.cv.SetContentLines(m.chatLines(m.cv.Width()))
	m.cv.GotoBottom()
}

// chatBox is the popup's outer size: a margin at the sides, and one line
// above, over the transcript's area.
func (m *model) chatBox() (w, h int) {
	w = m.width
	if w >= 40 {
		w = min(m.width-4, maxMeasure+6)
	}
	h = max(3, m.height-lipgloss.Height(m.bottom())-1)
	return w, h
}

// chatLines renders the turns for a width: a header for each speaker,
// your messages with their code blocks, the Tutor's replies as markdown, and
// markers muted.
func (m *model) chatLines(width int) []string {
	var f textFormat
	f.width.Store(int64(width + 1))
	f.styled.Store(m.s.text.styled.Load())
	turns := m.chatTurns
	if m.pending != "" {
		turns = append(slices.Clip(turns), chatTurn{role: "learner", text: m.pending})
	}
	var out []string
	add := func(s string) { out = append(out, wrapText(s, width)...) }
	for i, t := range turns {
		if i > 0 {
			out = append(out, "")
		}
		switch t.role {
		case "learner":
			add(promptStyle.Render("you"))
			add(f.learnerText(t.text))
		case "tutor":
			add(labelStyle.Render("tutor"))
			add(f.md(t.text, 0))
		default:
			add(f.muted(t.text))
		}
	}
	switch {
	case m.pending != "" && m.busy:
		out = append(out, "", labelStyle.Render("tutor"), mutedStyle.Render("…"))
	case len(turns) == 0 && m.tutor && m.inRep:
		add(f.muted("No messages yet. Type below to ask the Tutor."))
	case len(turns) == 0 && m.tutor:
		add(f.muted("No messages yet. Type below to provide your reasoning or ask a question."))
	case len(turns) == 0:
		add(f.muted("No messages yet. What you type below is kept as your reasoning."))
	}
	return out
}

// chatView draws the popup, centred, its title in the top border.
func (m *model) chatView() string {
	bw, bh := m.chatBox()
	inner := bw - 4
	border := lipgloss.NewStyle().Foreground(accent)
	title := " Tutor · " + m.chatTitle + " "
	title = ansi.Truncate(title, max(bw-4, 1), "…")
	top := border.Render("╭─") + titleStyle.Render(title) + border.Render(strings.Repeat("─", max(0, bw-3-ansi.StringWidth(title)))+"╮")
	pad := strings.Repeat(" ", max(0, (m.width-bw)/2))
	lines := []string{"", pad + top}
	for _, l := range strings.Split(m.cv.View(), "\n") {
		l += strings.Repeat(" ", max(0, inner-ansi.StringWidth(l)))
		lines = append(lines, pad+border.Render("│")+" "+l+" "+border.Render("│"))
	}
	for len(lines) < bh {
		lines = append(lines, pad+border.Render("│")+strings.Repeat(" ", inner+2)+border.Render("│"))
	}
	lines = append(lines, pad+border.Render("╰"+strings.Repeat("─", bw-2)+"╯"))
	return strings.Join(lines, "\n")
}
