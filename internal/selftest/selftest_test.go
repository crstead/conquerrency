package selftest

import (
	"context"
	"strings"
	"testing"

	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/exercise"
)

// fakeRunner returns outcomes by looking at a marker file, and on the given
// call number (1-based) flips the result to simulate a flaky bug.
func fakeRunner(t *testing.T, starter, reference check.Outcome, flakyStarterRun int) {
	calls := 0
	orig := runner
	t.Cleanup(func() { runner = orig })
	runner = func(_ context.Context, files check.Files, _ check.Settings) (*check.Outcome, error) {
		if _, ok := files["solved"]; ok {
			o := reference
			return &o, nil
		}
		calls++
		o := starter
		if calls == flakyStarterRun {
			o = check.Outcome{Passed: true}
		}
		return &o, nil
	}
}

func construction(claims ...check.Problem) *exercise.Exercise {
	e := &exercise.Exercise{Claims: claims}
	e.ID, e.Kind = "ex", exercise.Construction
	e.Starter = check.Files{"x.go": nil}
	e.Solution = check.Files{"solved": nil}
	return e
}

func TestConstruction(t *testing.T) {
	deadlocked := check.Outcome{Deadlocked: true}
	passed := check.Outcome{Passed: true}
	tests := []struct {
		name      string
		claims    []check.Problem
		starter   check.Outcome
		reference check.Outcome
		flaky     int
		want      string // substring of the problem, or "" for OK
	}{
		{"ok", []check.Problem{check.Deadlock}, deadlocked, passed, 0, ""},
		{"starter passes", nil, passed, passed, 0, "should fail"},
		{"flaky starter", nil, deadlocked, passed, 2, "run 2/3 passed"},
		{"claim missing", []check.Problem{check.Race}, deadlocked, passed, 0, "claimed race didn't happen"},
		{"reference fails", nil, deadlocked, deadlocked, 0, "Reference solution should pass"},
		{"starter doesn't build", nil, check.Outcome{CompileError: "boom"}, passed, 0, "doesn't build"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeRunner(t, tt.starter, tt.reference, tt.flaky)
			r := Exercise(context.Background(), construction(tt.claims...), 3)
			got := strings.Join(r.Problems, "\n")
			if tt.want == "" && !r.OK() {
				t.Fatalf("want OK, got %s", got)
			}
			if tt.want != "" && !strings.Contains(got, tt.want) {
				t.Fatalf("want %q, got %q", tt.want, got)
			}
		})
	}
}

func TestDrill(t *testing.T) {
	failed := check.Outcome{FailedTests: []string{"TestX"}}
	passed := check.Outcome{Passed: true}
	k := &exercise.Drill{Starter: check.Files{"x.go": nil}, Canonical: check.Files{"solved": nil}}
	k.ID = "kt"
	for _, tt := range []struct {
		name               string
		starter, canonical check.Outcome
		want               string
	}{
		{"ok", failed, passed, ""},
		{"starter passes", passed, passed, "starter should fail"},
		{"canonical fails", failed, failed, "Canonical version should pass"},
		{"starter doesn't build", check.Outcome{CompileError: "boom"}, passed, "starter doesn't build"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fakeRunner(t, tt.starter, tt.canonical, 0)
			r := Drill(context.Background(), k, 3)
			got := strings.Join(r.Problems, "\n")
			if r.ID != "drill/kt" {
				t.Errorf("ID = %q", r.ID)
			}
			if tt.want == "" && !r.OK() || tt.want != "" && !strings.Contains(got, tt.want) {
				t.Fatalf("want %q, got %q", tt.want, got)
			}
		})
	}
}
