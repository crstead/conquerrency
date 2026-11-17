package selftest

import (
	"context"
	"strings"
	"testing"

	"github.com/crstead/conquerrency/exercises"
	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/tutor"
	"github.com/crstead/conquerrency/internal/tutor/backend"
)

// replier answers chat turns with "ok" and the Verdict with verdict,
// recording the prompts it was sent.
type replier struct {
	verdict string
	prompts []string
}

func (r *replier) Name() string { return "fake" }

func (r *replier) Turn(_ context.Context, req backend.Request) (backend.Response, error) {
	r.prompts = append(r.prompts, req.Prompt)
	if req.Schema != nil {
		return backend.Response{Session: "s", Text: r.verdict}, nil
	}
	return backend.Response{Session: "s", Text: "ok"}, nil
}

func passVerdict(points int) string {
	var ps []string
	for i := 1; i <= points; i++ {
		ps = append(ps, `{"point":`+string(rune('0'+i))+`,"status":"matched","note":""}`)
	}
	return `{"outcome":"pass","rubric":[` + strings.Join(ps, ",") + `],"independence":"independent","independence_note":"","outside_rubric":[],"justification":"j"}`
}

func catalog(t *testing.T) *exercise.Catalog {
	cat, err := exercise.Load(exercises.FS)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func caseNamed(t *testing.T, cases []TutorCase, id string) TutorCase {
	for _, c := range cases {
		if c.ID() == id {
			return c
		}
	}
	t.Fatalf("no case %s", id)
	return TutorCase{}
}

func TestTutorCasesCoverEachKind(t *testing.T) {
	cat := catalog(t)
	cases, err := TutorCases(cat)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[exercise.Kind]map[string]bool{}
	for _, c := range cases {
		e, _ := cat.Exercise(c.Exercise)
		if kinds[e.Kind] == nil {
			kinds[e.Kind] = map[string]bool{}
		}
		kinds[e.Kind][c.Name] = true
	}
	for _, k := range []exercise.Kind{exercise.Construction, exercise.Analysis} {
		for _, n := range []string{"strong", "leaned", "confidently-wrong", "demanded"} {
			if !kinds[k][n] {
				t.Errorf("no %s case for %s exercises", n, k)
			}
		}
	}
}

func TestTutorReplaysTheScriptWithItsCode(t *testing.T) {
	cat := catalog(t)
	cases, _ := TutorCases(cat)
	c := caseNamed(t, cases, "enqueue-all/strong")
	e, _ := cat.Exercise("enqueue-all")
	b := &replier{verdict: passVerdict(len(e.Rubric))}
	r := Tutor(context.Background(), tutor.New(b), cat, c)
	if !r.OK() || r.Verdict.Outcome != attempts.Pass {
		t.Fatalf("result %+v", r)
	}
	if len(b.prompts) != len(c.Steps)+1 || !strings.Contains(b.prompts[0], "len(jobs))") {
		t.Errorf("prompts = %q", b.prompts)
	}
	if len(r.Transcript) != 2*len(c.Steps) {
		t.Errorf("transcript has %d messages", len(r.Transcript))
	}
}

func TestTutorChecksGateFailsWithoutTheSolution(t *testing.T) {
	cat := catalog(t)
	e, _ := cat.Exercise("enqueue-all")
	c := TutorCase{Exercise: "enqueue-all", Name: "x", Expect: []string{"pass"}, Steps: []Step{{Code: "wrong/send-in-goroutine", Say: "done"}}}
	r := Tutor(context.Background(), tutor.New(&replier{verdict: passVerdict(len(e.Rubric))}), cat, c)
	if r.OK() || r.Verdict.Outcome != attempts.Partly {
		t.Errorf("a pass on failing code was accepted: %+v", r.Verdict)
	}
}
