package shards

import (
	"slices"
	"testing"
	"testing/synctest"
)

func TestScanFindsMatchesInEveryShard(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		shards := [][]Row{
			{{1, "ada"}, {2, "bob"}},
			{{3, "amy"}, {4, "cid"}},
			{{5, "al"}},
		}
		var got []int
		for r := range Scan(shards, func(r Row) bool { return r.Name[0] == 'a' }) {
			got = append(got, r.ID)
		}
		slices.Sort(got)
		if want := []int{1, 3, 5}; !slices.Equal(got, want) {
			t.Errorf("got rows %v, want %v", got, want)
		}
	})
}
