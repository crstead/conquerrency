package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
)

// search gives up when the user changes the dates, but every supplier
// query runs to the end regardless and produces hits nobody reads. Nothing
// is left blocked: the buffered channel takes every answer.
func TestQueriesOutliveTheSearch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results, err, running, answered := run()
		if results != 0 || !errors.Is(err, context.Canceled) {
			t.Errorf("search = %d results, %v; want 0, context canceled", results, err)
		}
		if running != 3 {
			t.Errorf("%d queries still running after the search gave up, want 3", running)
		}
		if answered != 3 {
			t.Errorf("%d queries answered, want 3", answered)
		}
	})
}
