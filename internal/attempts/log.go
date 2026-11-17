// Package attempts stores Attempts in an append-only JSONL log. Box state
// is never stored; it's derived by replaying the log (ADR 0002).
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
)

// Message is one turn of the Tutor chat.
type Message struct {
	Role string    `json:"role"` // "learner" or "tutor"
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// Attempt is one recorded try at an exercise.
type Attempt struct {
	Exercise      string            `json:"exercise"`
	Concept       string            `json:"concept"`
	Outcome       Outcome           `json:"outcome"`
	SelfGraded    bool              `json:"self_graded,omitempty"`
	Tutor         string            `json:"tutor,omitempty"` // backend and prompt version of a Tutor Verdict, e.g. "codex/v1"
	Justification string            `json:"justification,omitempty"`
	Independence  string            `json:"independence,omitempty"`
	Transcript    []Message         `json:"transcript,omitempty"`
	FinalCode     map[string]string `json:"final_code,omitempty"`
	Started       time.Time         `json:"started"`
	Ended         time.Time         `json:"ended"`
}

// Log is an append-only Attempt log in a JSONL file.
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
func (l *Log) Append(a Attempt) error {
	line, err := json.Marshal(a)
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
	f, err := os.Open(l.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	// A final line without a newline is a record torn by a crash; ignore it.
	if i := bytes.LastIndexByte(data, '\n'); i < len(data)-1 {
		data = data[:i+1]
	}
	var out []Attempt
	for n, line := range bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var a Attempt
		if err := json.Unmarshal(line, &a); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", l.path, n+1, err)
		}
		out = append(out, a)
	}
	return out, nil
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
