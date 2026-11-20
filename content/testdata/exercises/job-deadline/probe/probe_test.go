package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// A job that makes its deadline: Stop stops the timer before it fires and
// the callback never runs.
func TestBackupDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := runJob("backup", func() { time.Sleep(100 * time.Millisecond) }, 300*time.Millisecond)
		if got != "done" {
			t.Errorf("backup: got %q, want done", got)
		}
	})
}

// A job that overruns: the callback started at 300ms and is still paging
// when the job ends at 400ms, so runJob reads "running". The callback then
// writes status at 500ms with nothing ordering it after runJob's read: the
// race detector reports it.
func TestReindexRaces(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := runJob("reindex", func() { time.Sleep(400 * time.Millisecond) }, 300*time.Millisecond)
		if got != "running" {
			t.Errorf("reindex: got %q, want running", got)
		}
		time.Sleep(time.Second) // let the callback finish
	})
}
