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

// rep is the Drill Rep in progress, one of a Drill session.
type rep struct {
	k         *exercise.Drill
	dir       string
	st        workspace.State
	lastCheck *check.Outcome
	lastRun   string
	switched  bool // ending as a skip because another Drill was picked
}

// drillStates replays the Reps into a state per Drill, in list order.
func (s *Session) drillStates(out io.Writer) ([]schedule.DrillState, bool) {
	reps, err := s.log.Reps()
	if err != nil {
		fmt.Fprintln(out, "Can't read the Rep log:", err)
		return nil, false
	}
	return schedule.DrillStates(s.drills, reps, s.now().Location()), true
}

// drillState is the state of one Drill.
func drillState(states []schedule.DrillState, id string) schedule.DrillState {
	i := slices.IndexFunc(states, func(st schedule.DrillState) bool { return st.ID == id })
	if i < 0 {
		return schedule.DrillState{ID: id}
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
		s.endRep(attempts.Skip, out, true)
	case "/giveup":
		s.endRep(attempts.GiveUp, out, true)
	case "/verdict":
		fmt.Fprintln(out, "Drills have no Verdict: a passing /check ends the Rep.")
	case "/next", "/practice":
		// Leaving the session: the Rep ends as a Skip, marked switched
		// as it isn't declining the Drill, then the command runs as usual.
		s.rep.switched = true
		if !s.endRep(attempts.Skip, io.Discard, false) {
			s.rep.switched = false
			fmt.Fprintln(out, "Couldn't end the Rep, so the Drill session goes on.")
			return true
		}
		fmt.Fprintln(out, s.text.muted("Drill session ended; the Rep counted as skipped."))
		return false
	case "/drill":
		if id := strings.TrimSpace(strings.TrimPrefix(line, cmd)); id != "" {
			s.pickDrill(id, out)
			return true
		}
		fmt.Fprintf(out, "You're in a Drill session already: %s is active.\n", s.rep.k.ID)
	default:
		return false
	}
	return true
}

// drillSession starts a Drill session: Reps one after the other until
// you do something else (see schedule.DrillSession). When only Drills
// skipped today are left, it offers them again, so you're never locked
// out. With a Drill's id, it starts with a Rep of that one (see
// pickDrill).
func (s *Session) drillSession(id string, out io.Writer) {
	if s.active != nil {
		fmt.Fprintf(out, "%s is still active: finish it with /verdict, /skip or /giveup first. A Drill session comes before your main practice.\n", s.active.ex.ID)
		return
	}
	if len(s.drills) == 0 {
		fmt.Fprintln(out, "There are no Drills yet.")
		return
	}
	if id != "" {
		s.pickDrill(id, out)
		return
	}
	if p := s.nextRep; p != nil {
		s.startRep(p.pick, p.done, p.since, out)
		return
	}
	states, ok := s.drillStates(out)
	if !ok {
		return
	}
	now := s.now()
	since := startOfDay(now)
	picks, ok := s.drillPicks(states, since, out)
	if !ok {
		return
	}
	if len(picks) == 0 {
		// Only Drills skipped today, if any: offer them again.
		since = now
		if picks, ok = s.drillPicks(states, since, out); !ok {
			return
		}
	}
	if len(picks) == 0 {
		if s.repsToday() {
			fmt.Fprintln(out, "Every Drill you can do today has had its Rep. /next gives an exercise.")
			return
		}
		fmt.Fprint(out, "No Drills ready: every Drill is fluent and none is due for maintenance.")
		if due := nextMaintenance(states); !due.IsZero() {
			fmt.Fprintf(out, " Next maintenance: %s.", s.when(due))
		}
		fmt.Fprintln(out)
		return
	}
	s.startRep(picks[0], 0, since, out)
}

// pickDrill starts a Rep of the Drill you chose, by /drill <id> or on the
// map, even one done today: you asked for it, and Fluency still counts at
// most one Clean rep a day. It starts a Drill session of your own, at its
// Rep 1. During a Rep, that Rep ends as a skip first, marked switched, so
// the session offers it again later; Drills declined with /skip earlier
// in the session stay out (the new session keeps its start). Either way
// the session goes on after the chosen Rep, as usual.
func (s *Session) pickDrill(id string, out io.Writer) {
	k, ok := s.catalog.Drill(id)
	if !ok {
		fmt.Fprintf(out, "No Drill %q. /drill then a space lists them.\n", id)
		return
	}
	states, ok := s.drillStates(out)
	if !ok {
		return
	}
	since := startOfDay(s.now())
	if r := s.rep; r != nil {
		if r.k.ID == id {
			fmt.Fprintf(out, "%s is the Rep you're on already.\n", drillName(k))
			return
		}
		since = r.st.Rep.Since
		r.switched = true
		if !s.endRep(attempts.Skip, io.Discard, false) {
			r.switched = false
			fmt.Fprintln(out, "Couldn't end the Rep, so it goes on.")
			return
		}
		fmt.Fprintln(out, s.text.muted(drillName(r.k)+" skipped; it counts for nothing."))
	}
	// Any Rep of a Fluent Drill is a maintenance Rep (schedule.DrillStates).
	maintenance := drillState(states, id).Status == schedule.DrillFluent
	s.startRep(schedule.RepPick{Drill: id, Maintenance: maintenance}, 0, since, out)
}

// drillPicks is what a Drill session offers now, given since (see
// schedule.DrillSession).
func (s *Session) drillPicks(states []schedule.DrillState, since time.Time, out io.Writer) ([]schedule.RepPick, bool) {
	reps, err := s.log.Reps()
	if err != nil {
		fmt.Fprintln(out, "Can't read the Rep log:", err)
		return nil, false
	}
	concept := ""
	if h, err := s.log.All(); err == nil {
		concept, _ = schedule.NextNew(s.curriculum, h)
	}
	return schedule.DrillSession(s.drills, states, reps, s.now(), since, concept), true
}

// repsToday reports whether any Drill has had a Rep today, skips aside.
func (s *Session) repsToday() bool {
	reps, err := s.log.Reps()
	if err != nil {
		return false
	}
	today := startOfDay(s.now())
	return slices.ContainsFunc(reps, func(r attempts.Rep) bool {
		return r.Outcome != attempts.Skip && !r.Ended.Before(today)
	})
}

// startOfDay is the start of t's calendar day, in its location.
func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// nextMaintenance is the soonest maintenance due date, zero if none.
func nextMaintenance(states []schedule.DrillState) time.Time {
	var next time.Time
	for _, st := range states {
		if st.Status == schedule.DrillFluent && (next.IsZero() || st.Due.Before(next)) {
			next = st.Due
		}
	}
	return next
}

// startRep starts a Rep of the picked Drill; done Reps of the Drill
// session came before it, which offers Drills skipped from since on no
// more.
func (s *Session) startRep(p schedule.RepPick, done int, since time.Time, out io.Writer) {
	k, ok := s.catalog.Drill(p.Drill)
	if !ok {
		fmt.Fprintf(out, "No Drill %q.\n", p.Drill)
		return
	}
	st := workspace.State{Drill: p.Drill, Started: s.now(), Rep: workspace.RepState{
		Maintenance: p.Maintenance,
		Done:        done,
		Since:       since,
	}}
	dir, err := workspace.Create(s.root, k.Starter, st)
	if err != nil {
		fmt.Fprintln(out, "Can't create the workspace:", err)
		return
	}
	s.rep = &rep{k: k, dir: dir, st: st}
	s.leaveFinished()
	s.beginChat(drillName(k), nil)
	s.describeDrill("", out)
}

// describeDrill shows the active Drill as a card, its spec and a generated
// "How to finish". note says why it's showing, if anything.
func (s *Session) describeDrill(note string, out io.Writer) {
	r := s.rep
	first := fmt.Sprintf("Drill session · Rep %d", r.st.Rep.Done+1)
	if note != "" {
		first = note + " · " + first
	}
	lines := []string{first}
	if states, ok := s.drillStates(io.Discard); ok {
		lines = append(lines, repStanding(drillState(states, r.k.ID), r.st.Rep.Maintenance))
	}
	if len(r.k.Concepts) > 0 {
		lines = append(lines, "Concepts: "+s.conceptTitles(r.k.Concepts))
	}
	title, body := drillName(r.k), "## Your task\n"+strings.TrimSpace(r.k.Spec)+"\n\n## How to finish\n"+s.drillHowToFinish()
	block(out, func() string {
		return s.text.card(title, lines, drillBadge) + "\n\n" + s.text.md(body, 0) + "\n\n" + s.text.muted(s.tutorLine()) + "\n"
	})
}

// drillName is how a Drill shows: its title, then its id in brackets, so
// the ids /map lists can be matched to it.
func drillName(k *exercise.Drill) string {
	return k.Title + " (" + k.ID + ")"
}

// repStanding describes where the Drill stands, for its card.
func repStanding(st schedule.DrillState, maintenance bool) string {
	switch {
	case maintenance:
		return "Fluent · maintenance Rep: a clean one keeps it fluent"
	case st.Reps == 0:
		return "New"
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

// drillHowToFinish is the numbered checklist for the active Rep.
func (s *Session) drillHowToFinish() string {
	r := s.rep
	var edit []string
	for _, name := range slices.Sorted(maps.Keys(r.k.Starter)) {
		edit = append(edit, "`"+name+"`")
	}
	return strings.Join([]string{
		"1. Edit " + strings.Join(edit, ", ") + " in `" + displayPath(r.dir) + "/` to the spec. No tests are provided; `/run` builds your code and runs any tests you add yourself.",
		"2. `/check` runs " + s.checksDescription(s.drillSettings(r.k)) + ". A pass ends the Rep.",
		"3. It's a Clean rep if your first `/check` passes and you don't ask the Tutor. `/skip` moves on without counting; `/giveup` shows the Canonical version.",
	}, "\n")
}

// drillSettings are the configured defaults with the Drill's own overrides.
func (s *Session) drillSettings(k *exercise.Drill) check.Settings {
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
	o, log, ok := s.runCheck(ctx, r.dir, code, r.k.Tests, s.drillSettings(r.k), out)
	if !ok {
		return
	}
	r.lastCheck = o
	r.st.Rep.Checks++
	if !o.Passed {
		r.st.Rep.FailedChecks++
	}
	s.saveRep(out)
	report(o, log, out, &s.text)
	s.chatTurn("mark", checkMark(o))
	if o.Passed {
		s.endRep(attempts.Pass, out, true)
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
	o, err := check.Run(ctx, code, check.Settings{CPU: "4", Count: 1, Timeout: s.drillSettings(r.k).Timeout})
	if err != nil {
		fmt.Fprintln(out, "Couldn't run:", err)
		return
	}
	report(o, "", out, &s.text)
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
	in := tutor.Input{Drill: r.k, ConceptTitle: s.conceptTitles(r.k.Concepts), Code: code, Run: r.lastRun, Transcript: r.st.Transcript}
	if r.lastCheck != nil {
		in.Check = checkText(r.lastCheck, tutorLines, "", nil)
	}
	return in
}

// endRep records the Rep, shows what's due, deletes the workspace and,
// if next, starts the next Rep of the Drill session. ok is false if the
// Rep couldn't be recorded, so it goes on.
func (s *Session) endRep(o attempts.Outcome, out io.Writer, next bool) (ok bool) {
	r := s.rep
	before, ok := s.drillStates(out)
	if !ok {
		return false
	}
	rs := r.st.Rep
	rec := attempts.Rep{
		Drill:       r.k.ID,
		Outcome:     o,
		Clean:       o == attempts.Pass && rs.FailedChecks == 0 && !rs.Tutored && !rs.Reference,
		Maintenance: rs.Maintenance,
		Checks:      rs.Checks,
		Tutored:     rs.Tutored,
		Switched:    o == attempts.Skip && r.switched,
		Started:     r.st.Started,
		Ended:       s.now(),
	}
	if err := s.log.AppendRep(rec); err != nil {
		fmt.Fprintln(out, "Can't record the Rep (workspace kept):", err)
		return false
	}
	s.chatTurn("mark", "Rep recorded: "+string(o))

	switch o {
	case attempts.Pass:
		headline := repHeadline(rec, rs)
		block(out, func() string { return "\n" + s.text.verdict(headline, rec.Clean) + "\n" })
		if !drillState(before, r.k.ID).Passed {
			fmt.Fprintln(out, "\nYour first pass of this Drill: here's the Canonical version.")
			s.mdBlock(out, canonical(r.k))
		}
	case attempts.GiveUp:
		s.mdBlock(out, canonical(r.k))
	}
	in := s.repTutorInput()
	if err := workspace.Remove(r.dir); err != nil {
		fmt.Fprintln(out, "Couldn't delete the workspace:", err)
	}
	s.rep = nil
	s.finished = nil
	if o != attempts.Skip {
		s.lastDrill = r.k.ID // a skipped Drill has nothing for /reference
		in.Finished = "the learner passed the checks"
		if o == attempts.GiveUp {
			in.Finished = "the learner gave up, and has been shown the Canonical version and its notes"
		}
		s.finished = &finished{prompt: "drill/" + r.k.ID + "> ", in: in, conv: r.st.Tutor}
	}

	after, ok := s.drillStates(out)
	if !ok {
		return true
	}
	if o != attempts.Skip {
		fmt.Fprintf(out, "\nRecorded. %s: %s.\n", drillName(r.k), s.standing(drillState(before, r.k.ID), drillState(after, r.k.ID)))
		s.askOn(out)
	}
	if !next {
		return true
	}
	picks, ok := s.drillPicks(after, rs.Since, out)
	if !ok {
		return true
	}
	if len(picks) == 0 {
		if o == attempts.Skip {
			fmt.Fprintln(out, "Skipped; it doesn't count either way.")
		}
		fmt.Fprintln(out, "\nThat's every Drill for today. /next gives an exercise.")
		return true
	}
	// Skipping opens on the next card: its "Rep n" says you've moved on.
	// Otherwise the prompt stays on the Rep just done, so you can ask the
	// Tutor about it, and /resume starts the next.
	if o == attempts.Skip {
		s.startRep(picks[0], rs.Done+1, rs.Since, out)
		return true
	}
	s.nextRep = &pendingRep{pick: picks[0], done: rs.Done + 1, since: rs.Since}
	// /next isn't named here: read as the way on, it ends the session.
	fmt.Fprintf(out, "\nNext: Rep %d. /resume opens it.\n", rs.Done+2)
	return true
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

// standing describes a Drill's state after a Rep, given the state before.
func (s *Session) standing(before, after schedule.DrillState) string {
	switch {
	case after.Status == schedule.DrillFluent && before.Status != schedule.DrillFluent:
		return "fluent now; maintenance " + s.when(after.Due)
	case after.Status == schedule.DrillFluent:
		return "still fluent; next maintenance " + s.when(after.Due)
	case before.Status == schedule.DrillFluent:
		return fmt.Sprintf("back to learning; it needs clean Reps on %d days to be fluent again", schedule.FluentDays)
	}
	return fmt.Sprintf("learning, clean on %d of %d days", after.CleanDays, schedule.FluentDays)
}

// canonical is the Canonical version and its notes, as markdown.
func canonical(k *exercise.Drill) string {
	md := "## Canonical version\n"
	for _, name := range slices.Sorted(maps.Keys(k.Canonical)) {
		md += "`" + name + "`\n```go\n" + strings.TrimRight(string(k.Canonical[name]), "\n") + "\n```\n\n"
	}
	return md + "## Notes\n" + strings.TrimSpace(k.Notes)
}

// reference shows the Canonical version of the active or last Drill, once
// you've passed it or given up (ADR 0003).
func (s *Session) reference(out io.Writer) {
	states, ok := s.drillStates(out)
	if !ok {
		return
	}
	id := s.lastDrill
	if s.rep != nil {
		id = s.rep.k.ID
	} else if id == "" {
		if reps, err := s.log.Reps(); err == nil {
			for i := len(reps) - 1; i >= 0 && id == ""; i-- {
				if reps[i].Outcome != attempts.Skip {
					id = reps[i].Drill
				}
			}
		}
	}
	k, found := s.catalog.Drill(id)
	if !found {
		fmt.Fprintln(out, "No Drill to show yet: /reference shows the active or last Drill's Canonical version.")
		return
	}
	if !drillState(states, id).Seen {
		fmt.Fprintf(out, "The Canonical version of %s shows once you've passed it or given up.\n", drillName(k))
		return
	}
	if s.rep != nil && !s.rep.st.Rep.Reference {
		s.rep.st.Rep.Reference = true
		s.saveRep(out)
		fmt.Fprintln(out, s.text.muted("Looking at the Canonical version means this Rep won't be clean."))
	}
	fmt.Fprintln(out, drillName(k))
	s.mdBlock(out, canonical(k))
}

// drillsReady is how many Drills a Drill session would offer now.
func (s *Session) drillsReady() int {
	if len(s.drills) == 0 {
		return 0
	}
	states, ok := s.drillStates(io.Discard)
	if !ok {
		return 0
	}
	picks, _ := s.drillPicks(states, startOfDay(s.now()), io.Discard)
	return len(picks)
}

// drillHint suggests a Drill session, at the start of the day's first session.
func (s *Session) drillHint() string {
	if !s.firstToday || s.active != nil || s.rep != nil {
		return ""
	}
	switch n := s.drillsReady(); n {
	case 0:
		return ""
	case 1:
		return "1 Drill ready · /drill"
	default:
		return fmt.Sprintf("%d Drills ready · /drill", n)
	}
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

// RepWaiting reports whether the Drill session's next Rep waits for
// /resume to start it.
func (s *Session) RepWaiting() bool { return s.nextRep != nil }
