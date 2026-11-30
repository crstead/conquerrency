package exercise

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
)

const curriculum = `
[[topic]]
id = "channels"
title = "Channels"

  [[topic.concept]]
  id = "blocking"
  title = "Blocking"
`

const explanation = `Notes.

## Answer
It deadlocks.

## Rubric
1. First point
   continues here.
2. Second point.
`

const constructionPrompt = `Enqueue hands back jobs.

## Your task
It never returns. Fix it.

## Requirements
- Every job is handed back.
`

const analysisPrompt = `## Questions
1. What happens?
`

func validConstruction() fstest.MapFS {
	return fstest.MapFS{
		"curriculum.toml": {Data: []byte(curriculum)},
		"exercises/ex-one/exercise.toml": {Data: []byte(`id = "ex-one"
title = "One"
kind = "construction"
concept = "blocking"
difficulty = 2
claims = ["deadlock"]
[check]
count = 10
timeout = "3s"
`)},
		"exercises/ex-one/prompt.md":            {Data: []byte(constructionPrompt)},
		"exercises/ex-one/explanation.md":       {Data: []byte(explanation)},
		"exercises/ex-one/starter/x.go":         {Data: []byte("package x")},
		"exercises/ex-one/starter/x_test.go":    {Data: []byte("package x")},
		"exercises/ex-one/tests/hidden_test.go": {Data: []byte("package x")},
		"exercises/ex-one/solution/x.go":        {Data: []byte("package x // solved")},
	}
}

func TestLoadValid(t *testing.T) {
	c, err := Load(validConstruction())
	if err != nil {
		t.Fatal(err)
	}
	e, ok := c.Exercise("ex-one")
	if !ok {
		t.Fatal("exercise not found")
	}
	if e.Topic != "channels" || e.Settings.Count != 10 || e.Settings.CPU != "1,2,4" || e.Settings.Timeout.String() != "3s" {
		t.Errorf("unexpected exercise: %+v", e)
	}
	if len(e.Rubric) != 2 || e.Rubric[0] != "First point continues here." {
		t.Errorf("rubric = %q", e.Rubric)
	}
	if string(e.ReferenceFiles()["x.go"]) != "package x // solved" || e.ReferenceFiles()["x_test.go"] == nil {
		t.Errorf("reference files = %v", e.ReferenceFiles())
	}
	if len(c.ForConcept("blocking")) != 1 {
		t.Errorf("ForConcept")
	}
}

func TestLoadReportsAllProblems(t *testing.T) {
	fsys := validConstruction()
	fsys["exercises/ex-one/exercise.toml"] = &fstest.MapFile{Data: []byte(`id = "wrong"
title = "One"
kind = "construction"
concept = "nope"
difficulty = 4
claims = ["slow"]
`)}
	fsys["exercises/ex-one/explanation.md"] = &fstest.MapFile{Data: []byte("## Rubric\n1. only one\n")}
	delete(fsys, "exercises/ex-one/tests/hidden_test.go")
	_, err := Load(fsys)
	if err == nil {
		t.Fatal("want error")
	}
	for _, want := range []string{"doesn't match directory", "isn't in curriculum", "difficulty", "unknown claim", "2–4 numbered", "missing or empty tests/"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}
}

func TestAnalysisNeedsAnswerAndProbeForClaims(t *testing.T) {
	fsys := fstest.MapFS{
		"curriculum.toml": {Data: []byte(curriculum)},
		"exercises/an-one/exercise.toml": {Data: []byte(`id = "an-one"
title = "A"
kind = "analysis"
concept = "blocking"
difficulty = 1
claims = ["deadlock"]
`)},
		"exercises/an-one/prompt.md":       {Data: []byte(analysisPrompt)},
		"exercises/an-one/explanation.md":  {Data: []byte("## Rubric\n1. a\n2. b\n")},
		"exercises/an-one/subject/main.go": {Data: []byte("package main")},
	}
	_, err := Load(fsys)
	if err == nil || !strings.Contains(err.Error(), "## Answer") || !strings.Contains(err.Error(), "probe/") {
		t.Fatalf("want answer and probe errors, got %v", err)
	}
}

func TestAnalysisWithoutClaimsMayHaveAProbe(t *testing.T) {
	fsys := fstest.MapFS{
		"curriculum.toml": {Data: []byte(curriculum)},
		"exercises/an-one/exercise.toml": {Data: []byte(`id = "an-one"
title = "A"
kind = "analysis"
concept = "blocking"
difficulty = 1
`)},
		"exercises/an-one/prompt.md":           {Data: []byte(analysisPrompt)},
		"exercises/an-one/explanation.md":      {Data: []byte(explanation)},
		"exercises/an-one/subject/main.go":     {Data: []byte("package main")},
		"exercises/an-one/probe/probe_test.go": {Data: []byte("package main")},
	}
	c, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := c.Exercise("an-one"); len(e.Probe) != 1 {
		t.Errorf("probe not loaded: %v", e.Probe)
	}
}

func TestPromptSections(t *testing.T) {
	for _, tt := range []struct {
		name, prompt string
		construction bool
		wantErr      string
	}{
		{"construction ok", constructionPrompt, true, ""},
		{"analysis ok", analysisPrompt, false, ""},
		{"analysis with the program", "## The program\nIt sums.\n\n## Questions\n1. What?\n", false, ""},
		{"analysis text first", "Hello.\n\n" + analysisPrompt, false, "text before the first section"},
		{"no setting", "## Your task\nA.\n\n## Requirements\n- B.\n", true, "no setting paragraph"},
		{"missing requirements", "S.\n\n## Your task\nA.\n", true, "sections are"},
		{"swapped", "S.\n\n## Requirements\n- B.\n\n## Your task\nA.\n", true, "sections are"},
		{"old headings", "S.\n\n## What it should do\nA.\n\n## What goes wrong\nB.\n\n## Your task\nC.\n", true, "sections are"},
		{"out of order", "## Questions\n1. What?\n\n## The program\nIt.\n", false, "sections are"},
		{"questions not numbered", "## Questions\nWhat?\n", false, "numbered list"},
		{"empty task", "S.\n\n## Your task\n\n## Requirements\n- B.\n", true, "is empty"},
		{"empty requirements", "S.\n\n## Your task\nA.\n\n## Requirements\n", true, "is empty"},
		{"boilerplate", constructionPrompt + "\nYour workspace has x.go.\n", true, "added by the app"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var errs []string
			checkPrompt(tt.prompt, tt.construction, func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) })
			got := strings.Join(errs, "; ")
			if tt.wantErr == "" && got != "" || tt.wantErr != "" && !strings.Contains(got, tt.wantErr) {
				t.Errorf("errors = %q, want %q", got, tt.wantErr)
			}
		})
	}
}

// Content outside exercises/ and drills/ is an error, not silently ignored.
func TestLoadRejectsStrayTopLevel(t *testing.T) {
	fsys := validConstruction()
	fsys["ex-old/exercise.toml"] = &fstest.MapFile{Data: []byte("id = \"ex-old\"\n")}
	_, err := Load(fsys)
	if err == nil || !strings.Contains(err.Error(), "ex-old: unexpected at the top level") {
		t.Errorf("err = %v", err)
	}
}

// A Topic may come back in a later block, so that a level-2 Concept can
// follow the level-1 Concepts of other Topics: the blocks merge into one
// Topic, and the Concepts keep their order in the file.
func TestTopicInSeveralBlocks(t *testing.T) {
	fsys := validConstruction()
	fsys["curriculum.toml"] = &fstest.MapFile{Data: []byte(curriculum + `
[[topic]]
id = "coordination"
title = "Coordination"

  [[topic.concept]]
  id = "fan-in"
  title = "Fan-in"

[[topic]]
id = "channels"

  [[topic.concept]]
  id = "pipeline"
  level = 2
  requires = ["blocking", "fan-in"]
  title = "Pipeline"
`)}
	c, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	var topics []string
	for _, tp := range c.Topics {
		var ks []string
		for _, k := range tp.Concepts {
			ks = append(ks, k.ID+"@"+k.Topic)
		}
		topics = append(topics, tp.ID+":"+tp.Title+"="+strings.Join(ks, ","))
	}
	if got, want := strings.Join(topics, " "), "channels:Channels=blocking@channels,pipeline@channels coordination:Coordination=fan-in@coordination"; got != want {
		t.Errorf("topics = %s, want %s", got, want)
	}
	var order []string
	for _, k := range c.Concepts {
		order = append(order, k.ID)
	}
	if got := strings.Join(order, ","); got != "blocking,fan-in,pipeline" {
		t.Errorf("concepts = %s", got)
	}
}

func TestTopicTitleMustAgree(t *testing.T) {
	fsys := validConstruction()
	fsys["curriculum.toml"] = &fstest.MapFile{Data: []byte(curriculum + `
[[topic]]
id = "channels"
title = "Chans"
`)}
	if _, err := Load(fsys); err == nil || !strings.Contains(err.Error(), "title") {
		t.Errorf("err = %v, want a title mismatch", err)
	}
}
