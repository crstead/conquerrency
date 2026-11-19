package asynclog

import (
	"errors"
	"fmt"
	"io"
	"sync"
)

// ErrClosed is returned by Log once the Logger has been closed.
var ErrClosed = errors.New("asynclog: logger closed")

// Logger writes lines to an io.Writer from one background goroutine, so
// callers don't wait for slow writes.
type Logger struct {
	lines chan string
	done  chan struct{}

	// mu makes "check closed, then send" one step: Log holds it for
	// reading across both, and Close holds it for writing to close.
	mu     sync.RWMutex
	closed bool
}

// New starts a Logger that writes each line to w, followed by a newline.
func New(w io.Writer) *Logger {
	l := &Logger{
		lines: make(chan string, 64),
		done:  make(chan struct{}),
	}
	go func() {
		defer close(l.done)
		// The range drains every queued line after the close, then ends.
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
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.closed {
		return ErrClosed
	}
	// Close can't run until we unlock, so lines is still open. If the
	// buffer is full we wait here, but the writer doesn't need mu, so it
	// keeps draining.
	l.lines <- line
	return nil
}

// Close stops the Logger. It returns once every line that Log accepted has
// been written. Close is called once.
func (l *Logger) Close() {
	// Taking the write lock waits for every Log already sending, and makes
	// every later Log see closed. Only then can no send happen, so only
	// then is it safe to close.
	l.mu.Lock()
	l.closed = true
	close(l.lines)
	l.mu.Unlock()
	<-l.done
}
