package shell

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/schedule"
)

// The roadmap's glyphs: a Concept at the top Mastery, started, the
// current one (the new Concept /next starts), available (its Prerequisites
// passed) and locked (a Prerequisite hasn't had a pass yet, ADR 0007).
// The lock is two cells wide, so the glyph column is padded to that.
// Drills use ✔ for fluent, ● learning, ○ new and ◷ due for maintenance.
// Green means passed: a started Concept is green once it has had a pass
// since its latest Reset, a Drill once it's fluent; until then, grey.
const (
	glyphTop    = "✔"
	glyphActive = "●"
	glyphNext   = "◆"
	glyphReady  = "○"
	glyphLocked = "🔒"
	glyphDue    = "◷"
)

var (
	goodStyle     = lipgloss.NewStyle().Foreground(good)
	dueStyle      = lipgloss.NewStyle().Foreground(callout)
	nowStyle      = lipgloss.NewStyle().Foreground(accent)
	levelStyle    = lipgloss.NewStyle().Foreground(headingColor).Bold(true)
	ruleStyle     = lipgloss.NewStyle().Foreground(rule)
	faintStyle    = lipgloss.NewStyle().Foreground(faint)
	selectedStyle = lipgloss.NewStyle().Bold(true).Reverse(true)
	tabStyle      = lipgloss.NewStyle().Background(accent).Foreground(lipgloss.Color("234")).Bold(true)
)

// roadmapFixed is the width of a roadmap row without its title and note:
// the indent or highlight marker, glyph and the gaps between them.
const roadmapFixed = 3 + 2 + 1 + 2

// panelIndent is where the panel's lines start, under the rows' glyphs.
const panelIndent = "   "

// roadmapRow is one Concept or Drill on the roadmap.
type roadmapRow struct {
	id        string
	glyph     string // styled, one or two cells
	title     string
	suffix    string // the panel's, after the title: " (id)"
	started   bool
	now       string // before the note, in the accent colour, a dot after it: "in progress"
	note      string // its Mastery and when it's due, or what it is
	tail      string // kept when note is cut short: " · done today"
	noteStyle lipgloss.Style
	locked    bool
	// For the panel: its status in words; a Concept's Prerequisites each
	// marked ✓ or ✗ ("" if none), or a Drill's Concepts; and a Drill's
	// next maintenance ("" if it isn't fluent).
	status      string
	statusStyle lipgloss.Style
	needs       []string // a Concept's Prerequisites, each with ✓ or ✗
	drills      []string // a Concept's tagged Drills, each with its mark
	drillsHint  string   // after the Drills that help header: " · d shows them"
	more        string
}

// The map's tabs.
const (
	tabConcepts = iota
	tabDrills
)

// mapState is the roadmap's tab and highlights: the Concepts in order,
// which of them are locked and the one highlighted; the Drills in row
// order and the one highlighted. Each tab keeps its own highlight.
type mapState struct {
	tab      int
	order    []string
	locked   map[string]bool
	selected string // "" starts on the current Concept
	drills   []string
	drill    string // "" starts on the active Drill, or the next one
	panel    int    // the last lines of the last map drawn that are its panel
	head     int    // the first lines of the last map drawn: the Now line and the tabs
	confirm  string // a locked Concept Enter was pressed on once
	waiting  string // a row Enter was pressed on once with an exercise open
	finding  bool   // / was pressed: keys typed go to query
	query    string // what the rows are narrowed to, on both tabs
	helps    string // the Concept whose Drills the Drills tab is narrowed to
}

// match reports whether the row with id and title passes the find, and
// how well: the better of its title's and its id's fuzzy scores.
func (ms *mapState) match(id, title string) (int, bool) {
	if ms.query == "" {
		return 0, true
	}
	best, ok := mapMatch(ms.query, title)
	if sc, ok2 := mapMatch(ms.query, id); ok2 && (!ok || sc > best) {
		best, ok = sc, true
	}
	return best, ok
}

// mapMatch is the map's find, stricter than the suggestions' fuzzy match,
// since the map keeps every match in view in list order: each word of
// query must occur in s as a run of letters (scored as fuzzy scores it:
// a prefix, then a word's start, then anywhere) or as the starts of
// words of s in order ("wfa" in "wait-for-all"), which scores below any
// run. The score is the words' total.
func mapMatch(query, s string) (int, bool) {
	t := strings.ToLower(s)
	total, any := 0, false
	for _, w := range strings.Fields(strings.ToLower(query)) {
		any = true
		if strings.Contains(t, w) {
			sc, _ := fuzzy(w, t)
			total += sc
			continue
		}
		if !initials(w, t) {
			return 0, false
		}
		total += 1500 - len(t)
	}
	return total, any
}

// initials reports whether the letters of q start words of t, in order.
func initials(q, t string) bool {
	i := 0
	for j := 0; j < len(t) && i < len(q); j++ {
		if wordStart(t, j) && t[j] == q[i] {
			i++
		}
	}
	return i == len(q)
}

// MapFinding reports whether the map is taking a query.
func (s *Session) MapFinding() bool { return s.mapState.finding }

// MapFind starts a find, with an empty query.
func (s *Session) MapFind() {
	ms := &s.mapState
	ms.finding, ms.query, ms.confirm, ms.waiting = true, "", "", ""
}

// MapType adds text to the query, and MapBackspace takes its last
// character off; either puts the highlight on the best match.
func (s *Session) MapType(text string) { s.setQuery(s.mapState.query + text) }

// MapBackspace takes the query's last character off.
func (s *Session) MapBackspace() {
	q := []rune(s.mapState.query)
	if len(q) > 0 {
		s.setQuery(string(q[:len(q)-1]))
	}
}

func (s *Session) setQuery(q string) {
	ms := &s.mapState
	ms.query, ms.confirm, ms.waiting = q, "", ""
	ms.selected, ms.drill = "", "" // the next map drawn picks the best match
}

// MapHelps narrows the Drills tab to the Drills that help the highlighted
// Concept and opens it, reporting whether there are any.
func (s *Session) MapHelps() bool {
	ms := &s.mapState
	if ms.tab != tabConcepts || !s.MapTabs() || len(s.helpingDrills(ms.selected)) == 0 {
		return false
	}
	ms.helps, ms.tab, ms.drill, ms.confirm, ms.waiting = ms.selected, tabDrills, "", "", ""
	return true
}

// helpingDrills are the ids of the Drills tagged with the Concept.
func (s *Session) helpingDrills(concept string) []string {
	var ids []string
	for _, k := range s.catalog.Drills {
		if slices.Contains(k.Concepts, concept) {
			ids = append(ids, k.ID)
		}
	}
	return ids
}

// MapFiltered reports whether the rows are narrowed, by a find or to a
// Concept's Drills.
func (s *Session) MapFiltered() bool {
	ms := &s.mapState
	return ms.finding || ms.helps != "" && ms.tab == tabDrills
}

// MapClearFilter ends a find, or else shows every Drill again, keeping
// the highlight; it reports whether there was one, so Esc clears it
// instead of closing the map.
func (s *Session) MapClearFilter() bool {
	ms := &s.mapState
	switch {
	case ms.finding:
		ms.finding, ms.query = false, ""
	case ms.helps != "" && ms.tab == tabDrills:
		ms.helps = ""
	default:
		return false
	}
	return true
}

// MapReset puts the highlights back where they start, for a newly opened
// map, which opens on Concepts, or on Drills during a Rep.
func (s *Session) MapReset() {
	ms := &s.mapState
	ms.selected, ms.drill, ms.tab, ms.confirm, ms.waiting = "", "", tabConcepts, "", ""
	ms.finding, ms.query, ms.helps = false, "", ""
	if s.rep != nil && s.MapTabs() {
		ms.tab = tabDrills
	}
}

// MapOnFirst reports whether the tab's highlight is on its first row.
func (s *Session) MapOnFirst() bool {
	ms := &s.mapState
	order, sel := ms.order, ms.selected
	if ms.tab == tabDrills {
		order, sel = ms.drills, ms.drill
	}
	return len(order) > 0 && order[0] == sel
}

// MapTabs reports whether the map has tabs, Concepts and Drills: only
// when there are Drills.
func (s *Session) MapTabs() bool { return len(s.drills) > 0 }

// MapTab moves delta tabs along, stopping at either end.
func (s *Session) MapTab(delta int) {
	s.mapState.confirm, s.mapState.waiting = "", ""
	if s.MapTabs() {
		s.mapState.tab = min(max(s.mapState.tab+delta, tabConcepts), tabDrills)
	}
	if s.mapState.tab == tabConcepts {
		s.mapState.helps = ""
	}
}

// MapMove moves the tab's highlight by delta rows. One row up from the
// first wraps to the last, and one down from the last to the first;
// bigger moves stop at either end.
func (s *Session) MapMove(delta int) {
	ms := &s.mapState
	ms.confirm, ms.waiting = "", ""
	order, sel := ms.order, &ms.selected
	if ms.tab == tabDrills {
		order, sel = ms.drills, &ms.drill
	}
	n := len(order)
	if n == 0 {
		return
	}
	i := max(slices.Index(order, *sel), 0)
	if delta == 1 || delta == -1 {
		*sel = order[(i+delta+n)%n]
		return
	}
	*sel = order[min(max(i+delta, 0), n-1)]
}

// MapChoice is the line Enter runs on the highlighted row, /practice for
// a Concept or /drill for a Drill ("" if none), and whether it's a locked
// Concept.
func (s *Session) MapChoice() (line string, locked bool) {
	ms := &s.mapState
	if ms.tab == tabDrills {
		if ms.drill == "" {
			return "", false
		}
		return "/drill " + ms.drill, false
	}
	if ms.selected == "" {
		return "", false
	}
	return "/practice " + ms.selected, ms.locked[ms.selected]
}

// MapConfirm asks before practising the highlighted locked Concept: the
// first Enter on it only arms the question, shown in the panel. With an
// exercise open, the first Enter on any row asks too, and the second
// skips the exercise before the pick starts (one question covers a locked
// Concept as well). It reports whether Enter should go ahead.
func (s *Session) MapConfirm() bool {
	ms := &s.mapState
	if s.active != nil {
		row := ms.selected
		if ms.tab == tabDrills {
			row = ms.drill
		}
		if ms.waiting != row {
			ms.waiting, ms.confirm = row, ""
			return false
		}
		ms.waiting = ""
		s.skipForPick = true
		return true
	}
	if ms.tab == tabDrills || !ms.locked[ms.selected] || ms.confirm == ms.selected {
		ms.confirm = ""
		return true
	}
	ms.confirm = ms.selected
	return false
}

// skipAsk is the panel's question when Enter is pressed on a row with an
// exercise open.
func (s *Session) skipAsk() string {
	verb := "skip "
	if s.pausesForMap() {
		verb = "pause "
	}
	return "Enter again to " + verb + s.active.ex.ID + " and start this · Esc cancels"
}

// MapCancel drops a pending "practise anyway?" question, reporting
// whether there was one, so Esc cancels it instead of closing the map.
func (s *Session) MapCancel() bool {
	had := s.mapState.confirm != "" || s.mapState.waiting != ""
	s.mapState.confirm, s.mapState.waiting = "", ""
	return had
}

// MapPanelLines is how many lines at the end of the last map drawn are
// its panel (the highlighted row's details and the legend), which the
// full-screen shell pins below the list. Its height doesn't depend on the
// highlight.
func (s *Session) MapPanelLines() int { return s.mapState.panel }

// MapHeadLines is how many lines at the start of the last map drawn are
// its head (the Now line and the tabs), which the full-screen shell pins
// above the list so they stay in view as it scrolls.
func (s *Session) MapHeadLines() int { return s.mapState.head }

// mapStyler styles text when the output is styled.
type mapStyler func(style lipgloss.Style, text string) string

// roadmap shows where you are: on top what's in progress, or else the
// Drills bar; then the tabs; then the tab's rows, each level of Concepts
// with its Mastery and when it's due, or the Drills by group; and last a
// panel with the highlighted row's details, so no row moves as the
// highlight does.
func (s *Session) roadmap(out io.Writer) {
	h, ok := s.history(out)
	if !ok {
		return
	}
	var states []schedule.DrillState
	if len(s.drills) > 0 {
		if states, ok = s.drillStates(out); !ok {
			return
		}
	}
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
	ms := &s.mapState
	if !s.MapTabs() {
		ms.tab = tabConcepts
	}

	top := ""
	switch {
	case s.rep != nil:
		top = nowLine("Drill", s.rep.k.Title, "", width, st)
	case s.active != nil && s.active.hidden():
		// Its Concept is named at the Verdict, and till then so are those
		// with Reviews due: the map gives only their count.
		top = nowLine("Review", "", " · "+reviewsDue(s.reviewsDueNow(h)), width, st)
	case s.active != nil:
		k, _ := s.catalog.Concept(s.active.ex.Concept)
		top = nowLine("Exercise", k.Title, "", width, st)
	case ms.tab == tabDrills && len(s.drills) > 0:
		top = s.drillBar(states, width)
	default:
		top = s.conceptBar(h, width)
	}
	if s.paused != nil {
		if top != "" {
			top += "\n"
		}
		top += s.pausedLine(width, st)
	}
	ms.head = 0
	if top != "" {
		fmt.Fprintln(out, top)
		fmt.Fprintln(out)
		ms.head += strings.Count(top, "\n") + 2
	}
	if s.MapTabs() {
		fmt.Fprintln(out, s.tabsLine([]string{"Concepts", "Drills"}, ms.tab))
		fmt.Fprintln(out)
		ms.head += 2
	}
	if lines := s.filterLines(width, st); len(lines) > 0 {
		for _, l := range lines {
			fmt.Fprintln(out, l)
		}
		fmt.Fprintln(out)
		ms.head += len(lines) + 1
	}
	if ms.tab == tabDrills {
		s.drillsTab(out, states, width, st)
		return
	}
	s.conceptsTab(out, h, states, width, st)
}

// filterLines are the head's lines saying what the rows are narrowed to:
// the find, with a cursor, and when it matches nothing on this tab, how
// many it matches on the other; and on Drills, the Concept whose Drills
// they are.
func (s *Session) filterLines(width int, st mapStyler) []string {
	ms := &s.mapState
	var lines []string
	if ms.helps != "" && ms.tab == tabDrills {
		k, _ := s.catalog.Concept(ms.helps)
		tail := " · esc shows all"
		if ms.finding {
			tail = ""
		}
		title := ansi.Truncate(k.Title, max(width-len(" Drills that help: ")-len(tail)-1, 10), "…")
		lines = append(lines, " "+st(boldStyle, "Drills that help:")+" "+title+st(mutedStyle, tail))
	}
	if ms.finding {
		concepts, drills := 0, 0
		for _, k := range s.catalog.Concepts {
			if _, ok := ms.match(k.ID, k.Title); ok {
				concepts++
			}
		}
		for _, k := range s.catalog.Drills {
			if _, ok := ms.match(k.ID, k.Title); ok && (ms.tab != tabDrills || ms.helps == "" || slices.Contains(k.Concepts, ms.helps)) {
				drills++
			}
		}
		here, there, other := concepts, drills, "Drills"
		if ms.tab == tabDrills {
			here, there, other = drills, concepts, "Concepts"
		}
		if !s.MapTabs() {
			there = 0
		}
		note := ""
		if here == 0 {
			note = "  no matches"
			if there > 0 {
				note += fmt.Sprintf(" · %d on %s", there, other)
			}
		}
		q := ansi.Truncate(ms.query, max(width-len(" Find: ")-ansi.StringWidth(note)-2, 10), "…")
		lines = append(lines, " "+st(boldStyle, "Find:")+" "+q+st(nowStyle, "▏")+st(mutedStyle, note))
	}
	return lines
}

// bestMatch is the id of the best-matching row of ids (titled by titles),
// the first of equals; "" if none.
func (ms *mapState) bestMatch(ids, titles []string) string {
	best, id := 0, ""
	for i := range ids {
		if sc, ok := ms.match(ids[i], titles[i]); ok && (id == "" || sc > best) {
			best, id = sc, ids[i]
		}
	}
	return id
}

// pausedLine says an exercise is paused: its Concept, unless it's a
// Review whose Concept is hidden (ADR 0008).
func (s *Session) pausedLine(width int, st mapStyler) string {
	what, sep, title := "Review", "", ""
	if !s.paused.hidden() {
		k, _ := s.catalog.Concept(s.paused.ex.Concept)
		what, sep, title = "Exercise", " - ", k.Title
	}
	rest := " · /next comes back to it"
	room := width - ansi.StringWidth("Paused: "+what+sep+rest)
	if ansi.StringWidth(title) > room {
		title = ansi.Truncate(title, max(room, 8), "…")
	}
	line := st(boldStyle, "Paused:") + " " + st(boldStyle, what) + sep + title + st(mutedStyle, rest)
	return ansi.Truncate(line, width, "…")
}

// nowLine says what's in progress: what, in bold, then " - " and title if
// there is one, then suffix, and that Esc (in bold) returns to it. When
// it's too wide, the title is cut short.
func nowLine(what, title, suffix string, width int, st mapStyler) string {
	esc := " · Esc returns to it"
	sep := ""
	if title != "" {
		sep = " - "
	}
	room := width - ansi.StringWidth("Now: "+what+sep+suffix+esc)
	if ansi.StringWidth(title) > room {
		title = ansi.Truncate(title, max(room, 8), "…")
	}
	line := st(nowStyle.Bold(true), "Now:") + " " + st(boldStyle, what) + sep + title + suffix + " · " + st(mutedStyle.Bold(true), "Esc") + st(mutedStyle, " returns to it")
	return ansi.Truncate(line, width, "…")
}

// whenNote is when something is due, for a row's note: "tomorrow", or
// "Mon 30 Nov · in 6 days".
func (s *Session) whenNote(due time.Time) string {
	return strings.TrimSuffix(strings.Replace(s.when(due), " (in ", " · in ", 1), ")")
}

// shortWhen is when something is due, without its date: "tomorrow", "in
// 6 days".
func (s *Session) shortWhen(due time.Time) string {
	w := s.when(due)
	if _, in, ok := strings.Cut(w, " ("); ok {
		return strings.TrimSuffix(in, ")")
	}
	return w
}

// conceptsTab lists each level of Concepts, every one in full, and then
// the highlighted Concept's panel.
func (s *Session) conceptsTab(out io.Writer, h []attempts.Attempt, states []schedule.DrillState, width int, st mapStyler) {
	now := s.now()
	// Each Concept's tagged Drills, in drills.toml order, as "Title ✔".
	tagged := map[string][]string{}
	for _, k := range s.catalog.Drills {
		mark := drillGlyph(drillState(states, k.ID), now, st)
		for _, c := range k.Concepts {
			tagged[c] = append(tagged[c], k.Title+" "+mark)
		}
	}
	masteries := schedule.Masteries(h)
	passed := schedule.Met(h)
	current, _ := schedule.NextNew(s.curriculum, h)
	inProgress := ""
	if s.active != nil && !s.active.hidden() {
		inProgress = s.active.ex.Concept
	}
	// During a hidden Review no row says when its Review is due: which
	// are due would narrow down the Review's Concept (ADR 0008).
	hidden := s.active != nil && s.active.hidden()
	ms := &s.mapState
	ms.order, ms.locked = nil, map[string]bool{}
	rows := map[int][]roadmapRow{}
	byID := map[string]roadmapRow{}
	var all []roadmapRow // every row, matched or not, so the columns stay put
	var ids, titles []string
	for _, k := range s.catalog.Concepts {
		r := roadmapRow{id: k.ID, title: k.Title, suffix: " (" + k.ID + ")"} // the id, for /practice, is in the panel
		unmet := schedule.Unmet(s.curriculum, h, k.ID)
		if m, started := masteries[k.ID]; started {
			r.started = true
			mastery := fmt.Sprintf("Mastery %d/%d · ", m.Mastery, schedule.MaxMastery)
			switch {
			case m.Mastery == schedule.MaxMastery:
				r.glyph = st(goodStyle, glyphTop)
			case passed[k.ID]:
				r.glyph = st(goodStyle, glyphActive)
			default:
				r.glyph = st(mutedStyle, glyphActive)
			}
			if due := m.Due(now.Location()); hidden {
				r.note, r.noteStyle = strings.TrimSuffix(mastery, " · "), mutedStyle
			} else if s.when(due) == "due now" {
				r.note, r.noteStyle = mastery+"review due now", dueStyle
			} else {
				r.note, r.noteStyle = mastery+"review "+s.whenNote(due), mutedStyle
			}
			r.status, r.statusStyle = r.note, r.noteStyle
			// The row gives the date alone; the panel adds how far off it is.
			r.note, _, _ = strings.Cut(r.note, " · in ")
		} else {
			r.status, r.statusStyle = "", mutedStyle // the row says where it stands
			switch {
			case len(unmet) > 0:
				r.locked = true
				r.glyph = st(faintStyle, glyphLocked)
				r.noteStyle = faintStyle
				if ms.confirm == k.ID {
					r.status, r.statusStyle = "Enter again to practise anyway, before it's unlocked · Esc cancels", dueStyle
				}
			case k.ID == current:
				r.glyph = st(dueStyle, glyphNext)
				r.note, r.noteStyle = "current Concept", dueStyle
			default:
				r.glyph = st(mutedStyle, glyphReady)
				r.note, r.noteStyle = "available", faintStyle
			}
		}
		if k.ID == inProgress && !r.locked { // a locked one stays just locked
			r.note, r.noteStyle = "in progress", nowStyle
		}
		if ms.waiting == k.ID && s.active != nil {
			r.status, r.statusStyle = s.skipAsk(), dueStyle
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
		r.needs, r.drills = needs, tagged[k.ID]
		if len(r.drills) > 0 && s.MapTabs() && !ms.finding {
			r.drillsHint = " · d shows them"
		}
		ms.locked[k.ID] = r.locked
		all = append(all, r)
		if _, ok := ms.match(k.ID, k.Title); !ok {
			continue
		}
		ms.order = append(ms.order, k.ID)
		ids, titles = append(ids, k.ID), append(titles, k.Title)
		rows[k.Level] = append(rows[k.Level], r)
		byID[k.ID] = r
	}
	if ms.query != "" && !slices.Contains(ms.order, ms.selected) {
		ms.selected = ms.bestMatch(ids, titles)
	}
	if !slices.Contains(ms.order, ms.selected) && len(ms.order) > 0 {
		// The Concept in progress; failing that, the current Concept;
		// failing that, whatever /next offers (an unmet Prerequisite,
		// say); failing that, the first.
		ms.selected = inProgress
		if ms.selected == "" {
			ms.selected = current
		}
		if ms.selected == "" && !hidden { // what /next offered is the Review's Concept
			if p, ok := schedule.Next(s.curriculum, h, now); ok {
				ms.selected = p.Concept
			}
		}
		if !slices.Contains(ms.order, ms.selected) {
			ms.selected = ms.order[0]
		}
	}
	if len(ms.order) == 0 {
		ms.selected = ""
		byID[""] = roadmapRow{title: "No matches"}
	}

	// Every level is listed in full, reached or not, so no row moves as
	// the highlight crosses levels.
	titleW, noteRoom := rowColumns(all, width, 40)
	first := true
	for i, name := range exercise.Levels {
		level := i + 1
		rs := rows[level]
		// The summary is the whole level's, matched or not.
		var whole []roadmapRow
		for _, r := range all {
			if k, _ := s.catalog.Concept(r.id); k.Level == level {
				whole = append(whole, r)
			}
		}
		started, locked, reached := 0, 0, false
		for _, r := range whole {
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
		case len(whole) == 0:
			summary = "coming later"
		case locked == len(whole):
			summary = fmt.Sprintf("locked · %d Concepts", len(whole))
		case !reached:
			summary = fmt.Sprintf("%d Concepts", len(whole))
		default:
			summary = fmt.Sprintf("%d of %d started", started, len(whole))
		}
		if len(rs) == 0 && s.MapFiltered() {
			continue // no match: the heading goes too
		}
		if !first {
			fmt.Fprintln(out)
		}
		first = false
		headStyle, sumStyle := levelStyle, mutedStyle
		if !reached {
			headStyle, sumStyle = faintStyle, faintStyle
		}
		fmt.Fprintln(out, groupHeading(fmt.Sprintf("%d · %s", level, strings.ToUpper(name)), summary, headStyle, sumStyle, width, st))
		printRows(out, rs, titleW, noteRoom, ms.selected, width, st)
	}
	fmt.Fprintln(out)

	legend := []string{
		st(goodStyle, glyphTop) + st(faintStyle, " top Mastery"),
		st(goodStyle, glyphActive) + st(faintStyle, " passed"),
		st(mutedStyle, glyphActive) + st(faintStyle, " not passed yet"),
		st(dueStyle, glyphNext) + st(faintStyle, " current"),
		st(mutedStyle, glyphReady) + st(faintStyle, " available"),
		st(faintStyle, glyphLocked+"locked"), // 🔒 is two cells wide: its word starts where the others do
	}
	ms.panel = printPanel(out, byID, ms.selected, legend, width, false, st)
}

// drillsTab lists every Drill, in drills.toml order under Primitives and
// Patterns, and then the highlighted Drill's panel.
func (s *Session) drillsTab(out io.Writer, states []schedule.DrillState, width int, st mapStyler) {
	now := s.now()
	today := startOfDay(now)
	active := ""
	if s.rep != nil {
		active = s.rep.k.ID
	}
	groups := []struct{ group, name string }{{exercise.GroupPrimitive, "PRIMITIVES"}, {exercise.GroupPattern, "PATTERNS"}}
	rows := make([][]roadmapRow, len(groups))
	whole := make([]int, len(groups)) // matched or not
	var all []roadmapRow
	var ids, titles []string
	fluent := make([]int, len(groups))
	byID := map[string]roadmapRow{}
	ms := &s.mapState
	ms.drills = nil
	for gi, g := range groups {
		for _, k := range s.catalog.Drills {
			if k.Group != g.group {
				continue
			}
			ds := drillState(states, k.ID)
			r := roadmapRow{id: k.ID, title: k.Title, suffix: " (" + k.ID + ")", noteStyle: mutedStyle, statusStyle: mutedStyle}
			switch {
			case ds.DueAt(now):
				r.note, r.noteStyle = "due for maintenance", dueStyle
				r.more = "Next maintenance: due now"
			case ds.Status == schedule.DrillFluent:
				r.note = "maintenance " + s.shortWhen(ds.Due) // ✓ says fluent
				r.more = "Next maintenance: " + s.when(ds.Due)
			case ds.Status == schedule.DrillLearning:
				r.note = fmt.Sprintf("clean on %d of %d days", ds.CleanDays, schedule.FluentDays)
			default:
				r.note, r.noteStyle = "new", faintStyle
			}
			r.glyph = drillGlyph(ds, now, st)
			if ds.Status == schedule.DrillFluent {
				fluent[gi]++
			}
			if ds.Reps > 0 && !ds.Last.Before(today) {
				r.tail = " · today"
			}
			if k.ID == active {
				r.now = "in progress"
			}
			if ms.waiting == k.ID && s.active != nil {
				r.status, r.statusStyle = s.skipAsk(), dueStyle
			}
			whole[gi]++
			all = append(all, r)
			if _, ok := ms.match(k.ID, k.Title); !ok || ms.helps != "" && !slices.Contains(k.Concepts, ms.helps) {
				continue
			}
			rows[gi] = append(rows[gi], r)
			ms.drills = append(ms.drills, k.ID)
			ids, titles = append(ids, k.ID), append(titles, k.Title)
			byID[k.ID] = r
		}
	}
	if ms.query != "" && !slices.Contains(ms.drills, ms.drill) {
		ms.drill = ms.bestMatch(ids, titles)
	}
	if !slices.Contains(ms.drills, ms.drill) && len(ms.drills) > 0 {
		// The active Drill; failing that, the one a Drill session would
		// offer first; failing that, the first.
		ms.drill = active
		if ms.drill == "" {
			if picks, ok := s.drillPicks(states, today, io.Discard); ok && len(picks) > 0 {
				ms.drill = picks[0].Drill
			}
		}
		if !slices.Contains(ms.drills, ms.drill) {
			ms.drill = ms.drills[0]
		}
	}
	if len(ms.drills) == 0 {
		ms.drill = ""
		byID[""] = roadmapRow{title: "No matches"}
	}

	// The notes get more of the row than on the Concepts tab: they say
	// how far each Drill has got, which the panel only repeats.
	titleW, noteRoom := rowColumns(all, width, 55)
	first := true
	for gi, g := range groups {
		if len(rows[gi]) == 0 && s.MapFiltered() {
			continue // no match: the heading goes too
		}
		if !first {
			fmt.Fprintln(out)
		}
		first = false
		summary := fmt.Sprintf("%d of %d fluent", fluent[gi], whole[gi])
		if whole[gi] == 0 {
			summary = "none yet"
		}
		fmt.Fprintln(out, groupHeading(g.name, summary, levelStyle, mutedStyle, width, st))
		printRows(out, rows[gi], titleW, noteRoom, ms.drill, width, st)
	}
	fmt.Fprintln(out)

	legend := []string{
		st(goodStyle, glyphTop) + st(faintStyle, " fluent"),
		st(mutedStyle, glyphActive) + st(faintStyle, " learning"),
		st(mutedStyle, glyphReady) + st(faintStyle, " new"),
		st(dueStyle, glyphDue) + st(faintStyle, " due for maintenance"),
	}
	ms.panel = printPanel(out, byID, ms.drill, legend, width, true, st)
}

// groupHeading is a group's heading: its label, a rule and a summary at the
// right end.
func groupHeading(label, summary string, headStyle, sumStyle lipgloss.Style, width int, st mapStyler) string {
	fill := width - ansi.StringWidth(label) - ansi.StringWidth(summary) - 4
	return " " + st(headStyle, label) + " " + st(ruleStyle, strings.Repeat("─", max(fill, 2))) + " " + st(sumStyle, summary)
}

// rowColumns is how wide the titles and notes of a tab's rows are: they
// share what the glyph leaves, one column for the whole tab, and when
// both don't fit the notes keep share percent of it, so they stay
// readable.
func rowColumns(rs []roadmapRow, width, share int) (titleW, noteRoom int) {
	noteW := 0
	for _, r := range rs {
		titleW = max(titleW, ansi.StringWidth(r.title))
		noteW = max(noteW, ansi.StringWidth(r.nowLead()+r.note+r.tail))
	}
	avail := width - roadmapFixed
	if titleW+noteW > avail {
		titleW = max(min(titleW, avail-min(noteW, max(avail*share/100, 16))), 10)
	}
	return titleW, max(avail-titleW, 1)
}

// nowLead is what goes before the note: now and a dot, or "".
func (r roadmapRow) nowLead() string {
	if r.now == "" {
		return ""
	}
	return r.now + " · "
}

// printRows prints a group's rows in the tab's columns, the selected one
// highlighted.
func printRows(out io.Writer, rs []roadmapRow, titleW, noteRoom int, selected string, width int, st mapStyler) {
	for _, r := range rs {
		note, room := r.note+r.tail, noteRoom-ansi.StringWidth(r.nowLead())
		if ansi.StringWidth(note) > room {
			note = ansi.Truncate(r.note, max(room-ansi.StringWidth(r.tail), 1), "…") + r.tail
		}
		t := r.title // a suffix such as a Drill's id is left to the panel
		if ansi.StringWidth(t) > titleW {
			t = ansi.Truncate(t, titleW, "…")
		}
		t += strings.Repeat(" ", titleW-ansi.StringWidth(t))
		lead := "   "
		switch {
		case r.id == selected:
			lead, t = " "+st(dueStyle, "▸")+" ", st(selectedStyle, t)
		case r.locked:
			t = st(faintStyle, t)
		}
		glyph := r.glyph
		if ansi.StringWidth(ansi.Strip(glyph)) == 1 {
			glyph += " "
		}
		now := ""
		if r.now != "" {
			now = st(nowStyle, r.now) + st(r.noteStyle, " · ")
		}
		line := lead + glyph + " " + t + "  " + now + st(r.noteStyle, note)
		fmt.Fprintln(out, strings.TrimRight(ansi.Truncate(line, width, "…"), " "))
	}
}

// drillGlyph is a Drill's mark, as on the Drills tab: ◷ due for
// maintenance, ✔ fluent, ● learning, ○ new.
func drillGlyph(ds schedule.DrillState, now time.Time, st mapStyler) string {
	switch {
	case ds.DueAt(now):
		return st(dueStyle, glyphDue)
	case ds.Status == schedule.DrillFluent:
		return st(goodStyle, glyphTop)
	case ds.Status == schedule.DrillLearning:
		return st(mutedStyle, glyphActive)
	}
	return st(mutedStyle, glyphReady)
}

// printPanel prints the selected row's panel and the legend, and returns
// how many lines it took. It's as tall as the row needs, so its rule moves
// as the highlight does: the title, then the row's sections, a blank line
// before each, then a blank line and the legend.
func printPanel(out io.Writer, byID map[string]roadmapRow, selected string, legendItems []string, width int, drills bool, st mapStyler) int {
	room := max(width-len(panelIndent), 10)
	sel := byID[selected]
	// A Concept's sections: Unlocked by and Drills that help, each a
	// header with its items below, one a line, indented and wrapped in
	// full; and its status (none before it's started) or a question. A Drill's row says where it stands, so its one section is
	// a question or its next maintenance.
	var sections [][]string
	if drills {
		switch {
		case sel.status != "": // a question
			sections = append(sections, []string{st(sel.statusStyle, ansi.Truncate(sel.status, room, "…"))})
		case sel.more != "":
			sections = append(sections, []string{st(mutedStyle, ansi.Truncate(sel.more, room, "…"))})
		}
	} else {
		for _, list := range []struct {
			header string
			items  []string
			hint   string
		}{{"Unlocked by", sel.needs, ""}, {"Drills that help", sel.drills, sel.drillsHint}} {
			if len(list.items) == 0 {
				continue
			}
			sec := []string{st(boldStyle, list.header) + st(faintStyle, list.hint)}
			for _, it := range list.items {
				for i, l := range wrapWords(it, max(room-4, 8)) {
					indent := "  "
					if i > 0 {
						indent = "    " // a long item's next lines hang below its start
					}
					sec = append(sec, indent+l)
				}
			}
			sections = append(sections, sec)
		}
		if sel.status != "" {
			sections = append(sections, []string{st(sel.statusStyle, ansi.Truncate(sel.status, room, "…"))})
		}
	}
	title := sel.title + sel.suffix
	if ansi.StringWidth(title) > room && room-ansi.StringWidth(sel.suffix) >= 8 {
		title = ansi.Truncate(sel.title, room-ansi.StringWidth(sel.suffix), "…") + sel.suffix
	}
	panel := []string{
		" " + st(ruleStyle, strings.Repeat("─", max(width-2, 2))),
		panelIndent + st(boldStyle, ansi.Truncate(title, room, "…")),
	}
	for _, sec := range sections {
		panel = append(panel, " ")
		for _, l := range sec {
			panel = append(panel, panelIndent+l)
		}
	}
	panel = append(panel, " ")
	for _, l := range legend(legendItems, room) {
		panel = append(panel, panelIndent+l)
	}
	for _, l := range panel {
		fmt.Fprintln(out, l)
	}
	return len(panel)
}

// legend joins the items explaining the glyphs into lines of at most
// width cells.
func legend(items []string, width int) []string {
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
	text := fmt.Sprintf("%d of %d fluent · %d learning", fluent, n, learning)
	if due > 0 {
		text += fmt.Sprintf(" · %d due", due)
	}
	return s.progressBar("DRILLS", fluent, n, text, width)
}

// conceptBar is the Concepts tab's top line when nothing is in progress:
// a bar of the Concepts passed (since their latest Reset) and the
// Reviews due. Only counts, so no Concept is named (ADR 0008).
func (s *Session) conceptBar(h []attempts.Attempt, width int) string {
	met := schedule.Met(h)
	passed := 0
	for _, k := range s.catalog.Concepts {
		if met[k.ID] {
			passed++
		}
	}
	n := len(s.catalog.Concepts)
	text := fmt.Sprintf("%d of %d passed", passed, n)
	if due := s.reviewsDueNow(h); due > 0 {
		text += " · " + reviewsDue(due)
	}
	return s.progressBar("CONCEPTS", passed, n, text, width)
}

// progressBar is a top line: a label, a bar of done out of n, and text.
// The bar takes what the text leaves, so the line fits.
func (s *Session) progressBar(label string, done, n int, text string, width int) string {
	barW := min(24, max(width-ansi.StringWidth(label+text)-8, 6))
	filled := 0
	if n > 0 {
		filled = done * barW / n
	}
	if !s.text.styled.Load() {
		return " " + label + "  [" + strings.Repeat("#", filled) + strings.Repeat("-", barW-filled) + "]  " + text
	}
	return " " + levelStyle.Render(label) + "  " + goodStyle.Render(strings.Repeat("█", filled)) + ruleStyle.Render(strings.Repeat("░", barW-filled)) + "  " + mutedStyle.Render(text)
}

// plural is "1 Drill", "2 Drills" and so on.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
