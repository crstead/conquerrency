package shell

import (
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/crstead/conquerrency/internal/check"
)

// goRoot is the Go root of the go command that runs checks, asked of it
// once; runtime.GOROOT would give conq's build-time root instead, wrong
// after a Go upgrade. "" if go can't say: absolute paths still count as
// library frames.
var goRoot = sync.OnceValue(func() string {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
})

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
	pcOffset     = regexp.MustCompile(`\s\+0x[0-9a-fA-F]+(?: fp=0x\S+ sp=0x\S+ pc=0x\S+)?$`)
	recovered    = regexp.MustCompile(`\s*\[recovered(?:, repanicked)?\]`)
	raceAddr     = regexp.MustCompile(` at 0x[0-9a-fA-F]+ by `)
	raceCreated  = regexp.MustCompile(`^(Goroutine \d+) \([^)]*\) created at:$`)
	gHeader      = regexp.MustCompile(`^goroutine (\d+)(?: gp=\S+ m=\S+(?: mp=\S+)?)? \[(.*)\]:$`)
	leakHeader   = regexp.MustCompile(`^\[?\s*Goroutine (\d+) in state ([^,]+), with .* on top of the stack:$`)
	stateNoise   = regexp.MustCompile(` \(durable\)|, synctest bubble \d+|, \d+ minutes|, locked to thread`)
	goroutineRef = regexp.MustCompile(`goroutine \d+`)
	createdIn    = regexp.MustCompile(` in goroutine \d+$`)
	timeoutPanic = regexp.MustCompile(`^panic: test timed out after `)
)

const raceDelim = "=================="

// raceNote is the message the testing package adds to a test with a data
// race; the race report says more.
const raceNote = "race detected during execution of test"

// checkText is an Outcome as text: the summary, and on failure the
// condensed output in sections, cut to max lines. log is where the full
// output is saved, named when lines are left out; empty if it isn't
// saved. f, if not nil, styles the section labels and gives the measure
// long lines wrap at; without it the text is plain, as the Tutor gets it.
func checkText(o *check.Outcome, max int, log string, f *textFormat) string {
	if o.Passed {
		return "✓ " + o.Summary()
	}
	if o.CompileError != "" {
		lines := capLines(cleanLines(o.CompileError), max, false, log)
		if len(lines) == 0 {
			return "✗ " + o.Summary()
		}
		return "✗ " + o.Summary() + "\n" + indent(strings.Join(lines, "\n"))
	}
	secs, cut := condense(o.Output)
	out := summaryLines(o.Parts(), f)
	if body := capBody(secs.render(f), max, cut, log); len(body) > 0 {
		out = append(append(out, ""), body...)
	}
	return strings.Join(out, "\n")
}

// summaryLines is the ✗ line: the one problem, or how many there are and
// a bullet for each.
func summaryLines(parts []string, f *textFormat) []string {
	if len(parts) == 1 {
		return []string{"✗ " + parts[0]}
	}
	out := []string{"✗ " + count(len(parts), "problem")}
	for _, p := range parts {
		out = append(out, hanging("  • ", "    ", p, f)...)
	}
	return out
}

// hanging is text after first, wrapped at f's measure (if f isn't nil)
// with every later line after rest, which is all spaces.
func hanging(first, rest, text string, f *textFormat) []string {
	if f != nil {
		text = f.wrap(text, len(rest))
	}
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if i == 0 {
			l = first + l
		} else {
			l = rest + l
		}
		lines[i] = strings.TrimRight(l, " ")
	}
	return lines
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

// capBody keeps at most limit lines of the sections, as capLines does,
// with the note a blank line below them. Blank lines left out aren't
// counted.
func capBody(lines []string, limit int, cut bool, log string) []string {
	if len(lines) == 0 {
		return nil
	}
	if len(lines) > limit {
		more := 0
		for _, l := range lines[limit:] {
			if l != "" {
				more++
			}
		}
		kept := lines[:limit:limit]
		for len(kept) > 0 && kept[len(kept)-1] == "" {
			kept = kept[:len(kept)-1]
		}
		tail := "  … " + count(more, "more line")
		if log != "" {
			tail += " in " + log
		}
		return append(kept, "", tail)
	}
	if cut && log != "" {
		lines = append(lines, "", "  (full output in "+log+")")
	}
	return lines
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
	goroot := goRoot()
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

// A section of the condensed report: what kind of output it holds.
type sectionKind int

const (
	testsSection   sectionKind = iota // failing tests and their messages
	raceSection                       // the first data race report
	blockedSection                    // goroutines in a timeout's or deadlock's dump
	leakedSection                     // goroutines goleak found after the tests
	panicSection                      // a panic and its goroutines
	otherSection                      // anything else
	numSections
)

var sectionNames = [numSections]string{
	"Failing tests", "Data race", "Goroutines still blocked", "Goroutines left running", "Panic", "Other output",
}

// A row is one line of a stanza: a frame or message (with a location,
// aligned in a column across the section), a further line of a message
// (under its text), or plain text.
type row struct {
	depth int    // 0 for the head of a stanza, 1 beneath it
	loc   string // file:line
	text  string
	cont  bool // a further line of the message above
	wrap  bool // may wrap at the measure
}

// A stanza is one failing test, goroutine, race report or run of lines.
type stanza []row

// sections holds the stanzas of each section, in order.
type sections [numSections][]stanza

func (s *sections) add(k sectionKind, b stanza) { s[k] = append(s[k], b) }

// render lays the sections out: each under its label, a blank line from
// the next; stanzas of more than one line a blank line apart.
func (s *sections) render(f *textFormat) []string {
	var out []string
	for k, blocks := range s {
		if len(blocks) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, "")
		}
		label := sectionNames[k]
		if f != nil {
			label = f.sectionLabel(label, 2)
		}
		out = append(out, "  "+label)
		w := 0
		for _, b := range blocks {
			for _, r := range b {
				w = max(w, len(r.loc))
			}
		}
		for i, b := range blocks {
			if i > 0 && (len(b) > 1 || len(blocks[i-1]) > 1) {
				out = append(out, "")
			}
			for _, r := range b {
				out = append(out, r.render(w, f)...)
			}
		}
	}
	return out
}

// render lays a row out with locations w wide.
func (r row) render(w int, f *textFormat) []string {
	pad := strings.Repeat(" ", 4+2*r.depth)
	first, rest := pad, pad+"  "
	switch {
	case r.loc != "":
		first = pad + r.loc + strings.Repeat(" ", w-len(r.loc)+2)
		rest = pad + strings.Repeat(" ", w+2)
	case r.cont:
		first = pad + strings.Repeat(" ", w+2)
		rest = first
	}
	if !r.wrap {
		f = nil
	}
	return hanging(first, rest, r.text, f)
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

// condense turns go test output into a short report in sections: each
// failing test with its first few distinct messages, then the rest of the
// output (data races, goroutine dumps, leaks, panics) without noise. It
// reports whether anything was collapsed or left out beyond noise.
func condense(raw string) (secs *sections, cut bool) {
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

	secs = &sections{}
	for _, name := range order {
		g := groups[name]
		if !g.failed {
			continue
		}
		// A test without messages adds nothing to the summary: it failed
		// through its subtests, a race, a panic or the timeout, shown
		// elsewhere.
		msgs := slices.DeleteFunc(g.msgs, func(m *message) bool {
			return len(m.lines) == 1 && strings.Contains(m.lines[0], raceNote)
		})
		if len(msgs) == 0 {
			continue
		}
		rows, gcut := groupRows(msgs)
		secs.add(testsSection, append(stanza{{text: name}}, rows...))
		cut = cut || gcut
	}
	ocut := condenseOther(other, secs, otherSection)
	return secs, cut || ocut
}

// groupRows shows a failing test's first few distinct messages, each
// with how many more are like it.
func groupRows(msgs []*message) (rows stanza, cut bool) {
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
			return append(rows, row{depth: 1, text: "… and " + count(rest, "more message")}), true
		}
		rows = append(rows, row{depth: 1, loc: k.first.loc, text: k.first.lines[0], wrap: true})
		for _, l := range k.first.lines[1:] {
			rows = append(rows, row{depth: 1, cont: true, text: l, wrap: true})
		}
		if k.n > 1 {
			rows = append(rows, row{depth: 1, text: "… and " + count(k.n-1, "more") + " like this"})
			cut = true
		}
	}
	return rows, cut
}

// How a chunk says how many more like it were left out.
type moreStyle int

const (
	moreInHead moreStyle = iota // on its first line: a goroutine
	moreRaces                   // a line after it: a race report
	moreLines                   // a line after it: a plain line
)

// A chunk is a stanza for a section, and how many more like it were left
// out. Plain lines (loose) in a row join one stanza.
type chunk struct {
	sec   sectionKind
	rows  stanza
	key   string
	loose bool
	more  int
	style moreStyle
}

// withMore is the chunk's rows, saying how many more there were.
func (c *chunk) withMore() stanza {
	if c.more == 0 {
		return c.rows
	}
	rows := slices.Clone(c.rows)
	switch c.style {
	case moreInHead:
		rows[0].text += " · and " + count(c.more, "more") + " like this"
	case moreRaces:
		rows = append(rows, row{text: "… and " + count(c.more, "more data race report")})
	case moreLines:
		rows = append(rows, row{depth: rows[0].depth, text: "… and " + count(c.more, "more") + " like this"})
	}
	return rows
}

// condenseOther condenses output outside test messages into secs: the
// first data race report, goroutine dumps without library frames and with
// repeated goroutines collapsed, panics, and other lines without noise.
// What a dump is about (a timeout, a deadlock, a leak, a panic) is said
// by a line before it, or by ctx, the section goroutines go to until such
// a line; lines the summary already says are dropped.
func condenseOther(in []string, secs *sections, ctx sectionKind) (cut bool) {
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
				race = &chunk{sec: raceSection, rows: raceBlock(in[i+1 : j]), style: moreRaces}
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
			if len(frames) == 0 || harnessOnly(frames) {
				continue
			}
			rows := append(stanza{{text: "goroutine " + id + " · " + state}}, frameRows(frames)...)
			var key strings.Builder
			fmt.Fprintf(&key, "%d\n%s", ctx, state)
			for _, r := range rows[1:] {
				key.WriteString("\n" + r.loc + " " + goroutineRef.ReplaceAllString(r.text, "goroutine #"))
			}
			if c, ok := goroutines[key.String()]; ok {
				c.more++
				continue
			}
			c := &chunk{sec: ctx, rows: rows, style: moreInHead}
			goroutines[key.String()] = c
			chunks = append(chunks, c)
			continue
		}
		i++
		switch {
		case t == "" || t == "]" || t == "PASS" || t == "FAIL" || strings.HasPrefix(t, "ok ") ||
			strings.HasPrefix(t, "FAIL\t") || strings.HasPrefix(t, "exit status "):
			continue
		case timeoutPanic.MatchString(line):
			// The summary names the timeout and the tests it caught.
			ctx = blockedSection
			for i < len(in) && strings.HasPrefix(in[i], "\t") {
				i++
			}
			continue
		case strings.Contains(t, "all goroutines are asleep") || strings.Contains(t, "all goroutines in bubble are blocked"):
			ctx = blockedSection
			continue
		case strings.Contains(t, "blocked goroutines remain") || strings.Contains(t, "found unexpected goroutines"):
			ctx = leakedSection
			continue
		case strings.HasPrefix(line, "panic: "):
			ctx = panicSection
		case strings.HasPrefix(line, "\t") && isLibrary(line):
			continue // a library location outside a goroutine's stack
		}
		sec := otherSection
		if ctx == panicSection {
			sec = panicSection
		}
		r := row{text: cleanFrameLine(t), wrap: true}
		if t != line {
			r.depth = 1
		}
		key := fmt.Sprintf("%d %d %s", sec, r.depth, digitRun.ReplaceAllString(r.text, "#"))
		if n := len(chunks); n > 0 && chunks[n-1].loose && chunks[n-1].key == key {
			chunks[n-1].more++
			continue
		}
		chunks = append(chunks, &chunk{sec: sec, rows: stanza{r}, key: key, loose: true, style: moreLines})
	}
	for i, c := range chunks {
		if c.more > 0 {
			cut = true
		}
		rows := c.withMore()
		n := len(secs[c.sec])
		if c.loose && i > 0 && chunks[i-1].loose && chunks[i-1].sec == c.sec && n > 0 {
			secs[c.sec][n-1] = append(secs[c.sec][n-1], rows...)
			continue
		}
		secs.add(c.sec, rows)
	}
	return cut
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

// A frame is a function line of a stack and its location, file:line.
type frame struct{ fn, loc string }

// harnessOnly reports whether a goroutine's frames are all in conq's own
// TestMain: nothing the learner wrote.
func harnessOnly(frames []frame) bool {
	for _, f := range frames {
		if !strings.Contains(f.loc, check.LeakFile) {
			return false
		}
	}
	return true
}

// stackFrames keeps the frames of a goroutine stack in the learner's and
// test files: pairs of a function line and a tab-indented location.
func stackFrames(block []string) []frame {
	var out []frame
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
			out = append(out, frame{fn, cleanLoc(loc)})
		}
	}
	return out
}

// frameRows is one row per frame: the location and the function, or
// where the goroutine was created.
func frameRows(frames []frame) stanza {
	var rows stanza
	for _, f := range frames {
		if by, ok := strings.CutPrefix(strings.TrimSpace(f.fn), "created by "); ok {
			by = funcName(createdIn.ReplaceAllString(by, ""))
			rows = append(rows, row{depth: 1, text: "created by " + by + " at " + f.loc})
			continue
		}
		rows = append(rows, row{depth: 1, loc: f.loc, text: funcName(f.fn)})
	}
	return rows
}

// funcName is a stack's function line without its arguments or the
// exercise's package.
func funcName(fn string) string {
	fn = strings.TrimSpace(fn)
	if strings.HasSuffix(fn, ")") {
		depth := 0
	scan:
		for i := len(fn) - 1; i >= 0; i-- {
			switch fn[i] {
			case ')':
				depth++
			case '(':
				if depth--; depth == 0 {
					fn = fn[:i]
					break scan
				}
			}
		}
	}
	if s, ok := strings.CutPrefix(fn, check.ModulePath+"."); ok {
		return s
	}
	return strings.TrimPrefix(fn, check.ModulePath+"/")
}

// cleanLoc is a frame's location without indentation or program-counter
// offset.
func cleanLoc(loc string) string {
	return pcOffset.ReplaceAllString(strings.TrimSpace(loc), "")
}

// raceBlock is a data race report (without its delimiters) with only the
// frames in the learner's and test files, and without addresses: each
// access or creation, and its frames beneath it.
func raceBlock(report []string) stanza {
	type part struct {
		header string
		frames []frame
	}
	var parts []*part
	for i := 0; i < len(report); i++ {
		line := report[i]
		switch {
		case strings.TrimSpace(line) == "":
		case !strings.HasPrefix(line, " "):
			h := raceAddr.ReplaceAllString(line, " by ")
			h = raceCreated.ReplaceAllString(h, "$1 created at")
			parts = append(parts, &part{header: strings.TrimSuffix(h, ":")})
		case len(parts) > 0 && i+1 < len(report) && strings.HasPrefix(report[i+1], "    "):
			loc := report[i+1]
			i++
			if !isLibrary(loc) {
				p := parts[len(parts)-1]
				p.frames = append(p.frames, frame{line, cleanLoc(loc)})
			}
		}
	}
	var out stanza
	for _, p := range parts {
		if len(p.frames) > 0 {
			out = append(out, row{text: p.header})
			out = append(out, frameRows(p.frames)...)
		}
	}
	if len(out) == 0 {
		out = stanza{{text: "(no frames in your code or the tests)"}}
	}
	return out
}

// isLibrary reports whether a stack frame's location is outside the
// learner's and test files. Those sit in the check's temporary module,
// whose path is stripped, so anything still absolute is the Go root or a
// module cache.
func isLibrary(loc string) bool {
	t := strings.TrimSpace(loc)
	goroot := goRoot()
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
