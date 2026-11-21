package shell

import (
	"fmt"
	"io"
	"strings"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/schedule"
)

// resetPrompt is the prompt while /reset waits for a yes or no.
const resetPrompt = "reset? "

// reset asks to start a Concept over: from a Reset on, it counts as not
// started, though its Attempts stay in the log. The answer comes as the
// next line, to confirmReset.
func (s *Session) reset(arg string, out io.Writer) {
	if s.rep != nil {
		fmt.Fprintf(out, "Finish the Rep of %s first: /check, /skip or /giveup.\n", s.rep.k.ID)
		return
	}
	if s.refuseIfActive(out) {
		return
	}
	if arg == "" {
		fmt.Fprintln(out, "Usage: /reset <concept>: start a Concept over; your history is kept.")
		return
	}
	id, ok := s.matchConcept(arg, out)
	if !ok {
		return
	}
	h, ok := s.history(out)
	if !ok {
		return
	}
	k, _ := s.catalog.Concept(id)
	st, started := schedule.Masteries(h)[id]
	if !started {
		fmt.Fprintf(out, "%s isn't started: nothing to reset.\n", k.Title)
		return
	}
	s.resetting = id
	fmt.Fprintf(out, "Reset %s: Mastery %s goes back to not started; your history is kept. [y]es / [n]o\n",
		k.Title, mastery(st.Mastery))
}

// confirmReset takes the answer to /reset: y resets, anything else
// cancels.
func (s *Session) confirmReset(line string, out io.Writer) {
	id := s.resetting
	s.resetting = ""
	k, _ := s.catalog.Concept(id)
	if a := strings.ToLower(line); a != "y" && a != "yes" {
		fmt.Fprintf(out, "Not reset: %s is as it was.\n", k.Title)
		return
	}
	if err := s.log.Append(attempts.ResetMarker(id, s.now())); err != nil {
		fmt.Fprintln(out, "Can't record the reset:", err)
		return
	}
	fmt.Fprintf(out, "%s is not started again; /next brings it back as a new Concept.\n", k.Title)
}

// matchConcept finds one Concept by id or title: exact first, then by
// prefix.
func (s *Session) matchConcept(arg string, out io.Writer) (string, bool) {
	q := strings.ToLower(arg)
	for _, exact := range []bool{true, false} {
		var ids []string
		for _, k := range s.catalog.Concepts {
			id, title := strings.ToLower(k.ID), strings.ToLower(k.Title)
			if exact && (id == q || title == q) || !exact && (strings.HasPrefix(id, q) || strings.HasPrefix(title, q)) {
				ids = append(ids, k.ID)
			}
		}
		switch {
		case len(ids) == 1:
			return ids[0], true
		case len(ids) > 1:
			fmt.Fprintf(out, "%q matches %d Concepts: %s. Which one?\n", arg, len(ids), strings.Join(ids, ", "))
			return "", false
		}
	}
	fmt.Fprintf(out, "No Concept matches %q.\n", arg)
	return "", false
}

// resetChoices are the slash-menu suggestions for /reset: the started
// Concepts, in curriculum order.
func (s *Session) resetChoices() []command {
	h, err := s.log.All()
	if err != nil {
		return nil
	}
	started := schedule.Masteries(h)
	var out []command
	for _, k := range s.catalog.Concepts {
		if st, ok := started[k.ID]; ok {
			out = append(out, command{name: "/reset " + k.ID, show: k.ID, desc: k.Title + " · " + mastery(st.Mastery), match: k.Title})
		}
	}
	return out
}
