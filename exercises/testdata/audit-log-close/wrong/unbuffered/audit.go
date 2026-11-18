package audit

// Add now waits for the writer to receive each entry, but Close still
// returns while the last one is being written.
type Log struct {
	entries chan string
}

func New(capacity int, write func(string)) *Log {
	l := &Log{entries: make(chan string)}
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
}
