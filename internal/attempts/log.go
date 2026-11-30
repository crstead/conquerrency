// Package attempts stores Attempts and Drill Reps in an append-only JSONL
// log. Mastery and Fluency are never stored; they're derived by replaying
// the log (ADR 0002).
//
// Each line is one record. Rep records carry "type": "rep"; Attempt
// records have no type (so logs written before Drills existed read as they
// are).
package attempts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Outcome is how an Attempt ended: a Verdict, a Skip or a Give up.
type Outcome string

const (
	Pass   Outcome = "pass"
	Partly Outcome = "partly correct"
	Fail   Outcome = "fail"
	Skip   Outcome = "skip"
	GiveUp Outcome = "give up"
	// Reset marks a Reset rather than an Attempt: the record has only
	// the Concept and the time (Started and Ended alike), no exercise.
	// From it on, the Concept counts as not started.
	Reset Outcome = "reset"
)

// Graded reports whether o is the outcome of a graded Attempt: a Verdict
// or a Give up, not a Skip or a Reset.
func (o Outcome) Graded() bool {
	switch o {
	case Pass, Partly, Fail, GiveUp:
		return true
	}
	return false
}

// ResetMarker is the record of a Reset of concept at time at.
func ResetMarker(concept string, at time.Time) Attempt {
	return Attempt{Concept: concept, Outcome: Reset, Started: at, Ended: at}
}

// Message is one turn of the Tutor chat.
type Message struct {
	Role string    `json:"role"` // "learner" or "tutor"
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// Attempt is one recorded try at an exercise.
type Attempt struct {
	Exercise      string  `json:"exercise"`
	Concept       string  `json:"concept"`
	Outcome       Outcome `json:"outcome"`
	SelfGraded    bool    `json:"self_graded,omitempty"`
	Tutor         string  `json:"tutor,omitempty"` // backend and prompt version of a Tutor Verdict, e.g. "codex/v1"
	Justification string  `json:"justification,omitempty"`
	Independence  string  `json:"independence,omitempty"`
	// ConceptHidden: a Review whose Concept wasn't named until the
	// Verdict (ADR 0008).
	ConceptHidden bool `json:"concept_hidden,omitempty"`
	// Switched: a Skip because you picked something else from /map, not
	// a /skip; it doesn't keep the exercise from being offered.
	Switched bool `json:"switched,omitempty"`
	// WhatIf is the What-if question the Tutor posed on a repeat, if any;
	// WhatIfStatus its judgement in the Verdict: matched, missed or wrong
	// ("" if the Verdict didn't judge it, e.g. self-graded).
	WhatIf       string            `json:"what_if,omitempty"`
	WhatIfStatus string            `json:"what_if_status,omitempty"`
	Transcript   []Message         `json:"transcript,omitempty"`
	FinalCode    map[string]string `json:"final_code,omitempty"`
	Started      time.Time         `json:"started"`
	Ended        time.Time         `json:"ended"`
}

// Rep is one recorded go at a Drill.
type Rep struct {
	Drill   string  `json:"drill"`
	Outcome Outcome `json:"outcome"` // Pass, Skip or GiveUp
	// Clean: the first /check passed and no message went to the Tutor.
	Clean bool `json:"clean"`
	// Maintenance: the Drill was Fluent and due for maintenance.
	Maintenance bool `json:"maintenance,omitempty"`
	Checks      int  `json:"checks,omitempty"`  // /check runs during the Rep
	Tutored     bool `json:"tutored,omitempty"` // a message went to the Tutor
	// Switched: a Skip because you picked another Drill from /map, not a
	// /skip; it doesn't keep the Drill out of the Drill session.
	Switched bool      `json:"switched,omitempty"`
	Started  time.Time `json:"started"`
	Ended    time.Time `json:"ended"`
}

// repType marks Rep records in the log.
const repType = "rep"

// repRecord is a Rep as stored, with its type.
type repRecord struct {
	Type string `json:"type"`
	Rep
}

// Log is an append-only log of Attempts and Reps in a JSONL file.
type Log struct {
	path string
}

// Open opens the log at path, creating its directory if needed. The file
// itself is created on the first Append.
func Open(path string) (*Log, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return &Log{path: path}, nil
}

// Append adds an Attempt to the end of the log.
func (l *Log) Append(a Attempt) error { return l.append(a) }

// AppendRep adds a Rep to the end of the log.
func (l *Log) AppendRep(r Rep) error { return l.append(repRecord{Type: repType, Rep: r}) }

// append adds one record to the end of the log.
func (l *Log) append(rec any) error {
	line, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	end, err := completeEnd(f)
	if err != nil {
		f.Close()
		return err
	}
	// Drop any torn record left by a crash, then write after the last
	// complete one.
	if err := f.Truncate(end); err != nil {
		f.Close()
		return err
	}
	if _, err := f.WriteAt(append(line, '\n'), end); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// All returns every Attempt in the order they were appended.
func (l *Log) All() ([]Attempt, error) {
	var out []Attempt
	err := l.each(func(typ string, line []byte) error {
		if typ != "" {
			return nil
		}
		var a Attempt
		err := json.Unmarshal(line, &a)
		out = append(out, a)
		return err
	})
	return out, err
}

// Reps returns every Rep in the order they were appended.
func (l *Log) Reps() ([]Rep, error) {
	var out []Rep
	err := l.each(func(typ string, line []byte) error {
		if typ != repType {
			return nil
		}
		var r repRecord
		err := json.Unmarshal(line, &r)
		out = append(out, r.Rep)
		return err
	})
	return out, err
}

// each calls fn with every complete record and its type ("" for an
// Attempt), in order.
func (l *Log) each(fn func(typ string, line []byte) error) error {
	f, err := os.Open(l.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	// A final line without a newline is a record torn by a crash; ignore it.
	if i := bytes.LastIndexByte(data, '\n'); i < len(data)-1 {
		data = data[:i+1]
	}
	for n, line := range bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var head struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(line, &head); err != nil {
			return fmt.Errorf("%s:%d: %w", l.path, n+1, err)
		}
		if err := fn(head.Type, line); err != nil {
			return fmt.Errorf("%s:%d: %w", l.path, n+1, err)
		}
	}
	return nil
}

// completeEnd returns the offset just after the last newline in f, i.e. the
// end of the last complete record.
func completeEnd(f *os.File) (int64, error) {
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	const chunk = 4096
	buf := make([]byte, chunk)
	for end := info.Size(); end > 0; {
		start := max(end-chunk, 0)
		n, err := f.ReadAt(buf[:end-start], start)
		if err != nil && err != io.EOF {
			return 0, err
		}
		if i := bytes.LastIndexByte(buf[:n], '\n'); i >= 0 {
			return start + int64(i) + 1, nil
		}
		end = start
	}
	return 0, nil
}

// DefaultPath is the Attempt log under $XDG_DATA_HOME (default
// ~/.local/share)/conquerrency.
func DefaultPath() (string, error) {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "conquerrency", "attempts.jsonl"), nil
}
