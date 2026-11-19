// Package resource has a Close that is safe to call more than once.
package resource

import (
	"errors"
	"sync"
)

// ErrClosed is returned by every Close after the first.
var ErrClosed = errors.New("resource: already closed")

// Resource is something to be cleaned up exactly once. It is safe for
// concurrent use.
type Resource struct {
	cleanup   func() error
	done      chan struct{}
	closeOnce sync.Once
}

// New returns an open Resource whose first Close will call cleanup.
func New(cleanup func() error) *Resource {
	return &Resource{cleanup: cleanup, done: make(chan struct{})}
}

// Done returns a channel that is closed once r is closed.
func (r *Resource) Done() <-chan struct{} {
	return r.done
}

// Close calls cleanup and closes Done, the first time, returning cleanup's
// error. Every other call waits for the first to finish and returns
// ErrClosed.
func (r *Resource) Close() error {
	err := ErrClosed
	r.closeOnce.Do(func() {
		err = r.cleanup()
		close(r.done)
	})
	return err
}
