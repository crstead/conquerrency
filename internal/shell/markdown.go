package shell

import (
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

var (
	headingStyle = lipgloss.NewStyle().Bold(true).Underline(true)
	boldStyle    = lipgloss.NewStyle().Bold(true)
	codeStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	labelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Bold(true)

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

// md renders markdown, indenting every line by indent spaces.
func (f *textFormat) md(s string, indent int) string {
	pad := strings.Repeat(" ", indent)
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
			out = append(out, "")
		}
		hang := strings.Repeat(" ", ansi.StringWidth(marker))
		wrapped := strings.ReplaceAll(f.wrap(text, indent+len(hang)), nbsp, " ")
		for i, l := range strings.Split(wrapped, "\n") {
			if i == 0 {
				out = append(out, pad+marker+l)
			} else {
				out = append(out, pad+hang+l)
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
				out = append(out, "")
			}
			// Code is shown as is, without its fences.
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				out = append(out, pad+"    "+strings.TrimRight(lines[i], " \t"))
			}
			blank = true
		case line == "":
			flush()
			blank = true
		case heading.MatchString(line):
			flush()
			if len(out) > 0 {
				out = append(out, "")
			}
			h := line
			if f.styled.Load() {
				h = headingStyle.Render(heading.ReplaceAllString(line, ""))
			}
			out = append(out, pad+h)
			blank = false
		case listItem.MatchString(line):
			b := blank
			flush()
			blank = b
			marker = listItem.FindString(line)
			para = []string{strings.TrimSpace(line[len(marker):])}
			// Items of one list stay together; blank only before the list.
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

// inline styles `code` and **bold** spans on a terminal.
func (f *textFormat) inline(s string) string {
	if !f.styled.Load() {
		return s
	}
	parts := strings.Split(s, "`")
	if len(parts)%2 == 0 { // unbalanced backticks: leave them alone
		return boldSpan.ReplaceAllStringFunc(s, renderBold)
	}
	for i := range parts {
		if i%2 == 1 {
			parts[i] = codeStyle.Render(parts[i])
		} else {
			parts[i] = boldSpan.ReplaceAllStringFunc(parts[i], renderBold)
		}
	}
	return strings.Join(parts, "")
}

func renderBold(m string) string { return boldStyle.Render(m[2 : len(m)-2]) }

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
