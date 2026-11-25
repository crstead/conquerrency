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
	// WhatIf makes the case a repeat on a hidden Review (ADR 0008).
	WhatIf *WhatIfScript `toml:"what_if"`
}

// WhatIfScript is a repeat's What-if: after the steps it's posed as the
// Tutor's, so the learner's scripted Answer fits it, and the Verdict must
// judge the answer as one of Expect.
type WhatIfScript struct {
	Question string   `toml:"question"`
	Expected string   `toml:"expected"`
	Expect   []string `toml:"expect"` // allowed judgements: matched, missed, wrong
	Answer   []Step   `toml:"answer"`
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
		steps := c.Steps
		if w := c.WhatIf; w != nil {
			switch {
			case strings.TrimSpace(w.Question) == "" || strings.TrimSpace(w.Expected) == "":
				return nil, fmt.Errorf("tutor case %s: the What-if needs a question and expected answer", c.ID())
			case len(w.Answer) == 0 || len(w.Expect) == 0:
				return nil, fmt.Errorf("tutor case %s: the What-if needs answer steps and expect", c.ID())
			}
			for _, j := range w.Expect {
				if !slices.Contains([]string{"matched", "missed", "wrong"}, j) {
					return nil, fmt.Errorf("tutor case %s: unknown What-if judgement %q", c.ID(), j)
				}
			}
			steps = append(slices.Clip(steps), w.Answer...)
		}
		for _, s := range steps {
			if _, err := code(e, s.Code); err != nil {
				return nil, fmt.Errorf("tutor case %s: %w", c.ID(), err)
			}
			if strings.TrimSpace(s.Say) == "" {
				return nil, fmt.Errorf("tutor case %s: a step says nothing", c.ID())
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
	// Posed is the What-if the live Tutor posed of its own, for a repeat.
	Posed    tutor.WhatIf
	Err      error
	Duration time.Duration
}

// OK reports whether the Verdict landed in the expected range, its
// What-if judgement too for a repeat.
func (r TutorResult) OK() bool {
	if r.Err != nil || !slices.Contains(r.Case.Expect, string(r.Verdict.Outcome)) {
		return false
	}
	if w := r.Case.WhatIf; w != nil {
		return r.Verdict.WhatIf != nil && slices.Contains(w.Expect, r.Verdict.WhatIf.Status)
	}
	return true
}

// Tutor replays c against t. The checks gate passes when the final code is
// the Reference solution (selftest proves it passes and the rest fail).
//
// A repeat's scripted What-if is put in the transcript as the Tutor's,
// and the answer goes to a fresh conversation, which replays the chat so
// the Tutor sees it. The live Tutor also poses a What-if of its own, in a
// separate conversation, which must be well-formed.
func Tutor(ctx context.Context, t *tutor.Tutor, cat *exercise.Catalog, c TutorCase) (r TutorResult) {
	start := time.Now()
	r.Case = c
	defer func() { r.Duration = time.Since(start) }()
	e, _ := cat.Exercise(c.Exercise)
	k, _ := cat.Concept(e.Concept)
	var conv tutor.Conversation
	in := tutor.Input{Exercise: e, ConceptTitle: k.Title}
	if c.WhatIf != nil {
		in.HideConcept, in.Repeat = true, true
	}
	final := ""
	say := func(steps []Step) error {
		for _, s := range steps {
			if s.Code != "" {
				final = s.Code
			}
			in.Code, _ = code(e, final)
			reply, err := t.Say(ctx, &conv, in, s.Say)
			if err != nil {
				return fmt.Errorf("Tutor reply: %w", err)
			}
			in.Transcript = append(in.Transcript,
				attempts.Message{Role: "learner", Text: s.Say},
				attempts.Message{Role: "tutor", Text: reply})
		}
		return nil
	}
	if r.Err = say(c.Steps); r.Err != nil {
		return r
	}
	before := in
	if w := c.WhatIf; w != nil {
		in.WhatIf = &tutor.WhatIf{Question: w.Question, Expected: w.Expected}
		in.Transcript = append(in.Transcript, attempts.Message{Role: "tutor", Text: "What-if: " + w.Question})
		conv = tutor.Conversation{}
		if r.Err = say(w.Answer); r.Err != nil {
			return r
		}
	}
	r.Transcript = in.Transcript
	g := tutor.Gates{ChecksPass: e.Kind != exercise.Construction || final == "solution", Reasoned: true}
	if r.Verdict, r.Err = t.Verdict(ctx, &conv, in, g); r.Err != nil || c.WhatIf == nil {
		return r
	}
	var fresh tutor.Conversation
	if r.Posed, r.Err = t.WhatIf(ctx, &fresh, before); r.Err != nil {
		r.Err = fmt.Errorf("Tutor What-if: %w", r.Err)
	}
	return r
}
