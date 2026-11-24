// Package selftest verifies exercises and Drills by running them (ADR 0003):
// Reference solutions and Canonical versions pass, starters and known wrong
// fixes fail, and every claimed race, leak and deadlock really happens, on
// every run.
package selftest

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/exercise"
)

// DefaultRuns is how many separate check runs each verification needs to
// succeed on. Each run is itself many test runs (the exercise's -cpu and
// -count settings), so this proves a buggy starter fails reliably.
const DefaultRuns = 3

// Result is the verification result of one exercise.
type Result struct {
	ID       string
	Problems []string
	Duration time.Duration
}

// OK reports whether the exercise verified cleanly.
func (r Result) OK() bool { return len(r.Problems) == 0 }

// runner and programRunner are check.Run and check.RunProgram,
// replaceable in tests.
var (
	runner        = check.Run
	programRunner = check.RunProgram
)

// verifier runs files under the checks and records problems in a Result.
type verifier struct {
	ctx      context.Context
	runs     int
	settings check.Settings
	r        *Result
}

func (v verifier) problem(format string, args ...any) {
	v.r.Problems = append(v.r.Problems, fmt.Sprintf(format, args...))
}

// expect runs files `runs` times; wantPass selects whether every run must
// pass or must fail, and every claim must show up on every run.
func (v verifier) expect(label string, files check.Files, wantPass bool, claims []check.Problem) {
	ctx, runs, problem := v.ctx, v.runs, v.problem
	for i := 1; i <= runs; i++ {
		o, err := runner(ctx, files, v.settings)
		if err != nil {
			problem("%s: run %d: %v", label, i, err)
			return
		}
		if o.CompileError != "" {
			problem("%s doesn't build:\n%s", label, o.CompileError)
			return
		}
		if wantPass && !o.Passed {
			problem("%s should pass but run %d/%d failed: %s\n%s", label, i, runs, o.Summary(), o.Output)
			return
		}
		if !wantPass && o.Passed {
			problem("%s should fail but run %d/%d passed", label, i, runs)
			return
		}
		for _, c := range claims {
			if !o.Has(c) {
				problem("%s: claimed %s didn't happen on run %d/%d (got: %s)", label, c, i, runs, o.Summary())
				return
			}
		}
	}
}

// Exercise verifies one exercise with the given number of runs.
func Exercise(ctx context.Context, e *exercise.Exercise, runs int) Result {
	start := time.Now()
	r := Result{ID: e.ID}
	v := verifier{ctx: ctx, runs: runs, settings: e.Settings, r: &r}
	expect, problem := v.expect, v.problem

	switch e.Kind {
	case exercise.Construction:
		hidden := e.Tests
		expect("starter", check.Merge(e.Starter, hidden), false, e.Claims)
		expect("Reference solution", check.Merge(e.ReferenceFiles(), hidden), true, nil)
		for _, name := range slices.Sorted(maps.Keys(e.Wrong)) {
			expect("wrong fix "+name, check.Merge(e.Starter, e.Wrong[name], hidden), false, nil)
		}
	case exercise.Analysis:
		if len(e.Probe) > 0 {
			expect("subject", check.Merge(e.Subject, e.Probe), len(e.Claims) == 0, e.Claims)
		} else if err := check.Build(ctx, e.Subject); err != nil {
			problem("subject doesn't build: %v", err)
		}
		if e.Output != "" {
			var buf bytes.Buffer
			err := programRunner(ctx, e.Subject, false, e.Settings.Timeout, &buf)
			if err != nil || buf.String() != e.Output {
				problem("subject output = %q (err %v), want %q", buf.String(), err, e.Output)
			}
		}
	}
	r.Duration = time.Since(start)
	return r
}

// Drill verifies one Drill with the given number of runs: the starter fails
// the hidden tests (it must still build) and the Canonical version passes.
// Its Result ID is "drill/<id>".
func Drill(ctx context.Context, k *exercise.Drill, runs int) Result {
	start := time.Now()
	r := Result{ID: "drill/" + k.ID}
	v := verifier{ctx: ctx, runs: runs, settings: k.Settings, r: &r}
	v.expect("starter", check.Merge(k.Starter, k.Tests), false, nil)
	v.expect("Canonical version", check.Merge(k.CanonicalFiles(), k.Tests), true, nil)
	r.Duration = time.Since(start)
	return r
}
