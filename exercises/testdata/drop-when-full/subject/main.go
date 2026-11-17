package main

import "fmt"

// Logger buffers log lines for a background shipper. Logging must never
// slow down the code that calls it.
type Logger struct {
	lines chan string
}

func NewLogger() *Logger {
	return &Logger{lines: make(chan string, 3)}
}

// Log records a line. It never blocks.
func (l *Logger) Log(s string) {
	select {
	case l.lines <- s:
	default:
	}
}

// Flush returns the lines recorded since the last Flush, oldest first.
func (l *Logger) Flush() []string {
	var out []string
	for {
		select {
		case s := <-l.lines:
			out = append(out, s)
		default:
			return out
		}
	}
}

// Next waits until a line has been recorded and returns it. (A teammate's
// proposal for a streaming shipper; nothing calls it yet.)
func (l *Logger) Next() string {
	for {
		select {
		case s := <-l.lines:
			return s
		default:
		}
	}
}

func run() ([]string, []string) {
	l := NewLogger()
	for _, s := range []string{"start", "load", "parse", "save", "stop"} {
		l.Log(s)
	}
	first := l.Flush()
	l.Log("exit")
	return first, l.Flush()
}

func main() {
	fmt.Println(run())
}
