package audit

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestCloseAfterWrites(t *testing.T) {
	// synctest runs with a fake clock, so the slow writes take no real time.
	synctest.Test(t, func(t *testing.T) {
		var written []string
		l := New(4, func(e string) {
			time.Sleep(10 * time.Millisecond)
			written = append(written, e)
		})
		l.Add("login alice")
		l.Add("delete invoice 17")
		l.Add("logout alice")
		l.Close()
		if want := []string{"login alice", "delete invoice 17", "logout alice"}; !slices.Equal(written, want) {
			t.Errorf("after Close, written = %q, want %q", written, want)
		}
		// Let any write still running finish, so the bubble can end cleanly.
		time.Sleep(time.Minute)
	})
}
