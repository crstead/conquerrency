// Package workspace manages ./workspace/<exercise-id>/: the Go module the
// learner edits during an Attempt, plus the state of the Attempt in
// progress so a session can be resumed.
package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/tutor"
)

// stateFile holds the Attempt in progress; hidden, so it's never copied
// into checks.
const stateFile = ".conq-attempt.json"

// State is the Attempt in progress.
type State struct {
	Exercise   string             `json:"exercise"`
	Concept    string             `json:"concept"`
	Started    time.Time          `json:"started"`
	Transcript []attempts.Message `json:"transcript,omitempty"`
	Tutor      tutor.Conversation `json:"tutor,omitzero"`
}

// Create writes the exercise files and a go.mod into root/<id>/ and saves
// the initial state. It fails if the directory already exists.
func Create(root string, files check.Files, st State) (string, error) {
	dir := filepath.Join(root, st.Exercise)
	if _, err := os.Stat(dir); err == nil {
		return "", fmt.Errorf("%s already exists", dir)
	}
	all := check.Merge(files, check.Files{"go.mod": []byte(check.GoMod)})
	if err := check.WriteFiles(dir, all); err != nil {
		return "", err
	}
	return dir, Save(dir, st)
}

// Save stores the Attempt state in dir.
func Save(dir string, st State) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, stateFile+".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, stateFile))
}

// Active finds an Attempt left in progress under root, if any.
func Active(root string) (dir string, st State, ok bool, err error) {
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return "", st, false, nil
	}
	if err != nil {
		return "", st, false, err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		d := filepath.Join(root, e.Name())
		data, err := os.ReadFile(filepath.Join(d, stateFile))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", st, false, err
		}
		if err := json.Unmarshal(data, &st); err != nil {
			return "", st, false, fmt.Errorf("%s: %w", d, err)
		}
		return d, st, true, nil
	}
	return "", st, false, nil
}

// Code returns the learner's files: everything except go.mod, go.sum and
// hidden files.
func Code(dir string) (check.Files, error) {
	files, err := check.ReadFiles(dir)
	if err != nil {
		return nil, err
	}
	delete(files, "go.mod")
	delete(files, "go.sum")
	return files, nil
}

// Remove deletes the workspace directory.
func Remove(dir string) error {
	return os.RemoveAll(dir)
}
