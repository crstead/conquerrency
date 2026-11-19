package asynclog

import (
	"errors"
	"fmt"
	"io"
)

var ErrClosed = errors.New("asynclog: logger closed")

// Never closes lines, so nothing can panic, but the writer stops as soon as
// it sees quit: lines still queued (and any sent after it stops) are
// accepted but never written.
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
		for {
			select {
			case line := <-l.lines:
				fmt.Fprintln(w, line)
			case <-l.quit:
				return
			}
		}
	}()
	return l
}

func (l *Logger) Log(line string) error {
	select {
	case <-l.quit:
		return ErrClosed
	default:
	}
	select {
	case <-l.quit:
		return ErrClosed
	case l.lines <- line:
		return nil
	}
}

func (l *Logger) Close() {
	close(l.quit)
	<-l.done
}
