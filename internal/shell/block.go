package shell

import (
	"io"
	"strings"
)

// blockWriter is an output that can draw a block again, as the
// full-screen transcript does when the terminal's width changes.
type blockWriter interface {
	WriteBlock(render func() string)
}

// block writes what render returns to out. Where out can redraw it (the
// full-screen transcript), render is called again at each new width, so
// it must depend only on what it captures and on s.text; it runs only
// while no command is running.
func block(out io.Writer, render func() string) {
	if bw, ok := out.(blockWriter); ok {
		bw.WriteBlock(render)
		return
	}
	io.WriteString(out, render())
}

// mdBlock writes markdown as a block, between blank lines as before.
func (s *Session) mdBlock(out io.Writer, md string) {
	block(out, func() string { return "\n" + s.text.md(md, 0) + "\n" })
}

// rendered captures what a writer-based renderer prints, for a block.
func rendered(draw func(io.Writer)) func() string {
	return func() string {
		var b strings.Builder
		draw(&b)
		return b.String()
	}
}
