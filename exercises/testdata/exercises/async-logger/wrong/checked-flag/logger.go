package asynclog

import (
	"errors"
	"fmt"
	"io"
	"sync"
)

var ErrClosed = errors.New("asynclog: logger closed")

// The flag itself is locked, but Log sends after unlocking: Close can set
// the flag and close the channel between Log's check and its send, so the
// send panics, and the race detector reports the send racing with the close.
type Logger struct {
	lines  chan string
	done   chan struct{}
	mu     sync.Mutex
	closed bool
}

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

func (l *Logger) Log(line string) error {
	l.mu.Lock()
	closed := l.closed
	l.mu.Unlock()
	if closed {
		return ErrClosed
	}
	l.lines <- line
	return nil
}

func (l *Logger) Close() {
	l.mu.Lock()
	l.closed = true
	l.mu.Unlock()
	close(l.lines)
	<-l.done
}
