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
	drills     []schedule.Drill
	firstToday bool // no session started earlier today

	active    *active
	rep       *rep     // the Drill Rep in progress; never at the same time as active
	lastDrill string   // the Drill of the last Rep this session, for /reference
	grading   *grading // non-nil while waiting for a self-graded Verdict
	// resetting is the Concept /reset waits to confirm, "" if none.
	resetting string
	// skipping: /skip waits for a yes before it ends the exercise.
	skipping bool
	// askingVerdict: /verdict waits for a yes to a Verdict that would be
	// capped (failing checks, no stated reasoning).
	askingVerdict bool
	// skipForPick: the map's second Enter asked for the open exercise to
	// be left before the /practice or /drill it sends: paused if /next
	// offered it, else skipped.
	skipForPick bool
	// paused is the exercise left for a pick from /map, which /next comes
	// back to; nil if none. Its workspace and chat are kept.
	paused *active

	chatLog   *chatLog // the chat of the current or last Attempt or Rep
	chatPopup bool     // replies are read in the chat popup

	mapState mapState // the roadmap's highlight
	helpTab  int      // /help's tab, Guide or Commands, kept for the session
	// finished is the Attempt or Rep just ended, until something else
	// starts; nil if none.
	finished *finished
	// nextRep is the Drill session's next Rep, started by /drill once
	// you're done with the last one's results; nil if none waits.
	nextRep *pendingRep
	// cards counts the cards started, so the shell can tell a command
	// started one.
	cards int
}

// finished is an Attempt or Rep that has ended with a pass, a give-up or
// a Verdict. The prompt stays on it, and the Tutor can still be asked
// about it, the answer no longer kept back.
type finished struct {
	prompt string
	in     tutor.Input // Finished set; Transcript is the chat so far
	conv   tutor.Conversation
}

// pendingRep is a Rep picked to come next in the Drill session.
type pendingRep struct {
	pick  schedule.RepPick
	done  int
	since time.Time
}

type active struct {
	ex        *exercise.Exercise
	dir       string
	st        workspace.State
	lastCheck *check.Outcome
	checked   check.Files // the code lastCheck ran on
	lastRun   string      // output of the latest /run, for the Tutor
}

// hidden reports whether the Attempt is a Review whose Concept isn't shown
// until the Verdict (ADR 0008).
func (a *active) hidden() bool { return a.st.HideConcept && !a.st.ConceptShown }

// repeat reports whether the learner has had a graded Attempt at the
// active exercise before, anywhere in the history (Resets included).
func (s *Session) repeat() bool {
	h, err := s.log.All()
	if err != nil {
		return false
	}
	return slices.ContainsFunc(h, func(a attempts.Attempt) bool {
		return a.Exercise == s.active.ex.ID && a.Outcome.Graded()
	})
}

// whatIfOwed reports whether a What-if is still to be posed: on a repeat,
// with a Tutor to pose it.
func (s *Session) whatIfOwed() bool {
	return s.tutor != nil && s.active.st.WhatIf == nil && s.repeat()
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
	// so the day's first session can suggest a Drill session. Empty: every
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
		drills:     schedule.DrillsFromCatalog(o.Catalog),
	}
	if s.now == nil {
		s.now = time.Now
	}
	s.firstToday = firstSessionToday(o.SessionStamp, s.now())
	dir, st, ok, err := workspace.Active(s.root)
	if err != nil {
		return nil, err
	}
	if ok {
		done, err := s.recorded(st)
		if err != nil {
			return nil, err
		}
		if done {
			// Deleting the workspace after the Verdict failed; finish the
			// job, and if it fails again start without it all the same.
			_ = workspace.Remove(dir)
			ok = false
		}
	}
	if err := s.loadPaused(); err != nil {
		return nil, err
	}
	if ok && st.Drill != "" {
		k, found := s.catalog.Drill(st.Drill)
		if !found {
			return nil, fmt.Errorf("%s holds a Rep of unknown Drill %q; delete it to continue", dir, st.Drill)
		}
		s.rep = &rep{k: k, dir: dir, st: st}
		s.beginChat(drillName(k), st.Transcript)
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

// loadPaused finds the paused exercise in the workspace root, if any.
func (s *Session) loadPaused() error {
	dir, st, ok, err := workspace.Paused(s.root)
	if err != nil || !ok {
		return err
	}
	if done, err := s.recorded(st); err != nil {
		return err
	} else if done {
		_ = workspace.Remove(dir)
		return nil
	}
	ex, found := s.catalog.Exercise(st.Exercise)
	if !found {
		return fmt.Errorf("%s holds a paused Attempt at unknown exercise %q; delete it to continue", dir, st.Exercise)
	}
	s.paused = &active{ex: ex, dir: dir, st: st}
	return nil
}

// recorded reports whether the log already holds the Attempt or Rep in
// progress in st: a record of the same exercise or Drill that started at
// the same time. Reset markers have no exercise, so they never match.
func (s *Session) recorded(st workspace.State) (bool, error) {
	if st.Drill != "" {
		reps, err := s.log.Reps()
		if err != nil {
			return false, err
		}
		return slices.ContainsFunc(reps, func(r attempts.Rep) bool {
			return r.Drill == st.Drill && r.Started.Equal(st.Started)
		}), nil
	}
	all, err := s.log.All()
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(all, func(a attempts.Attempt) bool {
		return a.Outcome != attempts.Reset && a.Exercise == st.Exercise && a.Started.Equal(st.Started)
	}), nil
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
		s.describeDrill("Resumed · started "+s.rep.st.Started.Format("Mon 2 Jan 15:04"), out)
	case s.active != nil:
		s.describe("Resumed · started "+s.active.st.Started.Format("Mon 2 Jan 15:04"), out)
	default:
		if o := s.overview(); o != "" {
			fmt.Fprintln(out, s.text.muted(o))
		}
		if h := s.drillHint(); h != "" {
			fmt.Fprintln(out, s.text.muted(h))
		}
	}
	if s.rep != nil || s.active != nil {
		return // the card ends with the Tutor line
	}
	fmt.Fprintln(out, s.tutorLine()+".")
	fmt.Fprintln(out, "Type /next to start, /help for commands.")
}

// tutorLine says which Tutor is in use and how to change it; every card
// ends with it, so it's there after a switch too.
func (s *Session) tutorLine() string {
	switchable := s.switchTo != nil && len(s.tutors) > 1
	switch {
	case s.tutor != nil && switchable:
		return "Tutor: " + s.tutor.Name() + " · /tutor to switch"
	case s.tutor != nil:
		return "Tutor: " + s.tutor.Name()
	case switchable:
		return "No Tutor: you grade yourself · /tutor to pick one"
	default:
		return "No Tutor: you grade yourself · install the codex, claude or gemini CLI to get one"
	}
}

// tutorChoices lists the Tutors available, the current one marked.
func (s *Session) tutorChoices() string {
	var names []string
	for _, n := range s.tutors {
		if n == s.tutorName() {
			n += " (current)"
		}
		names = append(names, n)
	}
	return strings.Join(names, ", ")
}

// backToTask is a note on how to get back to the active task, if any.
func (s *Session) backToTask() string {
	switch {
	case s.rep != nil:
		return " Esc returns to the Drill."
	case s.active != nil:
		return " Esc returns to the exercise."
	}
	return ""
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
			fmt.Fprintf(out, " Available: %s. /tutor <name> switches; the choice is saved.", s.tutorChoices())
		}
		fmt.Fprintln(out)
		return
	}
	switch {
	case s.switchTo == nil:
		fmt.Fprintln(out, "Switching Tutor isn't available here.")
		return
	case name == cur:
		fmt.Fprintf(out, "The Tutor is already %s.%s\n", cur, s.backToTask())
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
		fmt.Fprintln(out, "No Tutor now: Verdicts are self-graded. Saved for next time."+s.backToTask())
		return
	}
	fmt.Fprintf(out, "Tutor: %s. Saved for next time.", t.Name())
	if s.active != nil && len(s.active.st.Transcript) > 0 {
		fmt.Fprint(out, " It gets this Attempt's chat so far.")
	}
	fmt.Fprintln(out, s.backToTask())
}

// Prompt is the label shown before the input box.
func (s *Session) Prompt() string {
	switch {
	case s.grading != nil:
		return "grade> "
	case s.resetting != "":
		return resetPrompt
	case s.skipping:
		return skipPrompt
	case s.askingVerdict:
		return verdictPrompt
	case s.rep != nil:
		return "drill/" + s.rep.k.ID + "> "
	case s.active != nil:
		return s.active.ex.ID + "> "
	case s.finished != nil:
		return s.finished.prompt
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
	if s.skipping {
		s.confirmSkip(line, out)
		return false
	}
	if s.askingVerdict {
		s.askingVerdict = false
		if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
			fmt.Fprintf(out, "No Verdict yet: %s is still open.\n", s.active.ex.ID)
			return false
		}
		s.verdict(ctx, out, true)
		return false
	}
	cmd, arg, _ := strings.Cut(line, " ")
	arg = strings.TrimSpace(arg)
	if s.skipForPick {
		s.skipForPick = false
		if (cmd == "/practice" || cmd == "/drill") && s.active != nil && !s.leaveForMap(out) {
			return false
		}
	}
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
		s.verdict(ctx, out, false)
	case "/skip":
		if p := s.nextRep; p != nil && s.active == nil {
			// The Rep waiting is declined unseen, so the one after opens.
			s.startRep(p.pick, p.done, p.since, io.Discard)
			if s.rep != nil {
				s.endRep(attempts.Skip, out, true)
			}
			return false
		}
		s.askSkip(out)
	case "/giveup":
		s.giveUp(out)
	case "/drill":
		s.drillSession(arg, out)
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
	case "/resume":
		// The full-screen shell brings the card back itself. A finished
		// Rep has no card to go back to: /drill starts the next.
		if s.nextRep != nil {
			fmt.Fprintln(out, "The Rep is done. /drill starts the next one.")
		} else if s.active == nil && s.rep == nil && s.paused != nil {
			s.resumePaused(out)
		} else if s.active == nil && s.rep == nil {
			fmt.Fprintln(out, noResume)
		}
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
	if s.paused != nil {
		s.resumePaused(out)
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
	s.start(p, p.Reason == schedule.DueReview, true, out)
	if p.Reason == schedule.UnmetPrerequisite {
		waiting, _ := s.catalog.Concept(p.For)
		k, _ := s.catalog.Concept(p.Concept)
		fmt.Fprintln(out, "\n"+s.text.muted(fmt.Sprintf("%s needs a pass of %s first.", waiting.Title, k.Title)))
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
	s.start(p, false, false, out) // the learner chose the Concept, so it stays named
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

// start begins an Attempt at the exercise picked; hide keeps its Concept
// hidden until the Verdict, for a Review /next offers (ADR 0008), and
// scheduled says /next offered it, so leaving it from /map pauses it. A
// pick of the paused exercise resumes it.
func (s *Session) start(p schedule.Pick, hide, scheduled bool, out io.Writer) {
	if s.paused != nil && s.paused.ex.ID == p.Exercise {
		s.resumePaused(out)
		return
	}
	ex, _ := s.catalog.Exercise(p.Exercise)
	st := workspace.State{Exercise: ex.ID, Concept: ex.Concept, Started: s.now(), HideConcept: hide, Scheduled: scheduled}
	dir, err := workspace.Create(s.root, ex.Workspace(), st)
	if err != nil {
		fmt.Fprintln(out, "Can't create the workspace:", err)
		return
	}
	s.active = &active{ex: ex, dir: dir, st: st}
	s.leaveFinished()
	s.beginChat(ex.Title, nil)
	switch p.Reason {
	case schedule.DueReview:
		s.describe("Review due", out)
	case schedule.NewConcept:
		s.describe("", out) // the card marks a first Attempt itself
	case schedule.UnmetPrerequisite:
		s.describe("Prerequisite", out)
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
	if s.active.hidden() {
		concept = "Review · Concept revealed at the Verdict"
	}
	foot := s.text.muted(s.tutorLine())
	if s.tutor == nil && s.repeat() {
		foot += "\n" + s.text.muted("You've had this exercise before. With no Tutor there's no What-if: nothing can pose or judge one.")
	}
	title, body := ex.Title, ex.Prompt+"\n\n## How to finish\n"+s.howToFinish()
	block(out, func() string {
		return s.text.card(title, []string{first, concept}, b) + "\n\n" + s.text.md(body, 0) + "\n\n" + foot + "\n"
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
	switch {
	case s.tutor == nil:
		verdict = "`/verdict` to finish: you grade yourself against the Rubric."
	case s.active.st.WhatIf != nil:
		verdict = "Answer the Tutor's What-if in the chat, then `/verdict` to finish: the Tutor grades your Attempt and your answer."
	case s.repeat():
		verdict = "`/verdict` to finish. You've had this exercise before, so the Tutor first asks one What-if: answer it in the chat, then `/verdict` again for the Verdict."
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
	if s.active == nil && s.finished != nil {
		s.finishedChat(ctx, text, out)
		return
	}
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
	// The shell decides a What-if is owed; the Tutor poses it now only if
	// this message states the learner's reasoning, else /verdict asks.
	in.WhatIfOwed = s.whatIfOwed()
	reply, err := s.tutor.Say(ctx, &a.st.Tutor, in, text)
	if err != nil {
		s.tutorFailed(out, err, "Your message is kept and counts as stated reasoning.")
		return
	}
	if in.WhatIfOwed {
		var w *tutor.WhatIf
		if reply, w = tutor.SplitWhatIf(reply); w != nil {
			a.st.WhatIf = w
			reply = strings.TrimSpace(reply + "\n\nWhat-if: " + w.Question)
		}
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
	in := tutor.Input{
		Exercise: a.ex, ConceptTitle: k.Title, Code: code, Run: a.lastRun, Transcript: a.st.Transcript,
		HideConcept: a.hidden(), Repeat: s.repeat(), WhatIf: a.st.WhatIf,
	}
	if o := a.lastCheck; o != nil {
		in.Check = checkText(o, tutorLines, "", nil)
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
	return s.settingsFor(ex.Check, ex.Settings)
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
		report(o, log, out, &s.text)
		s.chatTurn("mark", checkMark(o))
	}
}

// report prints an Outcome: the summary, and the condensed output on
// failure, in f's style and measure. log is the full output's path, if
// it's saved.
func report(o *check.Outcome, log string, out io.Writer, f *textFormat) {
	fmt.Fprintln(out, checkText(o, shownLines, log, f))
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
	report(o, "", out, &s.text)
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

// poseWhatIf asks the Tutor for the What-if owed on a repeat and shows it.
// It reports whether it did; if not, it has said why.
func (s *Session) poseWhatIf(ctx context.Context, out io.Writer) bool {
	a := s.active
	fmt.Fprintln(out, "You've had this exercise before, so the Tutor asks one What-if first…")
	w, err := s.tutor.WhatIf(ctx, &a.st.Tutor, s.tutorInput())
	if err != nil {
		if ctx.Err() != nil {
			fmt.Fprintln(out, "Cancelled; the Attempt is still active.")
		} else {
			fmt.Fprintln(out, "The Tutor couldn't pose a What-if:", err)
		}
		return false
	}
	a.st.WhatIf = &w
	text := "What-if: " + w.Question
	a.st.Transcript = append(a.st.Transcript, attempts.Message{Role: "tutor", Text: text, At: s.now()})
	s.chatTurn("tutor", text)
	if err := workspace.Save(a.dir, a.st); err != nil {
		fmt.Fprintln(out, "Can't save the What-if:", err)
	}
	// Shown here even with the chat popup: it's the answer to /verdict.
	block(out, func() string { return s.text.label("tutor: ", text, true) + "\n" })
	fmt.Fprintln(out, s.text.muted("Answer it in the chat, then /verdict for the Verdict."))
	return true
}

// verdictPrompt is the prompt while /verdict waits for a yes to a capped
// Verdict.
const verdictPrompt = "verdict? "

// verdict ends the Attempt with a Verdict. A Verdict that would be capped
// asks first, unless confirmed: the answer was yes, so the caps have been
// shown and the checks needn't run again on unchanged code.
func (s *Session) verdict(ctx context.Context, out io.Writer, confirmed bool) {
	if !s.requireActive(out) {
		return
	}
	// On a repeat, the first /verdict poses the What-if rather than grading.
	// If the Tutor can't pose it, the learner grades themselves.
	noTutor := false
	if s.whatIfOwed() {
		if s.poseWhatIf(ctx, out) || ctx.Err() != nil {
			return
		}
		noTutor = true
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
		unchanged := a.lastCheck != nil && maps.EqualFunc(code, a.checked, bytes.Equal)
		switch {
		case confirmed && unchanged:
			// Shown with the question just answered.
		case unchanged && !a.lastCheck.Passed:
			fmt.Fprintln(out, "Checks still fail, as at your last /check.")
		default:
			o, _, ok := s.runChecks(ctx, code, out)
			if !ok {
				return
			}
			if o.Passed {
				report(o, "", out, &s.text)
			} else {
				fmt.Fprintln(out, "✗ "+o.Summary()+"\n  (/check shows the details)")
			}
		}
		g.code = code
		if !a.lastCheck.Passed {
			g.allowPass = false
			if !confirmed {
				fmt.Fprintln(out, "The checks don't pass, so the best possible Verdict is partly correct.")
			}
		}
	}
	reasoned := s.hasReasoning()
	if !reasoned {
		g.allowPass = false
		if !confirmed {
			fmt.Fprintln(out, "You haven't stated your reasoning in the chat, so the best possible Verdict is partly correct.")
		}
	}
	if !g.allowPass && !confirmed {
		s.askingVerdict = true
		fmt.Fprintln(out, "Get the Verdict anyway? [y]es / [n]o")
		return
	}
	switch {
	case noTutor:
		fmt.Fprintln(out, "Grade yourself instead, or /cancel and try /verdict again.")
	case s.tutor != nil:
		gates := tutor.Gates{ChecksPass: ex.Kind != exercise.Construction || s.active.lastCheck.Passed, Reasoned: reasoned}
		fmt.Fprintln(out, "Asking the Tutor for the Verdict…")
		v, err := s.tutor.Verdict(ctx, &s.active.st.Tutor, s.tutorInput(), gates)
		if err == nil {
			s.showVerdict(v, out)
			how := ending{
				justification: v.Justification, independence: v.Independence,
				tutor: s.tutor.Name() + "/" + tutor.PromptVersion, showAnswer: true,
			}
			if v.WhatIf != nil {
				how.whatIfStatus = v.WhatIf.Status
			}
			s.end(v.Outcome, how, g.code, out)
			return
		}
		if ctx.Err() != nil {
			fmt.Fprintln(out, "Cancelled; the Attempt is still active.")
			return
		}
		fmt.Fprintln(out, "The Tutor couldn't give a Verdict:", err)
		fmt.Fprintln(out, "Grade yourself instead, or /cancel and try /verdict again.")
	default:
		fmt.Fprintln(out, "\nNo Tutor is available, so grade yourself against the Rubric.")
	}
	s.revealConcept(out)
	md := ""
	if ex.Answer != "" {
		md += "## Expected answer\n" + ex.Answer + "\n\n"
	}
	md += "## Rubric\n" + numbered(ex.Rubric)
	s.mdBlock(out, md)
	s.grading = g
	fmt.Fprintln(out, "\n"+gradeChoices(g))
}

// revealConcept names a hidden Review's Concept, at its Verdict, and from
// then on the Attempt shows it. Self-grading shows the Rubric, so the
// Concept is revealed even if the learner goes back to the exercise.
func (s *Session) revealConcept(out io.Writer) {
	a := s.active
	if !a.hidden() {
		return
	}
	k, _ := s.catalog.Concept(a.ex.Concept)
	fmt.Fprintln(out, "\nConcept: "+k.Title)
	a.st.ConceptShown = true
	if err := workspace.Save(a.dir, a.st); err != nil {
		fmt.Fprintln(out, "Can't save the Attempt:", err)
	}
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
	whatIfStatus  string // the Tutor's judgement of the What-if, if it judged one
	switched      bool   // a Skip because something else was picked from the map
}

// showVerdict prints a Tutor Verdict.
func (s *Session) showVerdict(v tutor.Verdict, out io.Writer) {
	a := s.active
	rubric := a.ex.Rubric
	concept := ""
	if a.hidden() {
		k, _ := s.catalog.Concept(a.ex.Concept)
		concept = "Concept: " + k.Title + "\n\n"
	}
	block(out, rendered(func(out io.Writer) {
		fmt.Fprintf(out, "\n%s\n\n%s", s.text.verdict("Tutor Verdict: "+string(v.Outcome), v.Outcome == attempts.Pass), concept)
		fmt.Fprintln(out, s.text.sectionLabel("Rubric", 0))
		mark := map[string]string{"matched": "✓", "missed": "·", "wrong": "✗"}
		for _, p := range v.Rubric {
			fmt.Fprintln(out, s.text.labelled(fmt.Sprintf("  %s %d. ", mark[p.Status], p.Point), rubric[p.Point-1]))
			if p.Note != "" {
				fmt.Fprintln(out, s.text.labelled("       ", p.Status+": "+p.Note))
			}
		}
		// The What-if is judged like a Rubric point.
		if w := v.WhatIf; w != nil && a.st.WhatIf != nil {
			fmt.Fprintln(out, s.text.labelled("  "+mark[w.Status]+" What-if. ", a.st.WhatIf.Question))
			if w.Note != "" {
				fmt.Fprintln(out, s.text.labelled("       ", w.Status+": "+w.Note))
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
		ConceptHidden: a.st.HideConcept,
		Switched:      o == attempts.Skip && how.switched,
		WhatIfStatus:  how.whatIfStatus,
		Transcript:    a.st.Transcript,
		Started:       a.st.Started,
		Ended:         s.now(),
	}
	if a.st.WhatIf != nil {
		rec.WhatIf = a.st.WhatIf.Question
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

	in := s.tutorInput()
	if err := workspace.Remove(a.dir); err != nil {
		fmt.Fprintln(out, "Couldn't delete the workspace:", err)
	}
	s.active = nil
	s.finished = nil
	if o != attempts.Skip {
		in.Code, in.HideConcept, in.Repeat, in.WhatIf = code, false, false, nil
		in.Finished = exerciseEnding(o, how)
		s.finished = &finished{prompt: a.ex.ID + "> ", in: in, conv: a.st.Tutor}
	}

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
	s.askOn(out)
	fmt.Fprintln(out, "/next for the next exercise.")
}

// exerciseEnding says how an Attempt ended, for the Tutor.
func exerciseEnding(o attempts.Outcome, how ending) string {
	switch {
	case o == attempts.GiveUp:
		return "the learner gave up, and has been shown the Reference solution, explanation and key points"
	case how.selfGraded:
		return "the learner graded it themselves: " + string(o)
	}
	return "your Verdict was " + string(o)
}

// askOn says the Tutor can still be asked about what just finished.
func (s *Session) askOn(out io.Writer) {
	if s.tutor != nil && s.finished != nil {
		fmt.Fprintln(out, s.text.muted("Questions about it still go to the Tutor."))
	}
}

// leaveFinished forgets the Attempt or Rep that finished, and any Rep
// waiting, as something else starts.
func (s *Session) leaveFinished() {
	s.finished, s.nextRep = nil, nil
	s.cards++
}

// finishedChat sends a message about the Attempt or Rep that finished to
// the Tutor. The chat isn't recorded: the Attempt or Rep already is.
func (s *Session) finishedChat(ctx context.Context, text string, out io.Writer) {
	f := s.finished
	if s.tutor == nil {
		s.chatNote(out, "(No Tutor, so nothing was sent. /tutor picks one.)")
		return
	}
	in := f.in
	f.in.Transcript = append(f.in.Transcript, attempts.Message{Role: "learner", Text: text, At: s.now()})
	s.chatTurn("learner", text)
	reply, err := s.tutor.Say(ctx, &f.conv, in, text)
	if err != nil {
		s.tutorFailed(out, err, "")
		return
	}
	f.in.Transcript = append(f.in.Transcript, attempts.Message{Role: "tutor", Text: reply, At: s.now()})
	s.chatTurn("tutor", reply)
	s.tutorReply(reply, out)
}

// Finished reports whether an Attempt or Rep has just finished, so
// messages still go to its chat.
func (s *Session) Finished() bool { return s.active == nil && s.rep == nil && s.finished != nil }

// Cards counts the cards started this session.
func (s *Session) Cards() int { return s.cards }

// skipPrompt is the prompt while /skip waits for a yes or no.
const skipPrompt = "skip? "

// askSkip asks before /skip ends the active exercise: its workspace goes,
// and there's no undo.
func (s *Session) askSkip(out io.Writer) {
	if !s.requireActive(out) {
		return
	}
	s.skipping = true
	fmt.Fprintf(out, "Skip %s? Its workspace is deleted, and there's no undo. [y]es / [n]o\n", s.active.ex.ID)
}

// confirmSkip takes the answer to /skip: y skips, anything else keeps the
// exercise.
func (s *Session) confirmSkip(line string, out io.Writer) {
	s.skipping = false
	if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
		fmt.Fprintf(out, "Not skipped: %s is still open.\n", s.active.ex.ID)
		return
	}
	s.skip(out)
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

// leaveForMap leaves the open exercise for a pick from the map: it's
// paused if /next offered it, else skipped. It reports whether the
// exercise was left.
func (s *Session) leaveForMap(out io.Writer) bool {
	if s.pausesForMap() {
		return s.pause(out)
	}
	return s.skipForMap(out)
}

// pausesForMap reports whether leaving the open exercise for a pick from
// the map pauses it rather than skipping it.
func (s *Session) pausesForMap() bool {
	return s.active != nil && s.active.st.Scheduled && s.paused == nil
}

// pause sets the open exercise aside, its workspace and chat kept, with
// one line saying so; /next comes back to it. Nothing is recorded until
// it ends. It reports whether the exercise was paused.
func (s *Session) pause(out io.Writer) bool {
	a := s.active
	a.st.Paused = true
	if err := workspace.Save(a.dir, a.st); err != nil {
		a.st.Paused = false
		fmt.Fprintln(out, "Can't pause the exercise:", err)
		return false
	}
	s.paused, s.active = a, nil
	fmt.Fprintln(out, s.text.muted(a.ex.ID+" paused; /next comes back to it."))
	return true
}

// resumePaused makes the paused exercise the open one again and shows its
// card.
func (s *Session) resumePaused(out io.Writer) {
	a := s.paused
	a.st.Paused = false
	if err := workspace.Save(a.dir, a.st); err != nil {
		a.st.Paused = true
		fmt.Fprintln(out, "Can't resume the paused exercise:", err)
		return
	}
	s.paused, s.active = nil, a
	s.leaveFinished()
	s.beginChat(a.ex.Title, a.st.Transcript)
	s.describe("Paused · started "+a.st.Started.Format("Mon 2 Jan 15:04"), out)
}

// skipForMap ends the open exercise as a skip marked switched, for a pick
// from the map, with one line saying so. It reports whether the exercise
// ended.
func (s *Session) skipForMap(out io.Writer) bool {
	id := s.active.ex.ID
	var ended strings.Builder
	s.end(attempts.Skip, ending{switched: true}, nil, &ended)
	if s.active != nil {
		fmt.Fprint(out, ended.String()) // it couldn't be recorded
		return false
	}
	fmt.Fprintln(out, s.text.muted(id+" skipped; no effect on your schedule."))
	return true
}

// notes is the explanation without its "## " sections.
func notes(explanation string) string {
	if i := strings.Index(explanation, "\n## "); i >= 0 {
		explanation = explanation[:i]
	}
	return strings.TrimSpace(explanation)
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

// reviewsDueNow counts the Reviews due now.
func (s *Session) reviewsDueNow(h []attempts.Attempt) int {
	now := s.now()
	n := 0
	for _, d := range schedule.Upcoming(s.curriculum, h, now.Location()) {
		if !now.Before(d.At) {
			n++
		}
	}
	return n
}

// reviewsDue is a count of Reviews due: "1 Review due", "2 Reviews due".
func reviewsDue(n int) string {
	if n == 1 {
		return "1 Review due"
	}
	return fmt.Sprintf("%d Reviews due", n)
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
	if s.paused != nil {
		parts = append(parts, "an exercise is paused (/next comes back to it)")
	}
	switch {
	case due > 0:
		parts = append(parts, reviewsDue(due))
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
