package shell

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/schedule"
)

const (
	// statsDays is how many days the activity strip shows, today last.
	statsDays = 28
	// statsWindow is the days "How you're doing" looks back over, against
	// as many days before them.
	statsWindow = 30
	// statsPercentFrom is how many graded Attempts a window needs before
	// it shows percentages rather than counts.
	statsPercentFrom = 5
	// statsWeakFrom is how many graded Attempts a Topic needs to be called
	// the weakest.
	statsWeakFrom = 3
	// statsDropDays is how far back "Needs work" looks for Mastery drops.
	statsDropDays = 14
	// statsWidth is the widest a line of /stats gets.
	statsWidth = 64
	// barIndent is the columns before a Progress bar: the indent and the
	// label.
	barIndent = 4 + 11 + 2
	// minBarCells is the fewest columns the longest Progress bar shrinks
	// to on a narrow terminal.
	minBarCells = 12
)

// maxCounted caps the time one Attempt or Rep adds to time spent, so one
// left open overnight doesn't swamp the week.
const maxCounted = 2 * time.Hour

// statsPage holds what every section of /stats reads.
type statsPage struct {
	s         *Session
	out       io.Writer
	h         []attempts.Attempt
	reps      []attempts.Rep
	states    []schedule.DrillState
	masteries map[string]schedule.State
	now       time.Time
	today     time.Time
	started   bool // a section has been written
}

// stats shows where you stand, in sections: Progress, By Topic, How
// you're doing, Activity, Reviews ahead, Needs work and Drills. Every
// section but Progress is left out when it has nothing to say. Exercises
// are never named (ADR 0003): only Concepts, Topics, Drills, kinds and
// Difficulty levels.
func (s *Session) stats(out io.Writer) {
	h, ok := s.history(out)
	if !ok {
		return
	}
	p := &statsPage{s: s, out: out, h: h, masteries: schedule.Masteries(h), now: s.now()}
	p.today = p.day(p.now)
	if len(s.drills) > 0 {
		var err error
		if p.reps, err = s.log.Reps(); err != nil {
			fmt.Fprintln(out, "Can't read the Rep log:", err)
			return
		}
		p.states = schedule.DrillStates(s.drills, p.reps, p.now.Location())
	}
	p.progress()
	p.byTopic()
	p.doing()
	p.activity()
	p.reviews()
	p.needsWork()
	p.drills()
}

func (p *statsPage) section(name string) {
	if p.started {
		fmt.Fprintln(p.out)
	}
	p.started = true
	fmt.Fprintln(p.out, p.s.text.sectionLabel(name, 0))
}

// blockGap sets Progress's blocks (Concepts, Drills, and the line on
// where you stand) further apart than the bars inside them.
const blockGap = "\n\n"

// subheading names a block inside a section: wheat and bold on a
// terminal, plain off one.
func (p *statsPage) subheading(name string) string {
	if !p.s.text.styled.Load() {
		return name
	}
	return lipgloss.NewStyle().Foreground(headingColor).Bold(true).Render(name)
}

func (p *statsPage) line(format string, args ...any) {
	fmt.Fprintf(p.out, "  "+format+"\n", args...)
}

// day is the start of t's calendar day.
func (p *statsPage) day(t time.Time) time.Time {
	y, m, d := t.In(p.now.Location()).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, p.now.Location())
}

func (p *statsPage) title(concept string) string {
	k, _ := p.s.catalog.Concept(concept)
	return k.Title
}

// date is a day as "today", "yesterday" or "Thu 12 Nov".
func (p *statsPage) date(t time.Time) string {
	switch int(math.Round(p.today.Sub(p.day(t)).Hours() / 24)) {
	case 0:
		return "today"
	case 1:
		return "yesterday"
	}
	return t.Format("Mon 2 Jan")
}

// bar is a Progress bar as long as halves half-columns: done (passed, or
// fluent) of total in green, the rest faint, so green is the only colour
// to read. Green fills whole columns, the nearest to its share, so no
// half-cell leaves a gap where it meets the faint part; anything done
// gets at least one, and anything not done leaves at least one faint.
func (p *statsPage) bar(done, total, halves int) string {
	cols, d := (halves+1)/2, 0
	if total > 0 && done > 0 {
		d = max((2*done*cols+total)/(2*total), 1)
		if done < total {
			d = min(d, cols-1)
		}
	}
	full, empty := strings.Repeat("█", d), strings.Repeat("░", cols-d)
	if p.s.text.styled.Load() {
		full, empty = goodStyle.Render(full), ruleStyle.Render(empty)
	}
	return full + empty
}

// barHalves is how many halves a Progress bar of n gets: one each, unless
// the longest, of most, wouldn't fit the terminal; then every bar shrinks
// by the same factor, so their lengths still compare.
func (p *statsPage) barHalves(n, most int) int {
	w := int(p.s.text.width.Load())
	room := 2 * max(w-barIndent, minBarCells)
	if w <= 0 || most <= room {
		return n
	}
	return max((n*room+most/2)/most, 1)
}

// truncate shortens s to n columns, ending it with … if cut.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimRight(string(r[:n-1]), " ") + "…"
}

// percent is n of total as a whole percentage.
func percent(n, total int) int {
	return int(math.Round(100 * float64(n) / float64(total)))
}

// progress, in two blocks: Concepts, per level a bar of the exercises
// passed, and the exercises and Concepts passed (since the Concept's
// latest Reset); then Drills, per group a bar of the Drills fluent.
// Always shown.
func (p *statsPage) progress() {
	s := p.s
	p.section("Progress")
	met := schedule.Met(p.h)
	passedX := map[string]bool{}
	seen := false
	for _, a := range p.h {
		switch a.Outcome {
		case attempts.Reset:
			for _, x := range s.catalog.ForConcept(a.Concept) {
				delete(passedX, x.ID)
			}
		case attempts.Pass:
			passedX[a.Exercise] = true
		}
		seen = seen || a.Outcome.Graded()
	}
	type row struct {
		label   string
		done, n int
		text    string
	}
	var concepts, drills []row
	for i, name := range exercise.Levels {
		n, passed, xs, xPassed := 0, 0, 0, 0
		for _, k := range s.catalog.Concepts {
			if k.Level != i+1 {
				continue
			}
			n++
			if met[k.ID] {
				passed++
			}
			for _, x := range s.catalog.ForConcept(k.ID) {
				xs++
				if passedX[x.ID] {
					xPassed++
				}
			}
		}
		if n > 0 {
			concepts = append(concepts, row{name, xPassed, xs, fmt.Sprintf("%d of %d exercises · %d of %d Concepts passed", xPassed, xs, passed, n)})
		}
	}
	for _, g := range []struct{ id, label string }{{exercise.GroupPrimitive, "Primitives"}, {exercise.GroupPattern, "Patterns"}} {
		n, fluent, learning := 0, 0, 0
		for _, st := range p.states {
			if k, ok := s.catalog.Drill(st.ID); !ok || k.Group != g.id {
				continue
			}
			n++
			switch st.Status {
			case schedule.DrillFluent:
				fluent++
			case schedule.DrillLearning:
				learning++
			}
		}
		if n > 0 {
			drills = append(drills, row{g.label, fluent, n, fmt.Sprintf("%d of %d fluent · %d learning", fluent, n, learning)})
		}
	}
	most := 0
	for _, r := range append(slices.Clone(concepts), drills...) {
		most = max(most, r.n)
	}
	// A bar has half a column per exercise or Drill, so its length shows
	// how much there is, across both blocks; the counts go underneath, as
	// they wouldn't fit beside the longest.
	block := func(heading string, rows []row) {
		if len(rows) == 0 {
			return
		}
		if heading == "Drills" && len(concepts) > 0 {
			fmt.Fprint(p.out, blockGap)
		}
		p.line("%s", p.subheading(heading))
		for i, r := range rows {
			if i > 0 {
				fmt.Fprintln(p.out) // a bar and its counts, apart from the next
			}
			p.line("  %-11s  %s", r.label, p.bar(r.done, r.n, p.barHalves(r.n, most)))
			p.line("  %-11s  %s", "", r.text)
		}
	}
	block("Concepts", concepts)
	block("Drills", drills)
	rows := append(concepts, drills...)
	if len(p.masteries) == 0 {
		if len(rows) > 0 {
			fmt.Fprint(p.out, blockGap)
		}
		p.line("No Concepts started yet (%d to go).", len(s.catalog.Concepts))
		if s.active == nil && s.rep == nil && !seen {
			p.line("%s", s.text.muted("/next starts your first exercise."))
		}
	}
}

// byTopic: per Topic with a Concept started, how many are, their average
// Mastery and the share of graded Attempts passed. The Topic with the
// lowest pass rate, of those with statsWeakFrom graded Attempts, is marked
// as the weakest, if any other Topic does better.
func (p *statsPage) byTopic() {
	type row struct {
		title               string
		started, total, sum int
		graded, passed      int
	}
	topicOf := map[string]int{}
	var rows []row
	for i, t := range p.s.catalog.Topics {
		r := row{title: t.Title, total: len(t.Concepts)}
		for _, k := range t.Concepts {
			topicOf[k.ID] = i
			if st, ok := p.masteries[k.ID]; ok {
				r.started++
				r.sum += st.Mastery
			}
		}
		rows = append(rows, r)
	}
	for _, a := range p.h {
		if i, ok := topicOf[a.Concept]; ok && a.Outcome.Graded() {
			rows[i].graded++
			if a.Outcome == attempts.Pass {
				rows[i].passed++
			}
		}
	}
	weakest, worst, best, eligible := -1, 101, -1, 0
	for i, r := range rows {
		if r.started == 0 || r.graded < statsWeakFrom {
			continue
		}
		eligible++
		pc := percent(r.passed, r.graded)
		if pc < worst {
			weakest, worst = i, pc
		}
		best = max(best, pc)
	}
	if eligible < 2 || worst == best {
		weakest = -1
	}
	shown := false
	for i, r := range rows {
		if r.started == 0 {
			continue
		}
		if !shown {
			p.section("By Topic")
			shown = true
		}
		name := r.title
		if i == weakest {
			name += "  ← weakest"
		}
		p.line("%s", name)
		pass := ""
		if r.graded > 0 {
			pass = fmt.Sprintf(" · %d%% passed", percent(r.passed, r.graded))
		}
		p.line("  %d/%d started · Mastery %.1f avg%s", r.started, r.total, float64(r.sum)/float64(r.started), pass)
	}
}

// tally counts graded Attempts in a window.
type tally struct {
	graded, passed       int
	outcomes             map[attempts.Outcome]int
	kind                 map[exercise.Kind][2]int // graded, passed
	difficulty           [4][2]int
	tutored, independent int
	spent                time.Duration
}

func (p *statsPage) tally(from, to time.Time) tally {
	t := tally{outcomes: map[attempts.Outcome]int{}, kind: map[exercise.Kind][2]int{}}
	for _, a := range p.h {
		if !a.Outcome.Graded() || a.Ended.Before(from) || !a.Ended.Before(to) {
			continue
		}
		pass := 0
		if a.Outcome == attempts.Pass {
			pass = 1
		}
		t.graded++
		t.passed += pass
		t.outcomes[a.Outcome]++
		if x, ok := p.s.catalog.Exercise(a.Exercise); ok {
			k := t.kind[x.Kind]
			t.kind[x.Kind] = [2]int{k[0] + 1, k[1] + pass}
			if x.Difficulty >= 1 && x.Difficulty <= 3 {
				t.difficulty[x.Difficulty][0]++
				t.difficulty[x.Difficulty][1] += pass
			}
		}
		if a.Tutor != "" && a.Outcome != attempts.GiveUp {
			t.tutored++
			if a.Independence == "independent" {
				t.independent++
			}
		}
		if d := a.Ended.Sub(a.Started); d > 0 {
			t.spent += min(d, maxCounted)
		}
	}
	return t
}

// doing: the last statsWindow days, against as many before them: the pass
// rate and its trend, by kind and by Difficulty, how many Tutor Verdicts
// found the work independent, and the outcomes. Below statsPercentFrom
// graded Attempts it gives counts, not percentages.
func (p *statsPage) doing() {
	from := p.now.AddDate(0, 0, -statsWindow)
	cur := p.tally(from, p.now.AddDate(100, 0, 0))
	if cur.graded == 0 {
		return
	}
	prev := p.tally(from.AddDate(0, 0, -statsWindow), from)
	pcs := cur.graded >= statsPercentFrom
	rate := func(n, of int) string {
		if pcs {
			return fmt.Sprintf("%d%%", percent(n, of))
		}
		return fmt.Sprintf("%d of %d", n, of)
	}
	p.section("How you're doing")
	p.line("%s", p.s.text.muted(fmt.Sprintf("Last %d days", statsWindow)))
	if pcs {
		pass := fmt.Sprintf("%d%% of %d graded", percent(cur.passed, cur.graded), cur.graded)
		if prev.graded >= statsPercentFrom {
			now, was := percent(cur.passed, cur.graded), percent(prev.passed, prev.graded)
			arrow := "="
			switch {
			case now > was:
				arrow = "↑"
			case now < was:
				arrow = "↓"
			}
			pass += fmt.Sprintf(" · %s from %d%% the %d days before", arrow, was, statsWindow)
		}
		p.line("%-10s  %s", "Pass rate", pass)
	} else {
		p.line("%-10s  %d of %d passed", "Pass rate", cur.passed, cur.graded)
	}
	var kinds []string
	for _, k := range []exercise.Kind{exercise.Construction, exercise.Analysis} {
		if c := cur.kind[k]; c[0] > 0 {
			kinds = append(kinds, fmt.Sprintf("%s %s", strings.ToUpper(string(k[:1]))+string(k[1:]), rate(c[1], c[0])))
		}
	}
	if len(kinds) > 0 {
		p.line("%-10s  %s", "By kind", strings.Join(kinds, " · "))
	}
	var diffs []string
	for d := 1; d <= 3; d++ {
		if c := cur.difficulty[d]; c[0] > 0 {
			diffs = append(diffs, fmt.Sprintf("%d: %s", d, rate(c[1], c[0])))
		}
	}
	if len(diffs) > 0 {
		p.line("%-10s  %s", "Difficulty", strings.Join(diffs, " · "))
	}
	if cur.tutored > 0 {
		p.line("%-10s  %d of %d Tutor Verdicts said independent", "Unaided", cur.independent, cur.tutored)
	}
	var outcomes []string
	for _, o := range []struct {
		o    attempts.Outcome
		name string
	}{{attempts.Pass, "passed"}, {attempts.Partly, "partly"}, {attempts.Fail, "failed"}, {attempts.GiveUp, "gave up"}} {
		if n := cur.outcomes[o.o]; n > 0 {
			outcomes = append(outcomes, fmt.Sprintf("%d %s", n, o.name))
		}
	}
	p.line("%-10s  %s", "Outcomes", strings.Join(outcomes, " · "))
}

// activity: which of the last statsDays days you practised, the streak,
// time spent this week and last (each Attempt or Rep capped at
// maxCounted; skips don't count), and the average graded Attempt.
func (p *statsPage) activity() {
	active := map[time.Time]bool{}
	var thisWeek, lastWeek time.Duration
	weekStart := p.today.AddDate(0, 0, -6)
	lastStart := weekStart.AddDate(0, 0, -7)
	count := func(start, end time.Time) {
		if end.IsZero() {
			return
		}
		active[p.day(end)] = true
		d := min(max(end.Sub(start), 0), maxCounted)
		switch {
		case !end.Before(weekStart):
			thisWeek += d
		case !end.Before(lastStart):
			lastWeek += d
		}
	}
	for _, a := range p.h {
		if a.Outcome.Graded() { // not skips or reset markers
			count(a.Started, a.Ended)
		}
	}
	for _, r := range p.reps {
		if r.Outcome != attempts.Skip {
			count(r.Started, r.Ended)
		}
	}
	if len(active) == 0 {
		return
	}
	p.section("Activity")
	var strip strings.Builder
	for i := statsDays - 1; i >= 0; i-- {
		if active[p.today.AddDate(0, 0, -i)] {
			strip.WriteString("▪")
		} else {
			strip.WriteString("·")
		}
	}
	st := strip.String()
	if p.s.text.styled.Load() {
		st = strings.ReplaceAll(strings.ReplaceAll(st, "▪", goodStyle.Render("▪")), "·", ruleStyle.Render("·"))
	}
	p.line("%s  today", st)
	// The streak runs back from today, or from yesterday if you haven't
	// practised yet today.
	streak := 0
	d := p.today
	if !active[d] {
		d = d.AddDate(0, 0, -1)
	}
	for active[d] {
		streak++
		d = d.AddDate(0, 0, -1)
	}
	if streak > 0 {
		p.line("Streak %s", plural(streak, "day"))
	} else {
		p.line("No streak")
	}
	p.line("This week %s · last week %s", minutes(thisWeek), minutes(lastWeek))
	if t := p.tally(p.now.AddDate(0, 0, -statsWindow), p.now.AddDate(100, 0, 0)); t.graded > 0 {
		p.line("Average %s a graded Attempt (last %d days)", minutes(t.spent/time.Duration(t.graded)), statsWindow)
	}
}

// minutes shows a duration as "45 min" or "2 h 5 min".
func minutes(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	if m < 60 {
		return fmt.Sprintf("%d min", m)
	}
	return fmt.Sprintf("%d h %d min", m/60, m%60)
}

// reviews: how many are due now, a forecast for the week from today
// (today's count includes what's overdue), and the next few, unless a
// hidden Review is open.
func (p *statsPage) reviews() {
	up := schedule.Upcoming(p.s.curriculum, p.h, p.now.Location())
	if len(up) == 0 {
		return
	}
	p.section("Reviews ahead")
	var days [7]int
	for _, d := range up {
		n := int(math.Round(d.At.Sub(p.today).Hours() / 24))
		if n < len(days) {
			days[max(n, 0)]++
		}
	}
	p.line("%-11s  %d", "Due now", days[0])
	var week []string
	for i, n := range days {
		week = append(week, fmt.Sprintf("%s %d", p.today.AddDate(0, 0, i).Weekday().String()[:2], n))
	}
	p.line("%-11s  %s", "Next 7 days", strings.Join(week, " · "))
	if a := p.s.active; a != nil && a.hidden() {
		// Which Concepts are due would narrow down the Review's (ADR 0008).
		p.line("%s", p.s.text.muted("Concepts are revealed after the Verdict."))
		return
	}
	const whenW = 10 // "Thu 19 Nov"
	for _, d := range up[:min(len(up), 5)] {
		when := d.At.Format("Mon 2 Jan")
		switch days := int(math.Round(d.At.Sub(p.today).Hours() / 24)); {
		case days <= 0:
			when = "due now"
		case days == 1:
			when = "tomorrow"
		}
		p.line("%-*s  %s  %s", whenW, when, mastery(d.Mastery), truncate(p.title(d.Concept), statsWidth-2-whenW-2-9-2))
	}
}

// needsWork: the Concepts with the most fails or give-ups in their last 5
// graded Attempts, with the latest outcome to show which way it's going;
// and those whose Mastery a fail or give-up lowered in the last
// statsDropDays days. Each Concept is listed once.
func (p *statsPage) needsWork() {
	recent := map[string][]attempts.Outcome{}
	for _, a := range p.h {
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
	ws = ws[:min(len(ws), 3)]

	// Replay the Mastery, as schedule.Masteries does, for the drops.
	type drop struct {
		from int
		at   time.Time
	}
	drops := map[string]drop{}
	var order []string
	held := map[string]int{}
	since := p.now.AddDate(0, 0, -statsDropDays)
	for _, a := range p.h {
		if a.Outcome == attempts.Reset {
			delete(held, a.Concept)
			delete(drops, a.Concept)
			continue
		}
		if !a.Outcome.Graded() {
			continue
		}
		m, ok := held[a.Concept]
		if !ok {
			m = 1
		}
		switch a.Outcome {
		case attempts.Pass:
			m = min(m+1, schedule.MaxMastery)
		case attempts.Fail, attempts.GiveUp:
			if m > 1 && !a.Ended.Before(since) {
				if _, seen := drops[a.Concept]; !seen {
					order = append(order, a.Concept)
				}
				drops[a.Concept] = drop{m, a.Ended}
			}
			m = 1
		}
		held[a.Concept] = m
	}

	details := map[string][]string{}
	var ids []string
	for _, w := range ws {
		ids = append(ids, w.id)
		details[w.id] = append(details[w.id], fmt.Sprintf("%d of the last %d Attempts failed · last: %s", w.fails, w.of, w.last))
	}
	for _, id := range order {
		d, ok := drops[id]
		if !ok {
			continue
		}
		if _, listed := details[id]; !listed {
			ids = append(ids, id)
		}
		details[id] = append(details[id], fmt.Sprintf("Mastery dropped from %d/%d to 1/%d on %s", d.from, schedule.MaxMastery, schedule.MaxMastery, p.date(d.at)))
	}
	if len(ids) == 0 {
		return
	}
	p.section("Needs work")
	if a := p.s.active; a != nil && a.hidden() {
		// A Concept that failed lately comes back for Review soon, so its
		// name would hint at the Review's (ADR 0008).
		p.line("%s", plural(len(ids), "Concept")+" · "+p.s.text.muted("revealed after the Verdict."))
		return
	}
	for _, id := range ids {
		p.line("%s", truncate(p.title(id), statsWidth-2))
		for _, d := range details[id] {
			p.line("  %s", d)
		}
	}
}

// drills: the Drills being learned, with the days they've passed first
// try toward Fluency and when the next Rep counts; then the Fluent ones
// due for maintenance.
func (p *statsPage) drills() {
	name := func(id string) string {
		k, ok := p.s.catalog.Drill(id)
		if !ok {
			return id
		}
		suffix := " (" + k.ID + ")"
		return truncate(k.Title, statsWidth-2-len([]rune(suffix))) + suffix
	}
	var learning, due []schedule.DrillState
	for _, st := range p.states {
		switch {
		case st.Status == schedule.DrillLearning:
			learning = append(learning, st)
		case st.DueAt(p.now):
			due = append(due, st)
		}
	}
	if len(learning)+len(due) == 0 {
		return
	}
	p.section("Drills")
	first := true
	entry := func() {
		if !first {
			fmt.Fprintln(p.out)
		}
		first = false
	}
	for _, st := range learning {
		entry()
		next := "today"
		if !st.Last.Before(p.today) {
			next = "tomorrow"
		}
		p.line("%s", name(st.ID))
		p.line("  passed first try on %d of %d days · next one counts %s", st.CleanDays, schedule.FluentDays, next)
	}
	for _, st := range due {
		entry()
		p.line("%s", name(st.ID))
		p.line("  fluent, due for maintenance · /drill")
	}
}
