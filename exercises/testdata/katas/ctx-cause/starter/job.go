// Package job runs work that can be cancelled with a reason.
package job

import (
	"context"
	"errors"
	"time"
)

// ErrTimeout is the cause when a Job's own timeout ends it.
var ErrTimeout = errors.New("job: timed out")

// Job is work running in the background.
type Job struct {
}

// Start runs work in a goroutine of its own and returns at once. work's
// ctx ends when parent does, when timeout passes (cause ErrTimeout), or
// when Stop is called (cause the reason given to Stop).
func Start(parent context.Context, timeout time.Duration, work func(ctx context.Context) error) *Job {
	return &Job{}
}

// Stop cancels the Job's ctx with reason as its cause. Calls after the
// first, or after ctx has ended, do nothing.
func (j *Job) Stop(reason error) {
}

// Wait waits for work to return. It returns nil if work returned nil;
// otherwise context.Cause of work's ctx if that had ended, or work's own
// error if not.
func (j *Job) Wait() error {
	return nil
}
