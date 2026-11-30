package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/crstead/conquerrency/internal/attempts"
)

// Reviews hide their Concept until the Verdict, and repeats get a What-if
// (ADR 0008). Both seed exercises are on one Concept.

const reviewConcept = "buffered-vs-unbuffered"

// reviewDue gives up both seed exercises, then moves two days on, so /next
// offers the Concept's Review, and it's a repeat.
func (e *env) reviewDue() {
	e.t.Helper()
	e.do("/next")
	e.do("/giveup")
	e.do("/practice " + reviewConcept)
	e.do("/giveup")
	if len(e.attempts()) != 2 {
		e.t.Fatal("both seed exercises weren't given up")
	}
	e.now = e.now.AddDate(0, 0, 2)
}

// last is the last Attempt recorded.
func (e *env) last() attempts.Attempt {
	a := e.attempts()
	return a[len(a)-1]
}

func (e *env) conceptTitle() string {
	k, _ := e.cat.Concept(reviewConcept)
	return k.Title
}

func (e *env) card() string {
	var b strings.Builder
	if !e.s.ShowCard(&b) {
		e.t.Fatal("no active card")
	}
	return b.String()
}

// solveActive writes the Reference solution into the active workspace.
func (e *env) solveActive() {
	e.t.Helper()
	a := e.s.active
	for name, data := range a.ex.Solution {
		if err := os.WriteFile(filepath.Join(a.dir, name), data, 0o644); err != nil {
			e.t.Fatal(err)
		}
	}
}

// verdictReply is a Tutor Verdict on every Rubric point of the active
// exercise, with a What-if judgement if whatIf isn't "".
func (e *env) verdictReply(outcome, whatIf string) string {
	var ps []string
	for i := range e.s.active.ex.Rubric {
		ps = append(ps, fmt.Sprintf(`{"point":%d,"status":"matched","note":"ok"}`, i+1))
	}
	w := ""
	if whatIf != "" {
		w = `"what_if":{"status":"` + whatIf + `","note":"WHATIF-NOTE"},`
	}
	return `{"outcome":"` + outcome + `","rubric":[` + strings.Join(ps, ",") + `],"independence":"independent","independence_note":"","outside_rubric":[],` + w + `"justification":"j"}`
}

func TestReviewCardHidesTheConcept(t *testing.T) {
	e := newEnv(t)
	e.reviewDue()
	title := e.conceptTitle()
	out := e.must("/next", "Review due", "Review · Concept revealed at the Verdict", "Difficulty ")
	if strings.Contains(out, title) || strings.Contains(e.card(), title) {
		t.Error("a Review's card names its Concept")
	}
	if !e.s.active.st.HideConcept {
		t.Error("the hidden Concept isn't in the Attempt state")
	}
	e.s = e.open() // resumed, it's still hidden
	if c := e.card(); strings.Contains(c, title) || !strings.Contains(c, "Concept revealed at the Verdict") {
		t.Error("the resumed Review names its Concept")
	}
	if s := e.s.Summary(); strings.Contains(s, title) {
		t.Errorf("the exit summary names the Concept")
	}
}

func TestFirstAttemptAndPracticeKeepTheConcept(t *testing.T) {
	e := newEnv(t)
	title := e.conceptTitle()
	e.must("/next", "Concept: "+title)
	e.do("/giveup")
	e.now = e.now.AddDate(0, 0, 2) // due, but chosen by /practice
	e.must("/practice "+reviewConcept, "Concept: "+title)
	if e.s.active.st.HideConcept {
		t.Error("/practice hides the Concept")
	}
}

func TestMapDuringAHiddenReview(t *testing.T) {
	e := newEnv(t)
	e.reviewDue()
	e.do("/next")
	out := e.do("/map")
	if first := strings.Split(out, "\n")[0]; first != "Now: Review · 1 Review due · Esc returns to it" {
		t.Errorf("Now line = %q", first)
	}
	if strings.Contains(out, "in progress") {
		t.Error("a Concept row is marked in progress during a hidden Review")
	}
	if strings.Contains(out, "review ") {
		t.Error("a Concept row says when its Review is due during a hidden Review")
	}
	e.do("/giveup") // the Review is over: back to the usual notes
	if out := e.do("/map"); !strings.Contains(out, "Mastery 1/5 · review tomorrow") || strings.Contains(out, "Review due") {
		t.Error("the map doesn't say when Reviews are due after the Review")
	}
}

// During a hidden Review with several due, neither /map nor /stats says
// which Concepts have Reviews due or when: only counts (ADR 0008).
func TestHiddenReviewNamesNoDueConcept(t *testing.T) {
	e := statsEnv(t)                                      // now is a Tuesday
	e.addAt("buffered-vs-unbuffered", attempts.Partly, 2) // due now
	e.addAt("close-and-range", attempts.Partly, 0)        // due tomorrow
	e.addAt("race-shared-state", attempts.Pass, 10)       // due now
	started := []string{"buffered-vs-unbuffered", "close-and-range", "race-shared-state"}
	e.must("/next", "Concept revealed at the Verdict")
	hidden := e.s.active.ex.Concept

	out := e.do("/map")
	if first := strings.Split(out, "\n")[0]; first != "Now: Review · 2 Reviews due · Esc returns to it" {
		t.Errorf("Now line = %q", first)
	}
	for _, id := range started {
		l := lineWith(t, out, e.title(id))
		if strings.Contains(l, "review") || strings.Contains(l, "tomorrow") {
			t.Errorf("the %s row says when its Review is due", id)
		}
	}
	e.s.mapState.selected = hidden
	if p := mapPanel(t, e.do("/map")); strings.Contains(p, "review") || strings.Contains(p, "due") {
		t.Error("the panel on the Review's Concept says when it's due")
	}
	e.s.mapState.selected = "close-and-range"
	if p := mapPanel(t, e.do("/map")); strings.Contains(p, "review") || strings.Contains(p, "tomorrow") {
		t.Error("the panel on another started Concept says when it's due")
	}

	r := section(t, e.do("/stats"), "REVIEWS AHEAD")
	has(t, r, "Due now      2", "Next 7 days  Tu 2 · We 1 · Th 0", "Concepts are revealed after the Verdict")
	for _, id := range started {
		if strings.Contains(r, e.title(id)) {
			t.Errorf("Reviews ahead names %s", id)
		}
	}

	e.do("/giveup") // the Review is over: Concepts are revealed again
	r = section(t, e.do("/stats"), "REVIEWS AHEAD")
	if !strings.Contains(r, e.title(hidden)) || strings.Contains(r, "revealed after") {
		t.Error("Reviews ahead doesn't name Concepts after the Review")
	}
	if out := e.do("/map"); !strings.Contains(lineWith(t, out, e.title("close-and-range")), "Mastery 1/5 · review") {
		t.Error("the map doesn't say when Reviews are due after the Review")
	}
}

// Without a Tutor, a repeat says there's no What-if; the self-graded
// Verdict names the Concept.
func TestSelfGradedReviewRevealsTheConcept(t *testing.T) {
	e := newEnv(t)
	e.reviewDue()
	e.must("/next", "no What-if")
	e.do("my reasoning")
	e.must("/verdict", "Get the Verdict anyway?")
	e.must("y", "Concept: "+e.conceptTitle(), "RUBRIC")
	e.must("c", "Recorded: partly correct")
	last := e.last()
	if !last.ConceptHidden || last.WhatIf != "" || last.WhatIfStatus != "" {
		t.Errorf("recorded %+v", last)
	}
}

func TestFirstAttemptHasNoWhatIf(t *testing.T) {
	b := &scripted{replies: []string{"reply"}}
	e := withTutor(t, b)
	out := e.must("/next")
	if strings.Contains(out, "What-if") {
		t.Error("a first Attempt's card mentions a What-if")
	}
	e.do("reasoning")
	if strings.Contains(b.prompts[0], "<what_if_owed>") || strings.Contains(b.systems[0], "What-if") {
		t.Error("a first Attempt asks the Tutor for a What-if")
	}
}

// The first /verdict on a repeat poses the What-if; the next grades, and
// a missed What-if caps the Verdict at partly correct.
func TestWhatIfAtVerdict(t *testing.T) {
	b := &scripted{}
	e := withTutor(t, b)
	e.reviewDue()
	e.must("/next", "What-if")
	e.solveActive()
	b.replies = []string{"plain reply"} // states reasoning, but the Tutor poses nothing yet
	e.do("my reasoning")
	if !strings.Contains(b.prompts[0], "<what_if_owed>") {
		t.Error("the chat doesn't say a What-if is owed")
	}
	if s := b.systems[0]; !strings.Contains(s, "Do not name the Concept") || !strings.Contains(s, "What-if") {
		t.Error("the Tutor isn't told to hide the Concept and pose a What-if")
	}
	b.replies = []string{`{"question":"WHATIF-Q","expected":"WHATIF-E"}`}
	out := e.must("/verdict", "WHATIF-Q", "Answer it in the chat, then /verdict")
	if strings.Contains(out, "WHATIF-E") || strings.Contains(out, "Tutor Verdict") || strings.Contains(out, "Running checks") {
		t.Errorf("the What-if step showed its answer, graded or ran checks:\n%s", out)
	}
	if len(e.attempts()) != 2 {
		t.Fatal("the What-if step recorded the Attempt")
	}
	e.s = e.open() // the What-if survives a resume
	if w := e.s.active.st.WhatIf; w == nil || w.Question != "WHATIF-Q" {
		t.Fatalf("What-if in state = %+v", w)
	}

	b.replies = []string{"noted"}
	e.do("my answer to the What-if")
	if strings.Contains(b.prompts[len(b.prompts)-1], "<what_if_owed>") {
		t.Error("a second What-if is owed")
	}
	b.replies = []string{e.verdictReply("pass", "missed")}
	e.must("/verdict", "Tutor Verdict: partly correct", "Concept: "+e.conceptTitle(), "· What-if", "WHATIF-Q",
		"missed: WHATIF-NOTE", "the What-if was missed")
	if p := b.prompts[len(b.prompts)-1]; !strings.Contains(p, "WHATIF-Q") || !strings.Contains(p, "WHATIF-E") {
		t.Error("the Verdict request lacks the What-if")
	}
	last := e.last()
	if last.Outcome != attempts.Partly || !last.ConceptHidden || last.WhatIf != "WHATIF-Q" || last.WhatIfStatus != "missed" {
		t.Errorf("recorded %+v", last)
	}
}

// When the learner's message states their reasoning, the Tutor may pose
// the What-if in its reply; then /verdict grades straight away.
func TestWhatIfInTheChat(t *testing.T) {
	b := &scripted{}
	e := withTutor(t, b)
	e.reviewDue()
	e.do("/next")
	e.solveActive()
	b.replies = []string{"Good.\n\n<what_if>WHATIF-Q</what_if>\n<what_if_expected>WHATIF-E</what_if_expected>"}
	out := e.must("my reasoning", "Good.", "WHATIF-Q")
	if strings.Contains(out, "WHATIF-E") || strings.Contains(out, "<what_if") {
		t.Errorf("the reply showed the expected answer or tags:\n%s", out)
	}
	if w := e.s.active.st.WhatIf; w == nil || w.Expected != "WHATIF-E" {
		t.Fatalf("What-if in state = %+v", w)
	}
	if tr := e.s.active.st.Transcript; strings.Contains(tr[len(tr)-1].Text, "WHATIF-E") {
		t.Error("the transcript holds the expected answer")
	}
	b.replies = []string{"ok"}
	e.do("my answer")
	b.replies = []string{e.verdictReply("pass", "matched")}
	e.must("/verdict", "Tutor Verdict: pass", "✓ What-if")
	if last := e.last(); last.Outcome != attempts.Pass || last.WhatIfStatus != "matched" {
		t.Errorf("recorded %+v", last)
	}
}

// If the Tutor can't pose the What-if, the learner grades themselves.
func TestWhatIfFailureFallsBackToSelfGrading(t *testing.T) {
	b := &scripted{}
	e := withTutor(t, b)
	e.reviewDue()
	e.do("/next")
	b.err = fmt.Errorf("codex: not logged in")
	e.must("/verdict", "Get the Verdict anyway?")
	e.must("y", "couldn't pose a What-if", "not logged in", "RUBRIC", "[c] partly correct")
}

// While a Review is hidden, "Needs work" names no Concept: one that failed
// lately comes back for Review soon, so it would hint at the hidden one.
func TestHiddenReviewNeedsWorkNamesNoConcept(t *testing.T) {
	e := statsEnv(t)
	e.addAt("buffered-vs-unbuffered", attempts.Pass, 6)
	e.addAt("buffered-vs-unbuffered", attempts.Fail, 3) // a drop, and due now
	e.addAt("close-and-range", attempts.Fail, 2)
	failed := []string{"buffered-vs-unbuffered", "close-and-range"}
	before := section(t, e.do("/stats"), "NEEDS WORK")
	for _, id := range failed {
		if !strings.Contains(before, e.title(id)) {
			t.Fatalf("before the Review, Needs work doesn't name %s", id)
		}
	}
	e.must("/next", "Concept revealed at the Verdict")

	w := section(t, e.do("/stats"), "NEEDS WORK")
	has(t, w, "2 Concepts", "revealed after the Verdict")
	for _, id := range failed {
		if strings.Contains(w, e.title(id)) {
			t.Errorf("Needs work names %s", id)
		}
	}

	e.do("/giveup")
	if w := section(t, e.do("/stats"), "NEEDS WORK"); strings.Contains(w, "revealed after") {
		t.Error("Needs work doesn't name Concepts after the Review")
	}
}
