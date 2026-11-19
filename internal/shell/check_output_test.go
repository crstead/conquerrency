package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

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
	got := checkText(failed(b.String()), shownLines, "ws/.conq/last-check.log")

	lines := strings.Split(got, "\n")
	if lines[0] != "✗ failed: TestWidget" {
		t.Errorf("first line = %q, want the summary", lines[0])
	}
	has(t, got,
		"--- FAIL: TestWidget\n",
		"widget_test.go:12: widget 0 has 0 parts, want 0\n",
		"… and 59 more like this",
		"widget_test.go:30: lid missing\n          second line of it",
		"(full output in ws/.conq/last-check.log)")
	lacks(t, got, "widget 1 has", "TestQuiet", "just a log line", "(0.00s)", "FAIL\texercise", "=== RUN")
	if len(lines) > 10 {
		t.Errorf("%d lines, want a handful:\n%s", len(lines), got)
	}
}

func TestCheckTextShowsTheFirstFewDistinctMessages(t *testing.T) {
	var b strings.Builder
	b.WriteString("=== RUN   TestWidget\n")
	for _, w := range []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "golf"} {
		fmt.Fprintf(&b, "    widget_test.go:9: %s is wrong\n", w)
	}
	b.WriteString("--- FAIL: TestWidget (0.00s)\n")
	got := checkText(failed(b.String()), shownLines, "")
	has(t, got, "alpha", "echo", "… and 3 more messages")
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
	got := checkText(failed(out), shownLines, "")
	has(t, got, "--- FAIL: TestWidget/small\n      widget_test.go:20: too small")
	lacks(t, got, "--- FAIL: TestWidget\n", "large", "full output")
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

func TestCheckTextTrimsGoroutineDumps(t *testing.T) {
	got := checkText(failed(deadlockOutput), shownLines, "ws/.conq/last-check.log")
	has(t, got,
		"panic: test timed out after 10s",
		"TestWidget (10s)",
		"goroutine 7 [sync.WaitGroup.Wait]:\n  exercise.TestWidget(…)\n  \twidget_test.go:41\n",
		"goroutine 8 [chan send]:\n  exercise.(*Pool).feed(…)\n  \twidget.go:17\n  created by exercise.NewPool in goroutine 7\n  \twidget.go:9\n",
		"… and 1 more goroutine like this")
	lacks(t, got, "0x", "goroutine 31", "goroutine 1 ", "goroutine 9", "_testmain", "testing.go", "sema.go",
		"durable", "bubble", "minutes", runtime.GOROOT(), "/tmp/")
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
	got := checkText(failed(out), shownLines, "")
	has(t, got,
		"--- FAIL: TestWidget\n  panic: assignment to entry in nil map\n  \tpanic: widget gone\n",
		"goroutine 7 [running]:\n  exercise.Build(…)\n  \twidget.go:22\n  exercise.TestWidget(…)\n  \twidget_test.go:8")
	lacks(t, got, "recovered", "0x", "panic.go")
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

func TestCheckTextKeepsTheFirstDataRace(t *testing.T) {
	out := "=== RUN   TestWidget\n" + raceReport1 + "    testing.go:1712: race detected during execution of test\n--- FAIL: TestWidget (0.00s)\n" +
		"=== RUN   TestWidget\n" + strings.ReplaceAll(raceReport1, "widget.go:11", "widget.go:12") +
		"    testing.go:1712: race detected during execution of test\n--- FAIL: TestWidget (0.00s)\nFAIL\n"
	got := checkText(failed(out), shownLines, "")
	has(t, got,
		"WARNING: DATA RACE\n",
		"Read by goroutine 10:\n    exercise.(*Counter).Add()\n        widget.go:11\n    exercise.TestWidget.func1()\n        widget_test.go:15\n",
		"Previous write by goroutine 9:\n    exercise.(*Counter).Add()\n        widget.go:11\n",
		"Goroutine 9 (finished) created at:\n    exercise.TestWidget()\n        widget_test.go:14\n",
		"… and 1 more data race report")
	lacks(t, got, "0x", "Goroutine 10 (running)", "waitgroup.go", "widget.go:12", "=====")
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
	got := checkText(failed(b.String()), shownLines, "")
	has(t, got, "found unexpected goroutines:\n  goroutine 20 [chan receive]:\n  exercise.worker(…)\n  \twidget.go:30\n",
		"… and 3 more goroutines like this")
	lacks(t, got, "Goroutine 21", "\n  ]")
}

func TestCheckTextCapsLongOutput(t *testing.T) {
	var b strings.Builder
	for i := range 100 {
		fmt.Fprintf(&b, "=== RUN   TestCase%c%d\n    case_test.go:3: wrong\n--- FAIL: TestCase%c%d (0.00s)\n", 'A'+i%26, i, 'A'+i%26, i)
	}
	got := checkText(failed(b.String()), shownLines, "ws/.conq/last-check.log")
	lines := strings.Split(got, "\n")
	if len(lines) != shownLines+2 {
		t.Errorf("%d lines, want the summary, %d lines and a note", len(lines), shownLines)
	}
	if last := lines[len(lines)-1]; last != "  … 160 more lines in ws/.conq/last-check.log" {
		t.Errorf("last line = %q", last)
	}
}

func TestCheckTextKeepsCompileErrors(t *testing.T) {
	out := "# exercise\n./widget.go:3:2: undefined: frob\n./widget.go:4:2: x declared and not used\nFAIL\texercise [build failed]\n"
	o := &check.Outcome{Output: out, CompileError: out}
	got := checkText(o, shownLines, "ws/.conq/last-check.log")
	want := "✗ build failed\n  # exercise\n  ./widget.go:3:2: undefined: frob\n  ./widget.go:4:2: x declared and not used"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCheckTextPassed(t *testing.T) {
	o := &check.Outcome{Passed: true, Duration: 1200 * time.Millisecond}
	if got := checkText(o, shownLines, "ws/log"); got != "✓ all checks passed (1.2s)" {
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
