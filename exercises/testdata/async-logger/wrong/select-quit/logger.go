package asynclog

import (
	"errors"
	"fmt"
	"io"
)

var ErrClosed = errors.New("asynclog: logger closed")

// Close signals quit before closing lines, and Log selects on quit. But when
// both cases are ready select picks one at random, and a Log that has
// already chosen to send isn't stopped by quit: sends still race with the
// close, and some panic on the closed channel.
type Logger struct {
	lines chan string
	quit  chan struct{}
	done  chan struct{}
}

func New(w io.Writer) *Logger {
	l := &Logger{
		lines: make(chan string, 64),
		quit:  make(chan struct{}),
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
	select {
	case <-l.quit:
		return ErrClosed
	case l.lines <- line:
		return nil
	}
}

func (l *Logger) Close() {
	close(l.quit)
	close(l.lines)
	<-l.done
}
