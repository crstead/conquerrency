package shell

import (
	"context"
	"fmt"
	"io"
	"maps"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/schedule"
	"github.com/crstead/conquerrency/internal/tutor"
	"github.com/crstead/conquerrency/internal/workspace"
)

// Session is the state of one conq session, independent of the terminal UI:
// it takes input lines and writes text output.
type Session struct {
	catalog    *exercise.Catalog
	curriculum schedule.Curriculum
	log        *attempts.Log
	flagsPath  string
	root       string         // workspace root, e.g. ./workspace
	checks     check.Settings // configured defaults
	now        func() time.Time
	tutor      *tutor.Tutor // nil: self-grading
	text       textFormat

	active  *active
	grading *grading // non-nil while waiting for a self-graded Verdict
}

type active struct {
	ex        *exercise.Exercise
	dir       string
	st        workspace.State
	lastCheck *check.Outcome
	lastRun   string // output of the latest /run, for the Tutor
}

type grading struct {
	allowPass bool
	code      check.Files
}

// Options configures a Session.
type Options struct {
	Catalog       *exercise.Catalog
	Log           *attempts.Log
	FlagsPath     string
	WorkspaceRoot string
	Checks        check.Settings
	Now           func() time.Time // defaults to time.Now
	Tutor         *tutor.Tutor     // nil: no Tutor, so Verdicts are self-graded
}

// NewSession creates a session, resuming an Attempt left in progress in
// the workspace root if there is one.
func NewSession(o Options) (*Session, error) {
	s := &Session{
		catalog:    o.Catalog,
		curriculum: schedule.FromCatalog(o.Catalog),
		log:        o.Log,
		flagsPath:  o.FlagsPath,
		root:       o.WorkspaceRoot,
		checks:     o.Checks.WithDefaults(),
		now:        o.Now,
		tutor:      o.Tutor,
	}
	if s.now == nil {
		s.now = time.Now
	}
	dir, st, ok, err := workspace.Active(s.root)
	if err != nil {
		return nil, err
	}
	if ok {
		ex, found := s.catalog.Exercise(st.Exercise)
		if !found {
			return nil, fmt.Errorf("%s holds an Attempt at unknown exercise %q; delete it to continue", dir, st.Exercise)
		}
		s.active = &active{ex: ex, dir: dir, st: st}
	}
	return s, nil
}

// SetWidth sets the terminal width that text is wrapped to; 0 turns
// wrapping off. It's safe to call while a command runs.
func (s *Session) SetWidth(w int) { s.text.width.Store(int64(w)) }

// SetStyled turns terminal styling of exercise text on or off.
func (s *Session) SetStyled(on bool) { s.text.styled.Store(on) }

// Resumed describes the Attempt resumed at startup, if any.
func (s *Session) Resumed(out io.Writer) {
	if s.tutor != nil {
		fmt.Fprintf(out, "Tutor: %s.\n", s.tutor.Name())
	} else {
		fmt.Fprintln(out, "No Tutor configured: Verdicts are self-graded. `conq config` shows how to set one.")
	}
	if s.active == nil {
		fmt.Fprintln(out, "Type /next to start, /help for commands.")
		return
	}
	fmt.Fprintf(out, "Resuming %s (started %s).\n\n", s.active.ex.ID, s.active.st.Started.Format("Mon 2 Jan 15:04"))
	s.describe(out)
}

// Prompt is the label shown before the input box.
func (s *Session) Prompt() string {
	switch {
	case s.grading != nil:
		return "grade> "
	case s.active != nil:
		return s.active.ex.ID + "> "
	}
	return "conq> "
}

// Handle processes one input line. It returns true when the session
// should end.
func (s *Session) Handle(ctx context.Context, line string, out io.Writer) (quit bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return false
	}
	if s.grading != nil {
		s.grade(line, out)
		return false
	}
	if !strings.HasPrefix(line, "/") {
		s.chat(ctx, line, out)
		return false
	}
	cmd, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	switch cmd {
	case "/next":
		s.next(out)
	case "/practice":
		s.practice(arg, out)
	case "/check":
		s.check(ctx, out)
	case "/run":
		s.run(ctx, out)
	case "/verdict":
		s.verdict(ctx, out)
	case "/skip":
		s.end(attempts.Skip, ending{}, nil, out)
	case "/giveup":
		s.giveUp(out)
	case "/flag":
		s.flag(arg, out)
	case "/stats":
		s.stats(out)
	case "/show":
		if s.requireActive(out) {
			s.describe(out)
		}
	case "/help":
		fmt.Fprint(out, help)
	case "/quit", "/exit":
		if s.active != nil {
			fmt.Fprintln(out, "Your Attempt is saved; it resumes next time you start conq.")
		}
		return true
	default:
		fmt.Fprintf(out, "Unknown command %s. /help lists them.\n", cmd)
	}
	return false
}

const help = `Commands:
  /next                 start the next exercise
  /practice <topic|concept>
                        start an exercise from a specific Topic or Concept
  /check                run the Standard checks and Bespoke tests (Construction)
  /run                  run the code to see its behaviour
  /verdict              end the Attempt and get the Verdict
  /skip                 abandon without penalty
  /giveup               show the Reference solution; counts as a fail
  /flag <note>          report the exercise as possibly wrong
  /stats                Concepts by Strength, upcoming Reviews, most missed
  /show                 show the active exercise again
  /edit                 write a long message in $EDITOR
  /quit                 leave (an active Attempt resumes next time)
Anything else is a message for the Tutor chat.
Enter sends; Shift+Enter or Alt+Enter inserts a new line.
`

func (s *Session) history(out io.Writer) ([]attempts.Attempt, bool) {
	h, err := s.log.All()
	if err != nil {
		fmt.Fprintln(out, "Can't read the Attempt log:", err)
		return nil, false
	}
	return h, true
}

func (s *Session) requireActive(out io.Writer) bool {
	if s.active == nil {
		fmt.Fprintln(out, "No active exercise. /next starts one.")
		return false
	}
	return true
}

func (s *Session) refuseIfActive(out io.Writer) bool {
	if s.active != nil {
		fmt.Fprintf(out, "%s is still active: finish it with /verdict, /skip or /giveup first.\n", s.active.ex.ID)
		return true
	}
	return false
}

func (s *Session) next(out io.Writer) {
	if s.refuseIfActive(out) {
		return
	}
	h, ok := s.history(out)
	if !ok {
		return
	}
	now := s.now()
	p, found := schedule.Next(s.curriculum, h, now)
	if !found {
		fmt.Fprintln(out, "Nothing is due and every Concept has been started.")
		if up := schedule.Upcoming(s.curriculum, h, now.Location()); len(up) > 0 {
			k, _ := s.catalog.Concept(up[0].Concept)
			fmt.Fprintf(out, "Next Review: %s on %s. /practice <concept> to practise early.\n", k.Title, up[0].At.Format("Mon 2 Jan"))
		}
		return
	}
	s.start(p, out)
}

func (s *Session) practice(arg string, out io.Writer) {
	if s.refuseIfActive(out) {
		return
	}
	if arg == "" {
		fmt.Fprintln(out, "Usage: /practice <topic|concept>. Topics and Concepts:")
		s.listCurriculum(out)
		return
	}
	concepts := s.match(arg)
	if len(concepts) == 0 {
		fmt.Fprintf(out, "No Topic or Concept matches %q. Topics and Concepts:\n", arg)
		s.listCurriculum(out)
		return
	}
	h, ok := s.history(out)
	if !ok {
		return
	}
	p, found := schedule.NextIn(s.curriculum, h, s.now(), concepts)
	if !found {
		fmt.Fprintf(out, "No exercises yet for %q.\n", arg)
		return
	}
	s.start(p, out)
}

// match finds Concepts by Topic or Concept id or title: exact first, then
// by prefix.
func (s *Session) match(arg string) []string {
	arg = strings.ToLower(arg)
	for _, exact := range []bool{true, false} {
		eq := func(id, title string) bool {
			id, title = strings.ToLower(id), strings.ToLower(title)
			if exact {
				return id == arg || title == arg
			}
			return strings.HasPrefix(id, arg) || strings.HasPrefix(title, arg)
		}
		var out []string
		for _, t := range s.catalog.Topics {
			for _, k := range t.Concepts {
				if eq(t.ID, t.Title) || eq(k.ID, k.Title) {
					out = append(out, k.ID)
				}
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

func (s *Session) listCurriculum(out io.Writer) {
	for _, t := range s.catalog.Topics {
		fmt.Fprintf(out, "  %s\n", t.ID)
		for _, k := range t.Concepts {
			fmt.Fprintf(out, "    %-26s %s (%d exercises)\n", k.ID, k.Title, len(s.catalog.ForConcept(k.ID)))
		}
	}
}

func (s *Session) start(p schedule.Pick, out io.Writer) {
	ex, _ := s.catalog.Exercise(p.Exercise)
	st := workspace.State{Exercise: ex.ID, Concept: ex.Concept, Started: s.now()}
	dir, err := workspace.Create(s.root, ex.Workspace(), st)
	if err != nil {
		fmt.Fprintln(out, "Can't create the workspace:", err)
		return
	}
	s.active = &active{ex: ex, dir: dir, st: st}
	switch p.Reason {
	case schedule.DueReview:
		fmt.Fprint(out, "Review due.\n\n")
	case schedule.NewConcept:
		fmt.Fprint(out, "New Concept.\n\n")
	}
	s.describe(out)
}

func (s *Session) describe(out io.Writer) {
	ex := s.active.ex
	k, _ := s.catalog.Concept(ex.Concept)
	fmt.Fprintf(out, "%s · %s exercise · Difficulty %d\n", ex.Title, ex.Kind, ex.Difficulty)
	fmt.Fprintf(out, "Concept: %s\n\n", k.Title)
	fmt.Fprintln(out, s.text.md(ex.Prompt, 0))
	files := slices.Sorted(maps.Keys(ex.Workspace()))
	fmt.Fprintf(out, "\nWorkspace: %s/ (%s)\n", s.active.dir, strings.Join(files, ", "))
	if ex.Kind == exercise.Construction {
		fmt.Fprintln(out, "Commands: /check · /verdict · /skip · /giveup · /help")
	} else {
		fmt.Fprintln(out, "Commands: answer in the chat · /run · /verdict · /skip · /giveup · /help")
	}
}

func (s *Session) chat(ctx context.Context, text string, out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	a := s.active
	in := s.tutorInput()
	a.st.Transcript = append(a.st.Transcript, attempts.Message{Role: "learner", Text: text, At: s.now()})
	if err := workspace.Save(a.dir, a.st); err != nil {
		fmt.Fprintln(out, "Can't save the chat:", err)
		return
	}
	if s.tutor == nil {
		fmt.Fprintln(out, "(No Tutor: your message is kept with the Attempt and counts as stated reasoning. /verdict when ready.)")
		return
	}
	reply, err := s.tutor.Say(ctx, &a.st.Tutor, in, text)
	if err != nil {
		fmt.Fprintln(out, "The Tutor couldn't reply:", err)
		fmt.Fprintln(out, "Your message is kept and counts as stated reasoning.")
		return
	}
	a.st.Transcript = append(a.st.Transcript, attempts.Message{Role: "tutor", Text: reply, At: s.now()})
	if err := workspace.Save(a.dir, a.st); err != nil {
		fmt.Fprintln(out, "Can't save the chat:", err)
	}
	// Tutor replies are marked so they stand apart from command output.
	fmt.Fprintln(out, s.text.label("tutor: ", reply, true))
}

// tutorInput is the state of the active Attempt for the Tutor.
func (s *Session) tutorInput() tutor.Input {
	a := s.active
	k, _ := s.catalog.Concept(a.ex.Concept)
	code, _ := workspace.Code(a.dir)
	in := tutor.Input{Exercise: a.ex, ConceptTitle: k.Title, Code: code, Run: a.lastRun, Transcript: a.st.Transcript}
	if o := a.lastCheck; o != nil {
		in.Check = checkText(o)
	}
	return in
}

// checkText is an Outcome as text: the summary, and the relevant output on
// failure.
func checkText(o *check.Outcome) string {
	if o.Passed {
		return "✓ " + o.Summary()
	}
	text := o.Output
	if o.CompileError != "" {
		text = o.CompileError
	}
	return "✗ " + o.Summary() + "\n" + indent(trimOutput(text, 60))
}

// settings are the configured defaults with the exercise's own overrides.
func (s *Session) settings(ex *exercise.Exercise) check.Settings {
	st := s.checks
	if ex.Meta.Check.CPU != "" {
		st.CPU = ex.Settings.CPU
	}
	if ex.Meta.Check.Count != 0 {
		st.Count = ex.Settings.Count
	}
	if ex.Meta.Check.Timeout != "" {
		st.Timeout = ex.Settings.Timeout
	}
	return st
}

// runChecks runs the Standard checks and Bespoke tests on the workspace.
func (s *Session) runChecks(ctx context.Context, out io.Writer) (*check.Outcome, check.Files, bool) {
	code, err := workspace.Code(s.active.dir)
	if err != nil {
		fmt.Fprintln(out, "Can't read the workspace:", err)
		return nil, nil, false
	}
	st := s.settings(s.active.ex)
	fmt.Fprintf(out, "Running checks (-race -cpu=%s -count=%d, timeout %s)…\n", st.CPU, st.Count, st.Timeout)
	o, err := check.Run(ctx, check.Merge(code, s.active.ex.Tests), st)
	if err != nil {
		fmt.Fprintln(out, "Checks couldn't run:", err)
		return nil, nil, false
	}
	s.active.lastCheck = o
	return o, code, true
}

func (s *Session) check(ctx context.Context, out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	if s.active.ex.Kind != exercise.Construction {
		fmt.Fprintln(out, "/check is for Construction exercises. Answer in the chat; /run shows the behaviour.")
		return
	}
	o, _, ok := s.runChecks(ctx, out)
	if ok {
		report(o, out)
	}
}

// report prints an Outcome: the summary, and the relevant output on failure.
func report(o *check.Outcome, out io.Writer) {
	fmt.Fprintln(out, checkText(o))
}

var tempDir = regexp.MustCompile(`/\S*/conq-(check|run)-\d+/`)

// trimOutput keeps the useful part of go test output: it drops PASS/ok
// noise and stack frames from the Go runtime and testing package (with the
// function line above each), strips the temp directory from paths, and
// keeps at most max lines.
func trimOutput(s string, max int) string {
	goroot := runtime.GOROOT()
	var keep []string
	for line := range strings.Lines(s) {
		line = strings.TrimRight(line, "\n")
		t := strings.TrimSpace(line)
		switch {
		case t == "" || t == "PASS" || t == "FAIL" || strings.HasPrefix(t, "=== RUN") ||
			strings.HasPrefix(t, "--- PASS") || strings.HasPrefix(t, "ok ") || strings.HasPrefix(t, "FAIL\texercise"):
			continue
		case strings.HasPrefix(t, "created by testing") || strings.HasPrefix(t, "created by runtime"):
			continue
		case strings.HasPrefix(line, "\t") && (strings.Contains(t, "/vendor/go.uber.org/") ||
			goroot != "" && strings.HasPrefix(t, goroot)):
			// A library frame: drop its location and its function line.
			if n := len(keep); n > 0 && !strings.HasPrefix(keep[n-1], "\t") {
				keep = keep[:n-1]
			}
			continue
		}
		keep = append(keep, tempDir.ReplaceAllString(line, ""))
	}
	if len(keep) > max {
		n := len(keep) - max
		keep = append(keep[:max], fmt.Sprintf("… %d more lines", n))
	}
	return strings.Join(keep, "\n")
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}

func (s *Session) run(ctx context.Context, out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	code, err := workspace.Code(s.active.dir)
	if err != nil {
		fmt.Fprintln(out, "Can't read the workspace:", err)
		return
	}
	var captured strings.Builder
	defer func() { s.active.lastRun = trimOutput(captured.String(), 80) }()
	out = io.MultiWriter(out, &captured)
	if s.active.ex.Kind == exercise.Analysis {
		if !s.hasReasoning() {
			fmt.Fprintln(out, "Give your answer in the chat first; /run is for seeing the behaviour afterwards.")
			return
		}
		// Without -race first: the race detector stops the runtime from
		// reporting deadlocks. Then with -race, to show any data races.
		fmt.Fprintln(out, "── go run . (stops after 10s)")
		if err := check.RunProgram(ctx, code, false, 10*time.Second, out); err != nil {
			fmt.Fprintln(out, "→", err)
			return
		}
		fmt.Fprintln(out, "── go run -race .")
		if err := check.RunProgram(ctx, code, true, 10*time.Second, out); err != nil {
			fmt.Fprintln(out, "→", err)
		}
		return
	}
	// Construction code is a library: run its visible tests once, verbosely.
	fmt.Fprintln(out, "Running your tests once with -race…")
	o, err := check.Run(ctx, code, check.Settings{CPU: "4", Count: 1, Timeout: s.settings(s.active.ex).Timeout})
	if err != nil {
		fmt.Fprintln(out, "Couldn't run:", err)
		return
	}
	report(o, out)
}

func (s *Session) hasReasoning() bool {
	return slices.ContainsFunc(s.active.st.Transcript, func(m attempts.Message) bool { return m.Role == "learner" })
}

func (s *Session) verdict(ctx context.Context, out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	ex := s.active.ex
	g := &grading{allowPass: true}
	if ex.Kind == exercise.Construction {
		o, code, ok := s.runChecks(ctx, out)
		if !ok {
			return
		}
		report(o, out)
		g.code = code
		if !o.Passed {
			g.allowPass = false
			fmt.Fprintln(out, "The checks don't pass, so the best possible Verdict is partly correct.")
		}
	}
	reasoned := s.hasReasoning()
	if !reasoned {
		g.allowPass = false
		fmt.Fprintln(out, "You haven't stated your reasoning in the chat, so the best possible Verdict is partly correct.")
	}
	if s.tutor != nil {
		gates := tutor.Gates{ChecksPass: ex.Kind != exercise.Construction || s.active.lastCheck.Passed, Reasoned: reasoned}
		fmt.Fprintln(out, "Asking the Tutor for the Verdict…")
		v, err := s.tutor.Verdict(ctx, &s.active.st.Tutor, s.tutorInput(), gates)
		if err == nil {
			s.showVerdict(v, out)
			s.end(v.Outcome, ending{
				justification: v.Justification, independence: v.Independence,
				tutor: s.tutor.Name() + "/" + tutor.PromptVersion, showAnswer: true,
			}, g.code, out)
			return
		}
		if ctx.Err() != nil {
			fmt.Fprintln(out, "Cancelled; the Attempt is still active.")
			return
		}
		fmt.Fprintln(out, "The Tutor couldn't give a Verdict:", err)
		fmt.Fprintln(out, "Grade yourself instead, or /cancel and try /verdict again.")
	} else {
		fmt.Fprintln(out, "\nNo Tutor is available, so grade yourself against the Rubric.")
	}
	if ex.Answer != "" {
		fmt.Fprintf(out, "\nExpected answer:\n%s\n", s.text.md(ex.Answer, 2))
	}
	fmt.Fprintln(out, "\nRubric:")
	for i, r := range ex.Rubric {
		fmt.Fprintln(out, s.text.labelled(fmt.Sprintf("  %d. ", i+1), r))
	}
	s.grading = g
	fmt.Fprintln(out, "\n"+gradeChoices(g))
}

func gradeChoices(g *grading) string {
	if g.allowPass {
		return "Your Verdict: [p]ass, [c] partly correct, [f]ail (or /cancel to keep working)"
	}
	return "Your Verdict: [c] partly correct, [f]ail (or /cancel to keep working)"
}

func (s *Session) grade(line string, out io.Writer) {
	g := s.grading
	var o attempts.Outcome
	switch strings.ToLower(line) {
	case "/cancel":
		s.grading = nil
		fmt.Fprintln(out, "Back to the exercise.")
		return
	case "p", "pass":
		if !g.allowPass {
			fmt.Fprintln(out, "Pass isn't available for this Attempt.\n"+gradeChoices(g))
			return
		}
		o = attempts.Pass
	case "c", "partly", "partly correct":
		o = attempts.Partly
	case "f", "fail":
		o = attempts.Fail
	default:
		fmt.Fprintln(out, gradeChoices(g))
		return
	}
	s.grading = nil
	s.end(o, ending{selfGraded: true, justification: "self-graded"}, g.code, out)
}

func (s *Session) giveUp(out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	code, _ := workspace.Code(s.active.dir)
	s.end(attempts.GiveUp, ending{}, code, out)
}

// ending describes how a Verdict was reached.
type ending struct {
	selfGraded    bool
	justification string
	independence  string
	tutor         string // backend/prompt version, for Tutor Verdicts
	showAnswer    bool   // the expected answer wasn't shown during grading
}

// showVerdict prints a Tutor Verdict.
func (s *Session) showVerdict(v tutor.Verdict, out io.Writer) {
	rubric := s.active.ex.Rubric
	fmt.Fprintf(out, "\nTutor Verdict: %s\n\n", v.Outcome)
	mark := map[string]string{"matched": "✓", "missed": "·", "wrong": "✗"}
	for _, p := range v.Rubric {
		fmt.Fprintln(out, s.text.labelled(fmt.Sprintf("  %s %d. ", mark[p.Status], p.Point), rubric[p.Point-1]))
		if p.Note != "" {
			fmt.Fprintln(out, s.text.labelled("       ", p.Status+": "+p.Note))
		}
	}
	fmt.Fprintf(out, "\nIndependence: %s", v.Independence)
	if v.IndependenceNote != "" {
		fmt.Fprintf(out, " (%s)", v.IndependenceNote)
	}
	fmt.Fprintln(out)
	if len(v.OutsideRubric) > 0 {
		fmt.Fprintln(out, "Outside the Rubric (doesn't count against you):")
		for _, x := range v.OutsideRubric {
			fmt.Fprintln(out, s.text.labelled("  - ", x))
		}
	}
	if v.Justification != "" {
		fmt.Fprintf(out, "\n%s\n", s.text.md(v.Justification, 0))
	}
	if len(v.Capped) > 0 {
		fmt.Fprintf(out, "(Lowered to %s: %s.)\n", v.Outcome, strings.Join(v.Capped, "; "))
	}
}

// end records the Attempt, shows what's appropriate and deletes the
// workspace.
func (s *Session) end(o attempts.Outcome, how ending, code check.Files, out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	a := s.active
	rec := attempts.Attempt{
		Exercise:      a.ex.ID,
		Concept:       a.ex.Concept,
		Outcome:       o,
		SelfGraded:    how.selfGraded,
		Justification: how.justification,
		Independence:  how.independence,
		Tutor:         how.tutor,
		Transcript:    a.st.Transcript,
		Started:       a.st.Started,
		Ended:         s.now(),
	}
	if a.ex.Kind == exercise.Construction && len(code) > 0 {
		rec.FinalCode = map[string]string{}
		for name, data := range code {
			rec.FinalCode[name] = string(data)
		}
	}
	if err := s.log.Append(rec); err != nil {
		fmt.Fprintln(out, "Can't record the Attempt (workspace kept):", err)
		return
	}

	switch o {
	case attempts.Pass, attempts.GiveUp:
		if a.ex.Kind == exercise.Construction {
			fmt.Fprintln(out, "\nReference solution:")
			for _, name := range slices.Sorted(maps.Keys(a.ex.Solution)) {
				fmt.Fprintf(out, "\n── %s\n%s\n", name, strings.TrimRight(string(a.ex.Solution[name]), "\n"))
			}
		}
		fmt.Fprintf(out, "\n%s\n", s.text.md(a.ex.Explanation, 0))
	case attempts.Partly, attempts.Fail:
		// The Rubric was just shown for grading, and with self-grading
		// the Answer too.
		if how.showAnswer && a.ex.Answer != "" {
			fmt.Fprintf(out, "\nExpected answer:\n%s\n", s.text.md(a.ex.Answer, 2))
		}
		fmt.Fprintf(out, "\n%s\n", s.text.md(notes(a.ex.Explanation), 0))
	}

	if err := workspace.Remove(a.dir); err != nil {
		fmt.Fprintln(out, "Couldn't delete the workspace:", err)
	}
	s.active = nil

	if h, ok := s.history(out); ok && o != attempts.Skip {
		if st, ok := schedule.Strengths(h)[a.ex.Concept]; ok {
			k, _ := s.catalog.Concept(a.ex.Concept)
			fmt.Fprintf(out, "\nRecorded: %s. %s: Strength %s; next Review %s.\n", o, k.Title, strength(st.Strength), s.when(st.Due(s.now().Location())))
		}
	} else if o == attempts.Skip {
		fmt.Fprintln(out, "Skipped; no effect on your schedule.")
	}
	fmt.Fprintln(out, "/next for the next exercise.")
}

// notes is the explanation without its "## " sections.
func notes(explanation string) string {
	if i := strings.Index(explanation, "\n## "); i >= 0 {
		explanation = explanation[:i]
	}
	return strings.TrimSpace(explanation)
}

func (s *Session) flag(note string, out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	if note == "" {
		fmt.Fprintln(out, "Usage: /flag <what seems wrong>")
		return
	}
	if err := attempts.AppendFlag(s.flagsPath, attempts.Flag{Exercise: s.active.ex.ID, Note: note, At: s.now()}); err != nil {
		fmt.Fprintln(out, "Can't save the Flag:", err)
		return
	}
	fmt.Fprintln(out, "Flagged. The exercise stays active.")
}

func (s *Session) stats(out io.Writer) {
	h, ok := s.history(out)
	if !ok {
		return
	}
	now := s.now()
	strengths := schedule.Strengths(h)
	title := func(id string) string { k, _ := s.catalog.Concept(id); return k.Title }

	fmt.Fprintln(out, "Concepts by Strength")
	started := 0
	for b := schedule.MaxStrength; b >= 1; b-- {
		var names []string
		for _, k := range s.catalog.Concepts {
			if st, ok := strengths[k.ID]; ok && st.Strength == b {
				names = append(names, k.Title)
			}
		}
		started += len(names)
		if len(names) > 0 {
			fmt.Fprintf(out, "  %s  %s\n", strength(b), strings.Join(names, "; "))
		}
	}
	fmt.Fprintf(out, "  Not started: %d of %d Concepts\n", len(s.catalog.Concepts)-started, len(s.catalog.Concepts))

	if up := schedule.Upcoming(s.curriculum, h, now.Location()); len(up) > 0 {
		fmt.Fprintln(out, "\nUpcoming Reviews")
		for _, d := range up[:min(len(up), 8)] {
			fmt.Fprintf(out, "  %-20s %s  %s\n", s.when(d.At), strength(d.Strength), title(d.Concept))
		}
	}

	// Weakest: most fails or give-ups in each Concept's last 5 graded Attempts.
	recent := map[string][]attempts.Outcome{}
	for _, a := range h {
		if a.Outcome != attempts.Skip {
			recent[a.Concept] = append(recent[a.Concept], a.Outcome)
		}
	}
	type weak struct {
		id        string
		fails, of int
	}
	var ws []weak
	for id, os := range recent {
		os = os[max(len(os)-5, 0):]
		n := 0
		for _, o := range os {
			if o == attempts.Fail || o == attempts.GiveUp {
				n++
			}
		}
		if n > 0 {
			ws = append(ws, weak{id, n, len(os)})
		}
	}
	slices.SortFunc(ws, func(a, b weak) int {
		if a.fails != b.fails {
			return b.fails - a.fails
		}
		return strings.Compare(a.id, b.id)
	})
	if len(ws) > 0 {
		fmt.Fprintln(out, "\nMost missed Concepts")
		for _, w := range ws[:min(len(ws), 3)] {
			fmt.Fprintf(out, "  %s: %d of the last %d Attempts failed\n", title(w.id), w.fails, w.of)
		}
	}
}

// strength shows a Strength as a meter, like "●●○○○ 2/5".
func strength(n int) string {
	return strings.Repeat("●", n) + strings.Repeat("○", schedule.MaxStrength-n) + fmt.Sprintf(" %d/%d", n, schedule.MaxStrength)
}

// when describes a due date relative to today, like "Thu 19 Nov (in 3 days)".
func (s *Session) when(due time.Time) string {
	now := s.now().In(due.Location())
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, due.Location())
	days := int(due.Sub(today).Hours()+12) / 24
	switch {
	case days <= 0:
		return "due now"
	case days == 1:
		return "tomorrow"
	default:
		return fmt.Sprintf("%s (in %d days)", due.Format("Mon 2 Jan"), days)
	}
}

// Status is a one-line summary of where things stand, for the status bar:
// the active exercise, its Concept's Strength and the latest check, or
// else what's due. Don't call it while a command is running.
func (s *Session) Status() string {
	h, err := s.log.All()
	if err != nil {
		h = nil
	}
	now := s.now()
	strengths := schedule.Strengths(h)
	due := 0
	var next time.Time
	for _, d := range schedule.Upcoming(s.curriculum, h, now.Location()) {
		if s.active != nil && d.Concept == s.active.ex.Concept {
			continue
		}
		if !now.Before(d.At) {
			due++
		} else if next.IsZero() {
			next = d.At
		}
	}
	reviews := ""
	switch due {
	case 0:
	case 1:
		reviews = "1 Review due"
	default:
		reviews = fmt.Sprintf("%d Reviews due", due)
	}

	var parts []string
	if a := s.active; a != nil {
		k, _ := s.catalog.Concept(a.ex.Concept)
		parts = append(parts, a.ex.ID, k.Title)
		if st, ok := strengths[a.ex.Concept]; ok {
			parts = append(parts, "Strength "+strength(st.Strength))
		} else {
			parts = append(parts, "new Concept")
		}
		if a.ex.Kind == exercise.Construction {
			switch o := a.lastCheck; {
			case o == nil:
				parts = append(parts, "not checked yet")
			case o.Passed:
				parts = append(parts, "✓ checks pass")
			default:
				parts = append(parts, "✗ "+o.Summary())
			}
		}
		if reviews != "" {
			parts = append(parts, reviews)
		}
		return strings.Join(parts, " · ")
	}
	if reviews != "" {
		parts = append(parts, reviews)
	} else if !next.IsZero() {
		parts = append(parts, "next Review "+s.when(next))
	}
	if n := len(s.catalog.Concepts) - len(strengths); n > 0 {
		parts = append(parts, fmt.Sprintf("%d of %d Concepts not started", n, len(s.catalog.Concepts)))
	}
	if len(parts) == 0 {
		return "all caught up"
	}
	return strings.Join(parts, " · ")
}
