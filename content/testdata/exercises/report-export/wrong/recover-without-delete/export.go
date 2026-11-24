package reports

import (
	"errors"
	"fmt"
	"sync"
)

var ErrRenderFailed = errors.New("report render failed")

type Exporter struct {
	render func(month string) ([]byte, error)

	mu    sync.Mutex
	calls map[string]*call
}

type call struct {
	done chan struct{}
	pdf  []byte
	err  error
}

func NewExporter(render func(month string) ([]byte, error)) *Exporter {
	return &Exporter{render: render, calls: map[string]*call{}}
}

// On a panic, shares the error and releases the waiters, but leaves the
// call in the map: every later export of that month gets the old error.
func (e *Exporter) Export(month string) (pdf []byte, err error) {
	e.mu.Lock()
	if c, ok := e.calls[month]; ok {
		e.mu.Unlock()
		<-c.done
		return c.pdf, c.err
	}
	c := &call{done: make(chan struct{})}
	e.calls[month] = c
	e.mu.Unlock()

	defer func() {
		if r := recover(); r != nil {
			c.pdf, c.err = nil, fmt.Errorf("%w: %v", ErrRenderFailed, r)
			close(c.done)
			pdf, err = c.pdf, c.err
		}
	}()
	c.pdf, c.err = e.render(month)

	e.mu.Lock()
	delete(e.calls, month)
	e.mu.Unlock()
	close(c.done)
	return c.pdf, c.err
}
