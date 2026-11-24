// Package statements renders customers' monthly PDF statements.
package statements

import (
	"context"
	"errors"
	"sync"
)

var ErrClosed = errors.New("statements: renderer is shutting down")

// Never hangs, but cancels every render the moment Shutdown is called, so
// renders that would have finished within the grace period are cut off.
type Renderer struct {
	render func(ctx context.Context, account string) error

	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	closed  bool
	running sync.WaitGroup
}

func NewRenderer(render func(ctx context.Context, account string) error) *Renderer {
	ctx, cancel := context.WithCancel(context.Background())
	return &Renderer{render: render, ctx: ctx, cancel: cancel}
}

func (r *Renderer) Start(account string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	r.running.Go(func() {
		r.render(r.ctx, account)
	})
	return nil
}

func (r *Renderer) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()

	r.cancel()
	r.running.Wait()
	return ctx.Err()
}
