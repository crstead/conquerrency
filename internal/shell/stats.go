package shell

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/schedule"
)

// statsDays is how many days the activity strip shows, today last.
const statsDays = 14

// maxCounted caps the time one Attempt or Rep adds to "time spent", so
// one left open overnight doesn't swamp the week.
const maxCounted = 2 * time.Hour

// stats shows where you stand: an overview, your activity, outcomes, the
// Concepts by Mastery, Drill progress, upcoming Reviews and the Concepts
// missed most. A section with nothing to say is left out.
func (s *Session) stats(out io.Writer) {
	h, ok := s.history(out)
	if !ok {
		return
	}
	now := s.now()
	masteries := schedule.Masteries(h)
	title := func(id string) string { k, _ := s.catalog.Concept(id); return k.Title }
	var reps []attempts.Rep
	if len(s.drills) > 0 {
		var err error
		if reps, err = s.log.Reps(); err != nil {
			fmt.Fprintln(out, "Can't read the Rep log:", err)
			return
		}
	}
	var states []schedule.DrillState
	if len(s.drills) > 0 {
		if states, ok = s.drillStates(out); !ok {
			return
		}
	}
	section := func(heading string) {
		fmt.Fprintln(out)
		fmt.Fprintln(out, heading)
	}

	// Overview.
	if len(masteries) == 0 {
		fmt.Fprintf(out, "No Concepts started yet (%d to go).\n", len(s.catalog.Concepts))
		if s.active == nil && s.rep == nil && !slices.ContainsFunc(h, func(a attempts.Attempt) bool { return a.Outcome.Graded() }) {
			fmt.Fprintln(out, s.text.muted("/next starts your first exercise."))
		}
		if len(states) > 0 {
			fmt.Fprintln(out, s.drillSummary(states))
		}
	} else {
		fmt.Fprintln(out, "Overview")
		levels := []string{fmt.Sprintf("%d of %d started", len(masteries), len(s.catalog.Concepts))}
		for i, name := range exercise.Levels {
			n, started := 0, 0
			for _, k := range s.catalog.Concepts {
				if k.Level == i+1 {
					n++
					if _, ok := masteries[k.ID]; ok {
						started++
					}
				}
			}
			if n > 0 {
				levels = append(levels, fmt.Sprintf("%s %d/%d", name, started, n))
			}
		}
		fmt.Fprintln(out, "  Concepts   "+strings.Join(levels, " · "))
		if len(states) > 0 {
			fmt.Fprintln(out, "  Drills      "+strings.TrimPrefix(s.drillSummary(states), "Drills: "))
		}
		seen := map[string]bool{}
		for _, a := range h {
			if a.Outcome.Graded() {
				seen[a.Exercise] = true
			}
		}
		fmt.Fprintf(out, "  Exercises  %d of %d seen\n", len(seen), len(s.catalog.Exercises))
	}

	s.activity(out, h, reps, now, section)
	s.outcomes(out, h, now, section)

	if len(masteries) > 0 {
		section("Concepts by Mastery")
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

	s.drillProgress(out, states, now, section)

	if up := schedule.Upcoming(s.curriculum, h, now.Location()); len(up) > 0 {
		section("Upcoming Reviews")
		for _, d := range up[:min(len(up), 8)] {
			fmt.Fprintf(out, "  %-20s %s  %s\n", s.when(d.At), mastery(d.Mastery), title(d.Concept))
		}
	}

	// Weakest: most fails or give-ups in each Concept's last 5 graded
	// Attempts, with the latest outcome to show which way it's going.
	recent := map[string][]attempts.Outcome{}
	for _, a := range h {
		if a.Outcome.Graded() {
			recent[a.Concept] = append(recent[a.Concept], a.Outcome)
		}
	}
	type weak struct {
		id        string
		fails, of int
		last      attempts.Outcome
	}
	var ws []weak
	for id, os := range recent {
		last := os[len(os)-1]
		os = os[max(len(os)-5, 0):]
		n := 0
		for _, o := range os {
			if o == attempts.Fail || o == attempts.GiveUp {
				n++
			}
		}
		if n > 0 {
			ws = append(ws, weak{id, n, len(os), last})
		}
	}
	slices.SortFunc(ws, func(a, b weak) int {
		if a.fails != b.fails {
			return b.fails - a.fails
		}
		return strings.Compare(a.id, b.id)
	})
	if len(ws) > 0 {
		section("Most missed Concepts")
		for _, w := range ws[:min(len(ws), 3)] {
			fmt.Fprintf(out, "  %s: %d of the last %d Attempts failed · last: %s\n", title(w.id), w.fails, w.of, w.last)
		}
	}
}

// activity shows which of the last statsDays days you practised, your
// streak, and this week's Attempts, Reps and time spent.
func (s *Session) activity(out io.Writer, h []attempts.Attempt, reps []attempts.Rep, now time.Time, section func(string)) {
	day := func(t time.Time) time.Time {
		y, m, d := t.In(now.Location()).Date()
		return time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	}
	today := day(now)
	weekStart := today.AddDate(0, 0, -6)
	active := map[time.Time]bool{}
	var weekAttempts, weekReps int
	var spent time.Duration
	count := func(start, end time.Time) {
		if end.IsZero() {
			return
		}
		active[day(end)] = true
		if !end.Before(weekStart) {
			if d := end.Sub(start); d > 0 {
				spent += min(d, maxCounted)
			}
		}
	}
	for _, a := range h {
		if !a.Outcome.Graded() {
			continue // skips and reset markers
		}
		count(a.Started, a.Ended)
		if !a.Ended.Before(weekStart) {
			weekAttempts++
		}
	}
	for _, r := range reps {
		if r.Outcome == attempts.Skip {
			continue // a skipped Rep doesn't count either way
		}
		count(r.Started, r.Ended)
		if !r.Ended.Before(weekStart) {
			weekReps++
		}
	}
	if len(active) == 0 {
		return
	}
	section("Activity")
	var strip strings.Builder
	for i := statsDays - 1; i >= 0; i-- {
		if active[today.AddDate(0, 0, -i)] {
			strip.WriteString("▪")
		} else {
			strip.WriteString("·")
		}
	}
	fmt.Fprintf(out, "  %s  today\n", s.text.meter(strip.String()))
	// The streak runs back from today, or from yesterday if you haven't
	// practised yet today.
	streak := 0
	d := today
	if !active[d] {
		d = d.AddDate(0, 0, -1)
	}
	for active[d] {
		streak++
		d = d.AddDate(0, 0, -1)
	}
	streakText := "No streak"
	if streak > 0 {
		streakText = "Streak " + plural(streak, "day")
	}
	week := fmt.Sprintf("This week: %s · %s · %s", plural(weekAttempts, "Attempt"), plural(weekReps, "Rep"), minutes(spent))
	fmt.Fprintf(out, "  %s · %s\n", streakText, week)
}

// minutes shows a duration as "45 min" or "2 h 5 min".
func minutes(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	if m < 60 {
		return fmt.Sprintf("%d min", m)
	}
	return fmt.Sprintf("%d h %d min", m/60, m%60)
}

// outcomes counts graded Attempts by outcome, in the last 30 days and in
// all, and how many Tutor Verdicts found the work independent.
func (s *Session) outcomes(out io.Writer, h []attempts.Attempt, now time.Time, section func(string)) {
	kinds := []attempts.Outcome{attempts.Pass, attempts.Partly, attempts.Fail, attempts.GiveUp}
	recent, all := map[attempts.Outcome]int{}, map[attempts.Outcome]int{}
	since := now.AddDate(0, 0, -30)
	graded, tutored, independent := 0, 0, 0
	for _, a := range h {
		if !a.Outcome.Graded() {
			continue
		}
		graded++
		all[a.Outcome]++
		if !a.Ended.Before(since) {
			recent[a.Outcome]++
		}
		if a.Tutor != "" && a.Outcome != attempts.GiveUp {
			tutored++
			if a.Independence == "independent" {
				independent++
			}
		}
	}
	if graded == 0 {
		return
	}
	section("Outcomes")
	fmt.Fprintf(out, "  %-16s %12s %9s\n", "", "last 30 days", "all time")
	for _, o := range kinds {
		fmt.Fprintf(out, "  %-16s %12d %9d\n", o, recent[o], all[o])
	}
	if tutored > 0 {
		fmt.Fprintf(out, "  Without help: %d of %d Tutor Verdicts found the work independent\n", independent, tutored)
	}
}

// drillProgress lists the Drills being learned, with their clean days toward
// Fluency, and the Fluent ones due for maintenance.
func (s *Session) drillProgress(out io.Writer, states []schedule.DrillState, now time.Time, section func(string)) {
	name := func(id string) string {
		if k, ok := s.catalog.Drill(id); ok {
			return drillName(k)
		}
		return id
	}
	var learning, due []schedule.DrillState
	for _, st := range states {
		switch {
		case st.Status == schedule.DrillLearning:
			learning = append(learning, st)
		case st.DueAt(now):
			due = append(due, st)
		}
	}
	rows := func(heading string, sts []schedule.DrillState, note func(schedule.DrillState) string) {
		if len(sts) == 0 {
			return
		}
		section(heading)
		w := 0
		for _, st := range sts {
			w = max(w, len([]rune(name(st.ID))))
		}
		for _, st := range sts {
			fmt.Fprintf(out, "  %-*s  %s\n", w, name(st.ID), note(st))
		}
	}
	rows("Drills learning", learning, func(st schedule.DrillState) string {
		return fmt.Sprintf("%d of %d clean days", st.CleanDays, schedule.FluentDays)
	})
	rows("Drills due for maintenance", due, func(schedule.DrillState) string { return "/drill" })
}
