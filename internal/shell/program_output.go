package shell

import (
	"errors"
	"os/exec"
	"regexp"
	"strings"

	"github.com/crstead/conquerrency/internal/check"
)

// register is a line of the register dump after a SIGQUIT's stacks.
var register = regexp.MustCompile(`^[a-z][a-z0-9]*\s+0x[0-9a-fA-F]+$`)

// programText is what /run shows for a program run: the program's own
// output as it printed it, then a headline saying how it ended, and below
// that the trimmed trace (goroutine stacks, a data race), if any. err is
// what check.RunProgram returned.
func programText(output string, err error) string {
	if errors.Is(err, check.ErrBuild) {
		return "✗ build failed\n" + indent(strings.Join(cleanLines(output), "\n"))
	}
	var lines []string
	if output != "" {
		lines = strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	}
	cut := len(lines)
	for i, l := range lines {
		lines[i] = tempDir.ReplaceAllString(l, "")
		if cut == len(lines) && traceStart(l) {
			cut = i
		}
	}
	head := programHeadline(lines[cut:], err)
	var trace []string
	dropped := false
	for _, l := range lines[cut:] {
		t := strings.TrimSpace(l)
		switch {
		case t == "SIGQUIT: quit" || strings.HasPrefix(t, "PC=0x") || register.MatchString(t) ||
			strings.HasPrefix(t, "Found ") && strings.HasSuffix(t, "data race(s)"):
			continue
		case !dropped && "✗ "+recovered.ReplaceAllString(l, "") == head ||
			!dropped && l == "fatal error: all goroutines are asleep - deadlock!":
			dropped = true // the headline says it
			continue
		}
		trace = append(trace, l)
	}
	// The headline says what the goroutines in the dump are about.
	ctx := otherSection
	switch {
	case errors.Is(err, check.ErrStillRunning) || strings.Contains(head, "deadlock"):
		ctx = blockedSection
	case strings.HasPrefix(head, "✗ panic: ") || strings.HasPrefix(head, "✗ fatal error: "):
		ctx = panicSection
	}
	secs := &sections{}
	condenseOther(trace, secs, ctx)
	out := strings.Join(append(lines[:cut:cut], head), "\n")
	if body := capBody(secs.render(nil), shownLines, false, ""); len(body) > 0 {
		out += "\n\n" + strings.Join(body, "\n")
	}
	return out
}

// traceStart reports whether a line starts the runtime's report of how
// the program ended, or a data race report.
func traceStart(l string) bool {
	return l == raceDelim || strings.HasPrefix(l, "panic: ") || strings.HasPrefix(l, "fatal error: ") ||
		strings.HasPrefix(l, "SIGQUIT: ")
}

// programHeadline says how the program ended, with ✓ or ✗.
func programHeadline(trace []string, err error) string {
	races := 0
	var end string
	for _, l := range trace {
		switch {
		case l == "WARNING: DATA RACE":
			races++
		case end != "":
		case l == "fatal error: all goroutines are asleep - deadlock!":
			end = "deadlock: all goroutines are asleep"
		case strings.HasPrefix(l, "panic: ") || strings.HasPrefix(l, "fatal error: "):
			end = recovered.ReplaceAllString(l, "")
		}
	}
	if errors.Is(err, check.ErrStillRunning) {
		end = err.Error() + ": blocked, or too slow"
	}
	var parts []string
	if end != "" {
		parts = append(parts, end)
	}
	if races > 0 {
		parts = append(parts, count(races, "data race"))
	}
	var exit *exec.ExitError
	switch {
	case len(parts) > 0:
		return "✗ " + strings.Join(parts, "; ")
	case errors.As(err, &exit):
		return "✗ " + exit.ProcessState.String()
	case err != nil:
		return "✗ " + err.Error()
	}
	return "✓ ran to the end"
}
