package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/crstead/conquerrency/internal/check"
)

// Lines of failure output shown after /check, and given to the Tutor.
const (
	shownLines = 40
	tutorLines = 60
)

// Most distinct messages shown for one failing test.
const maxMessages = 5

var (
	tempDir      = regexp.MustCompile(`/\S*/conq-(check|run)-\d+/`)
	testHeader   = regexp.MustCompile(`^=== (RUN|CONT|NAME|PAUSE)\s+(\S+)`)
	testResult   = regexp.MustCompile(`^\s*--- (FAIL|PASS|SKIP): (\S+)`)
	testMessage  = regexp.MustCompile(`^( {4,})(\S+\.go:\d+): (.*)$`)
	digitRun     = regexp.MustCompile(`\d+`)
	hexArgs      = regexp.MustCompile(`\((?:\s*(?:0x[0-9a-fA-F]+\??|\{[^{}]*\}|\.\.\.)\s*,?)+\)`)
	pcOffset     = regexp.MustCompile(`\s\+0x[0-9a-fA-F]+$`)
	recovered    = regexp.MustCompile(`\s*\[recovered(?:, repanicked)?\]`)
	raceAddr     = regexp.MustCompile(` at 0x[0-9a-fA-F]+ by `)
	gHeader      = regexp.MustCompile(`^goroutine (\d+)(?: gp=\S+ m=\S+(?: mp=\S+)?)? \[(.*)\]:$`)
	leakHeader   = regexp.MustCompile(`^\[?\s*Goroutine (\d+) in state ([^,]+), with .* on top of the stack:$`)
	stateNoise   = regexp.MustCompile(` \(durable\)|, synctest bubble \d+|, \d+ minutes|, locked to thread`)
	goroutineRef = regexp.MustCompile(`goroutine \d+`)
)

const raceDelim = "=================="

// checkText is an Outcome as text: the summary, and on failure the
// condensed output, cut to max lines. log is where the full output is
// saved, named when lines are left out; empty if it isn't saved.
func checkText(o *check.Outcome, max int, log string) string {
	if o.Passed {
		return "✓ " + o.Summary()
	}
	var lines []string
	cut := false
	if o.CompileError != "" {
		lines = cleanLines(o.CompileError)
	} else {
		lines, cut = condense(o.Output)
	}
	lines = capLines(lines, max, cut, log)
	if len(lines) == 0 {
		return "✗ " + o.Summary()
	}
	return "✗ " + o.Summary() + "\n" + indent(strings.Join(lines, "\n"))
}

// capLines keeps at most max lines, saying how many more there are and
// where to find them. With cut set, some were already left out, so the
// log is named even when nothing more is cut here.
func capLines(lines []string, max int, cut bool, log string) []string {
	if len(lines) > max {
		tail := "… " + count(len(lines)-max, "more line")
		if log != "" {
			tail += " in " + log
		}
		return append(lines[:max:max], tail)
	}
	if cut && log != "" {
		lines = append(lines, "(full output in "+log+")")
	}
	return lines
}

// displayPath is path relative to the current directory when that's
// shorter, else absolute.
func displayPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, abs); err == nil && len(rel) < len(abs) {
			return rel
		}
	}
	return abs
}

// trimOutput keeps the useful part of go test output, at most max lines;
// see cleanLines.
func trimOutput(s string, max int) string {
	return strings.Join(capLines(cleanLines(s), max, false, ""), "\n")
}

// cleanLines drops PASS/ok noise and blank lines, and stack frames from
// the Go runtime and testing package (with the function line above each),
// and strips the temp directory from paths.
func cleanLines(s string) []string {
	goroot := runtime.GOROOT()
	var keep []string
	for line := range strings.Lines(s) {
		line = strings.TrimRight(line, "\r\n")
		t := strings.TrimSpace(line)
		switch {
		case t == "" || t == "PASS" || t == "FAIL" || strings.HasPrefix(t, "=== RUN") ||
			strings.HasPrefix(t, "--- PASS") || strings.HasPrefix(t, "ok ") || strings.HasPrefix(t, "FAIL\texercise"):
			continue
		case strings.HasPrefix(t, "created by testing") || strings.HasPrefix(t, "created by runtime"):
			continue
		case strings.HasPrefix(line, "\t") && (strings.Contains(t, "/vendor/go.uber.org/") ||
			goroot != "" && strings.HasPrefix(t, goroot)):
			// A library frame: drop its location and its function line.
			if n := len(keep); n > 0 && !strings.HasPrefix(keep[n-1], "\t") {
				keep = keep[:n-1]
			}
			continue
		}
		keep = append(keep, tempDir.ReplaceAllString(line, ""))
	}
	return keep
}

// A message is one t.Error or t.Log call: a file:line, the text, and any
// further lines of the text.
type message struct {
	loc   string
	lines []string
}

// key is the message with digit runs normalised, so messages that differ
// only in numbers count as repeats.
func (m *message) key() string {
	return m.loc + "\x00" + digitRun.ReplaceAllString(strings.Join(m.lines, "\n"), "#")
}

type testGroup struct {
	failed bool
	msgs   []*message
}

// condense turns go test output into a short report: each failing test
// with its first few distinct messages, then the rest of the output (panics,
// goroutine dumps, data races, leaks) without noise. It reports whether
// anything was collapsed or left out beyond noise.
func condense(raw string) (lines []string, cut bool) {
	var order []string
	groups := map[string]*testGroup{}
	group := func(name string) *testGroup {
		g, ok := groups[name]
		if !ok {
			g = &testGroup{}
			groups[name] = g
			order = append(order, name)
		}
		return g
	}
	pending := map[string][]*message{} // messages of a test run not yet finished
	var other []string
	cur := ""
	var last *message // the message continuation lines go to
	lastIndent := 0
	for line := range strings.Lines(raw) {
		line = tempDir.ReplaceAllString(strings.TrimRight(line, "\r\n"), "")
		if m := testHeader.FindStringSubmatch(line); m != nil {
			if m[1] != "PAUSE" {
				cur = m[2]
				group(cur)
			}
			last = nil
			continue
		}
		if m := testResult.FindStringSubmatch(line); m != nil {
			g := group(m[2])
			if m[1] == "FAIL" {
				g.failed = true
				g.msgs = append(g.msgs, pending[m[2]]...)
			}
			delete(pending, m[2])
			last = nil
			continue
		}
		if m := testMessage.FindStringSubmatch(line); m != nil {
			last = &message{loc: m[2], lines: []string{m[3]}}
			lastIndent = len(m[1])
			pending[cur] = append(pending[cur], last)
			continue
		}
		if last != nil && len(line)-len(strings.TrimLeft(line, " ")) > lastIndent {
			last.lines = append(last.lines, strings.TrimSpace(line))
			continue
		}
		last = nil
		other = append(other, line)
	}
	// Tests that never finished (a panic or a timeout) keep their messages.
	for _, name := range order {
		if msgs := pending[name]; len(msgs) > 0 {
			groups[name].failed = true
			groups[name].msgs = append(groups[name].msgs, msgs...)
		}
	}

	for _, name := range order {
		g := groups[name]
		if !g.failed {
			continue
		}
		// A test that failed only through its subtests adds nothing.
		if len(g.msgs) == 0 && slices.ContainsFunc(order, func(o string) bool {
			return strings.HasPrefix(o, name+"/") && groups[o].failed
		}) {
			continue
		}
		lines = append(lines, "--- FAIL: "+name)
		gl, gcut := groupLines(g.msgs)
		lines = append(lines, gl...)
		cut = cut || gcut
	}
	ol, ocut := condenseOther(other)
	return append(lines, ol...), cut || ocut
}

// groupLines shows a failing test's first few distinct messages, each
// with how many more are like it.
func groupLines(msgs []*message) (lines []string, cut bool) {
	type kind struct {
		first *message
		n     int
	}
	var kinds []*kind
	byKey := map[string]*kind{}
	for _, m := range msgs {
		k, ok := byKey[m.key()]
		if !ok {
			k = &kind{first: m}
			byKey[m.key()] = k
			kinds = append(kinds, k)
		}
		k.n++
	}
	for i, k := range kinds {
		if i == maxMessages {
			rest := 0
			for _, k := range kinds[i:] {
				rest += k.n
			}
			lines = append(lines, "    … and "+count(rest, "more message"))
			return lines, true
		}
		lines = append(lines, "    "+k.first.loc+": "+k.first.lines[0])
		for _, l := range k.first.lines[1:] {
			lines = append(lines, "        "+l)
		}
		if k.n > 1 {
			lines = append(lines, "    … and "+count(k.n-1, "more")+" like this")
			cut = true
		}
	}
	return lines, cut
}

// A chunk is some lines of output, and how many more like them were left
// out.
type chunk struct {
	lines    []string
	key      string
	more     int
	moreText func(n int) string
}

// condenseOther condenses output outside test messages: the first data
// race report, goroutine dumps without library frames and with repeated
// goroutines collapsed, and other lines without noise.
func condenseOther(in []string) (lines []string, cut bool) {
	var chunks []*chunk
	var race *chunk
	goroutines := map[string]*chunk{}
	for i := 0; i < len(in); {
		line := in[i]
		t := strings.TrimSpace(line)
		if line == raceDelim && i+1 < len(in) && in[i+1] == "WARNING: DATA RACE" {
			j := i + 1
			for j < len(in) && in[j] != raceDelim {
				j++
			}
			if race == nil {
				race = &chunk{lines: raceReport(in[i+1 : j]), moreText: func(n int) string { return "… and " + count(n, "more data race report") }}
				chunks = append(chunks, race)
			} else {
				race.more++
			}
			i = j + 1
			continue
		}
		id, state, ok := goroutineHeader(line)
		if ok {
			j := i + 1
			for j < len(in) && in[j] != "" && !isGoroutineHeader(in[j]) &&
				(strings.HasPrefix(in[j], "\t") || j+1 < len(in) && strings.HasPrefix(in[j+1], "\t")) {
				j++
			}
			frames := stackFrames(in[i+1 : j])
			i = j
			if len(frames) == 0 {
				continue
			}
			key := state + "\n" + goroutineRef.ReplaceAllString(strings.Join(frames, "\n"), "goroutine #")
			if c, ok := goroutines[key]; ok {
				c.more++
				continue
			}
			c := &chunk{
				lines:    append([]string{"goroutine " + id + " [" + state + "]:"}, frames...),
				moreText: func(n int) string { return "… and " + count(n, "more goroutine") + " like this" },
			}
			goroutines[key] = c
			chunks = append(chunks, c)
			continue
		}
		i++
		switch {
		case t == "" || t == "]" || t == "PASS" || t == "FAIL" || strings.HasPrefix(t, "ok ") ||
			strings.HasPrefix(t, "FAIL\t") || strings.HasPrefix(t, "exit status "):
			continue
		case strings.HasPrefix(line, "\t") && isLibrary(line):
			continue // a library location outside a goroutine's stack
		}
		line = cleanFrameLine(line)
		key := digitRun.ReplaceAllString(line, "#")
		if n := len(chunks); n > 0 && chunks[n-1].key == key {
			chunks[n-1].more++
			continue
		}
		chunks = append(chunks, &chunk{lines: []string{line}, key: key, moreText: func(n int) string { return "… and " + count(n, "more") + " like this" }})
	}
	for _, c := range chunks {
		lines = append(lines, c.lines...)
		if c.more > 0 {
			lines = append(lines, c.moreText(c.more))
			cut = true
		}
	}
	return lines, cut
}

// goroutineHeader parses the line that starts a goroutine's stack, from a
// panic, a timeout or goleak, into its id and state without noise.
func goroutineHeader(line string) (id, state string, ok bool) {
	m := gHeader.FindStringSubmatch(line)
	if m == nil {
		m = leakHeader.FindStringSubmatch(line)
	}
	if m == nil {
		return "", "", false
	}
	return m[1], stateNoise.ReplaceAllString(m[2], ""), true
}

func isGoroutineHeader(line string) bool {
	_, _, ok := goroutineHeader(line)
	return ok
}

// stackFrames keeps the frames of a goroutine stack in the learner's and
// test files: pairs of a function line and a tab-indented location.
func stackFrames(block []string) []string {
	var out []string
	for i := 0; i < len(block); i++ {
		fn := block[i]
		if strings.HasPrefix(fn, "\t") {
			continue // a location without a function line
		}
		if i+1 < len(block) && strings.HasPrefix(block[i+1], "\t") {
			loc := block[i+1]
			i++
			if isLibrary(loc) {
				continue
			}
			out = append(out, cleanFrameLine(fn), cleanFrameLine(loc))
		}
	}
	return out
}

// raceReport is a data race report (without its delimiters) with only the
// frames in the learner's and test files, and without addresses.
func raceReport(block []string) []string {
	type section struct {
		header string
		frames []string
	}
	var secs []*section
	for i := 0; i < len(block); i++ {
		line := block[i]
		switch {
		case strings.TrimSpace(line) == "":
		case !strings.HasPrefix(line, " "):
			secs = append(secs, &section{header: raceAddr.ReplaceAllString(line, " by ")})
		case len(secs) > 0 && i+1 < len(block) && strings.HasPrefix(block[i+1], "    "):
			loc := block[i+1]
			i++
			if !isLibrary(loc) {
				s := secs[len(secs)-1]
				s.frames = append(s.frames, cleanFrameLine(line), cleanFrameLine(loc))
			}
		}
	}
	var out []string
	for _, s := range secs {
		if len(s.frames) > 0 || strings.HasPrefix(s.header, "WARNING:") {
			out = append(out, s.header)
			out = append(out, s.frames...)
		}
	}
	return out
}

// isLibrary reports whether a stack frame's location is outside the
// learner's and test files. Those sit in the check's temporary module,
// whose path is stripped, so anything still absolute is the Go root or a
// module cache.
func isLibrary(loc string) bool {
	t := strings.TrimSpace(loc)
	goroot := runtime.GOROOT()
	return strings.HasPrefix(t, "/") || goroot != "" && strings.HasPrefix(t, goroot) ||
		strings.HasPrefix(t, "vendor/") || strings.Contains(t, "/vendor/") ||
		strings.HasPrefix(t, "_testmain.go")
}

// cleanFrameLine drops hex arguments, program-counter offsets and panic
// recovery notes.
func cleanFrameLine(line string) string {
	line = hexArgs.ReplaceAllString(line, "(…)")
	line = pcOffset.ReplaceAllString(line, "")
	return recovered.ReplaceAllString(line, "")
}

// count is n and a noun, plural unless n is 1: "3 more lines". "more"
// alone stays as it is.
func count(n int, noun string) string {
	if n != 1 && noun != "more" {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}
