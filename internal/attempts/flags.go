package attempts

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Flag is a note that an exercise may be wrong, for later correction.
type Flag struct {
	Exercise string    `json:"exercise"`
	Note     string    `json:"note"`
	At       time.Time `json:"at"`
}

// FlagsPath is the Flag log next to the Attempt log at attemptsPath.
func FlagsPath(attemptsPath string) string {
	return filepath.Join(filepath.Dir(attemptsPath), "flags.jsonl")
}

// AppendFlag adds a Flag to the JSONL file at path.
func AppendFlag(path string, f Flag) error {
	line, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(append(line, '\n')); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
