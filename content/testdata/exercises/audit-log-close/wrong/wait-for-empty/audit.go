package audit

import "time"

// An empty buffer means the writer has received every entry, not that it
// has written the last one.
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
	for len(l.entries) > 0 {
		time.Sleep(time.Millisecond)
	}
}
