package shell

import (
	"fmt"
	"io"
	"strings"

	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/schedule"
)

// Status is what the full-screen shell's header shows. Don't ask for it
// while a command is running.
type Status struct {
	Title  string // the exercise or Kata title; "" when nothing is active
	Detail string // Concept and Mastery, the Rep, or what's due when idle
	Check  string // the last /check: "✔ checks pass", "✘ checks fail" or ""
	Passed bool   // the last /check passed
}

// Status describes where the session stands, for the header.
func (s *Session) Status() Status {
	switch {
	case s.rep != nil:
		r := s.rep
		n := r.st.Rep.Done + 1
		st := Status{Title: "Kata: " + r.k.Title, Detail: fmt.Sprintf("Warm-up · Rep %d of %d", n, n+len(r.st.Rep.Queue))}
		st.setCheck(r.lastCheck)
		return st
	case s.active != nil:
		ex := s.active.ex
		k, _ := s.catalog.Concept(ex.Concept)
		st := Status{Title: ex.Title, Detail: k.Title + " · Mastery not set yet"}
		if h, err := s.log.All(); err == nil {
			if ms, ok := schedule.Masteries(h)[ex.Concept]; ok {
				st.Detail = k.Title + " · Mastery " + mastery(ms.Mastery)
			}
		}
		st.setCheck(s.active.lastCheck)
		return st
	}
	parts := []string{strings.TrimSuffix(s.overview(), ".")}
	if n := s.katasReady(); n > 0 {
		parts = append(parts, plural(n, "kata")+" ready")
	}
	return Status{Detail: strings.Join(parts, " · ")}
}

func (st *Status) setCheck(o *check.Outcome) {
	switch {
	case o == nil:
	case o.Passed:
		st.Check, st.Passed = "✔ checks pass", true
	default:
		st.Check = "✘ checks fail"
	}
}

// ShowCard writes the active exercise's or Kata's card, as /show does;
// it returns false, writing nothing, when nothing is active. Don't call it
// while a command is running.
func (s *Session) ShowCard(out io.Writer) bool {
	switch {
	case s.rep != nil:
		s.describeKata("", out)
	case s.active != nil:
		s.describe("", out)
	default:
		return false
	}
	return true
}

// Summary is a few plain lines for the terminal after the full-screen
// shell exits: what's in progress, and when the next Review and Warm-up
// are due.
func (s *Session) Summary() string {
	var lines []string
	switch {
	case s.rep != nil:
		lines = append(lines, fmt.Sprintf("In progress: Kata %s (%s); it resumes next time you start conq.", s.rep.k.Title, s.rep.dir))
	case s.active != nil:
		lines = append(lines, fmt.Sprintf("In progress: %s (%s); it resumes next time you start conq.", s.active.ex.Title, s.active.dir))
	default:
		lines = append(lines, "Nothing in progress.")
	}
	if h, err := s.log.All(); err == nil {
		now := s.now()
		due := 0
		var next schedule.Due
		for _, d := range schedule.Upcoming(s.curriculum, h, now.Location()) {
			if !now.Before(d.At) {
				due++
			} else if next.At.IsZero() {
				next = d
			}
		}
		switch {
		case due > 0:
			lines = append(lines, fmt.Sprintf("Reviews: %d due now.", due))
		case !next.At.IsZero():
			k, _ := s.catalog.Concept(next.Concept)
			lines = append(lines, fmt.Sprintf("Next Review: %s, %s.", k.Title, s.when(next.At)))
		}
	}
	if states, ok := s.kataStates(io.Discard); ok && len(s.katas) > 0 {
		if n := len(schedule.WarmUp(states, s.now())); n > 0 {
			lines = append(lines, "Warm-up: "+plural(n, "kata")+" ready.")
		} else if due := nextMaintenance(states); !due.IsZero() {
			lines = append(lines, "Next Warm-up: "+s.when(due)+".")
		}
	}
	return strings.Join(lines, "\n") + "\n"
}
