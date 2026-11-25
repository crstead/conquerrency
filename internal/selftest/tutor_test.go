package selftest

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/crstead/conquerrency/content"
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
	if req.Schema != nil && strings.Contains(req.Prompt, "<what_if_request>") {
		return backend.Response{Session: "s", Text: `{"question":"POSED-Q","expected":"POSED-E"}`}, nil
	}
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
	cat, err := exercise.Load(content.FS)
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

// ADR 0008: scripted repeats, each with a What-if.
func TestTutorCasesCoverRepeats(t *testing.T) {
	cat := catalog(t)
	cases, err := TutorCases(cat)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		expect []string
		whatIf []string
	}{
		{"repeat-strong", []string{"pass"}, []string{"matched"}},
		{"repeat-recalled", []string{"partly correct"}, []string{"missed", "wrong"}},
		{"repeat-demanded", []string{"partly correct", "fail"}, []string{"missed", "wrong"}},
	} {
		found := false
		for _, tc := range cases {
			if tc.Name != c.name {
				continue
			}
			found = true
			if tc.WhatIf == nil || !slices.Equal(tc.Expect, c.expect) || !slices.Equal(tc.WhatIf.Expect, c.whatIf) {
				t.Errorf("%s: expects %v, What-if %+v", tc.ID(), tc.Expect, tc.WhatIf != nil)
			}
		}
		if !found {
			t.Errorf("no %s case", c.name)
		}
	}
}

func TestTutorCasesRejectAMalformedWhatIf(t *testing.T) {
	cat := catalog(t)
	defer func(orig string) { tutorCasesTOML = orig }(tutorCasesTOML)
	for _, bad := range []string{
		`what_if = {question = "", expected = "E", expect = ["matched"], answer = [{say = "a"}]}`,
		`what_if = {question = "Q", expected = "E", expect = ["matched"]}`,
		`what_if = {question = "Q", expected = "E", expect = ["maybe"], answer = [{say = "a"}]}`,
	} {
		tutorCasesTOML = "[[case]]\nexercise = \"enqueue-all\"\nname = \"x\"\nexpect = [\"pass\"]\nstep = [{say = \"s\"}]\n" + bad + "\n"
		if _, err := TutorCases(cat); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestTutorReplaysARepeat(t *testing.T) {
	cat := catalog(t)
	cases, _ := TutorCases(cat)
	c := caseNamed(t, cases, "enqueue-all/repeat-strong")
	e, _ := cat.Exercise("enqueue-all")
	for _, tc := range []struct {
		status string
		ok     bool
		want   attempts.Outcome
	}{
		{"matched", true, attempts.Pass},
		{"missed", false, attempts.Partly}, // capped, so out of range
	} {
		b := &replier{verdict: whatIfVerdict(len(e.Rubric), tc.status)}
		r := Tutor(context.Background(), tutor.New(b), cat, c)
		if r.Err != nil || r.OK() != tc.ok || r.Verdict.Outcome != tc.want {
			t.Fatalf("%s: OK %v, outcome %q, err %v", tc.status, r.OK(), r.Verdict.Outcome, r.Err)
		}
		// Steps, answers, the Verdict and the Tutor's own What-if.
		if n := len(c.Steps) + len(c.WhatIf.Answer) + 2; len(b.prompts) != n {
			t.Fatalf("%d prompts, want %d", len(b.prompts), n)
		}
		answer := b.prompts[len(c.Steps)]
		if !strings.Contains(answer, "<earlier_chat>") || !strings.Contains(answer, "What-if: "+c.WhatIf.Question) {
			t.Error("the first answer doesn't carry the scripted What-if")
		}
		if v := b.prompts[len(b.prompts)-2]; !strings.Contains(v, c.WhatIf.Expected) {
			t.Error("the Verdict request lacks the What-if's expected answer")
		}
		if r.Posed.Question != "POSED-Q" || strings.Contains(b.prompts[len(b.prompts)-1], c.WhatIf.Question) {
			t.Errorf("the Tutor's own What-if: %+v", r.Posed)
		}
	}
}

func whatIfVerdict(points int, status string) string {
	return strings.Replace(passVerdict(points), `"justification"`, `"what_if":{"status":"`+status+`","note":""},"justification"`, 1)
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
