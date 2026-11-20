package shell

import (
	"fmt"
	"regexp"
	"strings"
)

// pasteCollapse is the most lines a paste may have and still go into the
// input as it is; a longer one is collapsed into a chip.
const pasteCollapse = 5

// paste is a long paste held back from the input, which shows its chip
// instead. The text is kept as pasted, tabs included: the input would turn
// them into spaces.
type paste struct {
	chip string
	text string
}

// normalizeNewlines turns CRLF and lone CR line ends into "\n".
func normalizeNewlines(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// lineCount is how many lines s has, a trailing newline aside.
func lineCount(s string) int {
	return strings.Count(strings.TrimRight(s, "\n"), "\n") + 1
}

// pasteChip is the placeholder for paste n (counting from 1) of lines
// lines; each is unique within a message.
func pasteChip(n, lines int) string {
	if n == 1 {
		return fmt.Sprintf("[pasted %d lines]", lines)
	}
	return fmt.Sprintf("[paste %d · %d lines]", n, lines)
}

// expandTabsLines expands the tabs of every line of s.
func expandTabsLines(s string) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = expandTabs(l)
	}
	return strings.Join(lines, "\n")
}

// codeLine matches a line that looks like Go.
var codeLine = regexp.MustCompile(`^\s*(package|import|func|type|var|const|go|defer|select|for|if|else|return|switch|case)\b|^\s*default:|:=|<-|\bchan\b|[{}]\s*$|^\s*}|^\s*//|^\t`)

// looksLikeCode says whether text looks like Go code: at least two lines,
// and a third of the non-blank ones, look like it.
func looksLikeCode(text string) bool {
	code, lines := 0, 0
	for l := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		lines++
		if codeLine.MatchString(l) {
			code++
		}
	}
	return code >= 2 && code*3 >= lines
}

// isFence says whether a line opens or closes a ``` code block.
func isFence(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), "```") }

// insideFence says whether the end of text is inside a ``` code block.
func insideFence(text string) bool {
	n := 0
	for l := range strings.SplitSeq(text, "\n") {
		if isFence(l) {
			n++
		}
	}
	return n%2 == 1
}

// expandPastes puts each paste back in place of its chip; chips that were
// deleted are dropped. A paste that looks like code, has no fences of its
// own and isn't inside a code block already goes in a ```go block, on
// lines of its own.
func expandPastes(text string, pastes []paste) string {
	for _, p := range pastes {
		i := strings.Index(text, p.chip)
		if i < 0 {
			continue
		}
		body := strings.TrimRight(p.text, "\n")
		before, after := text[:i], text[i+len(p.chip):]
		if looksLikeCode(body) && !strings.Contains(body, "```") && !insideFence(before) {
			body = "```go\n" + body + "\n```"
			if before != "" && !strings.HasSuffix(before, "\n") {
				body = "\n" + body
			}
			if after != "" && !strings.HasPrefix(after, "\n") {
				body += "\n"
			}
		}
		text = before + body + after
	}
	return text
}

// learnerText renders your message in the chat for a width: as you wrote
// it, with ``` code blocks shown as code, without their fences, and tabs
// expanded.
func (f *textFormat) learnerText(text string) string {
	var out, prose []string
	flush := func() {
		if len(prose) > 0 {
			out = append(out, f.wrap(echoStyle.Render(strings.Join(prose, "\n")), 0))
			prose = nil
		}
	}
	code := false
	for l := range strings.SplitSeq(strings.Trim(text, "\n"), "\n") {
		switch {
		case isFence(l):
			flush()
			code = !code
		case code:
			out = append(out, "    "+f.code(expandTabs(strings.TrimRight(l, " \t"))))
		default:
			prose = append(prose, expandTabs(l))
		}
	}
	flush()
	return strings.Join(out, "\n")
}
