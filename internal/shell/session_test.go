package shell

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/crstead/conquerrency/exercises"
	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
)

var now = time.Date(2026, 11, 17, 9, 0, 0, 0, time.Local)

// seedCatalog loads just the two seed exercises from the real content, so
// tests don't depend on how much content exists.
func seedCatalog(t *testing.T) *exercise.Catalog {
	t.Helper()
	m := fstest.MapFS{}
	err := fs.WalkDir(exercises.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if p == "curriculum.toml" || strings.HasPrefix(p, "enqueue-all/") || strings.HasPrefix(p, "request-reply/") {
			data, err := fs.ReadFile(exercises.FS, p)
			m[p] = &fstest.MapFile{Data: data}
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	c, err := exercise.Load(m)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

type env struct {
	t    *testing.T
	cat  *exercise.Catalog
	root string
	log  *attempts.Log
	s    *Session
}

func newEnv(t *testing.T) *env {
	dir := t.TempDir()
	log, err := attempts.Open(filepath.Join(dir, "data", "attempts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, cat: seedCatalog(t), root: filepath.Join(dir, "workspace"), log: log}
	e.s = e.open()
	return e
}

func (e *env) open() *Session {
	s, err := NewSession(Options{
		Catalog: e.cat, Log: e.log, FlagsPath: filepath.Join(e.root, "..", "data", "flags.jsonl"),
		WorkspaceRoot: e.root, Now: func() time.Time { return now },
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return s
}

// do sends a line and returns the output.
func (e *env) do(line string) string {
	var b strings.Builder
	e.s.Handle(context.Background(), line, &b)
	return b.String()
}

func (e *env) must(line string, wants ...string) string {
	e.t.Helper()
	out := e.do(line)
	for _, w := range wants {
		if !strings.Contains(out, w) {
			e.t.Fatalf("%s: output lacks %q:\n%s", line, w, out)
		}
	}
	return out
}

func (e *env) attempts() []attempts.Attempt {
	all, err := e.log.All()
	if err != nil {
		e.t.Fatal(err)
	}
	return all
}

func TestNextCreatesWorkspaceAndSkipRemovesIt(t *testing.T) {
	e := newEnv(t)
	e.must("/next", "Enqueue every job up front", "New Concept")
	ws := filepath.Join(e.root, "enqueue-all")
	for _, f := range []string{"go.mod", "enqueue.go", "enqueue_test.go"} {
		if _, err := os.Stat(filepath.Join(ws, f)); err != nil {
			t.Errorf("workspace lacks %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(ws, "enqueue_hidden_test.go")); err == nil {
		t.Error("hidden tests leaked into the workspace")
	}
	e.must("/next", "still active")
	e.must("/skip", "no effect")
	if _, err := os.Stat(ws); !os.IsNotExist(err) {
		t.Error("workspace not deleted")
	}
	if a := e.attempts(); len(a) != 1 || a[0].Outcome != attempts.Skip {
		t.Fatalf("attempts = %+v", a)
	}
}

func TestAttemptResumesInNewSession(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.do("my reasoning so far")
	e.s = e.open()
	if p := e.s.Prompt(); p != "enqueue-all> " {
		t.Fatalf("prompt = %q, want the resumed exercise", p)
	}
	e.must("/show", "Enqueue every job up front")
	if !e.s.hasReasoning() {
		t.Error("chat transcript not resumed")
	}
}

func TestAnalysisSelfGradedPass(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.do("/skip") // enqueue-all; the Concept stays new, so request-reply is next
	e.must("/next", "Two requests, one reply channel")
	e.must("/run", "Give your answer in the chat first")
	e.must("/check", "for Construction exercises")
	e.do("Deadlock: server blocked on reply send, main on second request send. Buffer reply by 1.")
	e.must("/run", "all goroutines are asleep")
	e.must("/verdict", "Expected answer", "Rubric:", "[p]ass")
	e.must("x", "Your Verdict")
	e.must("p", "Recorded: pass", "Box 2")
	a := e.attempts()
	last := a[len(a)-1]
	if last.Exercise != "request-reply" || last.Outcome != attempts.Pass || !last.SelfGraded || len(last.Transcript) != 1 {
		t.Fatalf("recorded %+v", last)
	}
	if e.s.active != nil {
		t.Error("attempt still active")
	}
}

func TestConstructionPassNeedsPassingChecksAndReasoning(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.must("/check", "✗", "deadlock")
	e.must("/verdict", "best possible Verdict is partly correct", "[c] partly correct")
	e.must("p", "Pass isn't available")
	e.must("/cancel", "Back to the exercise")

	// Fix the code the way the Reference solution does, and explain.
	ex, _ := e.cat.Exercise("enqueue-all")
	ws := filepath.Join(e.root, "enqueue-all")
	if err := os.WriteFile(filepath.Join(ws, "enqueue.go"), ex.Solution["enqueue.go"], 0o644); err != nil {
		t.Fatal(err)
	}
	e.do("An unbuffered send blocks until a receiver is ready; buffer len(jobs).")
	e.must("/verdict", "✓ all checks passed", "[p]ass")
	e.must("p", "Reference solution", "Recorded: pass")
	last := e.attempts()[0]
	if last.Outcome != attempts.Pass || !strings.Contains(last.FinalCode["enqueue.go"], "len(jobs)") {
		t.Fatalf("recorded %+v", last)
	}
}

func TestGiveUpShowsSolutionAndCountsAsFail(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.must("/giveup", "Reference solution", "make(chan string, len(jobs))", "Box 1")
	if a := e.attempts(); a[0].Outcome != attempts.GiveUp || a[0].SelfGraded {
		t.Fatalf("recorded %+v", a[0])
	}
}

func TestPracticeAndStats(t *testing.T) {
	e := newEnv(t)
	e.must("/practice nothing-like-this", "No Topic or Concept matches")
	e.must("/practice channels", "Enqueue every job up front")
	e.must("/flag the prompt is ambiguous", "Flagged")
	e.do("/giveup")
	e.must("/stats", "Box 1: Buffered vs unbuffered blocking", "Not started: 5 of 6", "Weakest Concepts")
	data, err := os.ReadFile(filepath.Join(e.root, "..", "data", "flags.jsonl"))
	if err != nil || !strings.Contains(string(data), "ambiguous") {
		t.Fatalf("flags: %s %v", data, err)
	}
}
