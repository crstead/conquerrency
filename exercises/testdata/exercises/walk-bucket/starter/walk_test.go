package bucket

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestWalkFindsEveryFile(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging, and makes
	// time.Sleep take fake time.
	synctest.Test(t, func(t *testing.T) {
		tree := map[string][]Entry{
			"photos":      {{"photos/2024", true}, {"photos/cover.jpg", false}},
			"photos/2024": {{"photos/2024/beach.jpg", false}, {"photos/2024/hill.jpg", false}},
		}
		list := func(dir string) []Entry {
			time.Sleep(time.Second) // each listing takes a second
			return tree[dir]
		}
		var got []string
		for f := range Walk("photos", list, 2) {
			got = append(got, f)
		}
		slices.Sort(got)
		want := []string{"photos/2024/beach.jpg", "photos/2024/hill.jpg", "photos/cover.jpg"}
		if !slices.Equal(got, want) {
			t.Errorf("got files %q, want %q", got, want)
		}
	})
}
