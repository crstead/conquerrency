package shell

import (
	"image/color"
	"regexp"
	"strings"
	"sync/atomic"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// maxMeasure caps the line length of rendered text, even on wide
// terminals: long lines are hard to read.
const maxMeasure = 88

// textFormat renders the markdown in exercise text and Tutor replies for
// the terminal: it wraps paragraphs and list items to the terminal width
// and, on a terminal, styles headings, **bold** and `code`. Code blocks lose
// their fences and are indented. With width 0 and no styling (plain,
// scripted use) prose passes through otherwise unchanged.
//
// The width is set from the UI goroutine while commands render in another,
// hence the atomics.
type textFormat struct {
	width  atomic.Int64
	styled atomic.Bool
}

// The palette, in 256-colour terms; lipgloss degrades it on smaller
// terminals.
var (
	accent  = lipgloss.Color("80")  // teal, as the gopher: labels, badges, borders
	wheat   = lipgloss.Color("223") // wheat: every heading
	callout = lipgloss.Color("222") // soft gold: what needs you (what's due, a miss)
	good    = lipgloss.Color("114") // outcomes only
	bad     = lipgloss.Color("210")
	// One grey scale, darkest first.
	rule   = lipgloss.Color("239")
	faint  = lipgloss.Color("240")
	muted  = lipgloss.Color("246")
	soft   = lipgloss.Color("250")
	bright = lipgloss.Color("252")

	boldStyle      = lipgloss.NewStyle().Bold(true)
	codeStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("116"))
	codeBlockStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("152"))
	labelStyle     = lipgloss.NewStyle().Foreground(accent).Bold(true)
	markerStyle    = lipgloss.NewStyle().Foreground(muted)
	mutedStyle     = lipgloss.NewStyle().Foreground(muted)
	titleStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Bold(true)
	badgeStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("16")).Bold(true).Padding(0, 1)
	meterStyle     = lipgloss.NewStyle().Foreground(good)
	cardStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent).Padding(0, 1)

	listItem = regexp.MustCompile(`^(\d+\.|[-*]) +`)
	boldSpan = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	heading  = regexp.MustCompile(`^#{1,6} +`)
)

// measure is the wrap width for text indented by indent columns; 0 means
// don't wrap.
func (f *textFormat) measure(indent int) int {
	w := int(f.width.Load())
	if w <= 0 {
		return 0
	}
	w = min(w-1, maxMeasure) - indent
	if w < 30 {
		return 0
	}
	return w
}

// md renders markdown, indenting every line by indent spaces. A "## "
// heading starts a section: its label sits at the indent and its body is
// indented two more, behind a coloured bar for callout sections (see
// callouts).
func (f *textFormat) md(s string, indent int) string {
	pad := strings.Repeat(" ", indent)
	prefix := pad // before every body line
	var out []string
	var para []string // lines of the current paragraph or list item
	marker := ""      // list marker of the current item, "" for a paragraph
	blank := false    // a blank line separates this block from the last

	flush := func() {
		if len(para) == 0 {
			return
		}
		text := f.inline(keepCodeTogether(strings.Join(para, " ")))
		if blank && len(out) > 0 {
			out = append(out, strings.TrimRight(prefix, " "))
		}
		hang := strings.Repeat(" ", ansi.StringWidth(marker))
		marked := marker
		if marker != "" && f.styled.Load() {
			marked = markerStyle.Render(marker)
		}
		wrapped := strings.ReplaceAll(f.wrap(text, ansi.StringWidth(prefix)+len(hang)), nbsp, " ")
		for i, l := range strings.Split(wrapped, "\n") {
			if i == 0 {
				out = append(out, prefix+marked+l)
			} else {
				out = append(out, prefix+hang+l)
			}
		}
		para, marker, blank = nil, "", false
	}

	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")
		switch {
		case strings.HasPrefix(strings.TrimSpace(line), "```"):
			flush()
			if len(out) > 0 {
				out = append(out, strings.TrimRight(prefix, " "))
			}
			// Code is shown as is, without its fences.
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				out = append(out, prefix+"    "+f.code(strings.TrimRight(lines[i], " \t")))
			}
			blank = true
		case line == "":
			flush()
			blank = true
		case heading.MatchString(line):
			flush()
			if len(out) > 0 {
				out = append(out, "", "") // sections two blank lines apart
			}
			name := heading.ReplaceAllString(line, "")
			out = append(out, pad+f.sectionLabel(name, indent))
			prefix = pad + f.bar(name)
			blank = false
		case listItem.MatchString(line):
			flush()
			blank = true // each item a blank line apart, so it stands out
			marker = listItem.FindString(line)
			para = []string{strings.TrimSpace(line[len(marker):])}
		default:
			if len(para) > 0 {
				para = append(para, strings.TrimSpace(line))
			} else {
				para = []string{line}
			}
		}
	}
	flush()
	return strings.Join(out, "\n")
}

// callouts are the sections that say what's required of the learner, with
// the colour that makes them stand out (wheat, like every heading).
var callouts = map[string]color.Color{"your task": wheat, "questions": wheat, "how to finish": wheat}

// headingColor is the colour of every section label, callout or not.
var headingColor = wheat

// sectionLabel renders a section heading: plain capitals off a terminal; on
// one, coloured capitals behind a marker, followed by a faint rule to the
// measure so each section is clearly separated from the last.
func (f *textFormat) sectionLabel(name string, indent int) string {
	label := strings.ToUpper(name)
	if !f.styled.Load() {
		return label
	}
	c, ok := callouts[strings.ToLower(name)]
	mark := "▌ "
	if ok {
		mark = "▶ "
	} else {
		c = headingColor
	}
	head := lipgloss.NewStyle().Foreground(c).Bold(true).Render(mark + label)
	w := f.measure(indent)
	if w == 0 {
		w = 60
	}
	if n := w - ansi.StringWidth(mark+label) - 1; n > 0 {
		head += " " + lipgloss.NewStyle().Foreground(rule).Render(strings.Repeat("─", n))
	}
	return head
}

// bar is the prefix for body lines of a section: a coloured bar for
// callouts on a terminal, else two spaces.
func (f *textFormat) bar(name string) string {
	if c, ok := callouts[strings.ToLower(name)]; ok && f.styled.Load() {
		return lipgloss.NewStyle().Foreground(c).Render("┃") + " "
	}
	return "  "
}

// code styles a line of a code block.
func (f *textFormat) code(line string) string {
	if !f.styled.Load() {
		return line
	}
	return codeBlockStyle.Render(line)
}

// wrap word-wraps text for the given indent; text with ANSI styling wraps
// by its visible width.
func (f *textFormat) wrap(text string, indent int) string {
	w := f.measure(indent)
	if w == 0 {
		return text
	}
	return ansi.Wordwrap(text, w, "")
}

// nbsp stands in for spaces inside `code` spans while wrapping, so a span
// never breaks across lines; md turns it back into a space.
const nbsp = "\u00a0"

// keepCodeTogether replaces the spaces in `code` spans with nbsp.
func keepCodeTogether(s string) string {
	parts := strings.Split(s, "`")
	if len(parts)%2 == 0 {
		return s
	}
	for i := 1; i < len(parts); i += 2 {
		parts[i] = strings.ReplaceAll(parts[i], " ", nbsp)
	}
	return strings.Join(parts, "`")
}

// inline styles `code` and **bold** spans on a terminal. Bold spans are
// found first, so a bold span may contain code.
func (f *textFormat) inline(s string) string {
	if !f.styled.Load() {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range boldSpan.FindAllStringIndex(s, -1) {
		b.WriteString(codeSpans(s[last:m[0]], false))
		b.WriteString(codeSpans(s[m[0]+2:m[1]-2], true))
		last = m[1]
	}
	b.WriteString(codeSpans(s[last:], false))
	return b.String()
}

// codeSpans styles the `code` spans in s, and the rest of s too if bold.
// Unbalanced backticks are left alone.
func codeSpans(s string, bold bool) string {
	text := func(t string) string {
		if bold && t != "" {
			return boldStyle.Render(t)
		}
		return t
	}
	parts := strings.Split(s, "`")
	if len(parts)%2 == 0 {
		return text(s)
	}
	code := codeStyle
	if bold {
		code = code.Bold(true)
	}
	for i := range parts {
		if i%2 == 1 {
			parts[i] = code.Render(parts[i])
		} else {
			parts[i] = text(parts[i])
		}
	}
	return strings.Join(parts, "")
}

// labelled renders markdown after a label such as "tutor: " or "  2. ",
// with later lines indented to line up under the first.
func (f *textFormat) labelled(label, s string) string {
	return f.label(label, s, false)
}

// label is labelled, optionally styling the label itself.
func (f *textFormat) label(label, s string, style bool) string {
	w := ansi.StringWidth(label)
	body := f.md(s, w)
	body = strings.TrimPrefix(body, strings.Repeat(" ", w))
	if style && f.styled.Load() {
		label = labelStyle.Render(label)
	}
	return label + body
}

// badge marks a card: a coloured label before the title and a border in
// the same colour on a terminal, plain words off one.
type badge struct {
	label string // on a terminal
	plain string // off one
	color color.Color
}

var (
	// firstAttempt marks your first Attempt on a Concept, so it can't be
	// mistaken for a Review.
	firstAttempt = badge{"✦ FIRST ATTEMPT", "First Attempt", callout}
	// drillBadge marks a Drill, so a Rep can't be mistaken for an exercise.
	drillBadge = badge{"◆ DRILL", "Drill", accent}
)

// card renders a header card: a bold title over muted lines, in a rounded
// box on a terminal, marked with b unless it's the zero badge.
func (f *textFormat) card(title string, lines []string, b badge) string {
	if !f.styled.Load() {
		if b.plain != "" {
			title = b.plain + " · " + title
		}
		return title + "\n" + strings.Join(lines, "\n")
	}
	head := titleStyle.Render(title)
	st := cardStyle
	if b.label != "" {
		head = badgeStyle.Background(b.color).Render(b.label) + " " + head
		st = st.BorderForeground(b.color)
	}
	body := head
	for _, l := range lines {
		body += "\n" + mutedStyle.Render(l)
	}
	if w := f.measure(0); w > 0 {
		st = st.Width(w)
	}
	return st.Render(body)
}

// meter colours the filled dots of a meter such as "●●○○○ 2/5" on a
// terminal.
func (f *textFormat) meter(m string) string {
	if !f.styled.Load() {
		return m
	}
	n := strings.Count(m, "●")
	return meterStyle.Render(strings.Repeat("●", n)) + mutedStyle.Render(strings.TrimLeft(m, "●"))
}

// muted renders a wrapped, de-emphasised note.
func (f *textFormat) muted(s string) string {
	s = f.wrap(s, 0)
	if !f.styled.Load() {
		return s
	}
	return mutedStyle.Render(s)
}

// verdict renders a Verdict headline, green for a pass and gold
// otherwise.
func (f *textFormat) verdict(text string, pass bool) string {
	if !f.styled.Load() {
		return text
	}
	c := callout
	if pass {
		c = good
	}
	return lipgloss.NewStyle().Foreground(c).Bold(true).Render("■ " + text)
}
