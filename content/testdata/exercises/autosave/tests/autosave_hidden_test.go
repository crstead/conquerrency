package editor

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

const ms = time.Millisecond

type edit struct {
	at  time.Duration // since the start
	doc string
}

type saved struct {
	at  time.Duration
	doc string
}

func (s saved) String() string { return fmt.Sprintf("%q at %v", s.doc, s.at) }

// session runs Autosave on a fake clock, sends each edit at its time,
// closes edits at closeAt, and returns every save with its time and when
// Autosave returned.
func session(t *testing.T, quiet, maxDelay time.Duration, edits []edit, closeAt time.Duration) (saves []saved, returned time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ch := make(chan string)
		done := make(chan struct{})
		go func() {
			Autosave(ch, quiet, maxDelay, func(doc string) {
				saves = append(saves, saved{time.Since(start), doc})
			})
			close(done)
		}()
		for _, e := range edits {
			time.Sleep(e.at - time.Since(start))
			ch <- e.doc
		}
		time.Sleep(closeAt - time.Since(start))
		close(ch)
		<-done
		returned = time.Since(start)
	})
	return saves, returned
}

// typing returns an edit every second from `from` to `to` seconds; the
// edit at i seconds is the document "v<i>".
func typing(from, to int) []edit {
	var es []edit
	for i := from; i <= to; i++ {
		es = append(es, edit{time.Duration(i) * time.Second, fmt.Sprintf("v%d", i)})
	}
	return es
}

func check(t *testing.T, got, want []saved) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("saves:\n got  %v\n want %v", got, want)
	}
}

// Someone who never pauses for quiet (2s) is still saved every maxDelay
// (4.5s), counted from the first edit not yet saved.
func TestContinuousTyping(t *testing.T) {
	got, _ := session(t, 2*time.Second, 4500*ms, typing(0, 29), 40*time.Second)
	check(t, got, []saved{
		{4500 * ms, "v4"},
		{9500 * ms, "v9"},
		{14500 * ms, "v14"},
		{19500 * ms, "v19"},
		{24500 * ms, "v24"},
		{29500 * ms, "v29"},
	})
}

// maxDelay counts from the first unsaved edit, not from when Autosave
// started.
func TestMaxDelayFromFirstUnsavedEdit(t *testing.T) {
	got, _ := session(t, 2*time.Second, 4500*ms, typing(3, 12), 30*time.Second)
	check(t, got, []saved{{7500 * ms, "v7"}, {12500 * ms, "v12"}})
}

// After a pause has saved the document, the next edit starts a new
// maxDelay.
func TestPauseThenTyping(t *testing.T) {
	edits := append([]edit{{0, "a"}}, typing(3, 10)...)
	got, _ := session(t, 2*time.Second, 4500*ms, edits, 30*time.Second)
	check(t, got, []saved{{2 * time.Second, "a"}, {7500 * ms, "v7"}, {12 * time.Second, "v10"}})
}

// Short bursts with pauses are saved once per pause, quiet after the last
// edit of each burst.
func TestBursts(t *testing.T) {
	edits := []edit{
		{0, "a"}, {500 * ms, "ab"}, {1000 * ms, "abc"},
		{5 * time.Second, "abcd"}, {5500 * ms, "abcde"},
	}
	got, _ := session(t, 2*time.Second, 10*time.Second, edits, 20*time.Second)
	check(t, got, []saved{{3 * time.Second, "abc"}, {7500 * ms, "abcde"}})
}

// Nothing is saved twice, and nothing is saved while nothing has changed.
func TestNoSaveWithoutChanges(t *testing.T) {
	got, returned := session(t, 2*time.Second, 4500*ms, []edit{{0, "a"}}, time.Minute)
	check(t, got, []saved{{2 * time.Second, "a"}})
	if returned != time.Minute {
		t.Errorf("Autosave returned at %v, want at once when edits closed at 1m", returned)
	}
}

// Closing edits saves anything unsaved at once and returns.
func TestCloseSavesPending(t *testing.T) {
	got, returned := session(t, 2*time.Second, 4500*ms, []edit{{0, "a"}, {time.Second, "ab"}}, 1500*ms)
	check(t, got, []saved{{1500 * ms, "ab"}})
	if returned != 1500*ms {
		t.Errorf("Autosave returned at %v, want 1.5s", returned)
	}
}

func TestCloseWithNothingUnsaved(t *testing.T) {
	got, returned := session(t, 2*time.Second, 4500*ms, nil, 0)
	check(t, got, nil)
	if returned != 0 {
		t.Errorf("Autosave returned at %v, want at once", returned)
	}
}
