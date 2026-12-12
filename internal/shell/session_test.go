package shell

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/crstead/conquerrency/content"
	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/tutor"
	"github.com/crstead/conquerrency/internal/tutor/backend"
	"github.com/crstead/conquerrency/internal/workspace"
)

var now = time.Date(2026, 11, 17, 9, 0, 0, 0, time.Local)

// goroutineDump finds a goroutine's stack in check output.
var goroutineDump = regexp.MustCompile(`goroutine \d+ \[`)

// seedCatalog loads just the two seed exercises from the real content, so
// tests don't depend on how much content exists.
func seedCatalog(t *testing.T) *exercise.Catalog {
	return catalogOf(t, "exercises/enqueue-all/", "exercises/request-reply/")
}

// catalogOf loads the curriculum and the content under the given
// prefixes, e.g. "exercises/enqueue-all/" or "drills/".
func catalogOf(t *testing.T, prefixes ...string) *exercise.Catalog {
	t.Helper()
	m := fstest.MapFS{}
	err := fs.WalkDir(content.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if p == "curriculum.toml" || slices.ContainsFunc(prefixes, func(pre string) bool { return strings.HasPrefix(p, pre) }) {
			data, err := fs.ReadFile(content.FS, p)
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
	t     *testing.T
	cat   *exercise.Catalog
	root  string
	log   *attempts.Log
	stamp string // the session stamp file
	now   time.Time
	s     *Session
	b     *scripted // nil: no Tutor
}

func newEnv(t *testing.T) *env {
	dir := t.TempDir()
	log, err := attempts.Open(filepath.Join(dir, "data", "attempts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, cat: seedCatalog(t), root: filepath.Join(dir, "workspace"), log: log,
		stamp: filepath.Join(dir, "data", "last-session"), now: now}
	e.s = e.open()
	return e
}

func (e *env) open() *Session {
	o := Options{
		Catalog: e.cat, Log: e.log,
		WorkspaceRoot: e.root, Now: func() time.Time { return e.now },
		SessionStamp: e.stamp,
	}
	if e.b != nil {
		o.Tutor = tutor.New(e.b)
	}
	s, err := NewSession(o)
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

// mustCard checks the active card, as its page shows it.
func (e *env) mustCard(wants ...string) {
	e.t.Helper()
	var b strings.Builder
	if !e.s.ShowCard(&b) {
		e.t.Fatal("no active card")
	}
	for _, w := range wants {
		if !strings.Contains(b.String(), w) {
			e.t.Fatalf("card lacks %q", w)
		}
	}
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
	e.must("/next", "Enqueue every job up front", "First Attempt")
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
	e.must("/skip", "Skip enqueue-all? Its workspace is deleted, and there's no undo. [y]es / [n]o")
	if _, err := os.Stat(ws); err != nil || e.s.Prompt() != skipPrompt {
		t.Fatal("/skip didn't wait for an answer")
	}
	out := e.do("y") // and straight on to the next exercise
	if _, err := os.Stat(ws); !os.IsNotExist(err) {
		t.Error("workspace not deleted")
	}
	if a := e.attempts(); len(a) != 1 || a[0].Outcome != attempts.Skip {
		t.Fatalf("attempts = %+v", a)
	}
	if e.s.active == nil || e.s.active.ex.ID == "enqueue-all" {
		t.Fatal("/skip didn't move on to another exercise")
	}
	if strings.Contains(out, "Skipped") || strings.Contains(out, "/next for") {
		t.Error("/skip says more than the next card")
	}
}

// Anything but y keeps the exercise as it was.
func TestSkipAsksFirst(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.do("/skip")
	if got := e.s.Actions(); len(got) != 2 || got[0].Line != "y" || got[1].Line != "n" {
		t.Errorf("actions = %+v, want yes and no", got)
	}
	e.must("n", "Not skipped: enqueue-all is still open.")
	if e.s.active == nil || e.s.active.ex.ID != "enqueue-all" || len(e.attempts()) != 0 {
		t.Fatal("answering n skipped the exercise")
	}
	if e.s.Prompt() != "enqueue-all> " {
		t.Errorf("prompt = %q", e.s.Prompt())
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
	e.mustCard("Enqueue every job up front")
	if !e.s.hasReasoning() {
		t.Error("chat transcript not resumed")
	}
	var b strings.Builder
	e.s.Resumed(&b)
	out := b.String()
	if card, tut := strings.Index(out, "Enqueue every job up front"), strings.Index(out, "No Tutor"); card < 0 || tut < card {
		t.Errorf("the Tutor line isn't below the resumed card:\n%s", out)
	}
}

// keepWorkspace notes the workspace at dir, so restore can put it back
// as if deleting it after the Verdict had failed.
func (e *env) keepWorkspace(dir string) (restore func()) {
	e.t.Helper()
	_, st, ok, err := workspace.Active(e.root)
	if err != nil || !ok {
		e.t.Fatalf("no workspace to keep: %v", err)
	}
	files, err := workspace.Code(dir)
	if err != nil {
		e.t.Fatal(err)
	}
	return func() {
		e.t.Helper()
		if _, err := workspace.Create(e.root, files, st); err != nil {
			e.t.Fatal(err)
		}
	}
}

// A workspace left behind after its Verdict was recorded isn't resumed,
// so the Attempt can't be graded twice; it's deleted instead.
func TestRecordedAttemptIsNotResumed(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	dir := e.s.active.dir
	restore := e.keepWorkspace(dir)
	e.s.end(attempts.Fail, ending{selfGraded: true}, nil, io.Discard)
	restore()
	e.s = e.open()
	if e.s.active != nil {
		t.Fatal("resumed an Attempt that is already recorded")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("workspace of the recorded Attempt not deleted")
	}
	if n := len(e.attempts()); n != 1 {
		t.Errorf("%d Attempts recorded, want 1", n)
	}
}

// A Reset of the Concept at the very time the Attempt started doesn't
// count as recording it.
func TestResetMarkerDoesNotEndAnAttempt(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	a := e.s.active
	if err := e.log.Append(attempts.ResetMarker(a.ex.Concept, a.st.Started)); err != nil {
		t.Fatal(err)
	}
	e.s = e.open()
	if e.s.active == nil {
		t.Fatal("Attempt not resumed")
	}
}

func TestAnalysisSelfGradedPass(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.do("/skip")
	e.must("y", "Two requests, one reply channel") // enqueue-all; the Concept stays new, so request-reply is next
	e.must("/run", "Give your answer in the chat first")
	e.must("/check", "for Construction exercises")
	e.do("Deadlock: server blocked on reply send, main on second request send. Buffer reply by 1.")
	e.must("/run", "all goroutines are asleep")
	e.must("/verdict", "EXPECTED ANSWER", "RUBRIC", "[p]ass")
	e.must("x", "Your Verdict")
	e.must("p", "Recorded: pass", "Mastery ●●○○○ 2/5")
	a := e.attempts()
	last := a[len(a)-1]
	if last.Exercise != "request-reply" || last.Outcome != attempts.Pass || !last.SelfGraded || len(last.Transcript) != 1 {
		t.Fatalf("recorded %+v", last)
	}
	if e.s.active != nil {
		t.Error("attempt still active")
	}
}

// /verdict on code that wasn't checked runs the checks, but leaves the
// details of a failure to /check.
func TestVerdictWithoutCheckShowsOnlyTheSummary(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	out := e.must("/verdict", "Running checks", "✗ ", "(/check shows the details)", "best possible Verdict is partly correct",
		"Get the Verdict anyway? [y]es / [n]o")
	if goroutineDump.MatchString(out) || strings.Contains(out, "more lines") {
		t.Errorf("/verdict showed the failure in full:\n%s", out)
	}
	e.must("n", "No Verdict yet: enqueue-all is still open.")
	// Changed code is checked again.
	ws := filepath.Join(e.root, "enqueue-all")
	if err := os.WriteFile(filepath.Join(ws, "notes.go"), []byte("package exercise\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.must("/verdict", "Running checks", "(/check shows the details)")
}

// Passing checks but no reasoning: /verdict asks, and y goes on without
// running the checks again.
func TestVerdictWithoutReasoningAsksFirst(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	ex, _ := e.cat.Exercise("enqueue-all")
	if err := os.WriteFile(filepath.Join(e.root, "enqueue-all", "enqueue.go"), ex.Solution["enqueue.go"], 0o644); err != nil {
		t.Fatal(err)
	}
	e.must("/verdict", "✓ all checks passed", "You haven't stated your reasoning in the chat", "Get the Verdict anyway? [y]es / [n]o")
	out := e.must("y", "[c] partly correct")
	if strings.Contains(out, "Running checks") || strings.Contains(out, "haven't stated") {
		t.Errorf("y reran the checks or repeated the cap:\n%s", out)
	}
}

func TestConstructionPassNeedsPassingChecksAndReasoning(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.must("/check", "✗", "deadlock", "Running checks: race detector, 5 runs each on 1, 2 and 4 CPUs, 10s limit…")
	ws := filepath.Join(e.root, "enqueue-all")
	if _, err := os.Stat(filepath.Join(ws, ".conq", "last-check.log")); err != nil {
		t.Errorf("no check log: %v", err)
	}
	// The code hasn't changed since /check: no rerun, no repeat.
	out := e.must("/verdict", "Checks still fail, as at your last /check.", "best possible Verdict is partly correct", "Get the Verdict anyway?")
	if strings.Contains(out, "Running checks") || goroutineDump.MatchString(out) || strings.Contains(out, "RUBRIC") {
		t.Errorf("/verdict reran or repeated the checks, or didn't wait:\n%s", out)
	}
	if e.s.Prompt() != verdictPrompt {
		t.Fatalf("prompt = %q, want the question's", e.s.Prompt())
	}
	if got := e.s.Actions(); len(got) != 2 || got[0].Line != "y" || got[1].Line != "n" {
		t.Errorf("actions = %+v, want yes and no", got)
	}
	out = e.must("y", "[c] partly correct")
	if strings.Contains(out, "Running checks") || strings.Contains(out, "Get the Verdict anyway") {
		t.Errorf("y reran the checks or asked again:\n%s", out)
	}
	e.must("p", "Pass isn't available")
	e.must("/cancel", "Back to the exercise")

	// Fix the code the way the Reference solution does, and explain.
	ex, _ := e.cat.Exercise("enqueue-all")
	if err := os.WriteFile(filepath.Join(ws, "enqueue.go"), ex.Solution["enqueue.go"], 0o644); err != nil {
		t.Fatal(err)
	}
	e.do("An unbuffered send blocks until a receiver is ready; buffer len(jobs).")
	out = e.must("/verdict", "✓ all checks passed", "[p]ass")
	if strings.Contains(out, "anyway") {
		t.Errorf("/verdict asked with nothing capping it:\n%s", out)
	}
	e.must("p", "REFERENCE SOLUTION", "Recorded: pass")
	last := e.attempts()[0]
	if last.Outcome != attempts.Pass || !strings.Contains(last.FinalCode["enqueue.go"], "len(jobs)") {
		t.Fatalf("recorded %+v", last)
	}
}

func TestGiveUpShowsSolutionAndCountsAsFail(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.must("/giveup", "REFERENCE SOLUTION", "make(chan string, len(jobs))", "Mastery ●○○○○ 1/5")
	if a := e.attempts(); a[0].Outcome != attempts.GiveUp || a[0].SelfGraded {
		t.Fatalf("recorded %+v", a[0])
	}
}

func TestPracticeAndStats(t *testing.T) {
	e := newEnv(t)
	e.must("/practice nothing-like-this", "No Topic or Concept matches")
	e.must("/practice channels", "Enqueue every job up front")
	e.do("/giveup")
	e.must("/stats", "0 of 6 Concepts passed", "●○○○○ 1/5  Buffered vs unbuffered blocking", "NEEDS WORK")
}

// With little history, /stats says so in a line or two rather than
// showing empty headings and zero counts.
func TestStatsWhenSparse(t *testing.T) {
	lacks := func(t *testing.T, out string, nots ...string) {
		t.Helper()
		for _, n := range nots {
			if strings.Contains(out, n) {
				t.Errorf("/stats has %q", n)
			}
		}
	}
	e := drillEnv(t)
	out := e.must("/stats", fmt.Sprintf("No Concepts started yet (%d to go).", len(e.cat.Concepts)),
		"/next starts your first exercise.", fmt.Sprintf("0 of %d fluent · 0 learning", e.inGroup(exercise.GroupPrimitive)))
	lacks(t, out, "BY TOPIC", "ACTIVITY", "REVIEWS AHEAD", "NEEDS WORK", "\nDRILLS")

	e.do("/next")
	out = e.must("/stats", "No Concepts started yet")
	lacks(t, out, "/next starts")
}

// scripted is a Tutor backend with canned replies.
type scripted struct {
	replies []string
	err     error
	prompts []string
	systems []string
}

func (b *scripted) Name() string { return "fake" }

func (b *scripted) Turn(_ context.Context, r backend.Request) (backend.Response, error) {
	b.prompts = append(b.prompts, r.Prompt)
	b.systems = append(b.systems, r.System)
	if b.err != nil {
		return backend.Response{}, b.err
	}
	text := b.replies[0]
	b.replies = b.replies[1:]
	return backend.Response{Session: "sess-1", Text: text}, nil
}

func withTutor(t *testing.T, b *scripted) *env {
	e := newEnv(t)
	e.b = b
	e.s = e.open()
	return e
}

func TestTutorChatAndVerdict(t *testing.T) {
	b := &scripted{replies: []string{
		"What does the server wait for after reading the first request?",
		`{"outcome":"pass","rubric":[{"point":1,"status":"matched","note":"Named both blocked sends."},{"point":2,"status":"matched","note":"Explained the cycle."},{"point":3,"status":"matched","note":"Buffered the reply."},{"point":4,"status":"matched","note":"Said why."}],"independence":"independent","independence_note":"One question from the Tutor.","outside_rubric":[],"justification":"You traced the deadlock yourself."}`,
	}}
	e := withTutor(t, b)
	e.do("/next")
	e.do("/skip")
	e.do("y") // on to request-reply, an Analysis exercise
	e.must("I think it deadlocks", "tutor: What does the server wait for")
	if !strings.Contains(b.prompts[0], "package main") {
		t.Error("the first message didn't carry the workspace code")
	}
	ex, _ := e.cat.Exercise("request-reply")
	if len(ex.Rubric) != 4 {
		t.Fatalf("test assumes 4 Rubric points, got %d", len(ex.Rubric))
	}
	e.must("/verdict", "Tutor Verdict: pass", "✓ 1.", "INDEPENDENCE\n  independent", "You traced the deadlock yourself", "Mastery ●●○○○ 2/5")
	last := e.attempts()[1]
	if last.Outcome != attempts.Pass || last.SelfGraded || last.Tutor != "fake/"+tutor.PromptVersion || last.Independence != "independent" || len(last.Transcript) != 2 {
		t.Fatalf("recorded %+v", last)
	}
}

func TestTutorChatResumesWithTheSession(t *testing.T) {
	b := &scripted{replies: []string{"first reply", "second reply"}}
	e := withTutor(t, b)
	e.do("/next")
	e.do("hello")
	e.s = e.open()
	e.must("again", "second reply")
	if strings.Contains(b.prompts[1], "package enqueue") {
		t.Error("unchanged code resent after resuming")
	}
}

func TestTutorFailureFallsBackToSelfGrading(t *testing.T) {
	e := withTutor(t, &scripted{err: errors.New("codex: not logged in")})
	e.do("/next")
	e.must("my reasoning", "The Tutor couldn't reply", "not logged in", "counts as stated reasoning")
	e.must("/verdict", "Get the Verdict anyway?")
	e.must("y", "couldn't give a Verdict", "RUBRIC", "[c] partly correct")
	e.must("c", "Recorded: partly correct")
	if a := e.attempts()[0]; !a.SelfGraded || a.Tutor != "" {
		t.Fatalf("recorded %+v", a)
	}
}

func TestSwitchTutor(t *testing.T) {
	e := newEnv(t)
	var saved []string
	e.s.tutors = []string{"fake", "none"}
	e.s.switchTo = func(name string) (*tutor.Tutor, error) {
		saved = append(saved, name)
		if name == "none" {
			return nil, nil
		}
		return tutor.New(&scripted{}), nil
	}
	e.must("/tutor", "Tutor: none.", "Available: fake, none (current).")
	e.must("/tutor gpt", `No Tutor "gpt" here.`)
	e.must("/tutor fake", "Tutor: fake. Saved for next time.")
	e.must("/tutor fake", "already fake")
	e.must("/tutor none", "self-graded")
	if strings.Join(saved, ",") != "fake,none" {
		t.Errorf("saved %v", saved)
	}
}

// Switching the Tutor during a task says how to get back to it, and the
// card always ends with the Tutor in use, before and after a switch.
func TestSwitchTutorOnCard(t *testing.T) {
	e := newEnv(t)
	e.s.tutors = []string{"fake", "none"}
	e.s.switchTo = func(name string) (*tutor.Tutor, error) {
		if name == "none" {
			return nil, nil
		}
		return tutor.New(&scripted{}), nil
	}
	e.must("/tutor fake", "Saved for next time.")
	if out := e.must("/tutor none", "self-graded"); strings.Contains(out, "Esc") {
		t.Errorf("Esc hint with no task: %q", out)
	}
	e.do("/next")
	card := func() string {
		var b strings.Builder
		e.s.ShowCard(&b)
		return b.String()
	}
	if c := card(); !strings.Contains(c, "No Tutor: you grade yourself · /tutor to pick one") {
		t.Errorf("card lacks the self-grading line:\n%s", c)
	}
	e.must("/tutor fake", "Tutor: fake. Saved for next time.", "Esc returns to the exercise.")
	if c := card(); !strings.Contains(c, "Tutor: fake · /tutor to switch") {
		t.Errorf("card lacks the Tutor line after a switch:\n%s", c)
	}
	choices := e.s.argChoices("/tutor", "")
	var names []string
	for _, c := range choices {
		names = append(names, c.show+" "+c.desc)
	}
	if !slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "fake") && strings.Contains(n, "current") }) ||
		slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "none") && strings.Contains(n, "current") }) {
		t.Errorf("/tutor choices don't mark the current one: %v", names)
	}
}

func TestOverview(t *testing.T) {
	e := newEnv(t)
	if got := e.s.overview(); got != "27 of 27 Concepts not started." {
		t.Errorf("idle overview = %q", got)
	}
	e.must("/next", "Concept: Buffered vs unbuffered blocking · Mastery not set yet")
	e.must("/giveup", "Next Review tomorrow · 26 of 27 Concepts not started.")
}

// A message keeps its leading indentation (a pasted snippet that isn't
// fenced); only blank lines around it and trailing space go.
func TestMessageKeepsLeadingIndent(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.do("\n    indented first\n\tsecond  \n\n")
	_, turns, ok := e.s.Chat()
	if !ok || len(turns) == 0 {
		t.Fatal("no chat turns")
	}
	if got, want := turns[len(turns)-1].text, "    indented first\n\tsecond"; got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}

// abandon skips the active exercise without moving on to the next.
func (e *env) abandon() {
	e.t.Helper()
	e.s.end(attempts.Skip, ending{}, nil, io.Discard)
	if e.s.active != nil {
		e.t.Fatal("still active after abandoning")
	}
}

// With nothing else to start, /skip says it skipped, then why there's
// no next exercise.
func TestSkipWithNothingNext(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	e.s.curriculum = e.s.curriculum[:1] // its one Concept, now started
	e.do("/giveup")
	e.do("/practice " + e.s.curriculum[0].ID)
	if e.s.active == nil {
		t.Fatal("/practice started nothing")
	}
	e.do("/skip")
	e.must("y", "Skipped; no effect on your schedule.", "Nothing is due")
	if e.s.active != nil {
		t.Error("/skip started an exercise with nothing due")
	}
}

func TestShortPath(t *testing.T) {
	for _, c := range []struct{ dir, cwd, home, want string }{
		{"/home/me/proj/workspace/x", "/home/me/proj", "/home/me", "workspace/x"},
		{"/home/me/proj", "/home/me/proj", "/home/me", "."},
		{"/home/me/other/x", "/home/me/proj", "/home/me", "~/other/x"},
		{"/home/me", "/srv", "/home/me", "~"},
		{"/srv/x", "/home/me/proj", "/home/me", "/srv/x"},
		{"/home/meet/x", "/tmp", "/home/me", "/home/meet/x"},
		{"/srv/x", "", "", "/srv/x"},
	} {
		if got := shortPath(c.dir, c.cwd, c.home); got != c.want {
			t.Errorf("shortPath(%q, %q, %q) = %q, want %q", c.dir, c.cwd, c.home, got, c.want)
		}
	}
}

// The card shows the workspace relative to where conq runs.
func TestCardShowsTheWorkspaceRelative(t *testing.T) {
	e := newEnv(t)
	t.Chdir(filepath.Dir(e.root))
	e.do("/next")
	e.mustCard("`workspace/")

	k := drillEnv(t)
	t.Chdir(filepath.Dir(k.root))
	k.do("/drill")
	k.mustCard("`workspace/")
}

// After the Attempt ends the prompt stays on its exercise, and messages
// still go to the Tutor, which may now discuss the answer, until another
// starts.
func TestTutorAfterTheAttempt(t *testing.T) {
	b := &scripted{replies: []string{"Because the channel is unbuffered."}}
	e := withTutor(t, b)
	e.do("/next")
	e.must("/giveup", "Questions about it still go to the Tutor.", "/next for the next exercise.")
	if p := e.s.Prompt(); p != "enqueue-all> " {
		t.Errorf("prompt = %q", p)
	}
	e.must("why does it block?", "tutor: Because the channel is unbuffered.")
	if !strings.Contains(b.prompts[0], "<attempt_over>") || !strings.Contains(b.prompts[0], "the learner gave up") {
		t.Errorf("the message didn't say the Attempt is over:\n%s", b.prompts[0])
	}
	if !strings.Contains(b.systems[0], "The rules that kept the answer back no longer apply") || strings.Contains(b.systems[0], "(never reveal)") {
		t.Error("the instructions still keep the answer back")
	}
	if a := e.attempts(); len(a) != 1 || len(a[0].Transcript) != 0 {
		t.Fatalf("the chat after the Attempt changed its record: %+v", a)
	}
	if out := e.do("/practice buffered-vs-unbuffered"); e.s.active == nil || e.s.finished != nil {
		t.Errorf("/practice didn't leave the Attempt that ended:\n%s", out)
	}
}

// Without a Tutor, a message after the Attempt sends nothing.
func TestNoTutorAfterTheAttempt(t *testing.T) {
	e := newEnv(t)
	e.do("/next")
	out := e.do("/giveup")
	if strings.Contains(out, "still go to the Tutor") {
		t.Error("offers a Tutor there isn't")
	}
	e.must("why?", "nothing was sent")
}
