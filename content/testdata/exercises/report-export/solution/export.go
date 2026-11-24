package reports

import (
	"errors"
	"fmt"
	"sync"
)

// ErrRenderFailed is returned when the charting library panics while
// rendering a report.
var ErrRenderFailed = errors.New("report render failed")

// Exporter renders monthly sales reports as PDFs. Concurrent exports of
// the same month share one render. Make one with NewExporter.
type Exporter struct {
	render func(month string) ([]byte, error)

	mu    sync.Mutex
	calls map[string]*call // the renders in flight, by month
}

// call is one render in flight; pdf and err are set before done is closed.
type call struct {
	done chan struct{}
	pdf  []byte
	err  error
}

// NewExporter returns an Exporter that renders a month, such as "2026-10",
// with render. render uses a charting library that panics on some
// malformed sales data.
func NewExporter(render func(month string) ([]byte, error)) *Exporter {
	return &Exporter{render: render, calls: map[string]*call{}}
}

// Export returns the report for month as a PDF. If a render of month is
// already in flight, Export waits for it and returns its result.
func (e *Exporter) Export(month string) ([]byte, error) {
	e.mu.Lock()
	if c, ok := e.calls[month]; ok {
		e.mu.Unlock()
		<-c.done
		return c.pdf, c.err
	}
	c := &call{done: make(chan struct{})}
	e.calls[month] = c
	e.mu.Unlock()

	c.pdf, c.err = e.safeRender(month)

	// However the render ended, the call is over: forget it and release
	// everyone waiting on it.
	e.mu.Lock()
	delete(e.calls, month)
	e.mu.Unlock()
	close(c.done)
	return c.pdf, c.err
}

// safeRender calls render, turning a panic into an error, so that the
// panic becomes the shared call's result like any other error.
func (e *Exporter) safeRender(month string) (pdf []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			pdf, err = nil, fmt.Errorf("%w: %v", ErrRenderFailed, r)
		}
	}()
	return e.render(month)
}
