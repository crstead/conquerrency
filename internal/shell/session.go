package shell

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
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
	root       string         // workspace root, e.g. ./workspace
	checks     check.Settings // configured defaults
	now        func() time.Time
	tutor      *tutor.Tutor // nil: self-grading
	tutors     []string
	switchTo   func(name string) (*tutor.Tutor, error)
	text       textFormat
	katas      []schedule.Kata
	firstToday bool // no session started earlier today

	active   *active
	rep      *rep     // the Kata Rep in progress; never at the same time as active
	lastKata string   // the Kata of the last Rep this session, for /reference
	grading  *grading // non-nil while waiting for a self-graded Verdict
	// resetting is the Concept /reset waits to confirm, "" if none.
	resetting string

	chatLog   *chatLog // the chat of the current or last Attempt or Rep
	chatPopup bool     // replies are read in the chat popup

	mapState mapState // the roadmap's highlight
}

type active struct {
	ex        *exercise.Exercise
	dir       string
	st        workspace.State
	lastCheck *check.Outcome
	checked   check.Files // the code lastCheck ran on
	lastRun   string      // output of the latest /run, for the Tutor
}

type grading struct {
	allowPass bool
	code      check.Files
}

// Options configures a Session.
type Options struct {
	Catalog       *exercise.Catalog
	Log           *attempts.Log
	WorkspaceRoot string
	Checks        check.Settings
	Now           func() time.Time // defaults to time.Now
	Tutor         *tutor.Tutor     // nil: no Tutor, so Verdicts are self-graded
	// Tutors offers the Tutor backends to /tutor: the CLIs installed, then
	// "none". SwitchTutor makes and saves the choice (nil: self-grading).
	// Without SwitchTutor, /tutor only shows the current Tutor.
	Tutors      []string
	SwitchTutor func(name string) (*tutor.Tutor, error)
	// SessionStamp is a file holding the date of the last session start,
	// so the day's first session can suggest a Warm-up. Empty: every
	// session counts as the first.
	SessionStamp string
}

// NewSession creates a session, resuming an Attempt left in progress in
// the workspace root if there is one.
func NewSession(o Options) (*Session, error) {
	s := &Session{
		catalog:    o.Catalog,
		curriculum: schedule.FromCatalog(o.Catalog),
		log:        o.Log,
		root:       o.WorkspaceRoot,
		checks:     o.Checks.WithDefaults(),
		now:        o.Now,
		tutor:      o.Tutor,
		tutors:     o.Tutors,
		switchTo:   o.SwitchTutor,
		katas:      schedule.KatasFromCatalog(o.Catalog),
	}
	if s.now == nil {
		s.now = time.Now
	}
	s.firstToday = firstSessionToday(o.SessionStamp, s.now())
	dir, st, ok, err := workspace.Active(s.root)
	if err != nil {
		return nil, err
	}
	if ok && st.Kata != "" {
		k, found := s.catalog.Kata(st.Kata)
		if !found {
			return nil, fmt.Errorf("%s holds a Rep of unknown Kata %q; delete it to continue", dir, st.Kata)
		}
		s.rep = &rep{k: k, dir: dir, st: st}
		s.beginChat(kataName(k), st.Transcript)
	} else if ok {
		ex, found := s.catalog.Exercise(st.Exercise)
		if !found {
			return nil, fmt.Errorf("%s holds an Attempt at unknown exercise %q; delete it to continue", dir, st.Exercise)
		}
		s.active = &active{ex: ex, dir: dir, st: st}
		s.beginChat(ex.Title, st.Transcript)
	}
	return s, nil
}

// SetWidth sets the terminal width that text is wrapped to; 0 turns
// wrapping off. It's safe to call while a command runs.
func (s *Session) SetWidth(w int) { s.text.width.Store(int64(w)) }

// SetStyled turns terminal styling of exercise text on or off.
func (s *Session) SetStyled(on bool) { s.text.styled.Store(on) }

// Resumed describes the Attempt resumed at startup, if any, then the
// Tutor below it.
func (s *Session) Resumed(out io.Writer) {
	switch {
	case s.rep != nil:
		s.describeKata("Resumed · started "+s.rep.st.Started.Format("Mon 2 Jan 15:04"), out)
	case s.active != nil:
		s.describe("Resumed · started "+s.active.st.Started.Format("Mon 2 Jan 15:04"), out)
	default:
		if o := s.overview(); o != "" {
			fmt.Fprintln(out, s.text.muted(o))
		}
		if h := s.warmupHint(); h != "" {
			fmt.Fprintln(out, s.text.muted(h))
		}
	}
	if s.rep != nil || s.active != nil {
		fmt.Fprintln(out)
	}
	switchable := s.switchTo != nil && len(s.tutors) > 1
	switch {
	case s.tutor != nil && switchable:
		fmt.Fprintf(out, "Tutor: %s (/tutor to switch).\n", s.tutor.Name())
	case s.tutor != nil:
		fmt.Fprintf(out, "Tutor: %s.\n", s.tutor.Name())
	case switchable:
		fmt.Fprintln(out, "No Tutor: Verdicts are self-graded. /tutor picks one.")
	default:
		fmt.Fprintln(out, "No Tutor: Verdicts are self-graded. Install the codex or claude CLI to get one.")
	}
	if s.rep == nil && s.active == nil {
		fmt.Fprintln(out, "Type /next to start, /help for commands.")
	}
}

// tutorName is the current Tutor's name, "none" when self-grading.
func (s *Session) tutorName() string {
	if s.tutor == nil {
		return "none"
	}
	return s.tutor.Name()
}

// switchTutor shows the Tutor, or with a name switches to that one.
func (s *Session) switchTutor(name string, out io.Writer) {
	cur := s.tutorName()
	if name == "" {
		fmt.Fprintf(out, "Tutor: %s.", cur)
		if s.switchTo != nil && len(s.tutors) > 1 {
			fmt.Fprintf(out, " Available: %s. /tutor <name> switches; the choice is saved.", strings.Join(s.tutors, ", "))
		}
		fmt.Fprintln(out)
		return
	}
	switch {
	case s.switchTo == nil:
		fmt.Fprintln(out, "Switching Tutor isn't available here.")
		return
	case name == cur:
		fmt.Fprintf(out, "The Tutor is already %s.\n", cur)
		return
	case !slices.Contains(s.tutors, name):
		fmt.Fprintf(out, "No Tutor %q here. Available: %s.\n", name, strings.Join(s.tutors, ", "))
		return
	}
	t, err := s.switchTo(name)
	if err != nil {
		fmt.Fprintln(out, "Couldn't switch Tutor:", err)
		return
	}
	s.tutor = t
	if t == nil {
		fmt.Fprintln(out, "No Tutor now: Verdicts are self-graded. Saved for next time.")
		return
	}
	fmt.Fprintf(out, "Tutor: %s. Saved for next time.", t.Name())
	if s.active != nil && len(s.active.st.Transcript) > 0 {
		fmt.Fprint(out, " It gets this Attempt's chat so far.")
	}
	fmt.Fprintln(out)
}

// Prompt is the label shown before the input box.
func (s *Session) Prompt() string {
	switch {
	case s.grading != nil:
		return "grade> "
	case s.resetting != "":
		return resetPrompt
	case s.rep != nil:
		return "kata/" + s.rep.k.ID + "> "
	case s.active != nil:
		return s.active.ex.ID + "> "
	}
	return "conq> "
}

// messageText is a line as a message to the Tutor: without the blank
// lines around it or trailing space, but keeping the first line's
// indentation, which may be part of pasted code.
func messageText(line string) string {
	line = strings.TrimRight(line, " \t\r\n")
	for {
		first, rest, ok := strings.Cut(line, "\n")
		if !ok || strings.TrimSpace(first) != "" {
			return line
		}
		line = rest
	}
}

// Handle processes one input line. It returns true when the session
// should end.
func (s *Session) Handle(ctx context.Context, line string, out io.Writer) (quit bool) {
	msg := messageText(line)
	line = strings.TrimSpace(line)
	if line == "" {
		return false
	}
	if s.grading != nil {
		s.grade(line, out)
		return false
	}
	if s.resetting != "" {
		s.confirmReset(line, out)
		return false
	}
	cmd, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	if s.rep != nil && s.handleRep(ctx, cmd, line, msg, out) {
		return false
	}
	if !strings.HasPrefix(line, "/") {
		s.chat(ctx, msg, out)
		return false
	}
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
		s.skip(out)
	case "/giveup":
		s.giveUp(out)
	case "/warmup":
		s.warmup(out)
	case "/reference":
		s.reference(out)
	case "/map":
		block(out, rendered(s.roadmap))
	case "/stats":
		s.stats(out)
	case "/reset":
		s.reset(arg, out)
	case "/tutor":
		s.switchTutor(arg, out)
	case "/help":
		s.help(out)
	case "/quit", "/exit":
		if s.active != nil {
			fmt.Fprintln(out, "Your Attempt is saved; it resumes next time you start conq.")
		}
		if s.rep != nil {
			fmt.Fprintln(out, "Your Rep is saved; it resumes next time you start conq.")
		}
		return true
	default:
		fmt.Fprintf(out, "Unknown command %s. /help lists them.\n", cmd)
	}
	return false
}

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
	states, ok := s.kataStates(out)
	if !ok {
		return
	}
	var note string // why a Concept is held back; after the card, which comes first
	p, found, held := schedule.NextUnheld(s.curriculum, h, now, schedule.HeldConcepts(s.katas, states))
	if held != "" {
		k, _ := s.catalog.Concept(held)
		var titles []string
		for _, id := range schedule.HeldConcepts(s.katas, states)[held] {
			kt, _ := s.catalog.Kata(id)
			titles = append(titles, kataName(kt))
		}
		note = s.text.muted(fmt.Sprintf("%s waits until its Katas are fluent: %s. /warmup drills them.",
			k.Title, strings.Join(titles, "; ")))
	}
	if !found && held != "" {
		fmt.Fprintln(out, note)
		return
	}
	if !found {
		fmt.Fprintln(out, "Nothing is due and every Concept has been started.")
		if up := schedule.Upcoming(s.curriculum, h, now.Location()); len(up) > 0 {
			k, _ := s.catalog.Concept(up[0].Concept)
			fmt.Fprintf(out, "Next Review: %s on %s. /practice <concept> to practise early.\n", k.Title, up[0].At.Format("Mon 2 Jan"))
		}
		return
	}
	s.start(p, out)
	if note != "" {
		fmt.Fprintln(out, "\n"+note)
	}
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
	s.beginChat(ex.Title, nil)
	switch p.Reason {
	case schedule.DueReview:
		s.describe("Review due", out)
	case schedule.NewConcept:
		s.describe("", out) // the card marks a first Attempt itself
	default:
		s.describe("Practice", out)
	}
}

// describe shows the active exercise as a lesson card: a header with the
// title and where it sits, the prompt's sections, then a generated "How
// to finish" checklist. note says why it's showing (Review due,
// Practice…), if anything.
func (s *Session) describe(note string, out io.Writer) {
	ex := s.active.ex
	k, _ := s.catalog.Concept(ex.Concept)
	kind := "Construction"
	if ex.Kind == exercise.Analysis {
		kind = "Analysis"
	}
	first := fmt.Sprintf("%s · Difficulty %s", kind, difficulty(ex.Difficulty))
	if note != "" {
		first = note + " · " + first
	}
	b := firstAttempt
	concept := "Concept: " + k.Title + " · Mastery not set yet"
	if h, err := s.log.All(); err == nil {
		if st, ok := schedule.Masteries(h)[ex.Concept]; ok {
			b = badge{}
			concept = "Concept: " + k.Title + " · Mastery " + s.text.meter(mastery(st.Mastery))
		}
	}
	title, body := ex.Title, ex.Prompt+"\n\n## How to finish\n"+s.howToFinish()
	block(out, func() string {
		return s.text.card(title, []string{first, concept}, b) + "\n\n" + s.text.md(body, 0) + "\n"
	})
}

// difficulty shows a Difficulty as a meter, like "●●○".
func difficulty(n int) string {
	return strings.Repeat("●", n) + strings.Repeat("○", max(3-n, 0))
}

// howToFinish is the numbered checklist of what a pass requires, for the
// active exercise.
func (s *Session) howToFinish() string {
	ex := s.active.ex
	dir := "`" + displayPath(s.active.dir) + "/`"
	var edit, tests []string
	for _, name := range slices.Sorted(maps.Keys(ex.Workspace())) {
		switch {
		case name == "go.mod" || name == "go.sum":
		case strings.HasSuffix(name, "_test.go"):
			tests = append(tests, "`"+name+"`")
		default:
			edit = append(edit, "`"+name+"`")
		}
	}
	verdict := "`/verdict` to finish: the Tutor grades your Attempt."
	if s.tutor == nil {
		verdict = "`/verdict` to finish: you grade yourself against the Rubric."
	}
	if ex.Kind == exercise.Analysis {
		return strings.Join([]string{
			"1. Read " + strings.Join(edit, ", ") + " in " + dir + " Don't run it yet.",
			"2. Answer every question in the chat, in your own words.",
			"3. `/run` to see what it really does. It works once you've answered.",
			"4. " + verdict,
		}, "\n")
	}
	example := ""
	if len(tests) > 0 {
		example = " " + strings.Join(tests, ", ") + " has an example test you can run with `go test`."
	}
	return strings.Join([]string{
		"1. Edit " + strings.Join(edit, ", ") + " in " + dir + "." + example,
		"2. `/check` until everything passes: " + s.checksDescription(s.settings(ex)) + ".",
		"3. In the chat, explain why the original code failed and why your fix works. A pass needs this reasoning, in your own words.",
		"4. " + verdict,
	}, "\n")
}

func (s *Session) chat(ctx context.Context, text string, out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	a := s.active
	in := s.tutorInput()
	a.st.Transcript = append(a.st.Transcript, attempts.Message{Role: "learner", Text: text, At: s.now()})
	s.chatTurn("learner", text)
	if err := workspace.Save(a.dir, a.st); err != nil {
		s.chatNote(out, fmt.Sprint("Can't save the chat: ", err))
		return
	}
	if s.tutor == nil {
		s.chatNote(out, "(No Tutor: your message is kept with the Attempt and counts as stated reasoning. /verdict when ready.)")
		return
	}
	reply, err := s.tutor.Say(ctx, &a.st.Tutor, in, text)
	if err != nil {
		s.tutorFailed(out, err, "Your message is kept and counts as stated reasoning.")
		return
	}
	a.st.Transcript = append(a.st.Transcript, attempts.Message{Role: "tutor", Text: reply, At: s.now()})
	s.chatTurn("tutor", reply)
	if err := workspace.Save(a.dir, a.st); err != nil {
		s.chatNote(out, fmt.Sprint("Can't save the chat: ", err))
	}
	s.tutorReply(reply, out)
}

// tutorInput is the state of the active Attempt for the Tutor.
func (s *Session) tutorInput() tutor.Input {
	a := s.active
	k, _ := s.catalog.Concept(a.ex.Concept)
	code, _ := workspace.Code(a.dir)
	in := tutor.Input{Exercise: a.ex, ConceptTitle: k.Title, Code: code, Run: a.lastRun, Transcript: a.st.Transcript}
	if o := a.lastCheck; o != nil {
		in.Check = checkText(o, tutorLines, "")
	}
	return in
}

// checksDescription says what the checks run, for How to finish.
func (s *Session) checksDescription(st check.Settings) string {
	return "the race detector, repeated runs on " + cpus(st) + ", leak and deadlock checks, and hidden tests"
}

// checksRunning says how the checks run, as they start: like "race
// detector, 5 runs each on 1, 2 and 4 CPUs, 10s limit".
func checksRunning(st check.Settings) string {
	runs := fmt.Sprintf("%d runs each", st.Count)
	if st.Count == 1 {
		runs = "1 run"
	}
	return fmt.Sprintf("race detector, %s on %s, %s limit", runs, cpus(st), st.Timeout)
}

// cpus lists the CPU counts the checks run on, like "1, 2 and 4 CPUs".
func cpus(st check.Settings) string {
	cpu := strings.Split(st.CPU, ",")
	if len(cpu) == 1 && cpu[0] == "1" {
		return "1 CPU"
	}
	list := cpu[0]
	if len(cpu) > 1 {
		list = strings.Join(cpu[:len(cpu)-1], ", ") + " and " + cpu[len(cpu)-1]
	}
	return list + " CPUs"
}

// settings are the configured defaults with the exercise's own overrides.
func (s *Session) settings(ex *exercise.Exercise) check.Settings {
	return s.settingsFor(ex.Meta.Check, ex.Settings)
}

// settingsFor are the configured defaults with the given overrides, which
// resolve to own.
func (s *Session) settingsFor(o exercise.CheckOverrides, own check.Settings) check.Settings {
	st := s.checks
	if o.CPU != "" {
		st.CPU = own.CPU
	}
	if o.Count != 0 {
		st.Count = own.Count
	}
	if o.Timeout != "" {
		st.Timeout = own.Timeout
	}
	return st
}

// runCheck runs the Standard checks and Bespoke tests on code, saying how
// as it starts, and saves the full output to the check log in dir. It
// returns the Outcome and the log's path for display (empty if it
// couldn't be saved).
func (s *Session) runCheck(ctx context.Context, dir string, code, tests check.Files, st check.Settings, out io.Writer) (*check.Outcome, string, bool) {
	fmt.Fprintf(out, "Running checks: %s…\n", checksRunning(st))
	o, err := check.Run(ctx, check.Merge(code, tests), st)
	if err != nil {
		fmt.Fprintln(out, "Checks couldn't run:", err)
		return nil, "", false
	}
	p, err := workspace.SaveCheckLog(dir, o.Output)
	if err != nil {
		fmt.Fprintln(out, "Can't save the full check output:", err)
		return o, "", true
	}
	return o, displayPath(p), true
}

// runChecks runs the checks on the active exercise's code.
func (s *Session) runChecks(ctx context.Context, code check.Files, out io.Writer) (*check.Outcome, string, bool) {
	a := s.active
	o, log, ok := s.runCheck(ctx, a.dir, code, a.ex.Tests, s.settings(a.ex), out)
	if ok {
		a.lastCheck, a.checked = o, code
	}
	return o, log, ok
}

func (s *Session) check(ctx context.Context, out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	if s.active.ex.Kind != exercise.Construction {
		fmt.Fprintln(out, "/check is for Construction exercises. Answer in the chat; /run shows the behaviour.")
		return
	}
	code, err := workspace.Code(s.active.dir)
	if err != nil {
		fmt.Fprintln(out, "Can't read the workspace:", err)
		return
	}
	if o, log, ok := s.runChecks(ctx, code, out); ok {
		report(o, log, out)
		s.chatTurn("mark", checkMark(o))
	}
}

// report prints an Outcome: the summary, and the condensed output on
// failure. log is the full output's path, if it's saved.
func report(o *check.Outcome, log string, out io.Writer) {
	fmt.Fprintln(out, checkText(o, shownLines, log))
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
		if !runProgram(ctx, code, false, out) {
			return
		}
		fmt.Fprintln(out, "── go run -race .")
		runProgram(ctx, code, true, out)
		return
	}
	// Construction code is a library: run its visible tests once, verbosely.
	fmt.Fprintln(out, "Running your tests once with -race…")
	o, err := check.Run(ctx, code, check.Settings{CPU: "4", Count: 1, Timeout: s.settings(s.active.ex).Timeout})
	if err != nil {
		fmt.Fprintln(out, "Couldn't run:", err)
		return
	}
	report(o, "", out)
}

// runProgram runs the code as a program for up to 10s and shows how it
// went; false if it didn't run to the end cleanly, or was cancelled.
func runProgram(ctx context.Context, code check.Files, race bool, out io.Writer) bool {
	var b strings.Builder
	err := check.RunProgram(ctx, code, race, 10*time.Second, &b)
	if ctx.Err() != nil {
		fmt.Fprintln(out, "Stopped.")
		return false
	}
	text := programText(b.String(), err)
	fmt.Fprintln(out, text)
	return err == nil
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
		a := s.active
		code, err := workspace.Code(a.dir)
		if err != nil {
			fmt.Fprintln(out, "Can't read the workspace:", err)
			return
		}
		// The learner has just seen any failure at /check: don't show it
		// again, nor rerun checks on the same code.
		if a.lastCheck != nil && !a.lastCheck.Passed && maps.EqualFunc(code, a.checked, bytes.Equal) {
			fmt.Fprintln(out, "Checks still fail, as at your last /check.")
		} else {
			o, _, ok := s.runChecks(ctx, code, out)
			if !ok {
				return
			}
			if o.Passed {
				report(o, "", out)
			} else {
				fmt.Fprintln(out, "✗ "+o.Summary()+"\n  (/check shows the details)")
			}
		}
		g.code = code
		if !a.lastCheck.Passed {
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
	md := ""
	if ex.Answer != "" {
		md += "## Expected answer\n" + ex.Answer + "\n\n"
	}
	md += "## Rubric\n" + numbered(ex.Rubric)
	s.mdBlock(out, md)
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
	block(out, rendered(func(out io.Writer) {
		fmt.Fprintf(out, "\n%s\n\n", s.text.verdict("Tutor Verdict: "+string(v.Outcome), v.Outcome == attempts.Pass))
		fmt.Fprintln(out, s.text.sectionLabel("Rubric", 0))
		mark := map[string]string{"matched": "✓", "missed": "·", "wrong": "✗"}
		for _, p := range v.Rubric {
			fmt.Fprintln(out, s.text.labelled(fmt.Sprintf("  %s %d. ", mark[p.Status], p.Point), rubric[p.Point-1]))
			if p.Note != "" {
				fmt.Fprintln(out, s.text.labelled("       ", p.Status+": "+p.Note))
			}
		}
	}))
	md := "## Independence\n" + v.Independence
	if v.IndependenceNote != "" {
		md += " (" + v.IndependenceNote + ")"
	}
	if len(v.OutsideRubric) > 0 {
		md += "\n\n## Outside the Rubric\nThese don't count against you.\n\n- " + strings.Join(v.OutsideRubric, "\n- ")
	}
	if v.Justification != "" {
		md += "\n\n## Why\n" + v.Justification
	}
	s.mdBlock(out, md)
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
	s.chatTurn("mark", endMark(o, how))

	switch o {
	case attempts.Pass, attempts.GiveUp:
		md := ""
		if a.ex.Kind == exercise.Construction {
			md += "## Reference solution\n"
			for _, name := range slices.Sorted(maps.Keys(a.ex.Solution)) {
				md += "`" + name + "`\n```go\n" + strings.TrimRight(string(a.ex.Solution[name]), "\n") + "\n```\n\n"
			}
		}
		md += "## Explanation\n" + notes(a.ex.Explanation) + "\n\n## Key points\n" + numbered(a.ex.Rubric)
		s.mdBlock(out, md)
	case attempts.Partly, attempts.Fail:
		// The Rubric was just shown for grading, and with self-grading
		// the Answer too.
		md := ""
		if how.showAnswer && a.ex.Answer != "" {
			md += "## Expected answer\n" + a.ex.Answer + "\n\n"
		}
		md += "## Explanation\n" + notes(a.ex.Explanation)
		s.mdBlock(out, md)
	}

	if err := workspace.Remove(a.dir); err != nil {
		fmt.Fprintln(out, "Couldn't delete the workspace:", err)
	}
	s.active = nil

	if h, ok := s.history(out); ok && o != attempts.Skip {
		if st, ok := schedule.Masteries(h)[a.ex.Concept]; ok {
			k, _ := s.catalog.Concept(a.ex.Concept)
			fmt.Fprintf(out, "\nRecorded: %s. %s: Mastery %s; next Review %s.\n", o, k.Title, mastery(st.Mastery), s.when(st.Due(s.now().Location())))
		}
	}
	if o == attempts.Skip {
		return // skip says what comes next
	}
	if ov := s.overview(); ov != "" {
		fmt.Fprintln(out, s.text.muted(ov))
	}
	fmt.Fprintln(out, "/next for the next exercise.")
}

// skip abandons the active exercise, without effect on the schedule, and
// moves straight on to the next: its card, or why there's none.
func (s *Session) skip(out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	var ended strings.Builder
	s.end(attempts.Skip, ending{}, nil, &ended)
	if s.active != nil {
		fmt.Fprint(out, ended.String()) // it couldn't be recorded
		return
	}
	var next strings.Builder
	s.next(&next)
	if s.active == nil {
		fmt.Fprint(out, ended.String())
		fmt.Fprintln(out, "Skipped; no effect on your schedule.")
		fmt.Fprint(out, next.String())
		return
	}
	fmt.Fprint(out, next.String()) // the card comes first
	if ended.Len() > 0 {
		fmt.Fprint(out, "\n"+ended.String())
	}
}

// notes is the explanation without its "## " sections.
func notes(explanation string) string {
	if i := strings.Index(explanation, "\n## "); i >= 0 {
		explanation = explanation[:i]
	}
	return strings.TrimSpace(explanation)
}

func (s *Session) stats(out io.Writer) {
	h, ok := s.history(out)
	if !ok {
		return
	}
	now := s.now()
	masteries := schedule.Masteries(h)
	title := func(id string) string { k, _ := s.catalog.Concept(id); return k.Title }

	if len(masteries) == 0 {
		fmt.Fprintf(out, "No Concepts started yet (%d to go).\n", len(s.catalog.Concepts))
		if s.active == nil && s.rep == nil && !slices.ContainsFunc(h, func(a attempts.Attempt) bool { return a.Outcome.Graded() }) {
			fmt.Fprintln(out, s.text.muted("/next starts your first exercise."))
		}
	} else {
		fmt.Fprintln(out, "Concepts by Mastery")
		started := 0
		for b := schedule.MaxMastery; b >= 1; b-- {
			var names []string
			for _, k := range s.catalog.Concepts {
				if st, ok := masteries[k.ID]; ok && st.Mastery == b {
					names = append(names, k.Title)
				}
			}
			started += len(names)
			if len(names) > 0 {
				fmt.Fprintf(out, "  %s  %s\n", mastery(b), strings.Join(names, "; "))
			}
		}
		if n := len(s.catalog.Concepts) - started; n > 0 {
			fmt.Fprintf(out, "  Not started: %d of %d Concepts\n", n, len(s.catalog.Concepts))
		}
	}
	if len(s.katas) > 0 {
		if states, ok := s.kataStates(out); ok {
			fmt.Fprintln(out, "\n"+s.kataSummary(states))
		}
	}

	if up := schedule.Upcoming(s.curriculum, h, now.Location()); len(up) > 0 {
		fmt.Fprintln(out, "\nUpcoming Reviews")
		for _, d := range up[:min(len(up), 8)] {
			fmt.Fprintf(out, "  %-20s %s  %s\n", s.when(d.At), mastery(d.Mastery), title(d.Concept))
		}
	}

	// Weakest: most fails or give-ups in each Concept's last 5 graded Attempts.
	recent := map[string][]attempts.Outcome{}
	for _, a := range h {
		if a.Outcome.Graded() {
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

// mastery shows a Mastery as a meter, like "●●○○○ 2/5".
func mastery(n int) string {
	return strings.Repeat("●", n) + strings.Repeat("○", schedule.MaxMastery-n) + fmt.Sprintf(" %d/%d", n, schedule.MaxMastery)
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

// overview is a one-line summary of what's due, for when no exercise is
// active: Reviews due or the next one, and Concepts not started yet.
func (s *Session) overview() string {
	h, err := s.log.All()
	if err != nil {
		return ""
	}
	now := s.now()
	due := 0
	var next time.Time
	for _, d := range schedule.Upcoming(s.curriculum, h, now.Location()) {
		if !now.Before(d.At) {
			due++
		} else if next.IsZero() {
			next = d.At
		}
	}
	var parts []string
	switch {
	case due == 1:
		parts = append(parts, "1 Review due")
	case due > 1:
		parts = append(parts, fmt.Sprintf("%d Reviews due", due))
	case !next.IsZero():
		parts = append(parts, "next Review "+s.when(next))
	}
	if n := len(s.catalog.Concepts) - len(schedule.Masteries(h)); n > 0 {
		parts = append(parts, fmt.Sprintf("%d of %d Concepts not started", n, len(s.catalog.Concepts)))
	}
	if len(parts) == 0 {
		return "All caught up."
	}
	t := strings.Join(parts, " · ")
	return strings.ToUpper(t[:1]) + t[1:] + "."
}

// displayPath is dir as the card shows it: relative to the working
// directory when it's under it, else with ~ for the home directory.
func displayPath(dir string) string {
	cwd, _ := os.Getwd()
	home, _ := os.UserHomeDir()
	return shortPath(dir, cwd, home)
}

// shortPath is dir relative to cwd when it's under it, else with ~ for
// home when it's under that, else absolute.
func shortPath(dir, cwd, home string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	under := func(base string) (string, bool) {
		if base == "" {
			return "", false
		}
		rel, err := filepath.Rel(base, dir)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", false
		}
		return rel, true
	}
	if rel, ok := under(cwd); ok {
		return rel
	}
	if rel, ok := under(home); ok {
		if rel == "." {
			return "~"
		}
		return "~" + string(filepath.Separator) + rel
	}
	return dir
}

// numbered is a markdown numbered list.
func numbered(items []string) string {
	var b strings.Builder
	for i, it := range items {
		fmt.Fprintf(&b, "%d. %s\n", i+1, it)
	}
	return b.String()
}
