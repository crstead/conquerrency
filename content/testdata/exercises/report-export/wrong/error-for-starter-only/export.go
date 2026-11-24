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

// Always forgets the call and releases the waiters, but only the caller
// that rendered gets the error: the others get no PDF and no error.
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
			pdf, err = nil, fmt.Errorf("%w: %v", ErrRenderFailed, r)
		}
		e.mu.Lock()
		delete(e.calls, month)
		e.mu.Unlock()
		close(c.done)
	}()
	c.pdf, c.err = e.render(month)
	return c.pdf, c.err
}
