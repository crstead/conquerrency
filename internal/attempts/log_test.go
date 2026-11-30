package attempts

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 17, 9, 0, 0, 0, time.UTC)

func sample() Attempt {
	return Attempt{
		Exercise:      "enqueue-all",
		Concept:       "buffered-vs-unbuffered",
		Outcome:       Pass,
		SelfGraded:    false,
		Justification: "Correct fix, reasoning stated unprompted.",
		Independence:  "high",
		Transcript: []Message{
			{Role: "learner", Text: "unbuffered send blocks\nso it deadlocks", At: t0.Add(time.Minute)},
			{Role: "tutor", Text: "Why does a buffer help?", At: t0.Add(2 * time.Minute)},
		},
		FinalCode: map[string]string{"enqueue.go": "package queue\n"},
		Started:   t0,
		Ended:     t0.Add(10 * time.Minute),
	}
}

func TestAppendedAttemptsSurviveReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "attempts.jsonl")
	log, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	first := sample()
	second := Attempt{Exercise: "request-reply", Concept: "buffered-vs-unbuffered", Outcome: Skip, Started: t0.Add(time.Hour), Ended: t0.Add(time.Hour + time.Minute)}
	for _, a := range []Attempt{first, second} {
		if err := log.Append(a); err != nil {
			t.Fatal(err)
		}
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.All()
	if err != nil {
		t.Fatal(err)
	}
	if want := []Attempt{first, second}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestMissingLogIsEmpty(t *testing.T) {
	log, _ := Open(filepath.Join(t.TempDir(), "attempts.jsonl"))
	got, err := log.All()
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want no attempts", got, err)
	}
}

func TestTornLastLineIsIgnoredAndOverwrittenByNextAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	log, _ := Open(path)
	if err := log.Append(sample()); err != nil {
		t.Fatal(err)
	}
	// Simulate a crash part-way through writing a second record.
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"exercise":"request-re`)
	f.Close()

	got, err := log.All()
	if err != nil || len(got) != 1 {
		t.Fatalf("after torn write: got %d attempts, err %v; want 1, nil", len(got), err)
	}
	third := Attempt{Exercise: "request-reply", Concept: "buffered-vs-unbuffered", Outcome: Fail, Started: t0, Ended: t0}
	if err := log.Append(third); err != nil {
		t.Fatal(err)
	}
	got, err = log.All()
	if err != nil || len(got) != 2 || got[1].Outcome != Fail {
		t.Fatalf("after next append: got %+v, err %v; want sample then the fail", got, err)
	}
}

func TestCorruptLineInTheMiddleIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	os.WriteFile(path, []byte("not json\n{\"exercise\":\"x\"}\n"), 0o644)
	log, _ := Open(path)
	if _, err := log.All(); err == nil {
		t.Fatal("want an error for a corrupt line that isn't the last")
	}
}

func TestRepsAndAttemptsShareTheLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	// A log written before Drills existed: Attempts only, no type field.
	old := `{"exercise":"enqueue-all","concept":"buffered-vs-unbuffered","outcome":"pass","started":"2026-11-17T09:00:00Z","ended":"2026-11-17T09:10:00Z"}` + "\n"
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	log, _ := Open(path)
	rep := Rep{Drill: "wait-for-all", Outcome: Pass, Clean: true, Maintenance: true, Checks: 1, Started: t0, Ended: t0.Add(time.Minute)}
	if err := log.AppendRep(rep); err != nil {
		t.Fatal(err)
	}
	if err := log.Append(sample()); err != nil {
		t.Fatal(err)
	}
	as, err := log.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(as) != 2 || as[0].Exercise != "enqueue-all" || as[1].Exercise != "enqueue-all" || as[1].Transcript == nil {
		t.Fatalf("attempts = %+v", as)
	}
	reps, err := log.Reps()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reps, []Rep{rep}) {
		t.Fatalf("reps = %+v, want %+v", reps, rep)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `{"type":"rep","drill":"wait-for-all"`) {
		t.Errorf("rep record not marked:\n%s", data)
	}
}

func TestResetMarkerIsAppendedInOrder(t *testing.T) {
	log, _ := Open(filepath.Join(t.TempDir(), "attempts.jsonl"))
	marker := ResetMarker("buffered-vs-unbuffered", t0.Add(time.Hour))
	for _, a := range []Attempt{sample(), marker} {
		if err := log.Append(a); err != nil {
			t.Fatal(err)
		}
	}
	got, err := log.All()
	if err != nil || len(got) != 2 || !reflect.DeepEqual(got[1], marker) {
		t.Fatalf("got %+v, %v; want the sample then the marker", got, err)
	}
	if got[1].Outcome.Graded() || Skip.Graded() || !GiveUp.Graded() || !Partly.Graded() {
		t.Error("Graded: want Verdicts and Give up only")
	}
}

// The What-if fields are new: records without them still load, and they
// survive a round trip.
func TestWhatIfFieldsAreOptional(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	old := `{"exercise":"x","concept":"k","outcome":"pass","started":"2026-11-17T09:00:00Z","ended":"2026-11-17T09:10:00Z"}` + "\n"
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	l, _ := Open(path)
	a := sample()
	a.WhatIf, a.WhatIfStatus, a.ConceptHidden = "Q", "missed", true
	if err := l.Append(a); err != nil {
		t.Fatal(err)
	}
	all, err := l.All()
	if err != nil || len(all) != 2 {
		t.Fatalf("all = %+v, err %v", all, err)
	}
	if all[0].WhatIf != "" || all[0].WhatIfStatus != "" || all[0].ConceptHidden {
		t.Errorf("an old record has What-if fields: %+v", all[0])
	}
	if !reflect.DeepEqual(all[1], a) {
		t.Errorf("round trip lost fields: %+v", all[1])
	}
	data, _ := os.ReadFile(path)
	if strings.Count(string(data), `"what_if`) != 2 || !strings.Contains(string(data), `"concept_hidden":true`) {
		t.Errorf("record lacks the new fields:\n%s", data)
	}
}

// Reps logged before 2026-11-30 kept the Drill id under an older field
// name; they still read.
func TestRepWithTheOldFieldNameStillReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempts.jsonl")
	line := `{"type":"rep","kata":"wait-for-all","outcome":"pass","clean":true,"started":"2026-11-29T10:00:00Z","ended":"2026-11-29T10:05:00Z"}` + "\n"
	if err := os.WriteFile(path, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	log, _ := Open(path)
	reps, err := log.Reps()
	if err != nil {
		t.Fatal(err)
	}
	if len(reps) != 1 || reps[0].Drill != "wait-for-all" {
		t.Fatalf("reps = %+v", reps)
	}
}
