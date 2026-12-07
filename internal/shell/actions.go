package shell

import (
	_ "embed"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/crstead/conquerrency/internal/exercise"
)

// command is a slash command, for /help and the slash menu.
type command struct {
	name  string // with the slash
	arg   string // placeholder for its argument, "" if none
	desc  string
	group string // its section in /help

	// For argument suggestions, where name is the whole line: what the
	// menu shows instead of name, and extra text the filter matches.
	show, match string
}

// The sections of /help, in order.
const (
	groupPractice = "Practice"
	groupWorking  = "While working"
	groupProgress = "Progress"
	groupShell    = "Shell"
)

var commands = []command{
	{name: "/next", desc: "start the next exercise, or the paused one first", group: groupPractice},
	{name: "/practice", arg: "<topic|concept>", desc: "start an exercise from a specific Topic or Concept", group: groupPractice},
	{name: "/drill", arg: "[drill]", desc: "a Drill session: Reps one after another, until you move on (with a Drill, it starts there); after a Rep, the next one", group: groupPractice},
	{name: "/resume", desc: "back to the exercise or Drill's card", group: groupWorking},
	{name: "/check", desc: "standard checks and hidden tests (Construction, Drill)", group: groupWorking},
	{name: "/run", desc: "run the code to see its behaviour", group: groupWorking},
	{name: "/verdict", desc: "end the Attempt and get the Verdict", group: groupWorking},
	{name: "/skip", desc: "abandon without penalty and move on to the next", group: groupWorking},
	{name: "/giveup", desc: "the Reference solution or Canonical version (a fail)", group: groupWorking},
	{name: "/reference", desc: "the last Drill's Canonical version, once seen", group: groupWorking},
	{name: "/map", desc: "the roadmap: where you are and what's left", group: groupProgress},
	{name: "/stats", desc: "progress, Topics, trends, Reviews ahead, Drills", group: groupProgress},
	{name: "/reset", arg: "<concept>", desc: "start a Concept over; your history is kept", group: groupProgress},
	{name: "/edit", desc: "write a longer message in $EDITOR", group: groupShell},
	{name: "/tutor", arg: "[codex|claude|none]", desc: "show or switch the Tutor (saved)", group: groupShell},
	{name: "/help", desc: "how conquerrency works, and the commands", group: groupShell},
	{name: "/quit", desc: "leave (an active Attempt resumes next time)", group: groupShell},
}

// noResume is what /resume says with nothing active.
const noResume = "Nothing to resume. /next starts an exercise, /drill a Drill."

// helpKeys are the keys /help lists, with what they do.
var helpKeys = [][2]string{
	{"Enter", "send"},
	{"Shift/Alt+Enter", "new line"},
	{"Ctrl+G", "write the message in $EDITOR (or /edit)"},
	{"Tab", "the action menu"},
	{"/", "matching commands"},
	{"PgUp/PgDn, wheel", "scroll"},
	{"Ctrl+Home/Ctrl+End", "jump to the top or bottom"},
	{"Esc", "back to the exercise or Drill; closes a full-screen view"},
	{"Ctrl+T", "the Tutor chat"},
	{"Shift+drag", "select text with the mouse"},
}

// mapKeys are the keys of /map, which /help lists too.
var mapKeys = [][2]string{
	{"←/→", "switch tabs"},
	{"↑/↓", "move"},
	{"Enter", "practise the Concept, or start a Drill"},
	{"/", "find as you type"},
	{"d", "the Drills that help this Concept"},
	{"Esc", "cancel, then clear the filter, then close"},
}

// guide is /help's Guide tab: what conquerrency is for and how it works.
//
//go:embed guide.md
var guide string

// The tabs of /help.
const (
	helpGuide = iota
	helpCommands
)

// helpColumn is where /help's descriptions start, after the indent.
const helpColumn = 22

// HelpTab moves delta tabs along /help's, stopping at either end. The
// tab stays for the session, so /help reopens on it.
func (s *Session) HelpTab(delta int) {
	s.helpTab = min(max(s.helpTab+delta, helpGuide), helpCommands)
}

// HelpHeadLines is how many lines at the start of /help are its head,
// the tabs and a blank, which the full-screen shell pins on top.
func (s *Session) HelpHeadLines() int { return 2 }

// tabsLine shows a view's tabs, the active one highlighted.
func (s *Session) tabsLine(names []string, active int) string {
	f := &s.text
	var tabs []string
	for i, name := range names {
		switch {
		case i == active && f.styled.Load():
			tabs = append(tabs, tabStyle.Render(" "+name+" "))
		case i == active:
			tabs = append(tabs, "["+name+"]")
		case f.styled.Load():
			tabs = append(tabs, mutedStyle.Render(" "+name+" "))
		default:
			tabs = append(tabs, " "+name+" ")
		}
	}
	return " " + strings.Join(tabs, " ")
}

// help shows its tabs, then the Guide, or the commands by section and
// the keys.
func (s *Session) help(out io.Writer) {
	f := &s.text
	fmt.Fprintln(out, s.tabsLine([]string{"Guide", "Commands"}, s.helpTab))
	fmt.Fprintln(out)
	if s.helpTab == helpGuide {
		fmt.Fprintln(out, f.md(guide, 0))
		return
	}
	muted := func(text string) string {
		if !f.styled.Load() {
			return text
		}
		return mutedStyle.Render(text)
	}
	bold := func(text string) string {
		if !f.styled.Load() {
			return text
		}
		return promptStyle.Render(text)
	}
	// row is one entry: name in a column, its description wrapped
	// under itself.
	row := func(name, desc string) {
		width := f.measure(2 + helpColumn)
		lines := []string{desc}
		if width > 0 {
			lines = strings.Split(ansi.Wordwrap(desc, width, ""), "\n")
		}
		pad := strings.Repeat(" ", 2+helpColumn)
		if len([]rune(name)) >= helpColumn-1 {
			fmt.Fprintln(out, "  "+bold(name))
		} else {
			fmt.Fprintf(out, "  %s%s%s\n", bold(name), strings.Repeat(" ", helpColumn-len([]rune(name))), muted(lines[0]))
			lines = lines[1:]
		}
		for _, l := range lines {
			fmt.Fprintln(out, pad+muted(l))
		}
	}
	for i, g := range []string{groupPractice, groupWorking, groupProgress, groupShell} {
		if i > 0 {
			fmt.Fprintln(out)
		}
		fmt.Fprintln(out, f.sectionLabel(g, 0))
		for _, c := range commands {
			if c.group != g || c.name == "/help" {
				continue
			}
			usage := c.name
			if c.arg != "" {
				usage += " " + c.arg
			}
			row(usage, c.desc)
		}
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, f.sectionLabel("Map", 0))
	for _, k := range mapKeys {
		row(k[0], k[1])
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, f.sectionLabel("Keys", 0))
	for _, k := range helpKeys {
		row(k[0], k[1])
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, f.muted("Anything else you type is a message for the Tutor. A paste of more than 5 lines shows as a chip like [pasted 42 lines] and is sent in full, code-fenced as Go."))
}

// matchCommands lists the commands starting with prefix (which starts
// with a slash), what's likely next first and what would only refuse
// right now last; the rest keep /help's order.
func (s *Session) matchCommands(prefix string) []command {
	var first, last []string
	switch {
	case s.rep != nil:
		first = []string{"/check", "/run", "/skip", "/giveup"}
		last = []string{"/drill", "/verdict"} // /next and /practice leave the Drill session
	case s.active != nil:
		first = []string{"/check", "/run", "/verdict", "/skip", "/giveup"}
		last = []string{"/next", "/practice", "/drill"}
		if s.active.ex.Kind != exercise.Construction {
			first = first[1:]
			last = append(last, "/check")
		}
	case s.nextRep != nil:
		first = []string{"/drill", "/next", "/practice", "/map", "/stats"}
		last = []string{"/check", "/run", "/verdict", "/giveup"}
	default:
		first = []string{"/next", "/drill", "/practice", "/map", "/stats"}
		last = []string{"/check", "/run", "/verdict", "/skip", "/giveup"}
	}
	rank := func(c command) int {
		if i := slices.Index(first, c.name); i >= 0 {
			return i - len(first)
		}
		if i := slices.Index(last, c.name); i >= 0 {
			return 1 + i
		}
		return 0
	}
	var out []command
	for _, c := range commands {
		if strings.HasPrefix(c.name, prefix) {
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b command) int { return rank(a) - rank(b) })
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
	case s.resetting != "":
		return []Action{{Label: "Yes, reset", Line: "y"}, {Label: "No", Line: "n"}}
	case s.skipping:
		return []Action{{Label: "Yes, skip", Line: "y"}, {Label: "No", Line: "n"}}
	case s.askingVerdict:
		return []Action{{Label: "Yes, get the Verdict", Line: "y"}, {Label: "No, keep working", Line: "n"}}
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
			{Label: "Map", Line: "/map"}, {Label: "Stats", Line: "/stats"},
			{Label: "Skip", Line: "/skip"},
			{Label: "Give up", Line: "/giveup"},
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
			Action{Label: "Map", Line: "/map"}, Action{Label: "Stats", Line: "/stats"},
			Action{Label: "Skip", Line: "/skip"},
			Action{Label: "Give up", Line: "/giveup"},
			Action{Label: "Help", Line: "/help"},
			Action{Label: "Quit", Line: "/quit"},
		)
	}
	var a []Action
	if s.drillsReady() > 0 && s.nextRep == nil { // the shell offers Next
		a = append(a, Action{Label: "Drill session", Line: "/drill"})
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
