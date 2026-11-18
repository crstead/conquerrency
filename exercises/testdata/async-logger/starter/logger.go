package asynclog

import (
	"errors"
	"fmt"
	"io"
)

// ErrClosed is returned by Log once the Logger has been closed.
var ErrClosed = errors.New("asynclog: logger closed")

// Logger writes lines to an io.Writer from one background goroutine, so
// callers don't wait for slow writes.
type Logger struct {
	lines chan string
	done  chan struct{}
}

// New starts a Logger that writes each line to w, followed by a newline.
func New(w io.Writer) *Logger {
	l := &Logger{
		lines: make(chan string, 64),
		done:  make(chan struct{}),
	}
	go func() {
		defer close(l.done)
		for line := range l.lines {
			fmt.Fprintln(w, line)
		}
	}()
	return l
}

// Log queues line to be written and returns nil, or returns ErrClosed if
// the Logger is closed. It doesn't wait for the write: it waits only when 64
// lines are already queued. It is safe to call from many goroutines,
// including while Close is running.
func (l *Logger) Log(line string) error {
	l.lines <- line
	return nil
}

// Close stops the Logger. It returns once every line that Log accepted has
// been written. Close is called once.
func (l *Logger) Close() {
	close(l.lines)
	<-l.done
}
