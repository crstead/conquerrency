//go:build unix

package attempts

import (
	"errors"
	"path/filepath"
	"testing"
)

// A second lock on the same log fails while the first is held, and
// succeeds once it's released. flock is per open file, so two opens in
// one process stand in for two processes.
func TestLockIsExclusive(t *testing.T) {
	l, err := Open(filepath.Join(t.TempDir(), "attempts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	release, err := l.Lock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Lock(); !errors.Is(err, ErrLocked) {
		t.Fatalf("second lock: err = %v, want ErrLocked", err)
	}
	release()
	again, err := l.Lock()
	if err != nil {
		t.Fatalf("lock after release: %v", err)
	}
	again()
}
