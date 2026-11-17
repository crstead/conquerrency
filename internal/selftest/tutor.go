package selftest

import (
	"context"
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/tutor"
)

// TutorCase is a scripted chat: the learner's side is fixed, the Tutor's is
// live, and the Verdict must land in Expect. It guards Tutor grading
// against drift in prompts, models and backends.
type TutorCase struct {
	Exercise string   `toml:"exercise"`
	Name     string   `toml:"name"`
	Expect   []string `toml:"expect"` // allowed outcomes
	Steps    []Step   `toml:"step"`
}

// ID names the case as exercise/name.
func (c TutorCase) ID() string { return c.Exercise + "/" + c.Name }

// Step is one learner message, optionally after changing the workspace code
// to "starter" (or the Analysis subject), "solution" or "wrong/<name>".
type Step struct {
	Code string `toml:"code"`
	Say  string `toml:"say"`
}

//go:embed tutorcases.toml
var tutorCasesTOML string

// TutorCases are the scripted chats, checked against cat.
func TutorCases(cat *exercise.Catalog) ([]TutorCase, error) {
	var f struct {
		Case []TutorCase `toml:"case"`
	}
	if _, err := toml.Decode(tutorCasesTOML, &f); err != nil {
		return nil, fmt.Errorf("tutorcases.toml: %w", err)
	}
	seen := map[string]bool{}
	for _, c := range f.Case {
		e, ok := cat.Exercise(c.Exercise)
		switch {
		case !ok:
			return nil, fmt.Errorf("tutor case %s: no such exercise", c.ID())
		case seen[c.ID()]:
			return nil, fmt.Errorf("tutor case %s: duplicate", c.ID())
		case len(c.Steps) == 0 || len(c.Expect) == 0:
			return nil, fmt.Errorf("tutor case %s: needs steps and expect", c.ID())
		}
		seen[c.ID()] = true
		for _, o := range c.Expect {
			if !slices.Contains([]attempts.Outcome{attempts.Pass, attempts.Partly, attempts.Fail}, attempts.Outcome(o)) {
				return nil, fmt.Errorf("tutor case %s: unknown outcome %q", c.ID(), o)
			}
		}
		for _, s := range c.Steps {
			if _, err := code(e, s.Code); err != nil {
				return nil, fmt.Errorf("tutor case %s: %w", c.ID(), err)
			}
		}
	}
	return f.Case, nil
}

// code is the workspace code a step names.
func code(e *exercise.Exercise, name string) (check.Files, error) {
	switch {
	case name == "" || name == "starter" || name == "subject":
		return e.Workspace(), nil
	case name == "solution" && e.Kind == exercise.Construction:
		return e.ReferenceFiles(), nil
	case strings.HasPrefix(name, "wrong/"):
		if w, ok := e.Wrong[strings.TrimPrefix(name, "wrong/")]; ok {
			return check.Merge(e.Starter, w), nil
		}
	}
	return nil, fmt.Errorf("unknown code %q", name)
}

// TutorResult is the outcome of one scripted chat.
type TutorResult struct {
	Case       TutorCase
	Verdict    tutor.Verdict
	Transcript []attempts.Message
	Err        error
	Duration   time.Duration
}

// OK reports whether the Verdict landed in the expected range.
func (r TutorResult) OK() bool {
	return r.Err == nil && slices.Contains(r.Case.Expect, string(r.Verdict.Outcome))
}

// Tutor replays c against t. The checks gate passes when the final code is
// the Reference solution (selftest proves it passes and the rest fail).
func Tutor(ctx context.Context, t *tutor.Tutor, cat *exercise.Catalog, c TutorCase) (r TutorResult) {
	start := time.Now()
	r.Case = c
	defer func() { r.Duration = time.Since(start) }()
	e, _ := cat.Exercise(c.Exercise)
	k, _ := cat.Concept(e.Concept)
	var conv tutor.Conversation
	in := tutor.Input{Exercise: e, ConceptTitle: k.Title}
	final := ""
	for _, s := range c.Steps {
		if s.Code != "" {
			final = s.Code
		}
		in.Code, _ = code(e, final)
		reply, err := t.Say(ctx, &conv, in, s.Say)
		if err != nil {
			r.Err = fmt.Errorf("Tutor reply: %w", err)
			return r
		}
		in.Transcript = append(in.Transcript,
			attempts.Message{Role: "learner", Text: s.Say},
			attempts.Message{Role: "tutor", Text: reply})
	}
	r.Transcript = in.Transcript
	g := tutor.Gates{ChecksPass: e.Kind != exercise.Construction || final == "solution", Reasoned: true}
	r.Verdict, r.Err = t.Verdict(ctx, &conv, in, g)
	return r
}
