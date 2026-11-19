package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// No backend has answered when render's selects run, so every one takes the
// default case. The bubble then ends with the three fetch goroutines blocked
// forever sending their results: synctest fails with "blocked goroutines
// remain".
func TestRenderLeaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := render([]string{"weather", "trains", "news"})
		want := []string{"weather: loading", "trains: loading", "news: loading"}
		if !slices.Equal(got, want) {
			t.Errorf("render() = %q, want %q", got, want)
		}
	})
}
