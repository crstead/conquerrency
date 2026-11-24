// Package timeout has a test helper for timeout wrappers.
package timeout

import (
	"context"
	"testing"
	"time"
)

// Call runs op with a context that is done d after the call. If op
// returns first, Call returns op's error at once. Otherwise, at exactly d,
// op's context is done and Call returns an error that errors.Is
// context.DeadlineExceeded (it may or may not wait for op to return).
type Call func(d time.Duration, op func(ctx context.Context) error) error

// CheckTimeout checks that call keeps the Call contract, with exact times,
// and reports through t every way it doesn't. It runs inside a synctest
// bubble, and returns once every op it started has returned.
func CheckTimeout(t testing.TB, call Call) {
	t.Helper()
}
