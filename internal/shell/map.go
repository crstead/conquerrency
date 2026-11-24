package shell

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/schedule"
)

// The roadmap's glyphs: a Concept at the top Mastery, started, the
// current one (the new Concept /next starts), ready (its Prerequisites passed) and
// locked (a Prerequisite hasn't had a pass yet, ADR 0007). The lock is
// two cells wide, so the glyph column is padded to that.
const (
	glyphTop    = "✔"
	glyphActive = "●"
	glyphNext   = "◆"
	glyphReady  = "○"
	glyphLocked = "🔒"
)

var (
	goodStyle     = lipgloss.NewStyle().Foreground(good)
	dueStyle      = lipgloss.NewStyle().Foreground(callout)
	levelStyle    = lipgloss.NewStyle().Foreground(headingColor).Bold(true)
	ruleStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("239"))
	faintStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	selectedStyle = lipgloss.NewStyle().Bold(true).Reverse(true)
)

// roadmapFixed is the width of a roadmap row without its title and note:
// the indent or highlight marker, glyph and the gaps between them.
const roadmapFixed = 3 + 2 + 1 + 2

// panelIndent is where the panel's lines start, under the rows' glyphs.
const panelIndent = "   "

// roadmapRow is one Concept on the roadmap.
type roadmapRow struct {
	id        string
	glyph     string // styled, one or two cells
	title     string
	started   bool
	note      string // its Mastery and when it's due, or what it is
	tail      string // kept when note is cut short: " +2" more
	noteStyle lipgloss.Style
	locked    bool
	// For the panel: its status (Mastery and next Review, or not
	// started), and its Prerequisites each marked ✓ or ✗ ("" if none).
	status      string
	statusStyle lipgloss.Style
	needs       string
}

// mapState is the roadmap's highlight: the Concepts in order, which of
// them are locked, and the one highlighted.
type mapState struct {
	order    []string
	locked   map[string]bool
	selected string // "" starts on the current Concept
	panel    int    // the last lines of the last map drawn that are its panel
}

// MapReset puts the highlight back on the current Concept, for a newly
// opened map.
func (s *Session) MapReset() { s.mapState.selected = "" }

// MapMove moves the highlight by delta Concepts, stopping at either end.
func (s *Session) MapMove(delta int) {
	ms := &s.mapState
	i := max(slices.Index(ms.order, ms.selected), 0)
	if len(ms.order) > 0 {
		ms.selected = ms.order[min(max(i+delta, 0), len(ms.order)-1)]
	}
}

// MapChoice is the highlighted Concept and whether it's locked.
func (s *Session) MapChoice() (id string, locked bool) {
	return s.mapState.selected, s.mapState.locked[s.mapState.selected]
}

// MapPanelLines is how many lines at the end of the last map drawn are
// its panel (the highlighted Concept's details and the legend), which the
// full-screen shell pins below the list. Its height doesn't depend on the
// highlight.
func (s *Session) MapPanelLines() int { return s.mapState.panel }

// roadmap shows where you are: the Drills bar on top, then each level of
// Concepts with its Mastery and when it's due, and last a panel with the
// highlighted Concept's details, so no row moves as the highlight does.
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

	if len(s.drills) > 0 {
		states, ok := s.drillStates(out)
		if !ok {
			return
		}
		fmt.Fprintln(out, s.drillBar(states, width))
		fmt.Fprintln(out)
	}

	masteries := schedule.Masteries(h)
	current, _ := schedule.NextNew(s.curriculum, h)
	ms := &s.mapState
	ms.order, ms.locked = nil, map[string]bool{}
	rows := map[int][]roadmapRow{}
	byID := map[string]roadmapRow{}
	for _, k := range s.catalog.Concepts {
		r := roadmapRow{id: k.ID, title: k.Title}
		unmet := schedule.Unmet(s.curriculum, h, k.ID)
		if m, started := masteries[k.ID]; started {
			r.started = true
			mastery := fmt.Sprintf("Mastery %d/%d · ", m.Mastery, schedule.MaxMastery)
			r.glyph = st(goodStyle, glyphActive)
			if m.Mastery == schedule.MaxMastery {
				r.glyph = st(goodStyle, glyphTop)
			}
			if due := s.when(m.Due(now.Location())); due == "due now" {
				r.note, r.noteStyle = mastery+"review due now", dueStyle
			} else {
				r.note, r.noteStyle = mastery+"review "+strings.TrimSuffix(strings.Replace(due, " (in ", " · in ", 1), ")"), mutedStyle
			}
			r.status, r.statusStyle = r.note, r.noteStyle
		} else {
			r.status, r.statusStyle = "Not started", mutedStyle
			switch {
			case len(unmet) > 0:
				r.locked = true
				r.glyph = st(faintStyle, glyphLocked)
				r.noteStyle = faintStyle
				r.status = "Not started · locked until every Needs is ✓"
			case k.ID == current:
				r.glyph = st(dueStyle, glyphNext)
				r.note, r.noteStyle = "current Concept", dueStyle
				r.status = "Not started · /next starts this one"
			default:
				r.glyph = st(mutedStyle, glyphReady)
				r.note, r.noteStyle = "ready", faintStyle
				r.status = "Not started · ready: /next comes to it later, Enter starts it now"
			}
		}
		// Every name here is a row of the map.
		var needs []string
		for _, id := range k.Requires {
			c, _ := s.catalog.Concept(id)
			mark := st(goodStyle, "✓")
			if slices.Contains(unmet, id) {
				mark = st(dueStyle, "✗")
			}
			needs = append(needs, c.Title+" "+mark)
		}
		if len(needs) > 0 {
			r.needs = "Needs: " + strings.Join(needs, " · ")
		}
		if ansi.StringWidth(ansi.Strip(r.glyph)) == 1 {
			r.glyph += " "
		}
		ms.order = append(ms.order, k.ID)
		ms.locked[k.ID] = r.locked
		rows[k.Level] = append(rows[k.Level], r)
		byID[k.ID] = r
	}
	if !slices.Contains(ms.order, ms.selected) {
		// The current Concept; failing that, whatever /next offers (an
		// unmet Prerequisite, say); failing that, the first.
		ms.selected = current
		if ms.selected == "" {
			if p, ok := schedule.Next(s.curriculum, h, now); ok {
				ms.selected = p.Concept
			}
		}
		if ms.selected == "" && len(ms.order) > 0 {
			ms.selected = ms.order[0]
		}
	}

	for i, name := range exercise.Levels {
		level := i + 1
		rs := rows[level]
		started, locked, reached := 0, 0, false
		for _, r := range rs {
			if r.started {
				started++
			}
			if r.locked {
				locked++
			}
			reached = reached || r.started || r.id == current
		}
		var summary string
		switch {
		case len(rs) == 0:
			summary = "coming later"
		case locked == len(rs):
			summary = fmt.Sprintf("locked · %d Concepts", len(rs))
		case !reached:
			summary = fmt.Sprintf("%d Concepts", len(rs))
		default:
			summary = fmt.Sprintf("%d of %d started", started, len(rs))
		}
		label := fmt.Sprintf("%d · %s", level, strings.ToUpper(name))
		fill := width - ansi.StringWidth(label) - ansi.StringWidth(summary) - 4
		if level > 1 {
			fmt.Fprintln(out)
		}
		headStyle, sumStyle := levelStyle, mutedStyle
		if !reached {
			headStyle, sumStyle = faintStyle, faintStyle
		}
		fmt.Fprintln(out, " "+st(headStyle, label)+" "+st(ruleStyle, strings.Repeat("─", max(fill, 2)))+" "+st(sumStyle, summary))
		// A level not reached yet lists its Concepts only when the
		// highlight is in it.
		if len(rs) == 0 || !reached && !slices.ContainsFunc(rs, func(r roadmapRow) bool { return r.id == ms.selected }) {
			continue
		}
		// The titles and notes share what the glyph leaves; when both
		// don't fit, the notes keep a readable column.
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
			t := ansi.Truncate(r.title, titleW, "…")
			t += strings.Repeat(" ", titleW-ansi.StringWidth(t))
			lead := "   "
			switch {
			case r.id == ms.selected:
				lead, t = " "+st(dueStyle, "▸")+" ", st(selectedStyle, t)
			case r.locked:
				t = st(faintStyle, t)
			}
			line := lead + r.glyph + " " + t + "  " + st(r.noteStyle, note)
			fmt.Fprintln(out, strings.TrimRight(ansi.Truncate(line, width, "…"), " "))
		}
	}
	fmt.Fprintln(out)

	// The panel is as tall for every Concept, so nothing below it moves
	// either: its Needs lines are padded to the most any Concept has.
	room := max(width-len(panelIndent), 10)
	needsH := 0
	for _, r := range byID {
		if r.needs != "" {
			needsH = max(needsH, len(wrapWords(r.needs, room)))
		}
	}
	sel := byID[ms.selected]
	panel := []string{
		" " + st(ruleStyle, strings.Repeat("─", max(width-2, 2))),
		panelIndent + st(boldStyle, ansi.Truncate(sel.title, room, "…")),
		panelIndent + st(sel.statusStyle, ansi.Truncate(sel.status, room, "…")),
	}
	var needs []string
	if sel.needs != "" {
		needs = wrapWords(sel.needs, room)
	}
	for i := range needsH {
		if i < len(needs) {
			panel = append(panel, panelIndent+needs[i])
		} else {
			panel = append(panel, " ")
		}
	}
	for _, l := range s.legend(room) {
		panel = append(panel, panelIndent+st(faintStyle, l))
	}
	for _, l := range panel {
		fmt.Fprintln(out, l)
	}
	ms.panel = len(panel)
}

// legend explains the glyphs, in lines of at most width cells.
func (s *Session) legend(width int) []string {
	items := []string{
		glyphTop + " top Mastery", glyphActive + " started", glyphNext + " current",
		glyphReady + " ready", glyphLocked + " Prerequisite not passed",
	}
	var lines []string
	line := ""
	for _, it := range items {
		switch {
		case line == "":
			line = it
		case ansi.StringWidth(line)+2+ansi.StringWidth(it) <= width:
			line += "  " + it
		default:
			lines = append(lines, line)
			line = it
		}
	}
	return append(lines, line)
}

// wrapWords breaks text into lines of at most width cells, at spaces.
func wrapWords(text string, width int) []string {
	var lines []string
	line := ""
	for _, w := range strings.Fields(text) {
		switch {
		case line == "":
			line = w
		case ansi.StringWidth(line)+1+ansi.StringWidth(w) <= width:
			line += " " + w
		default:
			lines = append(lines, line)
			line = w
		}
	}
	return append(lines, ansi.Truncate(line, width, "…"))
}

// drillBar summarises the Drills as a progress bar of Fluent ones.
func (s *Session) drillBar(states []schedule.DrillState, width int) string {
	var fluent, learning, due int
	for _, st := range states {
		switch st.Status {
		case schedule.DrillFluent:
			fluent++
			if st.DueAt(s.now()) {
				due++
			}
		case schedule.DrillLearning:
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
		text += fmt.Sprintf(" · %d due", due)
	}
	if fluent < n || due > 0 {
		text += " · /drill practises them"
	}
	if !s.text.styled.Load() {
		return " DRILLS  [" + strings.Repeat("#", filled) + strings.Repeat("-", barW-filled) + "]  " + text
	}
	return " " + levelStyle.Render("DRILLS") + "  " + goodStyle.Render(strings.Repeat("█", filled)) + ruleStyle.Render(strings.Repeat("░", barW-filled)) + "  " + mutedStyle.Render(text)
}

// plural is "1 Drill", "2 Drills" and so on.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
