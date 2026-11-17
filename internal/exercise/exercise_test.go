package exercise

import (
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

func validConstruction() fstest.MapFS {
	return fstest.MapFS{
		"curriculum.toml": {Data: []byte(curriculum)},
		"ex-one/exercise.toml": {Data: []byte(`id = "ex-one"
title = "One"
kind = "construction"
concept = "blocking"
difficulty = 2
claims = ["deadlock"]
[check]
count = 10
timeout = "3s"
`)},
		"ex-one/prompt.md":            {Data: []byte("Do it.")},
		"ex-one/explanation.md":       {Data: []byte(explanation)},
		"ex-one/starter/x.go":         {Data: []byte("package x")},
		"ex-one/starter/x_test.go":    {Data: []byte("package x")},
		"ex-one/tests/hidden_test.go": {Data: []byte("package x")},
		"ex-one/solution/x.go":        {Data: []byte("package x // solved")},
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
	fsys["ex-one/exercise.toml"] = &fstest.MapFile{Data: []byte(`id = "wrong"
title = "One"
kind = "construction"
concept = "nope"
difficulty = 4
claims = ["slow"]
`)}
	fsys["ex-one/explanation.md"] = &fstest.MapFile{Data: []byte("## Rubric\n1. only one\n")}
	delete(fsys, "ex-one/tests/hidden_test.go")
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
		"an-one/exercise.toml": {Data: []byte(`id = "an-one"
title = "A"
kind = "analysis"
concept = "blocking"
difficulty = 1
claims = ["deadlock"]
`)},
		"an-one/prompt.md":       {Data: []byte("What happens?")},
		"an-one/explanation.md":  {Data: []byte("## Rubric\n1. a\n2. b\n")},
		"an-one/subject/main.go": {Data: []byte("package main")},
	}
	_, err := Load(fsys)
	if err == nil || !strings.Contains(err.Error(), "## Answer") || !strings.Contains(err.Error(), "probe/") {
		t.Fatalf("want answer and probe errors, got %v", err)
	}
}

func TestAnalysisWithoutClaimsMayHaveAProbe(t *testing.T) {
	fsys := fstest.MapFS{
		"curriculum.toml": {Data: []byte(curriculum)},
		"an-one/exercise.toml": {Data: []byte(`id = "an-one"
title = "A"
kind = "analysis"
concept = "blocking"
difficulty = 1
`)},
		"an-one/prompt.md":           {Data: []byte("What happens?")},
		"an-one/explanation.md":      {Data: []byte(explanation)},
		"an-one/subject/main.go":     {Data: []byte("package main")},
		"an-one/probe/probe_test.go": {Data: []byte("package main")},
	}
	c, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := c.Exercise("an-one"); len(e.Probe) != 1 {
		t.Errorf("probe not loaded: %v", e.Probe)
	}
}
