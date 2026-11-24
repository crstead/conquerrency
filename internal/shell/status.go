package shell

import (
	"fmt"
	"io"
	"strings"

	"github.com/crstead/conquerrency/internal/schedule"
)

// ShowCard writes the active exercise's or Drill's card, the page
// between commands;
// it returns false, writing nothing, when nothing is active. Don't call it
// while a command is running.
func (s *Session) ShowCard(out io.Writer) bool {
	switch {
	case s.rep != nil:
		s.describeDrill("", out)
	case s.active != nil:
		s.describe("", out)
	default:
		return false
	}
	return true
}

// Summary is a few plain lines for the terminal after the full-screen
// shell exits: what's in progress, and when the next Review and Drill session
// are due.
func (s *Session) Summary() string {
	var lines []string
	switch {
	case s.rep != nil:
		lines = append(lines, fmt.Sprintf("In progress: Drill %s (%s); it resumes next time you start conq.", drillName(s.rep.k), displayPath(s.rep.dir)))
	case s.active != nil:
		lines = append(lines, fmt.Sprintf("In progress: %s (%s); it resumes next time you start conq.", s.active.ex.Title, displayPath(s.active.dir)))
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
	if states, ok := s.drillStates(io.Discard); ok && len(s.drills) > 0 {
		if n := len(schedule.DrillSession(states, s.now())); n > 0 {
			lines = append(lines, "Drill session: "+plural(n, "Drill")+" ready.")
		} else if due := nextMaintenance(states); !due.IsZero() {
			lines = append(lines, "Next Drill session: "+s.when(due)+".")
		}
	}
	return strings.Join(lines, "\n") + "\n"
}
