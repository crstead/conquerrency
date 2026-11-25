package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/crstead/conquerrency/internal/check"
)

// fixture turns synthetic go test output into what a check sees: $GOROOT
// is the Go root and $TMP the check's temporary module.
func fixture(s string) string {
	return strings.NewReplacer("$GOROOT", runtime.GOROOT(), "$TMP", "/tmp/conq-check-12345").Replace(s)
}

func failed(output string) *check.Outcome {
	return &check.Outcome{Output: fixture(output), FailedTests: []string{"TestWidget"}}
}

func lacks(t *testing.T, got string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(got, u) {
			t.Errorf("output has %q:\n%s", u, got)
		}
	}
}

func has(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("output lacks %q:\n%s", w, got)
		}
	}
}

func same(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCheckTextCollapsesMessagesThatDifferInNumbers(t *testing.T) {
	var b strings.Builder
	b.WriteString("=== RUN   TestQuiet\n    widget_test.go:5: just a log line\n--- PASS: TestQuiet (0.00s)\n")
	for run := range 3 {
		b.WriteString("=== RUN   TestWidget\n")
		for i := range 20 {
			fmt.Fprintf(&b, "    widget_test.go:12: widget %d has %d parts, want %d\n", i, i, 2*i)
		}
		if run == 0 {
			b.WriteString("    widget_test.go:30: lid missing\n        second line of it\n")
		}
		b.WriteString("--- FAIL: TestWidget (0.00s)\n")
	}
	b.WriteString("FAIL\nFAIL\texercise\t0.012s\n")
	got := checkText(failed(b.String()), shownLines, "ws/.conq/last-check.log", nil)
	same(t, got, `✗ failed: TestWidget

  Failing tests
    TestWidget
      widget_test.go:12  widget 0 has 0 parts, want 0
      … and 59 more like this
      widget_test.go:30  lid missing
                         second line of it

  (full output in ws/.conq/last-check.log)`)
	lacks(t, got, "widget 1 has", "TestQuiet", "just a log line", "(0.00s)", "FAIL\texercise", "=== RUN")
}

func TestCheckTextShowsTheFirstFewDistinctMessages(t *testing.T) {
	var b strings.Builder
	b.WriteString("=== RUN   TestWidget\n")
	for _, w := range []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "golf"} {
		fmt.Fprintf(&b, "    widget_test.go:9: %s is wrong\n", w)
	}
	b.WriteString("--- FAIL: TestWidget (0.00s)\n")
	got := checkText(failed(b.String()), shownLines, "", nil)
	has(t, got, "      widget_test.go:9  alpha is wrong\n", "echo", "\n      … and 3 more messages")
	lacks(t, got, "foxtrot", "golf")
}

// A test that fails only through its subtests isn't shown on its own;
// its subtests are.
func TestCheckTextShowsSubtests(t *testing.T) {
	out := `=== RUN   TestWidget
=== RUN   TestWidget/small
    widget_test.go:20: too small
--- FAIL: TestWidget/small (0.00s)
=== RUN   TestWidget/large
--- PASS: TestWidget/large (0.00s)
--- FAIL: TestWidget (0.00s)
FAIL
`
	got := checkText(failed(out), shownLines, "", nil)
	has(t, got, "\n  Failing tests\n    TestWidget/small\n      widget_test.go:20  too small")
	lacks(t, got, "    TestWidget\n", "large", "full output")
}

// Failing tests with several lines each are a blank line apart.
func TestCheckTextSpacesFailingTests(t *testing.T) {
	out := "=== RUN   TestA\n    a_test.go:1: wrong\n--- FAIL: TestA (0.00s)\n" +
		"=== RUN   TestB\n    b_test.go:22: also wrong\n--- FAIL: TestB (0.00s)\n"
	got := checkText(failed(out), shownLines, "", nil)
	has(t, got, "    TestA\n      a_test.go:1   wrong\n\n    TestB\n      b_test.go:22  also wrong")
}

const deadlockOutput = `=== RUN   TestWidget
panic: test timed out after 10s
	running tests:
		TestWidget (10s)

goroutine 31 [running]:
testing.(*M).startAlarm.func1()
	$GOROOT/src/testing/testing.go:2802 +0x605
created by time.goFunc
	$GOROOT/src/time/sleep.go:215 +0x45

goroutine 1 [chan receive]:
testing.(*T).Run(0xc0000b6008, {0x646a04, 0x8}, 0x6544a8)
	$GOROOT/src/testing/testing.go:2109 +0xb3e
main.main()
	_testmain.go:46 +0x165

goroutine 7 [sync.WaitGroup.Wait, 2 minutes]:
sync.runtime_SemacquireWaitGroup(0xc000009a40?, 0x53?)
	$GOROOT/src/runtime/sema.go:114 +0x2e
sync.(*WaitGroup).Wait(0xc0000181d0)
	$GOROOT/src/sync/waitgroup.go:206 +0xc5
exercise.TestWidget(0xc0000c4248)
	$TMP/widget_test.go:41 +0xfb
testing.tRunner(0xc0000b6248, 0x6544a8)
	$GOROOT/src/testing/testing.go:2036 +0x21d
created by testing.(*T).Run in goroutine 1
	$GOROOT/src/testing/testing.go:2101 +0xb13

goroutine 8 [chan send (durable), synctest bubble 1]:
exercise.(*Pool).feed(0xc0000c4248, {0xc000012345, 0x3, 0x4})
	$TMP/widget.go:17 +0x2e
created by exercise.NewPool in goroutine 7
	$TMP/widget.go:9 +0x45

goroutine 9 [chan send (durable), synctest bubble 1]:
exercise.(*Pool).feed(0xc0000c9999, {0xc000054321, 0x3, 0x4})
	$TMP/widget.go:17 +0x2e
created by exercise.NewPool in goroutine 7
	$TMP/widget.go:9 +0x45
FAIL	exercise	10.012s
`

// timedOut is the Outcome of a check whose tests ran out of time.
func timedOut(output string) *check.Outcome {
	return &check.Outcome{Output: fixture(output), FailedTests: []string{"TestWidget"},
		Deadlocked: true, TimedOut: "10s", Running: []string{"TestWidget"}}
}

// The timeout itself is in the summary, so the dump shows only the
// goroutines, one line per frame with the locations in a column.
func TestCheckTextTrimsGoroutineDumps(t *testing.T) {
	got := checkText(timedOut(deadlockOutput), shownLines, "ws/.conq/last-check.log", nil)
	same(t, got, `✗ TestWidget timed out after 10s: blocked, or too slow

  Goroutines still blocked
    goroutine 7 · sync.WaitGroup.Wait
      widget_test.go:41  TestWidget

    goroutine 8 · chan send · and 1 more like this
      widget.go:17       (*Pool).feed
      created by NewPool at widget.go:9

  (full output in ws/.conq/last-check.log)`)
	lacks(t, got, "0x", "goroutine 31", "goroutine 1 ", "goroutine 9", "_testmain", "testing.go", "sema.go",
		"durable", "bubble", "minutes", runtime.GOROOT(), "/tmp/", "exercise.", "running tests", "(10s)", "\t")
}

func TestCheckTextTrimsPanics(t *testing.T) {
	out := `=== RUN   TestWidget
--- FAIL: TestWidget (0.00s)
panic: assignment to entry in nil map [recovered]
	panic: widget gone [recovered, repanicked]

goroutine 7 [running]:
testing.tRunner.func1.2({0x615e20, 0x65d3f0})
	$GOROOT/src/testing/testing.go:1974 +0x419
panic({0x615e20?, 0x65d3f0?})
	$GOROOT/src/runtime/panic.go:860 +0x13a
exercise.Build(...)
	$TMP/widget.go:22
exercise.TestWidget(0xc0000b6488?)
	$TMP/widget_test.go:8 +0x48
FAIL	exercise	0.009s
`
	got := checkText(failed(out), shownLines, "", nil)
	same(t, got, `✗ failed: TestWidget

  Panic
    panic: assignment to entry in nil map
      panic: widget gone

    goroutine 7 · running
      widget.go:22      Build
      widget_test.go:8  TestWidget`)
	lacks(t, got, "recovered", "0x", "panic.go", "Failing tests")
}

const raceReport1 = `==================
WARNING: DATA RACE
Read at 0x00c0000a4010 by goroutine 10:
  exercise.(*Counter).Add()
      $TMP/widget.go:11 +0x24
  exercise.TestWidget.func1()
      $TMP/widget_test.go:15 +0x3c

Previous write at 0x00c0000a4010 by goroutine 9:
  exercise.(*Counter).Add()
      $TMP/widget.go:11 +0x3c

Goroutine 10 (running) created at:
  sync.(*WaitGroup).Go()
      $GOROOT/src/sync/waitgroup.go:238 +0x72
  testing.tRunner()
      $GOROOT/src/testing/testing.go:2036 +0x21c

Goroutine 9 (finished) created at:
  exercise.TestWidget()
      $TMP/widget_test.go:14 +0x72
==================
`

// raceOutput is two runs of a test, each with a data race report.
var raceOutput = "=== RUN   TestWidget\n" + raceReport1 + "    testing.go:1712: race detected during execution of test\n--- FAIL: TestWidget (0.00s)\n" +
	"=== RUN   TestWidget\n" + strings.ReplaceAll(raceReport1, "widget.go:11", "widget.go:12") +
	"    testing.go:1712: race detected during execution of test\n--- FAIL: TestWidget (0.00s)\nFAIL\n"

func TestCheckTextKeepsTheFirstDataRace(t *testing.T) {
	o := failed(raceOutput)
	o.Races = 2
	got := checkText(o, shownLines, "", nil)
	same(t, got, `✗ 2 problems
  • 2 data races
  • failed: TestWidget

  Data race
    Read by goroutine 10
      widget.go:11       (*Counter).Add
      widget_test.go:15  TestWidget.func1
    Previous write by goroutine 9
      widget.go:11       (*Counter).Add
    Goroutine 9 created at
      widget_test.go:14  TestWidget
    … and 1 more data race report`)
	lacks(t, got, "0x", "Goroutine 10", "waitgroup.go", "widget.go:12", "=====", "WARNING", "race detected")
}

func TestCheckTextCollapsesLeakedGoroutines(t *testing.T) {
	var b strings.Builder
	b.WriteString("PASS\ngoleak: Errors on successful test run: found unexpected goroutines:\n")
	for i := range 4 {
		sep := " "
		if i == 0 {
			sep = "["
		}
		fmt.Fprintf(&b, "%sGoroutine %d in state chan receive, with exercise.worker on top of the stack:\n", sep, 20+i)
		fmt.Fprintf(&b, "exercise.worker(0xc000%d)\n\t$TMP/widget.go:30 +0x1d\ncreated by exercise.Start in goroutine %d\n\t$TMP/widget.go:25 +0x9a\n", i, 10+i)
	}
	b.WriteString("]\nFAIL\texercise\t0.4s\n")
	o := &check.Outcome{Output: fixture(b.String()), Leaked: true, LeakCount: 4}
	got := checkText(o, shownLines, "", nil)
	same(t, got, `✗ 4 goroutines still running after the tests

  Goroutines left running
    goroutine 20 · chan receive · and 3 more like this
      widget.go:30  worker
      created by Start at widget.go:25`)
	lacks(t, got, "Goroutine 21", "]", "goleak")
}

// Each section is one blank line from the summary and from the next, in
// a fixed order; there are never two blank lines in a row.
func TestCheckTextSeparatesSections(t *testing.T) {
	out := "=== RUN   TestOther\n    other_test.go:3: wrong\n--- FAIL: TestOther (0.00s)\n" +
		"=== RUN   TestWidget\n" + raceReport1 + deadlockOutput[len("=== RUN   TestWidget\n"):] + "some stray line\n"
	o := timedOut(out)
	o.Races = 1
	o.FailedTests = append(o.FailedTests, "TestOther")
	got := checkText(o, 100, "", nil)
	has(t, got,
		"✗ 3 problems\n  • TestWidget timed out after 10s: blocked, or too slow\n  • 1 data race\n  • failed: TestOther\n\n  Failing tests\n",
		"      other_test.go:3  wrong\n\n  Data race\n    Read by goroutine 10\n",
		"      widget_test.go:14  TestWidget\n\n  Goroutines still blocked\n    goroutine 7 · ",
		"      created by NewPool at widget.go:9\n\n  Other output\n    some stray line")
	lacks(t, got, "\n\n\n", "\n \n")
}

// With a format, section labels are styled as elsewhere in the shell and
// long messages wrap at the measure, under their text.
func TestCheckTextWrapsAtTheMeasure(t *testing.T) {
	var f textFormat
	f.width.Store(61) // a measure of 60, less the indent
	long := strings.Repeat("the widget is wrong ", 6)
	out := "=== RUN   TestWidget\n    widget_test.go:9: " + long + "\n--- FAIL: TestWidget (0.00s)\n"
	o := failed(out)
	o.FailedTests = append(o.FailedTests, "TestOther")
	got := checkText(o, shownLines, "", &f)
	has(t, got, "\n  FAILING TESTS\n", "      widget_test.go:9  the widget is wrong",
		"\n                        wrong the widget")
	for _, l := range strings.Split(got, "\n") {
		if w := ansi.StringWidth(l); w > 60 {
			t.Errorf("line of %d columns: %q", w, l)
		}
	}
	// Without a measure, nothing wraps.
	got = checkText(o, shownLines, "", nil)
	has(t, got, "\n  Failing tests\n", "widget_test.go:9  "+strings.TrimSpace(long))
}

func TestCheckTextCapsLongOutput(t *testing.T) {
	var b strings.Builder
	for i := range 100 {
		fmt.Fprintf(&b, "=== RUN   TestCase%c%d\n    case_test.go:3: wrong\n--- FAIL: TestCase%c%d (0.00s)\n", 'A'+i%26, i, 'A'+i%26, i)
	}
	got := checkText(failed(b.String()), shownLines, "ws/.conq/last-check.log", nil)
	lines := strings.Split(got, "\n")
	// The summary and a blank line, then 40 lines: the label and 13 tests
	// three lines apiece, less the last blank line; then the note.
	if len(lines) != 2+shownLines-1+2 {
		t.Errorf("%d lines, want the summary, %d lines and a note:\n%s", len(lines), shownLines-1, got)
	}
	if lines[len(lines)-2] != "" || lines[len(lines)-3] == "" {
		t.Errorf("want one blank line before the note:\n%s", got)
	}
	// The other 87 tests, two lines each.
	if last := lines[len(lines)-1]; last != "  … 174 more lines in ws/.conq/last-check.log" {
		t.Errorf("last line = %q", last)
	}
}

func TestCheckTextKeepsCompileErrors(t *testing.T) {
	out := "# exercise\n./widget.go:3:2: undefined: frob\n./widget.go:4:2: x declared and not used\nFAIL\texercise [build failed]\n"
	o := &check.Outcome{Output: out, CompileError: out}
	got := checkText(o, shownLines, "ws/.conq/last-check.log", nil)
	same(t, got, "✗ build failed\n  # exercise\n  ./widget.go:3:2: undefined: frob\n  ./widget.go:4:2: x declared and not used")
}

func TestCheckTextPassed(t *testing.T) {
	o := &check.Outcome{Passed: true, Duration: 1200 * time.Millisecond}
	if got := checkText(o, shownLines, "ws/log", nil); got != "✓ all checks passed (1.2s)" {
		t.Errorf("got %q", got)
	}
}

func TestChecksRunning(t *testing.T) {
	for _, c := range []struct {
		st   check.Settings
		want string
	}{
		{check.Settings{CPU: "1,2,4", Count: 5, Timeout: 10 * time.Second}, "race detector, 5 runs each on 1, 2 and 4 CPUs, 10s limit"},
		{check.Settings{CPU: "1", Count: 1, Timeout: time.Minute}, "race detector, 1 run on 1 CPU, 1m0s limit"},
		{check.Settings{CPU: "2,8", Count: 3, Timeout: 5 * time.Second}, "race detector, 3 runs each on 2 and 8 CPUs, 5s limit"},
	} {
		if got := checksRunning(c.st); got != c.want {
			t.Errorf("checksRunning(%+v) = %q, want %q", c.st, got, c.want)
		}
	}
}

func TestDisplayPath(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got := displayPath(filepath.Join(wd, "ws", "log")); got != filepath.Join("ws", "log") {
		t.Errorf("under the working directory: %q", got)
	}
	if got := displayPath("/x"); got != "/x" {
		t.Errorf("absolute and shorter: %q", got)
	}
}
