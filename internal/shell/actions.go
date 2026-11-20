package shell

import (
	"fmt"
	"strings"

	"github.com/crstead/conquerrency/internal/exercise"
)

// command is a slash command, for /help and the slash menu.
type command struct {
	name string // with the slash
	arg  string // placeholder for its argument, "" if none
	desc string

	// For argument suggestions, where name is the whole line: what the
	// menu shows instead of name, and extra text the filter matches.
	show, match string
}

var commands = []command{
	{name: "/next", arg: "", desc: "start the next exercise"},
	{name: "/practice", arg: "<topic|concept>", desc: "start an exercise from a specific Topic or Concept"},
	{name: "/warmup", arg: "", desc: "a Warm-up: 2 Kata Reps, one after the other"},
	{name: "/check", arg: "", desc: "run the Standard checks and hidden tests (Construction, Kata)"},
	{name: "/run", arg: "", desc: "run the code to see its behaviour"},
	{name: "/verdict", arg: "", desc: "end the Attempt and get the Verdict"},
	{name: "/skip", arg: "", desc: "abandon without penalty (a Rep: doesn't count)"},
	{name: "/giveup", arg: "", desc: "show the Reference solution (a fail) or Canonical version"},
	{name: "/reference", arg: "", desc: "the Canonical version of the active or last Kata, once seen"},
	{name: "/map", arg: "", desc: "the roadmap: where you are and what's left"},
	{name: "/stats", arg: "", desc: "Concepts by Mastery, upcoming Reviews, most missed, Katas"},
	{name: "/show", arg: "", desc: "open the active exercise or Kata (ctrl+e; esc closes)"},
	{name: "/edit", arg: "", desc: "write a long message in $EDITOR"},
	{name: "/tutor", arg: "[codex|claude|none]", desc: "show or switch the Tutor (saved)"},
	{name: "/help", arg: "", desc: "list the commands"},
	{name: "/quit", arg: "", desc: "leave (an active Attempt resumes next time)"},
}

// helpText lists the commands.
func helpText() string {
	var b strings.Builder
	b.WriteString("Commands:\n")
	for _, c := range commands {
		if c.name == "/help" {
			continue
		}
		usage := c.name
		if c.arg != "" {
			usage += " " + c.arg
		}
		if len(usage) > 21 {
			fmt.Fprintf(&b, "  %s\n  %-21s %s\n", usage, "", c.desc)
		} else {
			fmt.Fprintf(&b, "  %-21s %s\n", usage, c.desc)
		}
	}
	b.WriteString("Anything else is a message for the Tutor chat.\n")
	b.WriteString("Enter sends; Shift+Enter or Alt+Enter inserts a new line; Ctrl+G (or /edit) writes the message in $EDITOR.\n")
	b.WriteString("A paste of more than 5 lines shows as a chip like [pasted 42 lines] and is sent in full, code fenced as Go.\n")
	b.WriteString("Tab opens the action menu; typing / lists matching commands.\n")
	b.WriteString("PgUp/PgDn or the mouse wheel scroll; Ctrl+Home/Ctrl+End jump to the top or bottom.\n")
	b.WriteString("Ctrl+E opens the exercise or Kata; Ctrl+T the Tutor chat; /map, /stats and /help open full-screen too; Esc closes them. Hold Shift to select text with the mouse.\n")
	return b.String()
}

// matchCommands lists the commands starting with prefix (which starts
// with a slash).
func matchCommands(prefix string) []command {
	var out []command
	for _, c := range commands {
		if strings.HasPrefix(c.name, prefix) {
			out = append(out, c)
		}
	}
	return out
}

// Action is an entry in the action menu: what makes sense to do next.
type Action struct {
	Label string
	Line  string // sent as if typed
	Arg   bool   // Line needs an argument: put it in the input box instead
}

// Actions lists what makes sense right now, most likely first. Don't call
// it while a command is running.
func (s *Session) Actions() []Action {
	switch {
	case s.grading != nil:
		var a []Action
		if s.grading.allowPass {
			a = append(a, Action{Label: "Pass", Line: "p"})
		}
		return append(a,
			Action{Label: "Partly correct", Line: "c"},
			Action{Label: "Fail", Line: "f"},
			Action{Label: "Back to the exercise", Line: "/cancel"},
		)
	case s.rep != nil:
		return []Action{
			{Label: "Check", Line: "/check"},
			{Label: "Run", Line: "/run"},
			{Label: "Show Kata", Line: "/show"},
			{Label: "Skip", Line: "/skip"},
			{Label: "Give up", Line: "/giveup"},
			{Label: "Map", Line: "/map"}, {Label: "Stats", Line: "/stats"},
			{Label: "Help", Line: "/help"},
			{Label: "Quit", Line: "/quit"},
		}
	case s.active != nil:
		var a []Action
		if s.active.ex.Kind == exercise.Construction {
			a = append(a, Action{Label: "Check", Line: "/check"})
		}
		a = append(a, Action{Label: "Run", Line: "/run"}, Action{Label: "Verdict", Line: "/verdict"})
		return append(a,
			Action{Label: "Show exercise", Line: "/show"},
			Action{Label: "Skip", Line: "/skip"},
			Action{Label: "Give up", Line: "/giveup"},
			Action{Label: "Stats", Line: "/stats"},
			Action{Label: "Help", Line: "/help"},
			Action{Label: "Quit", Line: "/quit"},
		)
	}
	var a []Action
	if s.katasReady() > 0 {
		a = append(a, Action{Label: "Warm-up", Line: "/warmup"})
	}
	return append(a, []Action{
		{Label: "Next exercise", Line: "/next"},
		{Label: "Practise…", Line: "/practice", Arg: true},
		{Label: "Map", Line: "/map"}, {Label: "Stats", Line: "/stats"},
		{Label: "Tutor…", Line: "/tutor", Arg: true},
		{Label: "Help", Line: "/help"},
		{Label: "Quit", Line: "/quit"},
	}...)
}
