package check

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

var fast = Settings{CPU: "1,4", Count: 2, Timeout: 5 * time.Second}

func TestPartsAndSummary(t *testing.T) {
	o := &Outcome{TimedOut: "10s", Running: []string{"TestWidget"}, Deadlocked: true, Races: 1,
		FailedTests: []string{"TestWidget", "TestOther"}}
	want := []string{"TestWidget timed out after 10s: blocked, or too slow", "1 data race", "failed: TestOther"}
	if got := o.Parts(); !slices.Equal(got, want) {
		t.Errorf("Parts() = %q, want %q", got, want)
	}
	if got := o.Summary(); got != strings.Join(want, "; ") {
		t.Errorf("Summary() = %q", got)
	}
	if got := (&Outcome{CompileError: "x"}).Parts(); !slices.Equal(got, []string{"build failed"}) {
		t.Errorf("compile error: Parts() = %q", got)
	}
	if got := (&Outcome{}).Parts(); !slices.Equal(got, []string{"tests failed"}) {
		t.Errorf("no detail: Parts() = %q", got)
	}
}

func pkg(code, test string) Files {
	return Files{
		"p.go":      []byte("package p\n\n" + code),
		"p_test.go": []byte("package p\n\n" + test),
	}
}

func run(t *testing.T, files Files, s Settings) *Outcome {
	t.Helper()
	o, err := Run(context.Background(), files, s)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestPasses(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`func Add(a, b int) int { return a + b }`, `
import "testing"
func TestAdd(t *testing.T) { if Add(1, 2) != 3 { t.Fatal("wrong") } }`), fast)
	if !o.Passed {
		t.Fatalf("want pass, got %s\n%s", o.Summary(), o.Output)
	}
}

func TestFailedTest(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`func Add(a, b int) int { return a - b }`, `
import "testing"
func TestAdd(t *testing.T) { if Add(1, 2) != 3 { t.Fatal("wrong") } }`), fast)
	if o.Passed || len(o.FailedTests) != 1 || o.FailedTests[0] != "TestAdd" {
		t.Fatalf("want TestAdd failed, got %+v", o.FailedTests)
	}
}

func TestCompileError(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`func Add(a, b int) int { return a + }`, `
import "testing"
func TestAdd(t *testing.T) {}`), fast)
	if o.Passed || o.CompileError == "" {
		t.Fatalf("want compile error, got %s\n%s", o.Summary(), o.Output)
	}
}

func TestRace(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`
import "sync"
func Count() int {
	n := 0
	var wg sync.WaitGroup
	for range 4 { wg.Go(func() { n++ }) }
	wg.Wait()
	return n
}`, `
import "testing"
func TestCount(t *testing.T) { Count() }`), fast)
	if o.Passed || !o.Has(Race) {
		t.Fatalf("want race, got %s\n%s", o.Summary(), o.Output)
	}
	if got := o.Summary(); !strings.Contains(got, "data race") || strings.Contains(got, "report(s)") {
		t.Errorf("summary = %q", got)
	}
}

func TestLeak(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`
func First() int {
	ch := make(chan int)
	go func() { ch <- 1 }()
	go func() { ch <- 2 }()
	return <-ch
}`, `
import "testing"
func TestFirst(t *testing.T) { First() }`), fast)
	if o.Passed || !o.Has(Leak) {
		t.Fatalf("want leak, got %s\n%s", o.Summary(), o.Output)
	}
	// Each of the 4 runs (2 CPUs × count 2) leaves one behind.
	if got := o.Summary(); got != "4 goroutines still running after the tests" {
		t.Errorf("summary = %q", got)
	}
}

func TestDeadlockTimeout(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`func Block() { make(chan int) <- 1 }`, `
import "testing"
func TestBlock(t *testing.T) { Block() }`), Settings{CPU: "1", Count: 1, Timeout: time.Second})
	if o.Passed || !o.Has(Deadlock) {
		t.Fatalf("want deadlock, got %s\n%s", o.Summary(), o.Output)
	}
	if got := o.Summary(); got != "TestBlock timed out after 1s: blocked, or too slow" {
		t.Errorf("summary = %q", got)
	}
}

func TestDeadlockSynctest(t *testing.T) {
	t.Parallel()
	start := time.Now()
	o := run(t, pkg(`func Block() { make(chan int) <- 1 }`, `
import ("testing"; "testing/synctest")
func TestBlock(t *testing.T) { synctest.Test(t, func(t *testing.T) { Block() }) }`), fast)
	if o.Passed || !o.Has(Deadlock) {
		t.Fatalf("want deadlock, got %s\n%s", o.Summary(), o.Output)
	}
	if time.Since(start) > 4*time.Second {
		t.Errorf("synctest deadlock should be detected without waiting for the timeout")
	}
	if got := o.Summary(); !strings.HasPrefix(got, "deadlock in TestBlock: every goroutine in the synctest bubble is blocked") {
		t.Errorf("summary = %q", got)
	}
}

func TestErrgroupIsVendored(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`
import "golang.org/x/sync/errgroup"
func Run() error {
	var g errgroup.Group
	g.Go(func() error { return nil })
	return g.Wait()
}`, `
import "testing"
func TestRun(t *testing.T) { if err := Run(); err != nil { t.Fatal(err) } }`), fast)
	if !o.Passed {
		t.Fatalf("want pass, got %s\n%s", o.Summary(), o.Output)
	}
}

func TestRunProgram(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := RunProgram(context.Background(), Files{
		"main.go": []byte("package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"hi\") }\n"),
	}, true, time.Minute, &buf)
	if err != nil || strings.TrimSpace(buf.String()) != "hi" {
		t.Fatalf("err=%v output=%q", err, buf.String())
	}
}

func TestPanicIsNamed(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`func Set() { var m map[string]int; m["a"] = 1 }`, `
import "testing"
func TestSet(t *testing.T) { Set() }`), fast)
	if got := o.Summary(); got != "TestSet panicked: assignment to entry in nil map" {
		t.Errorf("summary = %q", got)
	}
}

func program(src string) Files {
	return Files{"main.go": []byte("package main\n\n" + src)}
}

func TestRunProgramStoppedShowsWhereItWas(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	err := RunProgram(context.Background(), program(`func main() { c := make(chan int); go func() { <-c }(); select {} }`), true, 2*time.Second, &b)
	if !errors.Is(err, ErrStillRunning) {
		t.Fatalf("err = %v", err)
	}
	if out := b.String(); !strings.Contains(out, "[chan receive]") || !strings.Contains(out, "main.go:") {
		t.Errorf("no goroutine dump:\n%s", out)
	}
}

func TestRunProgramBuildError(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	if err := RunProgram(context.Background(), program(`func main() { x := 1 }`), false, 5*time.Second, &b); !errors.Is(err, ErrBuild) {
		t.Fatalf("err = %v", err)
	}
}
