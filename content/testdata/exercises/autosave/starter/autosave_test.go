package editor

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestSavesAfterPause(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		edits := make(chan string)
		var saved []string
		done := make(chan struct{})
		go func() {
			Autosave(edits, 2*time.Second, 10*time.Second, func(doc string) {
				saved = append(saved, doc)
			})
			close(done)
		}()

		edits <- "H"
		time.Sleep(time.Second)
		edits <- "Hi"
		time.Sleep(5 * time.Second) // the user pauses
		close(edits)
		<-done

		if want := []string{"Hi"}; !slices.Equal(saved, want) {
			t.Errorf("saved %q, want %q", saved, want)
		}
	})
}
