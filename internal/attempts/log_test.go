package attempts

import (
	"os"
	"path/filepath"
	"reflect"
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
