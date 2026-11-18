package asynclog

import (
	"errors"
	"fmt"
	"io"
	"sync"
)

var ErrClosed = errors.New("asynclog: logger closed")

// No channel, so nothing to close, but every Log now waits for its own
// write, and for everyone else's: the point of the Logger is gone.
type Logger struct {
	w      io.Writer
	mu     sync.Mutex
	closed bool
}

func New(w io.Writer) *Logger {
	return &Logger{w: w}
}

func (l *Logger) Log(line string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return ErrClosed
	}
	fmt.Fprintln(l.w, line)
	return nil
}

func (l *Logger) Close() {
	l.mu.Lock()
	l.closed = true
	l.mu.Unlock()
}
