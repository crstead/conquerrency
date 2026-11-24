// Package exercise loads and validates the embedded exercises and the
// curriculum.
//
// Exercises live under exercises/<id>/, Drills under katas/ (see drill.go),
// both next to curriculum.toml. Layout of one exercise directory:
//
//	exercise.toml    metadata (see Meta)
//	prompt.md        the statement shown to the learner (see checkPrompt):
//	                 Construction a setting paragraph with no heading, then
//	                 "## Your task", "## Requirements"; Analysis
//	                 optionally "## The program", then "## Questions"
//	explanation.md   notes, with "## Rubric" (2–4 numbered key points) and,
//	                 for Analysis exercises, "## Answer"
//	starter/         Construction: files copied to the workspace, incl. example tests
//	tests/           Construction: hidden Bespoke tests
//	solution/        Construction: Reference solution, overlaid on starter/
//	wrong/<name>/    Construction, optional: tempting wrong fixes, overlaid on
//	                 starter/, that the hidden tests must reject
//	subject/         Analysis: the code to examine, copied to the workspace
//	probe/           Analysis: hidden tests that demonstrate the claims
package exercise

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/crstead/conquerrency/internal/check"
)

// Kind is the kind of an exercise.
type Kind string

const (
	Construction Kind = "construction"
	Analysis     Kind = "analysis"
)

// Meta is the content of exercise.toml.
type Meta struct {
	ID         string         `toml:"id"`
	Title      string         `toml:"title"`
	Kind       Kind           `toml:"kind"`
	Concept    string         `toml:"concept"`
	Difficulty int            `toml:"difficulty"`
	Claims     []string       `toml:"claims"` // problems the starter/subject really has: race, leak, deadlock
	Output     string         `toml:"output"` // Analysis, optional: exact output of running the subject
	Check      CheckOverrides `toml:"check"`
}

// CheckOverrides are the optional [check] settings of an exercise or Drill;
// zero fields keep the defaults.
type CheckOverrides struct {
	CPU     string `toml:"cpu"`
	Count   int    `toml:"count"`
	Timeout string `toml:"timeout"`
}

// settings resolves the overrides against the package defaults.
func (o CheckOverrides) settings(fail func(string, ...any)) check.Settings {
	s := check.Settings{CPU: o.CPU, Count: o.Count}
	if t := o.Timeout; t != "" {
		d, err := time.ParseDuration(t)
		if err != nil || d <= 0 {
			fail("check.timeout %q isn't a positive duration", t)
		}
		s.Timeout = d
	}
	return s.WithDefaults()
}

// Exercise is one fully loaded exercise.
type Exercise struct {
	Meta
	Topic       string // derived from the curriculum
	Settings    check.Settings
	Claims      []check.Problem
	Prompt      string
	Explanation string // full explanation.md
	Answer      string // Analysis: the expected answer
	Rubric      []string

	Starter  check.Files
	Tests    check.Files
	Solution check.Files
	Wrong    map[string]check.Files // tempting wrong fixes, by name
	Subject  check.Files
	Probe    check.Files
}

// Workspace returns the files written to the learner's workspace.
func (e *Exercise) Workspace() check.Files {
	if e.Kind == Analysis {
		return e.Subject
	}
	return e.Starter
}

// ReferenceFiles returns the starter overlaid with the Reference solution.
func (e *Exercise) ReferenceFiles() check.Files {
	return check.Merge(e.Starter, e.Solution)
}

// Topic groups Concepts in the curriculum.
type Topic struct {
	ID       string    `toml:"id"`
	Title    string    `toml:"title"`
	Concepts []Concept `toml:"concept"`
}

// Concept is one idea to internalise.
type Concept struct {
	ID    string `toml:"id"`
	Title string `toml:"title"`
	// Level places the Concept on the roadmap (see Levels); 1 if unset.
	Level int `toml:"level"`
	// Requires lists the Concepts it builds on; each comes earlier in the
	// curriculum.
	Requires []string `toml:"requires"`
	Topic    string   `toml:"-"`
}

// Levels names the roadmap's levels, from 1: each builds on the last.
var Levels = []string{"Primitives", "Patterns", "Composition", "Systems"}

// Catalog is the loaded curriculum, exercises and Drills.
type Catalog struct {
	Topics    []Topic
	Concepts  []Concept // in curriculum order
	Exercises []*Exercise
	Drills    []*Drill // in katas.toml order
	byID      map[string]*Exercise
	concepts  map[string]Concept
	drills    map[string]*Drill
}

// Exercise returns the exercise with the given id.
func (c *Catalog) Exercise(id string) (*Exercise, bool) {
	e, ok := c.byID[id]
	return e, ok
}

// Concept returns the concept with the given id.
func (c *Catalog) Concept(id string) (Concept, bool) {
	k, ok := c.concepts[id]
	return k, ok
}

// ForConcept returns the exercises of a concept, sorted by id.
func (c *Catalog) ForConcept(id string) []*Exercise {
	var out []*Exercise
	for _, e := range c.Exercises {
		if e.Concept == id {
			out = append(out, e)
		}
	}
	return out
}

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// exercisesDir holds one directory per exercise, next to curriculum.toml
// and drillsDir.
const exercisesDir = "exercises"

// Load reads curriculum.toml and every exercise directory from fsys. It
// returns all validation problems found, joined, rather than stopping at
// the first.
func Load(fsys fs.FS) (*Catalog, error) {
	c := &Catalog{byID: map[string]*Exercise{}, concepts: map[string]Concept{}, drills: map[string]*Drill{}}
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	data, err := fs.ReadFile(fsys, "curriculum.toml")
	if err != nil {
		return nil, err
	}
	var cur struct {
		Topics []Topic `toml:"topic"`
	}
	if _, err := toml.Decode(string(data), &cur); err != nil {
		return nil, fmt.Errorf("curriculum.toml: %w", err)
	}
	// A Topic may have several blocks, so that a later level's Concept
	// comes after the earlier level's Concepts of other Topics; the blocks
	// merge into the first, and file order stays the order of Concepts.
	topics := map[string]int{} // index in c.Topics
	for _, t := range cur.Topics {
		i, seen := topics[t.ID]
		switch {
		case !idPattern.MatchString(t.ID):
			fail("curriculum.toml: bad topic id %q", t.ID)
		case seen && t.Title != "" && t.Title != c.Topics[i].Title:
			fail("curriculum.toml: topic %q has title %q here and %q earlier", t.ID, t.Title, c.Topics[i].Title)
		}
		if !seen {
			i = len(c.Topics)
			topics[t.ID] = i
			c.Topics = append(c.Topics, Topic{ID: t.ID, Title: t.Title})
		}
		for _, k := range t.Concepts {
			k.Topic = t.ID
			if _, clash := topics[k.ID]; !idPattern.MatchString(k.ID) || clash {
				fail("curriculum.toml: bad concept id %q (or it clashes with a topic)", k.ID)
			}
			if _, dup := c.concepts[k.ID]; dup {
				fail("curriculum.toml: duplicate concept id %q", k.ID)
			}
			if k.Level == 0 {
				k.Level = 1
			}
			if k.Level < 1 || k.Level > len(Levels) {
				fail("curriculum.toml: concept %q: level %d isn't 1 to %d", k.ID, k.Level, len(Levels))
			}
			for _, r := range k.Requires {
				if _, earlier := c.concepts[r]; !earlier {
					fail("curriculum.toml: concept %q requires %q, which isn't a Concept earlier in the curriculum", k.ID, r)
				}
			}
			c.concepts[k.ID] = k
			c.Concepts = append(c.Concepts, k)
			c.Topics[i].Concepts = append(c.Topics[i].Concepts, k)
		}
	}

	top, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	for _, d := range top {
		if n := d.Name(); n != "curriculum.toml" && n != exercisesDir && n != drillsDir {
			fail("%s: unexpected at the top level; exercises go in %s/, Drills in %s/", n, exercisesDir, drillsDir)
		}
	}

	entries, err := fs.ReadDir(fsys, exercisesDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, d := range entries {
		if !d.IsDir() {
			continue
		}
		sub, err := fs.Sub(fsys, path.Join(exercisesDir, d.Name()))
		if err != nil {
			return nil, err
		}
		e, err := loadOne(sub, d.Name(), c)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", d.Name(), err))
			continue
		}
		c.Exercises = append(c.Exercises, e)
		c.byID[e.ID] = e
	}
	sort.Slice(c.Exercises, func(i, j int) bool { return c.Exercises[i].ID < c.Exercises[j].ID })
	errs = append(errs, loadDrills(fsys, c)...)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return c, nil
}

func loadOne(fsys fs.FS, dir string, c *Catalog) (*Exercise, error) {
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	data, err := fs.ReadFile(fsys, "exercise.toml")
	if err != nil {
		return nil, err
	}
	e := &Exercise{}
	md, err := toml.Decode(string(data), &e.Meta)
	if err != nil {
		return nil, fmt.Errorf("exercise.toml: %w", err)
	}
	if und := md.Undecoded(); len(und) > 0 {
		fail("exercise.toml: unknown keys %v", und)
	}
	if e.ID != dir {
		fail("id %q doesn't match directory name", e.ID)
	}
	if !idPattern.MatchString(e.ID) {
		fail("id %q must be kebab-case", e.ID)
	}
	if e.Title == "" {
		fail("missing title")
	}
	if e.Kind != Construction && e.Kind != Analysis {
		fail("kind must be %q or %q, got %q", Construction, Analysis, e.Kind)
	}
	if k, ok := c.concepts[e.Concept]; ok {
		e.Topic = k.Topic
	} else {
		fail("concept %q isn't in curriculum.toml", e.Concept)
	}
	if e.Difficulty < 1 || e.Difficulty > 3 {
		fail("difficulty must be 1–3, got %d", e.Difficulty)
	}
	for _, cl := range e.Meta.Claims {
		switch p := check.Problem(cl); p {
		case check.Race, check.Leak, check.Deadlock:
			e.Claims = append(e.Claims, p)
		default:
			fail("unknown claim %q (want race, leak or deadlock)", cl)
		}
	}
	e.Settings = e.Meta.Check.settings(fail)

	text := func(name string) string {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			fail("missing %s", name)
			return ""
		}
		if len(bytes.TrimSpace(b)) == 0 {
			fail("%s is empty", name)
		}
		return string(b)
	}
	e.Prompt = text("prompt.md")
	e.Explanation = text("explanation.md")
	sections := splitSections(e.Explanation)
	e.Rubric = numberedItems(sections["rubric"])
	if n := len(e.Rubric); n < 2 || n > 4 {
		fail("explanation.md: \"## Rubric\" must have 2–4 numbered key points, found %d", n)
	}
	e.Answer = strings.TrimSpace(sections["answer"])

	files := func(sub string, required bool) check.Files {
		out, err := readTree(fsys, sub)
		if err != nil {
			fail("%s: %v", sub, err)
		}
		if required && len(out) == 0 {
			fail("missing or empty %s/", sub)
		}
		if !required && len(out) > 0 {
			fail("%s/ isn't used by %s exercises", sub, e.Kind)
		}
		return out
	}
	construction := e.Kind == Construction
	e.Starter = files("starter", construction)
	e.Tests = files("tests", construction)
	e.Solution = files("solution", construction)
	e.Wrong = map[string]check.Files{}
	if entries, err := fs.ReadDir(fsys, "wrong"); err == nil {
		if !construction {
			fail("wrong/ isn't used by analysis exercises")
		}
		for _, d := range entries {
			if !d.IsDir() {
				fail("wrong/%s: each wrong fix is a directory", d.Name())
				continue
			}
			w, err := readTree(fsys, "wrong/"+d.Name())
			if err != nil || len(w) == 0 {
				fail("wrong/%s: empty or unreadable", d.Name())
			}
			e.Wrong[d.Name()] = w
		}
	}
	e.Subject = files("subject", !construction)
	if construction || len(e.Claims) > 0 {
		e.Probe = files("probe", !construction)
	} else {
		// Optional: a probe that must pass, checking a claim about behaviour
		// that isn't a race, leak or deadlock.
		e.Probe, _ = readTree(fsys, "probe")
	}
	if construction && e.Output != "" {
		fail("output is only for analysis exercises")
	}
	checkPrompt(e.Prompt, construction, fail)
	if !construction && e.Answer == "" {
		fail("explanation.md: Analysis exercises need an \"## Answer\" section")
	}
	for name := range e.Tests {
		if !strings.HasSuffix(name, "_test.go") {
			fail("tests/%s: hidden tests must be _test.go files", name)
		}
		if _, clash := e.Starter[name]; clash {
			fail("tests/%s would overwrite a starter file", name)
		}
	}
	for name := range e.Probe {
		if !strings.HasSuffix(name, "_test.go") {
			fail("probe/%s: probes must be _test.go files", name)
		}
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return e, nil
}

func readTree(fsys fs.FS, dir string) (check.Files, error) {
	out := check.Files{}
	if _, err := fs.Stat(fsys, dir); errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		out[strings.TrimPrefix(p, dir+"/")] = data
		return nil
	})
	return out, err
}

// Prompt sections, in order. Construction prompts open with a setting
// paragraph (no heading), then have both sections; Analysis prompts have
// Questions, optionally after The program. The app adds how to work and
// finish, so prompts don't say it.
var (
	constructionSections = []string{"your task", "requirements"}
	analysisSections     = []string{"the program", "questions"}
)

// checkPrompt checks prompt.md has the sections for its kind, in order.
// A Construction prompt opens with its setting before the first section;
// an Analysis prompt has nothing there.
func checkPrompt(prompt string, construction bool, fail func(string, ...any)) {
	before, _, _ := strings.Cut("\n"+prompt, "\n## ")
	switch {
	case construction && strings.TrimSpace(before) == "":
		fail("prompt.md: no setting paragraph before the first section")
	case !construction && strings.TrimSpace(before) != "":
		fail("prompt.md: text before the first section")
	}
	var got []string
	for line := range strings.Lines(prompt) {
		if h, ok := strings.CutPrefix(line, "## "); ok {
			got = append(got, strings.ToLower(strings.TrimSpace(h)))
		}
	}
	want := constructionSections
	if !construction {
		want = analysisSections
		if len(got) > 0 && got[0] != "the program" {
			want = want[1:]
		}
	}
	if !slices.Equal(got, want) {
		fail("prompt.md: sections are %q, want %q", got, want)
	}
	sections := splitSections(prompt)
	for _, name := range got {
		if strings.TrimSpace(sections[name]) == "" {
			fail("prompt.md: %q is empty", name)
		}
	}
	if !construction && len(numberedItems(sections["questions"])) == 0 {
		fail("prompt.md: \"## Questions\" must be a numbered list")
	}
	for _, phrase := range []string{"Your workspace has", "/check runs", "Answer in your own words", "/run shows"} {
		if strings.Contains(prompt, phrase) {
			fail("prompt.md: %q is added by the app; leave it out", phrase)
		}
	}
}

// splitSections maps lower-cased "## " headings to their bodies.
func splitSections(md string) map[string]string {
	out := map[string]string{}
	var cur string
	var body strings.Builder
	flush := func() {
		if cur != "" {
			out[cur] = body.String()
		}
		body.Reset()
	}
	for line := range strings.Lines(md) {
		if h, ok := strings.CutPrefix(line, "## "); ok {
			flush()
			cur = strings.ToLower(strings.TrimSpace(h))
			continue
		}
		body.WriteString(line)
	}
	flush()
	return out
}

var numbered = regexp.MustCompile(`^(\d+)\.\s+(.*)$`)

// numberedItems returns the items of a numbered list; indented lines
// continue the previous item.
func numberedItems(s string) []string {
	var items []string
	for line := range strings.Lines(s) {
		line = strings.TrimRight(line, "\r\n")
		if m := numbered.FindStringSubmatch(line); m != nil {
			items = append(items, m[2])
		} else if len(items) > 0 && strings.TrimSpace(line) != "" && (line[0] == ' ' || line[0] == '\t') {
			items[len(items)-1] += " " + strings.TrimSpace(line)
		}
	}
	return items
}
