package asynclog

import (
	"bytes"
	"errors"
	"testing"
	"testing/synctest"
)

func TestLogThenClose(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		var buf bytes.Buffer
		l := New(&buf)
		l.Log("starting")
		l.Log("ready")
		l.Close()
		if got, want := buf.String(), "starting\nready\n"; got != want {
			t.Errorf("wrote %q, want %q", got, want)
		}
		if err := l.Log("too late"); !errors.Is(err, ErrClosed) {
			t.Errorf("Log after Close = %v, want ErrClosed", err)
		}
	})
}
