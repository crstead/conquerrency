package shell

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/schedule"
)

// The roadmap's glyphs: a Concept at the top Mastery, started, the
// current one (the next to start), ready to start, and waiting on
// something.
const (
	glyphTop    = "✔"
	glyphActive = "●"
	glyphNext   = "▶"
	glyphReady  = "○"
	glyphLocked = "·"
)

var (
	goodStyle  = lipgloss.NewStyle().Foreground(good)
	dueStyle   = lipgloss.NewStyle().Foreground(callout)
	levelStyle = lipgloss.NewStyle().Foreground(headingColor).Bold(true)
	ruleStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("239"))
	faintStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

// roadmapFixed is the width of a roadmap row without its title and note:
// the indent, glyph, meter and the gaps between them.
const roadmapFixed = 3 + 1 + 1 + 2 + schedule.MaxMastery + 2

// roadmapRow is one Concept on the roadmap.
type roadmapRow struct {
	glyph     string // styled
	title     string
	meter     string // styled Mastery meter, "" if not started
	note      string // when it's due, or what it waits on
	tail      string // kept when note is cut short: " +2" more it waits on
	noteStyle lipgloss.Style
	locked    bool
}

// roadmap shows where you are: Katas on top, then each level of Concepts
// with its Mastery, when it's due and what a Concept still waits on.
func (s *Session) roadmap(out io.Writer) {
	h, ok := s.history(out)
	if !ok {
		return
	}
	now := s.now()
	f := &s.text
	st := func(style lipgloss.Style, text string) string {
		if !f.styled.Load() {
			return text
		}
		return style.Render(text)
	}
	width := f.measure(0)
	if width == 0 {
		width = 80
	}

	masteries := schedule.Masteries(h)
	var held map[string][]string
	if len(s.katas) > 0 {
		states, ok := s.kataStates(out)
		if !ok {
			return
		}
		held = schedule.HeldConcepts(s.katas, states)
		fmt.Fprintln(out, s.kataBar(states, width))
		fmt.Fprintln(out)
	}

	title := func(id string) string { k, _ := s.catalog.Concept(id); return k.Title }
	nextFound := false
	rows := map[int][]roadmapRow{}
	prev := ""
	for _, k := range s.catalog.Concepts {
		r := roadmapRow{title: k.Title}
		if m, started := masteries[k.ID]; started {
			r.meter = f.meter(strings.Repeat("●", m.Mastery) + strings.Repeat("○", schedule.MaxMastery-m.Mastery))
			r.glyph = st(goodStyle, glyphActive)
			if m.Mastery == schedule.MaxMastery {
				r.glyph = st(goodStyle, glyphTop)
			}
			if due := s.when(m.Due(now.Location())); due == "due now" {
				r.note, r.noteStyle = "review due now", dueStyle
			} else {
				r.note, r.noteStyle = "review "+strings.TrimSuffix(strings.Replace(due, " (in ", " · in ", 1), ")"), mutedStyle
			}
		} else {
			var waits []string
			for _, req := range k.Requires {
				if _, ok := masteries[req]; !ok {
					waits = append(waits, title(req))
				}
			}
			switch {
			case len(waits) > 0:
				r.locked = true
				r.glyph = st(faintStyle, glyphLocked)
				// Waiting only on the Concept just above goes without
				// saying: the list is in order.
				if len(waits) > 1 || waits[0] != title(prev) {
					more := ""
					if len(waits) > 1 {
						more = fmt.Sprintf(" +%d", len(waits)-1)
					}
					r.note, r.tail, r.noteStyle = "after "+waits[0], more, faintStyle
				}
			case len(held[k.ID]) > 0:
				r.locked = true
				r.glyph = st(faintStyle, glyphLocked)
				r.note, r.noteStyle = plural(len(held[k.ID]), "Kata")+" to make fluent first", faintStyle
			case !nextFound:
				nextFound = true
				r.glyph = st(dueStyle, glyphNext)
				r.note, r.noteStyle = "current Concept", dueStyle
			default:
				r.glyph = st(mutedStyle, glyphReady)
				r.note, r.noteStyle = "ready", mutedStyle
			}
		}
		rows[k.Level] = append(rows[k.Level], r)
		prev = k.ID
	}

	for i, name := range exercise.Levels {
		level := i + 1
		rs := rows[level]
		started, locked := 0, 0
		for _, r := range rs {
			if r.meter != "" {
				started++
			}
			if r.locked {
				locked++
			}
		}
		var summary string
		switch {
		case len(rs) == 0:
			summary = "coming later"
		case locked == len(rs):
			summary = fmt.Sprintf("locked · %d Concepts", len(rs))
		default:
			summary = fmt.Sprintf("%d of %d started", started, len(rs))
		}
		label := fmt.Sprintf("%d · %s", level, strings.ToUpper(name))
		fill := width - ansi.StringWidth(label) - ansi.StringWidth(summary) - 4
		if level > 1 {
			fmt.Fprintln(out)
		}
		if len(rs) == 0 || locked == len(rs) {
			fmt.Fprintln(out, " "+st(faintStyle, label)+" "+st(ruleStyle, strings.Repeat("─", max(fill, 2)))+" "+st(faintStyle, summary))
			continue
		}
		fmt.Fprintln(out, " "+st(levelStyle, label)+" "+st(ruleStyle, strings.Repeat("─", max(fill, 2)))+" "+st(mutedStyle, summary))
		// The titles and notes share what the glyph and meter leave; when
		// both don't fit, the notes keep a readable column.
		titleW, noteW := 0, 0
		for _, r := range rs {
			titleW = max(titleW, ansi.StringWidth(r.title))
			noteW = max(noteW, ansi.StringWidth(r.note+r.tail))
		}
		avail := width - roadmapFixed
		if titleW+noteW > avail {
			titleW = max(min(titleW, avail-min(noteW, max(avail*2/5, 16))), 10)
		}
		noteRoom := max(avail-titleW, 1)
		for _, r := range rs {
			note := r.note + r.tail
			if ansi.StringWidth(note) > noteRoom {
				note = ansi.Truncate(r.note, max(noteRoom-ansi.StringWidth(r.tail), 1), "…") + r.tail
			}
			note = st(r.noteStyle, note)
			t := ansi.Truncate(r.title, titleW, "…")
			t += strings.Repeat(" ", titleW-ansi.StringWidth(t))
			if r.locked {
				t = st(faintStyle, t)
			}
			meter := r.meter
			if meter == "" {
				meter = strings.Repeat(" ", schedule.MaxMastery)
			}
			line := "   " + r.glyph + " " + t + "  " + meter + "  " + note
			fmt.Fprintln(out, ansi.Truncate(line, width, "…"))
		}
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, st(faintStyle, fmt.Sprintf("   %s top Mastery  %s started  %s current  %s ready  %s waiting", glyphTop, glyphActive, glyphNext, glyphReady, glyphLocked)))
}

// kataBar summarises the Katas as a progress bar of Fluent ones.
func (s *Session) kataBar(states []schedule.KataState, width int) string {
	var fluent, learning, due int
	for _, st := range states {
		switch st.Status {
		case schedule.KataFluent:
			fluent++
			if st.DueAt(s.now()) {
				due++
			}
		case schedule.KataLearning:
			learning++
		}
	}
	n := len(states)
	barW := min(24, max(width-60, 10))
	filled := 0
	if n > 0 {
		filled = fluent * barW / n
	}
	text := fmt.Sprintf("%d of %d fluent · %d learning", fluent, n, learning)
	if due > 0 {
		text += fmt.Sprintf(" · %d due · /warmup", due)
	}
	if !s.text.styled.Load() {
		return " KATAS  [" + strings.Repeat("#", filled) + strings.Repeat("-", barW-filled) + "]  " + text
	}
	return " " + levelStyle.Render("KATAS") + "  " + goodStyle.Render(strings.Repeat("█", filled)) + ruleStyle.Render(strings.Repeat("░", barW-filled)) + "  " + mutedStyle.Render(text)
}

// plural is "1 Kata", "2 Katas" and so on.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
