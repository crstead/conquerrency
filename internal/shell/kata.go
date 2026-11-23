package shell

import (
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

// rep is the Kata Rep in progress, one of a Warm-up.
type rep struct {
	k         *exercise.Kata
	dir       string
	st        workspace.State
	lastCheck *check.Outcome
	lastRun   string
}

// kataStates replays the Reps into a state per Kata, in list order.
func (s *Session) kataStates(out io.Writer) ([]schedule.KataState, bool) {
	reps, err := s.log.Reps()
	if err != nil {
		fmt.Fprintln(out, "Can't read the Rep log:", err)
		return nil, false
	}
	return schedule.KataStates(s.katas, reps, s.now().Location()), true
}

// kataState is the state of one Kata.
func kataState(states []schedule.KataState, id string) schedule.KataState {
	i := slices.IndexFunc(states, func(st schedule.KataState) bool { return st.ID == id })
	if i < 0 {
		return schedule.KataState{ID: id}
	}
	return states[i]
}

// handleRep handles a line during a Rep; handled is false for commands
// that work the same as outside one.
func (s *Session) handleRep(ctx context.Context, cmd, line, msg string, out io.Writer) (handled bool) {
	if !strings.HasPrefix(line, "/") {
		s.repChat(ctx, msg, out)
		return true
	}
	switch cmd {
	case "/check":
		s.repCheck(ctx, out)
	case "/run":
		s.repRun(ctx, out)
	case "/skip":
		s.endRep(attempts.Skip, out)
	case "/giveup":
		s.endRep(attempts.GiveUp, out)
	case "/verdict":
		fmt.Fprintln(out, "Katas have no Verdict: a passing /check ends the Rep.")
	case "/next", "/practice":
		fmt.Fprintf(out, "The Warm-up comes first: finish %s with /check, or /skip or /giveup to move on.\n", s.rep.k.ID)
	case "/warmup":
		fmt.Fprintf(out, "You're in a Warm-up already: %s is active.\n", s.rep.k.ID)
	default:
		return false
	}
	return true
}

// warmup starts a Warm-up: up to schedule.WarmUpSize Reps, one after the
// other.
func (s *Session) warmup(out io.Writer) {
	if s.active != nil {
		fmt.Fprintf(out, "%s is still active: finish it with /verdict, /skip or /giveup first. A Warm-up comes before your main practice.\n", s.active.ex.ID)
		return
	}
	if len(s.katas) == 0 {
		fmt.Fprintln(out, "There are no Katas yet.")
		return
	}
	states, ok := s.kataStates(out)
	if !ok {
		return
	}
	picks := schedule.WarmUp(states, s.now())
	if len(picks) == 0 {
		fmt.Fprint(out, "No Katas ready: every Kata is fluent and none is due for maintenance.")
		if due := nextMaintenance(states); !due.IsZero() {
			fmt.Fprintf(out, " Next maintenance: %s.", s.when(due))
		}
		fmt.Fprintln(out)
		return
	}
	var queue []string
	for _, p := range picks[1:] {
		queue = append(queue, p.Kata)
	}
	s.startRep(picks[0].Kata, 0, queue, states, out)
}

// nextMaintenance is the soonest maintenance due date, zero if none.
func nextMaintenance(states []schedule.KataState) time.Time {
	var next time.Time
	for _, st := range states {
		if st.Status == schedule.KataFluent && (next.IsZero() || st.Due.Before(next)) {
			next = st.Due
		}
	}
	return next
}

// startRep starts a Rep of the Kata id; done Reps of the Warm-up came
// before it and queue follows.
func (s *Session) startRep(id string, done int, queue []string, states []schedule.KataState, out io.Writer) {
	k, ok := s.catalog.Kata(id)
	if !ok {
		fmt.Fprintf(out, "No Kata %q.\n", id)
		return
	}
	st := workspace.State{Kata: id, Started: s.now(), Rep: workspace.RepState{
		Maintenance: kataState(states, id).Status == schedule.KataFluent,
		Done:        done,
		Queue:       queue,
	}}
	dir, err := workspace.Create(s.root, k.Starter, st)
	if err != nil {
		fmt.Fprintln(out, "Can't create the workspace:", err)
		return
	}
	s.rep = &rep{k: k, dir: dir, st: st}
	s.beginChat(kataName(k), nil)
	s.describeKata("", out)
}

// describeKata shows the active Kata as a card, its spec and a generated
// "How to finish". note says why it's showing, if anything.
func (s *Session) describeKata(note string, out io.Writer) {
	r := s.rep
	n := r.st.Rep.Done + 1
	first := fmt.Sprintf("Warm-up · Rep %d of %d", n, n+len(r.st.Rep.Queue))
	if note != "" {
		first = note + " · " + first
	}
	lines := []string{first}
	if states, ok := s.kataStates(io.Discard); ok {
		lines = append(lines, repStanding(kataState(states, r.k.ID), r.st.Rep.Maintenance))
	}
	if len(r.k.Concepts) > 0 {
		lines = append(lines, "Drills: "+s.conceptTitles(r.k.Concepts))
	}
	title, body := kataName(r.k), "## Your task\n"+strings.TrimSpace(r.k.Spec)+"\n\n## How to finish\n"+s.kataHowToFinish()
	block(out, func() string {
		return s.text.card(title, lines, kataBadge) + "\n\n" + s.text.md(body, 0) + "\n"
	})
}

// kataName is how a Kata shows: its title, then its id in brackets, so
// the ids /map lists can be matched to it.
func kataName(k *exercise.Kata) string {
	return k.Title + " (" + k.ID + ")"
}

// repStanding describes where the Kata stands, for its card.
func repStanding(st schedule.KataState, maintenance bool) string {
	switch {
	case maintenance:
		return "Fluent · maintenance Rep: a clean one keeps it fluent"
	case st.Reps == 0:
		return "Learning · first Rep: a clean one makes it fluent at once"
	}
	return fmt.Sprintf("Learning · clean on %d of %d days", st.CleanDays, schedule.FluentDays)
}

// conceptTitles joins the titles of Concepts.
func (s *Session) conceptTitles(ids []string) string {
	var titles []string
	for _, id := range ids {
		k, _ := s.catalog.Concept(id)
		titles = append(titles, k.Title)
	}
	return strings.Join(titles, "; ")
}

// kataHowToFinish is the numbered checklist for the active Rep.
func (s *Session) kataHowToFinish() string {
	r := s.rep
	var edit []string
	for _, name := range slices.Sorted(maps.Keys(r.k.Starter)) {
		edit = append(edit, "`"+name+"`")
	}
	return strings.Join([]string{
		"1. Edit " + strings.Join(edit, ", ") + " in `" + displayPath(r.dir) + "/` to the spec. No tests are provided; `/run` builds your code and runs any tests you add yourself.",
		"2. `/check` runs " + s.checksDescription(s.kataSettings(r.k)) + ". A pass ends the Rep.",
		"3. It's a Clean rep if your first `/check` passes and you don't ask the Tutor. `/skip` moves on without counting; `/giveup` shows the Canonical version.",
	}, "\n")
}

// kataSettings are the configured defaults with the Kata's own overrides.
func (s *Session) kataSettings(k *exercise.Kata) check.Settings {
	return s.settingsFor(k.Check, k.Settings)
}

// saveRep saves the Rep in progress.
func (s *Session) saveRep(out io.Writer) {
	if err := workspace.Save(s.rep.dir, s.rep.st); err != nil {
		fmt.Fprintln(out, "Can't save the Rep:", err)
	}
}

func (s *Session) repCheck(ctx context.Context, out io.Writer) {
	r := s.rep
	code, err := workspace.Code(r.dir)
	if err != nil {
		fmt.Fprintln(out, "Can't read the workspace:", err)
		return
	}
	o, log, ok := s.runCheck(ctx, r.dir, code, r.k.Tests, s.kataSettings(r.k), out)
	if !ok {
		return
	}
	r.lastCheck = o
	r.st.Rep.Checks++
	if !o.Passed {
		r.st.Rep.FailedChecks++
	}
	s.saveRep(out)
	report(o, log, out)
	s.chatTurn("mark", checkMark(o))
	if o.Passed {
		s.endRep(attempts.Pass, out)
	}
}

// repRun builds the code and runs any tests the learner wrote; the hidden
// tests stay out of it.
func (s *Session) repRun(ctx context.Context, out io.Writer) {
	r := s.rep
	code, err := workspace.Code(r.dir)
	if err != nil {
		fmt.Fprintln(out, "Can't read the workspace:", err)
		return
	}
	var captured strings.Builder
	defer func() { r.lastRun = trimOutput(captured.String(), 80) }()
	out = io.MultiWriter(out, &captured)
	if !slices.ContainsFunc(slices.Collect(maps.Keys(code)), func(n string) bool { return strings.HasSuffix(n, "_test.go") }) {
		if err := check.Build(ctx, code); err != nil {
			fmt.Fprintln(out, "✗ build failed\n"+indent(trimOutput(err.Error(), 40)))
			return
		}
		fmt.Fprintln(out, "✓ It builds. There are no tests in the workspace: add a _test.go to try your code, or /check.")
		return
	}
	fmt.Fprintln(out, "Running your tests once with -race…")
	o, err := check.Run(ctx, code, check.Settings{CPU: "4", Count: 1, Timeout: s.kataSettings(r.k).Timeout})
	if err != nil {
		fmt.Fprintln(out, "Couldn't run:", err)
		return
	}
	report(o, "", out)
}

// repChat sends a message to the Tutor; doing so means the Rep isn't
// clean.
func (s *Session) repChat(ctx context.Context, text string, out io.Writer) {
	r := s.rep
	if s.tutor == nil {
		s.chatNote(out, "(No Tutor, so nothing was sent. /tutor picks one.)")
		return
	}
	in := s.repTutorInput()
	first := !r.st.Rep.Tutored
	r.st.Transcript = append(r.st.Transcript, attempts.Message{Role: "learner", Text: text, At: s.now()})
	s.chatTurn("learner", text)
	r.st.Rep.Tutored = true
	s.saveRep(out)
	if first {
		s.chatNote(out, "Asking the Tutor means this Rep won't be clean.")
	}
	reply, err := s.tutor.Say(ctx, &r.st.Tutor, in, text)
	if err != nil {
		s.tutorFailed(out, err, "")
		return
	}
	r.st.Transcript = append(r.st.Transcript, attempts.Message{Role: "tutor", Text: reply, At: s.now()})
	s.chatTurn("tutor", reply)
	s.saveRep(out)
	s.tutorReply(reply, out)
}

// repTutorInput is the state of the Rep for the Tutor.
func (s *Session) repTutorInput() tutor.Input {
	r := s.rep
	code, _ := workspace.Code(r.dir)
	in := tutor.Input{Kata: r.k, ConceptTitle: s.conceptTitles(r.k.Concepts), Code: code, Run: r.lastRun, Transcript: r.st.Transcript}
	if r.lastCheck != nil {
		in.Check = checkText(r.lastCheck, tutorLines, "")
	}
	return in
}

// endRep records the Rep, shows what's due, deletes the workspace and
// starts the next Rep of the Warm-up, if any.
func (s *Session) endRep(o attempts.Outcome, out io.Writer) {
	r := s.rep
	before, ok := s.kataStates(out)
	if !ok {
		return
	}
	rs := r.st.Rep
	rec := attempts.Rep{
		Kata:        r.k.ID,
		Outcome:     o,
		Clean:       o == attempts.Pass && rs.FailedChecks == 0 && !rs.Tutored && !rs.Reference,
		Maintenance: rs.Maintenance,
		Checks:      rs.Checks,
		Tutored:     rs.Tutored,
		Started:     r.st.Started,
		Ended:       s.now(),
	}
	if err := s.log.AppendRep(rec); err != nil {
		fmt.Fprintln(out, "Can't record the Rep (workspace kept):", err)
		return
	}
	s.chatTurn("mark", "Rep recorded: "+string(o))

	switch o {
	case attempts.Pass:
		headline := repHeadline(rec, rs)
		block(out, func() string { return "\n" + s.text.verdict(headline, rec.Clean) + "\n" })
		if !kataState(before, r.k.ID).Passed {
			fmt.Fprintln(out, "\nYour first pass of this Kata: here's the Canonical version.")
			s.mdBlock(out, canonical(r.k))
		}
	case attempts.GiveUp:
		s.mdBlock(out, canonical(r.k))
	}
	if err := workspace.Remove(r.dir); err != nil {
		fmt.Fprintln(out, "Couldn't delete the workspace:", err)
	}
	s.rep = nil
	s.lastKata = r.k.ID

	after, ok := s.kataStates(out)
	if !ok {
		return
	}
	// Skipping on to the next Rep opens on its card: its "Rep n of m"
	// says you've moved on, and /skip never counts.
	switch {
	case o != attempts.Skip:
		fmt.Fprintf(out, "\nRecorded. %s: %s.\n", kataName(r.k), s.standing(kataState(before, r.k.ID), kataState(after, r.k.ID)))
	case len(rs.Queue) == 0:
		fmt.Fprintln(out, "Skipped; it doesn't count either way.")
	}
	if len(rs.Queue) > 0 {
		// Skipping opens on the next card. Otherwise the page stays on the
		// Rep just done, and Esc (the card page) shows the next one.
		if o == attempts.Skip {
			s.startRep(rs.Queue[0], rs.Done+1, rs.Queue[1:], after, out)
			return
		}
		s.startRep(rs.Queue[0], rs.Done+1, rs.Queue[1:], after, io.Discard)
		if s.rep != nil {
			n := rs.Done + 2
			fmt.Fprintf(out, "\nNext: Rep %d of %d. Esc opens it.\n", n, n+len(rs.Queue)-1)
		}
		return
	}
	fmt.Fprintln(out, "Warm-up done. /next for an exercise.")
}

// repHeadline says how a passing Rep went.
func repHeadline(rec attempts.Rep, rs workspace.RepState) string {
	if rec.Clean {
		return "Clean rep: passed on the first /check"
	}
	var why []string
	if rs.FailedChecks > 0 {
		why = append(why, fmt.Sprintf("%d /check(s) failed first", rs.FailedChecks))
	}
	if rs.Tutored {
		why = append(why, "you asked the Tutor")
	}
	if rs.Reference {
		why = append(why, "you looked at the Canonical version")
	}
	return "Passed, not clean: " + strings.Join(why, "; ")
}

// standing describes a Kata's state after a Rep, given the state before.
func (s *Session) standing(before, after schedule.KataState) string {
	switch {
	case after.Status == schedule.KataFluent && before.Status != schedule.KataFluent:
		return "fluent now; maintenance " + s.when(after.Due)
	case after.Status == schedule.KataFluent:
		return "still fluent; next maintenance " + s.when(after.Due)
	case before.Status == schedule.KataFluent:
		return fmt.Sprintf("back to learning; it needs clean Reps on %d days to be fluent again", schedule.FluentDays)
	}
	return fmt.Sprintf("learning, clean on %d of %d days", after.CleanDays, schedule.FluentDays)
}

// canonical is the Canonical version and its notes, as markdown.
func canonical(k *exercise.Kata) string {
	md := "## Canonical version\n"
	for _, name := range slices.Sorted(maps.Keys(k.Canonical)) {
		md += "`" + name + "`\n```go\n" + strings.TrimRight(string(k.Canonical[name]), "\n") + "\n```\n\n"
	}
	return md + "## Notes\n" + strings.TrimSpace(k.Notes)
}

// reference shows the Canonical version of the active or last Kata, once
// you've passed it or given up (ADR 0003).
func (s *Session) reference(out io.Writer) {
	states, ok := s.kataStates(out)
	if !ok {
		return
	}
	id := s.lastKata
	if s.rep != nil {
		id = s.rep.k.ID
	} else if id == "" {
		if reps, err := s.log.Reps(); err == nil && len(reps) > 0 {
			id = reps[len(reps)-1].Kata
		}
	}
	k, found := s.catalog.Kata(id)
	if !found {
		fmt.Fprintln(out, "No Kata to show yet: /reference shows the active or last Kata's Canonical version.")
		return
	}
	if !kataState(states, id).Seen {
		fmt.Fprintf(out, "The Canonical version of %s shows once you've passed it or given up.\n", kataName(k))
		return
	}
	if s.rep != nil && !s.rep.st.Rep.Reference {
		s.rep.st.Rep.Reference = true
		s.saveRep(out)
		fmt.Fprintln(out, s.text.muted("Looking at the Canonical version means this Rep won't be clean."))
	}
	fmt.Fprintln(out, kataName(k))
	s.mdBlock(out, canonical(k))
}

// katasReady is the number of Reps a Warm-up would have now.
func (s *Session) katasReady() int {
	if len(s.katas) == 0 {
		return 0
	}
	states, ok := s.kataStates(io.Discard)
	if !ok {
		return 0
	}
	return len(schedule.WarmUp(states, s.now()))
}

// warmupHint suggests a Warm-up, at the start of the day's first session.
func (s *Session) warmupHint() string {
	if !s.firstToday || s.active != nil || s.rep != nil {
		return ""
	}
	switch n := s.katasReady(); n {
	case 0:
		return ""
	case 1:
		return "1 Kata ready · /warmup"
	default:
		return fmt.Sprintf("%d Katas ready · /warmup", n)
	}
}

// kataSummary is the /stats line for Katas.
func (s *Session) kataSummary(states []schedule.KataState) string {
	var fluent, learning, notStarted, due int
	for _, st := range states {
		switch st.Status {
		case schedule.KataFluent:
			fluent++
			if st.DueAt(s.now()) {
				due++
			}
		case schedule.KataLearning:
			learning++
		default:
			notStarted++
		}
	}
	if reps, err := s.log.Reps(); err == nil && len(reps) == 0 {
		return fmt.Sprintf("Katas: none started yet (%d to make fluent). /warmup drills them.", len(states))
	}
	return fmt.Sprintf("Katas: %d fluent · %d learning · %d not started · %d due for maintenance", fluent, learning, notStarted, due)
}

// firstSessionToday reports whether no session has started today, by the
// date stored in path, and stores today's. An empty path means yes.
func firstSessionToday(path string, now time.Time) bool {
	if path == "" {
		return true
	}
	today := now.Format(time.DateOnly)
	data, _ := os.ReadFile(path)
	if strings.TrimSpace(string(data)) == today {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		os.WriteFile(path, []byte(today+"\n"), 0o644)
	}
	return true
}
