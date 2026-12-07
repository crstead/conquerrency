// Package workspace manages ./workspace/<id>/ (or the workspace conq was
// started inside, see Find): the Go module the learner
// edits during an Attempt (or a Drill Rep), plus the state of the Attempt or
// Rep in progress so a session can be resumed.
package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/check"
	"github.com/crstead/conquerrency/internal/tutor"
)

// stateFile holds the Attempt in progress; hidden, so it's never copied
// into checks.
const stateFile = ".conq-attempt.json"

// markerFile marks the workspace root, so conq started inside it (to edit
// there, say) uses it rather than making a workspace inside it.
const markerFile = ".conq-workspace"

// DefaultName is the workspace directory made in the current directory
// when there's no workspace above it.
const DefaultName = "workspace"

// Find is the workspace for conq started in cwd: the nearest directory at
// or above cwd that's marked as a workspace, else a directory named
// DefaultName at or above cwd with an Attempt in progress (made before the
// marker existed), else cwd/DefaultName.
func Find(cwd string) string {
	for d := cwd; ; {
		if _, err := os.Stat(filepath.Join(d, markerFile)); err == nil {
			return d
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	for d := cwd; ; {
		if filepath.Base(d) == DefaultName {
			if _, _, ok, _ := Active(d); ok {
				return d
			}
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	return filepath.Join(cwd, DefaultName)
}

// Mark marks root as the workspace root, making it if need be.
func Mark(root string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	p := filepath.Join(root, markerFile)
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	return os.WriteFile(p, []byte("conq workspace: conq started here or below uses this directory.\n"), 0o644)
}

// State is the Attempt, or the Drill Rep, in progress.
type State struct {
	Exercise   string             `json:"exercise,omitempty"`
	Concept    string             `json:"concept,omitempty"`
	Drill      string             `json:"drill,omitempty"` // set for a Rep instead of Exercise
	Started    time.Time          `json:"started"`
	Transcript []attempts.Message `json:"transcript,omitempty"`
	Tutor      tutor.Conversation `json:"tutor,omitzero"`
	// HideConcept: a Review whose Concept stays hidden until the Verdict
	// (ADR 0008).
	HideConcept bool `json:"hide_concept,omitempty"`
	// ConceptShown: the hidden Concept has been shown, with the Rubric for
	// self-grading, and the Attempt went on.
	ConceptShown bool `json:"concept_shown,omitempty"`
	// WhatIf is the What-if the Tutor posed on a repeat, once it has.
	WhatIf *tutor.WhatIf `json:"what_if,omitempty"`
	// Scheduled: /next offered the exercise, so leaving it for a pick
	// from /map pauses it rather than ending it.
	Scheduled bool `json:"scheduled,omitempty"`
	// Paused: left for a pick from /map; /next comes back to it.
	Paused bool     `json:"paused,omitempty"`
	Rep    RepState `json:"rep,omitzero"`
}

// RepState is what a Rep in progress needs beyond an Attempt's state.
type RepState struct {
	Maintenance  bool `json:"maintenance,omitempty"`   // the Drill was due for maintenance
	Checks       int  `json:"checks,omitempty"`        // /check runs so far
	FailedChecks int  `json:"failed_checks,omitempty"` // of which failed
	Tutored      bool `json:"tutored,omitempty"`       // a message went to the Tutor
	Reference    bool `json:"reference,omitempty"`     // the Canonical version was shown
	Done         int  `json:"done,omitempty"`          // Reps of this Drill session before this one
	// Since: Drills skipped today from this time on aren't offered again
	// in this Drill session; the start of the day, or when a session that
	// re-offers the day's skipped Drills began.
	Since time.Time `json:"since,omitzero"`
}

// ID is the exercise or Drill id, which names the workspace directory.
func (st State) ID() string {
	if st.Drill != "" {
		return st.Drill
	}
	return st.Exercise
}

// Create writes the exercise or Drill files and a go.mod into root/<id>/
// and saves the initial state. It fails if the directory already exists.
func Create(root string, files check.Files, st State) (string, error) {
	if err := Mark(root); err != nil {
		return "", err
	}
	dir := filepath.Join(root, st.ID())
	if _, err := os.Stat(dir); err == nil {
		return "", fmt.Errorf("%s already exists", dir)
	}
	// Code importing a vendored module gets the vendor directory too, so
	// editors resolve the import offline.
	goMod, vendored := check.GoMod, check.UsesVendored(files)
	if vendored {
		goMod += check.Requires
	}
	all := check.Merge(files, check.Files{"go.mod": []byte(goMod)})
	if err := check.WriteFiles(dir, all); err != nil {
		return "", err
	}
	if vendored {
		if err := check.WriteVendor(dir); err != nil {
			return "", err
		}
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

// Active finds an Attempt or Rep left in progress under root, if any; a
// paused Attempt doesn't count.
func Active(root string) (dir string, st State, ok bool, err error) {
	return find(root, false)
}

// Paused finds the paused Attempt under root, if any.
func Paused(root string) (dir string, st State, ok bool, err error) {
	return find(root, true)
}

// find finds the Attempt or Rep under root that's paused or not, as asked.
func find(root string, paused bool) (dir string, st State, ok bool, err error) {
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
		st = State{}
		if err := json.Unmarshal(data, &st); err != nil {
			return "", st, false, fmt.Errorf("%s: %w", d, err)
		}
		if st.Paused == paused {
			return d, st, true, nil
		}
	}
	return "", State{}, false, nil
}

// Code returns the learner's files: everything except go.mod, go.sum, the
// vendor directory and hidden files.
func Code(dir string) (check.Files, error) {
	files, err := check.ReadFiles(dir)
	if err != nil {
		return nil, err
	}
	delete(files, "go.mod")
	delete(files, "go.sum")
	for name := range files {
		if strings.HasPrefix(name, check.VendorDir+"/") {
			delete(files, name)
		}
	}
	return files, nil
}

// CheckLog is where the full output of the latest /check is kept, relative
// to the workspace directory. It's hidden, so Code leaves it out.
const CheckLog = ".conq/last-check.log"

// SaveCheckLog writes the full output of a check to CheckLog in dir and
// returns the file's path.
func SaveCheckLog(dir, output string) (string, error) {
	p := filepath.Join(dir, filepath.FromSlash(CheckLog))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	return p, os.WriteFile(p, []byte(output), 0o644)
}

// Remove deletes the workspace directory.
func Remove(dir string) error {
	return os.RemoveAll(dir)
}
