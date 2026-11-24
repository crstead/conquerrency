package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// collect refills the array the uploader is still holding: the uploader
// reads the lines of the next batch, and the race detector reports
// collect's appends against upload's reads.
func TestBatchesShareOneArray(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := run()
		want := []string{
			"order 1001 shipped | order 1002 paid | order 1003 placed",
			"order 1002 refunded | order 1002 paid | order 1003 placed",
			"order 1002 refunded",
		}
		if !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}
