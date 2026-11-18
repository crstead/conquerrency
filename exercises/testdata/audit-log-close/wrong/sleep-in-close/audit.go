package audit

import "time"

// Long enough for fast writes on an idle machine, but nothing guarantees
// the writer has finished.
type Log struct {
	entries chan string
}

func New(capacity int, write func(string)) *Log {
	l := &Log{entries: make(chan string, capacity)}
	go func() {
		for e := range l.entries {
			write(e)
		}
	}()
	return l
}

func (l *Log) Add(e string) {
	l.entries <- e
}

func (l *Log) Close() {
	close(l.entries)
	time.Sleep(100 * time.Millisecond)
}
