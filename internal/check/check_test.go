package check

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

var fast = Settings{CPU: "1,4", Count: 2, Timeout: 5 * time.Second}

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
}

func TestDeadlockTimeout(t *testing.T) {
	t.Parallel()
	o := run(t, pkg(`func Block() { make(chan int) <- 1 }`, `
import "testing"
func TestBlock(t *testing.T) { Block() }`), Settings{CPU: "1", Count: 1, Timeout: time.Second})
	if o.Passed || !o.Has(Deadlock) {
		t.Fatalf("want deadlock, got %s\n%s", o.Summary(), o.Output)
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
