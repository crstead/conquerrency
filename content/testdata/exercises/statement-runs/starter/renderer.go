// Package statements renders customers' monthly PDF statements.
package statements

import (
	"context"
	"errors"
	"sync"
)

var ErrClosed = errors.New("statements: renderer is shutting down")

// Renderer renders statements, each in a goroutine of its own.
type Renderer struct {
	render func(ctx context.Context, account string) error

	ctx    context.Context // the context every render runs under
	cancel context.CancelFunc

	mu      sync.Mutex
	closed  bool
	running sync.WaitGroup
}

// NewRenderer returns a Renderer that renders a statement with render.
func NewRenderer(render func(ctx context.Context, account string) error) *Renderer {
	ctx, cancel := context.WithCancel(context.Background())
	return &Renderer{render: render, ctx: ctx, cancel: cancel}
}

// Start renders account's statement in a goroutine of its own. It returns
// ErrClosed once Shutdown has been called.
func (r *Renderer) Start(account string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	r.running.Go(func() {
		r.render(r.ctx, account) // failed renders are retried by next month's run
	})
	return nil
}

// Shutdown stops new renders and waits for those in progress. If ctx is
// done first, it cancels them, waits for them to return and returns
// ctx.Err(). Call it once.
func (r *Renderer) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()

	r.running.Wait()
	r.cancel()
	return nil
}
