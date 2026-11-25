package tutor

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/tutor/backend"
)

// fake is a scripted Backend that records every request.
type fake struct {
	name    string
	reqs    []backend.Request
	replies []string
	fail    func(backend.Request) error
}

func (f *fake) Name() string { return f.name }

func (f *fake) Turn(_ context.Context, r backend.Request) (backend.Response, error) {
	f.reqs = append(f.reqs, r)
	if f.fail != nil {
		if err := f.fail(r); err != nil {
			return backend.Response{}, err
		}
	}
	if len(f.replies) == 0 {
		return backend.Response{}, errors.New("no reply scripted")
	}
	text := f.replies[0]
	f.replies = f.replies[1:]
	sess := r.Session
	if sess == "" {
		sess = "s" + string(rune('0'+len(f.reqs)))
	}
	return backend.Response{Session: sess, Text: text}, nil
}

func (f *fake) last() backend.Request { return f.reqs[len(f.reqs)-1] }

func testExercise() *exercise.Exercise {
	e := &exercise.Exercise{
		Prompt:      "Make Enqueue return without blocking.",
		Explanation: "An unbuffered send blocks.\n\n## Rubric\n\n1. Unbuffered sends block.\n2. Buffer len(jobs).",
		Rubric:      []string{"Unbuffered sends block.", "Buffer len(jobs)."},
		Starter:     check.Files{"enqueue.go": []byte("package enqueue // STARTER")},
		Solution:    check.Files{"enqueue.go": []byte("package enqueue // SOLUTION")},
		Tests:       check.Files{"enqueue_hidden_test.go": []byte("package enqueue // HIDDEN")},
	}
	e.ID, e.Title, e.Kind, e.Concept, e.Difficulty = "enqueue-all", "Enqueue every job up front", exercise.Construction, "buffered-vs-unbuffered", 1
	return e
}

func input(code string) Input {
	return Input{Exercise: testExercise(), ConceptTitle: "Buffered vs unbuffered blocking", Code: check.Files{"enqueue.go": []byte(code)}}
}

func TestSayStartsConversationWithExerciseInContext(t *testing.T) {
	f := &fake{name: "codex", replies: []string{"What does an unbuffered send wait for?"}}
	tu := New(f)
	var c Conversation
	reply, err := tu.Say(context.Background(), &c, input("package enqueue // MINE"), "Why does it hang?")
	if err != nil {
		t.Fatal(err)
	}
	if reply != "What does an unbuffered send wait for?" {
		t.Errorf("reply = %q", reply)
	}
	r := f.last()
	for _, want := range []string{"Enqueue every job up front", "Buffered vs unbuffered blocking", "// STARTER", "// SOLUTION", "// HIDDEN", "Buffer len(jobs)."} {
		if !strings.Contains(r.System, want) {
			t.Errorf("system prompt lacks %q", want)
		}
	}
	for _, want := range []string{"// MINE", "Why does it hang?"} {
		if !strings.Contains(r.Prompt, want) {
			t.Errorf("prompt lacks %q:\n%s", want, r.Prompt)
		}
	}
	if r.Session != "" || c.Session == "" || c.Backend != "codex" {
		t.Errorf("request session %q, conversation %+v", r.Session, c)
	}
}

func TestSaySendsCodeAndChecksOnlyWhenTheyChange(t *testing.T) {
	f := &fake{name: "codex", replies: []string{"a", "b", "c"}}
	tu := New(f)
	var c Conversation
	ctx := context.Background()
	tu.Say(ctx, &c, input("package enqueue // V1"), "first")
	tu.Say(ctx, &c, input("package enqueue // V1"), "second")
	if r := f.last(); strings.Contains(r.Prompt, "// V1") || r.Session != c.Session {
		t.Errorf("unchanged code resent, or session not continued:\n%+v", r)
	}
	in := input("package enqueue // V2")
	in.Check = "✗ 1 test failed: deadlock"
	tu.Say(ctx, &c, in, "third")
	if r := f.last(); !strings.Contains(r.Prompt, "// V2") || !strings.Contains(r.Prompt, "deadlock") {
		t.Errorf("changed code or new check result not sent:\n%s", r.Prompt)
	}
}

func TestSayStartsAFreshConversationWhenResumeFails(t *testing.T) {
	f := &fake{name: "claude", replies: []string{"fresh reply"}}
	f.fail = func(r backend.Request) error {
		if r.Session != "" {
			return errors.New("no such session")
		}
		return nil
	}
	tu := New(f)
	c := Conversation{Backend: "claude", Session: "gone", Code: hash("whatever")}
	in := input("package enqueue // MINE")
	in.Transcript = []attempts.Message{{Role: "learner", Text: "earlier question"}, {Role: "tutor", Text: "earlier answer"}}
	reply, err := tu.Say(context.Background(), &c, in, "next question")
	if err != nil || reply != "fresh reply" {
		t.Fatalf("reply %q, err %v", reply, err)
	}
	r := f.last()
	for _, want := range []string{"earlier question", "earlier answer", "// MINE", "next question"} {
		if !strings.Contains(r.Prompt, want) {
			t.Errorf("fresh prompt lacks %q", want)
		}
	}
}

func TestSayStartsOverWhenTheBackendChanged(t *testing.T) {
	f := &fake{name: "claude", replies: []string{"ok"}}
	c := Conversation{Backend: "codex", Session: "codex-thread"}
	New(f).Say(context.Background(), &c, input("x"), "hi")
	if f.last().Session != "" || c.Backend != "claude" {
		t.Errorf("reused another backend's session: %+v", f.last())
	}
}

const verdictJSON = `{"outcome":"pass","rubric":[{"point":1,"status":"matched","note":"Said it."},{"point":2,"status":"matched","note":"Did it."}],"independence":"independent","independence_note":"All yours.","outside_rubric":[],"justification":"Well reasoned."}`

func TestVerdictParsesSchemaReply(t *testing.T) {
	f := &fake{name: "codex", replies: []string{verdictJSON}}
	var c Conversation
	v, err := New(f).Verdict(context.Background(), &c, input("x"), Gates{ChecksPass: true, Reasoned: true})
	if err != nil {
		t.Fatal(err)
	}
	if v.Outcome != attempts.Pass || v.Independence != "independent" || len(v.Rubric) != 2 || v.Justification != "Well reasoned." {
		t.Errorf("verdict = %+v", v)
	}
	if r := f.last(); len(r.Schema) == 0 || !strings.Contains(r.Prompt, "2. Buffer len(jobs).") {
		t.Errorf("verdict request lacks schema or Rubric:\n%s", r.Prompt)
	}
}

func TestVerdictGatesCapTheOutcome(t *testing.T) {
	for _, tc := range []struct {
		name  string
		gates Gates
		reply string
		want  attempts.Outcome
	}{
		{"checks fail", Gates{ChecksPass: false, Reasoned: true}, verdictJSON, attempts.Partly},
		{"no reasoning", Gates{ChecksPass: true, Reasoned: false}, verdictJSON, attempts.Partly},
		{"tutor-led", Gates{ChecksPass: true, Reasoned: true}, strings.Replace(verdictJSON, `"independent"`, `"tutor-led"`, 1), attempts.Fail},
		{"wrong point", Gates{ChecksPass: true, Reasoned: true}, strings.Replace(verdictJSON, `"status":"matched","note":"Did`, `"status":"wrong","note":"Did`, 1), attempts.Fail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fake{name: "codex", replies: []string{tc.reply}}
			var c Conversation
			v, err := New(f).Verdict(context.Background(), &c, input("x"), tc.gates)
			if err != nil {
				t.Fatal(err)
			}
			if v.Outcome != tc.want || len(v.Capped) == 0 {
				t.Errorf("outcome %q (capped %v), want %q", v.Outcome, v.Capped, tc.want)
			}
		})
	}
}

func TestVerdictRejectsRubricMismatch(t *testing.T) {
	bad := `{"outcome":"pass","rubric":[{"point":1,"status":"matched","note":""}],"independence":"independent","independence_note":"","outside_rubric":[],"justification":""}`
	f := &fake{name: "codex", replies: []string{bad, "not json"}}
	var c Conversation
	tu := New(f)
	if _, err := tu.Verdict(context.Background(), &c, input("x"), Gates{true, true}); err == nil {
		t.Error("accepted a Verdict covering 1 of 2 Rubric points")
	}
	if _, err := tu.Verdict(context.Background(), &c, input("x"), Gates{true, true}); err == nil {
		t.Error("accepted a non-JSON Verdict")
	}
}

func TestSayDuringADrillRep(t *testing.T) {
	f := &fake{name: "claude", replies: []string{"Where does Add go?"}}
	k := &exercise.Drill{
		Spec:      "Write RunAll.",
		Notes:     "Add before go.",
		Starter:   check.Files{"runall.go": []byte("package runall // STUB")},
		Canonical: check.Files{"runall.go": []byte("package runall // CANONICAL")},
		Tests:     check.Files{"runall_hidden_test.go": []byte("package runall // HIDDEN")},
	}
	k.ID, k.Title = "wait-for-all", "Start N goroutines and wait"
	in := Input{Drill: k, ConceptTitle: "WaitGroup fan-in with close", Code: check.Files{"runall.go": []byte("package runall // MINE")}}
	var c Conversation
	if _, err := New(f).Say(context.Background(), &c, in, "help"); err != nil {
		t.Fatal(err)
	}
	r := f.last()
	for _, want := range []string{"Drill", "Start N goroutines and wait", "WaitGroup fan-in with close", "Write RunAll.", "// STUB", "// CANONICAL", "Add before go.", "// HIDDEN", "unless the learner asks for it outright"} {
		if !strings.Contains(r.System, want) {
			t.Errorf("system prompt lacks %q", want)
		}
	}
	if !strings.Contains(r.Prompt, "// MINE") {
		t.Errorf("prompt lacks the learner's code:\n%s", r.Prompt)
	}
}

func TestSystemPromptHidesTheConceptOnAReview(t *testing.T) {
	f := &fake{name: "codex", replies: []string{"a", "b"}}
	var c Conversation
	New(f).Say(context.Background(), &c, input("x"), "hi")
	if strings.Contains(f.last().System, "Do not name the Concept") {
		t.Error("a first Attempt is told to hide its Concept")
	}
	in := input("x")
	in.HideConcept = true
	c = Conversation{}
	New(f).Say(context.Background(), &c, in, "hi")
	if s := f.last().System; !strings.Contains(s, "Do not name the Concept") || !strings.Contains(s, "until the Verdict") {
		t.Errorf("a hidden Review's system prompt doesn't hide the Concept:\n%s", s)
	}
}

func TestSystemPromptOnARepeatDescribesTheWhatIf(t *testing.T) {
	f := &fake{name: "codex", replies: []string{"a", "b"}}
	var c Conversation
	New(f).Say(context.Background(), &c, input("x"), "hi")
	if strings.Contains(f.last().System, "What-if") {
		t.Error("a first Attempt's system prompt mentions a What-if")
	}
	in := input("x")
	in.Repeat = true
	c = Conversation{}
	New(f).Say(context.Background(), &c, in, "hi")
	if s := f.last().System; !strings.Contains(s, "What-if") || !strings.Contains(s, "one thing") {
		t.Errorf("a repeat's system prompt lacks the What-if:\n%s", s)
	}
}

func TestWhatIfAsksWithASchemaAndParses(t *testing.T) {
	f := &fake{name: "codex", replies: []string{`{"question":"Q?","expected":"E."}`}}
	var c Conversation
	in := input("x")
	in.Repeat = true
	w, err := New(f).WhatIf(context.Background(), &c, in)
	if err != nil {
		t.Fatal(err)
	}
	if w.Question != "Q?" || w.Expected != "E." {
		t.Errorf("What-if = %+v", w)
	}
	if r := f.last(); len(r.Schema) == 0 || !strings.Contains(r.Prompt, "<what_if_request>") {
		t.Errorf("What-if request lacks schema or tag:\n%s", r.Prompt)
	}
}

func TestWhatIfRejectsAnEmptyQuestion(t *testing.T) {
	f := &fake{name: "codex", replies: []string{`{"question":" ","expected":"E."}`, `{"question":"Q?","expected":""}`, "nope"}}
	var c Conversation
	tu := New(f)
	for range 3 {
		if _, err := tu.WhatIf(context.Background(), &c, input("x")); err == nil {
			t.Error("accepted a malformed What-if")
		}
	}
}

func TestSayWhenAWhatIfIsOwed(t *testing.T) {
	f := &fake{name: "codex", replies: []string{"a", "b"}}
	var c Conversation
	in := input("x")
	in.Repeat, in.WhatIfOwed = true, true
	New(f).Say(context.Background(), &c, in, "my reasoning")
	if p := f.last().Prompt; !strings.Contains(p, "<what_if_owed>") {
		t.Errorf("an owed What-if isn't asked for:\n%s", p)
	}
	in.WhatIfOwed = false
	New(f).Say(context.Background(), &c, in, "more")
	if strings.Contains(f.last().Prompt, "<what_if_owed>") {
		t.Error("a What-if asked for when none is owed")
	}
}

func TestSplitWhatIf(t *testing.T) {
	text, w := SplitWhatIf("Right so far.\n\n<what_if>What if Q?</what_if>\n<what_if_expected>E.</what_if_expected>")
	if text != "Right so far." || w == nil || w.Question != "What if Q?" || w.Expected != "E." {
		t.Errorf("split = %q, %+v", text, w)
	}
	if text, w := SplitWhatIf("Just a reply."); text != "Just a reply." || w != nil {
		t.Errorf("a plain reply split into %q, %+v", text, w)
	}
	if _, w := SplitWhatIf("<what_if> </what_if>"); w != nil {
		t.Errorf("an empty What-if was accepted: %+v", w)
	}
}

func whatIfVerdict(status string) string {
	return strings.Replace(verdictJSON, `"justification"`, `"what_if":{"status":"`+status+`","note":"n"},"justification"`, 1)
}

func TestVerdictJudgesTheWhatIf(t *testing.T) {
	for _, tc := range []struct {
		status string
		want   attempts.Outcome
	}{
		{"matched", attempts.Pass},
		{"missed", attempts.Partly},
		{"wrong", attempts.Partly}, // capped at partly, not failed
	} {
		t.Run(tc.status, func(t *testing.T) {
			f := &fake{name: "codex", replies: []string{whatIfVerdict(tc.status)}}
			var c Conversation
			in := input("x")
			in.Repeat, in.WhatIf = true, &WhatIf{Question: "WHATIF-Q", Expected: "WHATIF-E"}
			v, err := New(f).Verdict(context.Background(), &c, in, Gates{ChecksPass: true, Reasoned: true})
			if err != nil {
				t.Fatal(err)
			}
			if v.Outcome != tc.want || v.WhatIf == nil || v.WhatIf.Status != tc.status {
				t.Errorf("verdict %+v, want %q", v, tc.want)
			}
			if tc.status != "matched" && !slices.ContainsFunc(v.Capped, func(s string) bool { return strings.Contains(s, "What-if") }) {
				t.Errorf("capped %v doesn't name the What-if", v.Capped)
			}
			r := f.last()
			for _, want := range []string{"WHATIF-Q", "WHATIF-E", "what_if"} {
				if !strings.Contains(r.Prompt, want) {
					t.Errorf("verdict request lacks %q", want)
				}
			}
			if !strings.Contains(string(r.Schema), `"what_if"`) {
				t.Error("schema lacks what_if")
			}
		})
	}
}

func TestVerdictNeedsTheWhatIfJudgedWhenOneWasAsked(t *testing.T) {
	f := &fake{name: "codex", replies: []string{verdictJSON, whatIfVerdict("maybe")}}
	var c Conversation
	in := input("x")
	in.WhatIf = &WhatIf{Question: "Q", Expected: "E"}
	tu := New(f)
	for range 2 {
		if _, err := tu.Verdict(context.Background(), &c, in, Gates{true, true}); err == nil {
			t.Error("accepted a Verdict without a valid What-if judgement")
		}
	}
}

func TestVerdictWithoutAWhatIf(t *testing.T) {
	f := &fake{name: "codex", replies: []string{whatIfVerdict("missed")}}
	var c Conversation
	v, err := New(f).Verdict(context.Background(), &c, input("x"), Gates{true, true})
	if err != nil {
		t.Fatal(err)
	}
	if v.WhatIf != nil || v.Outcome != attempts.Pass {
		t.Errorf("a What-if judged though none was asked: %+v", v)
	}
	if r := f.last(); strings.Contains(string(r.Schema), "what_if") || strings.Contains(r.Prompt, "What-if") {
		t.Error("a Verdict without a What-if asks about one")
	}
}
