package shell

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestMarkdownWrapsToWidth(t *testing.T) {
	var f textFormat
	f.width.Store(50)
	in := "A long paragraph that goes on and on, well past the width of the terminal, so it must wrap.\n\n" +
		"1. First item, which is also long enough that it has to wrap onto a second line.\n" +
		"2. Second.\n\n```go\nfor {\n\tselect {}\n}\n```\n\nAfter."
	got := f.md(in, 2)
	for _, l := range strings.Split(got, "\n") {
		if ansi.StringWidth(l) > 49 && !strings.HasPrefix(strings.TrimSpace(l), "for") {
			t.Errorf("line too wide (%d): %q", ansi.StringWidth(l), l)
		}
	}
	for _, want := range []string{
		"  A long paragraph",
		"  1. First item",
		"\n     ", // hanging indent under the item text
		"  2. Second.",
		"\n\n      for {\n      \tselect {}\n      }\n\n  After.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "```") {
		t.Errorf("code fences kept:\n%s", got)
	}
}

func TestMarkdownPlainPassesProseThrough(t *testing.T) {
	var f textFormat
	in := "Some `code` and **bold** text.\n\nSecond paragraph."
	if got := f.md(in, 0); got != in {
		t.Errorf("md = %q, want unchanged", got)
	}
}

func TestMarkdownStyledInline(t *testing.T) {
	var f textFormat
	f.styled.Store(true)
	got := f.md("Use `ch <- v` and **never** close twice.", 0)
	if strings.Contains(got, "`") || strings.Contains(got, "**") {
		t.Errorf("markup left in %q", got)
	}
	if ansi.Strip(got) != "Use ch <- v and never close twice." {
		t.Errorf("visible text = %q", ansi.Strip(got))
	}
}

// A bold span may contain code, in a list item or anywhere else.
func TestMarkdownStyledBoldAroundCode(t *testing.T) {
	var f textFormat
	f.styled.Store(true)
	got := f.md("- **`close` the channel** once, then `range` it.", 0)
	if strings.Contains(got, "`") || strings.Contains(got, "**") {
		t.Errorf("markup left in %q", got)
	}
	if ansi.Strip(got) != "- close the channel once, then range it." {
		t.Errorf("visible text = %q", ansi.Strip(got))
	}
}

func TestLabelledAlignsContinuation(t *testing.T) {
	var f textFormat
	f.width.Store(40)
	got := f.labelled("tutor: ", "What happens to the sender when nobody is left to receive from it?")
	lines := strings.Split(got, "\n")
	if len(lines) < 2 || !strings.HasPrefix(lines[0], "tutor: What") || !strings.HasPrefix(lines[1], "       ") {
		t.Errorf("got:\n%s", got)
	}
}

func TestMarkdownKeepsCodeSpansOnOneLine(t *testing.T) {
	var f textFormat
	f.width.Store(30)
	got := f.md("It then prints the slice `[1 2 3 10 20]` and returns.", 0)
	if !strings.Contains(got, "`[1 2 3 10 20]`") {
		t.Errorf("code span split:\n%s", got)
	}
}

// List items are a blank line apart, so each stands out; a wrapped item
// stays together.
func TestMarkdownSpacesListItems(t *testing.T) {
	var f textFormat
	f.width.Store(40)
	in := "Intro:\n- First item, long enough to wrap onto another line here.\n- Second.\n\n1. One.\n2. Two."
	want := "Intro:\n\n- First item, long enough to wrap onto\n  another line here.\n\n- Second.\n\n1. One.\n\n2. Two."
	if got := f.md(in, 0); got != want {
		t.Errorf("md =\n%s\nwant\n%s", got, want)
	}
}

// Sections are two blank lines apart, so each stands out; the first
// heading gets none above it.
func TestMarkdownSpacesSections(t *testing.T) {
	var f textFormat
	got := f.md("## One\nBody.\n\n## Two\nMore.", 0)
	want := "ONE\n  Body.\n\n\nTWO\n  More."
	if got != want {
		t.Errorf("md = %q, want %q", got, want)
	}
}
