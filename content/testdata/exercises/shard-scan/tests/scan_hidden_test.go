package shards

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func all(Row) bool { return true }

func TestScanSingleShardInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var got []int
		for r := range Scan([][]Row{{{1, "a"}, {2, "b"}, {3, "c"}}}, all) {
			got = append(got, r.ID)
		}
		if want := []int{1, 2, 3}; !slices.Equal(got, want) {
			t.Errorf("got rows %v, want %v", got, want)
		}
	})
}

// Each match takes one second of fake time, so a row is found one second
// after the previous row of its shard, and shards run side by side.
func TestScanStreamsRowsAsFound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		shards := [][]Row{
			{{1, "a"}, {2, "b"}, {3, "c"}},
			{{4, "d"}, {5, "e"}},
			{}, // an empty shard is finished straight away
			{{6, "f"}},
		}
		foundAt := map[int]time.Duration{1: 1, 2: 2, 3: 3, 4: 1, 5: 2, 6: 1}
		start := time.Now()
		ch := Scan(shards, func(Row) bool {
			time.Sleep(time.Second)
			return true
		})
		if d := time.Since(start); d != 0 {
			t.Fatalf("Scan took %v to return; it should return at once", d)
		}
		var got []int
		for r := range ch {
			if at, want := time.Since(start), foundAt[r.ID]*time.Second; at != want {
				t.Errorf("row %d received after %v, want %v (as soon as it was found)", r.ID, at, want)
			}
			got = append(got, r.ID)
		}
		slices.Sort(got)
		if want := []int{1, 2, 3, 4, 5, 6}; !slices.Equal(got, want) {
			t.Errorf("got rows %v, want %v", got, want)
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("channel closed after %v, want 3s (when the last shard was scanned)", d)
		}
	})
}

func TestScanManyShards(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var shards [][]Row
		for i := range 40 {
			shards = append(shards, []Row{{2 * i, "x"}, {2*i + 1, "y"}})
		}
		n := 0
		for range Scan(shards, func(r Row) bool { return r.Name == "y" }) {
			n++
		}
		if n != 40 {
			t.Errorf("got %d matching rows from 40 shards, want 40", n)
		}
	})
}

func TestScanNothingToFind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if r, ok := <-Scan(nil, all); ok {
			t.Fatalf("received %v with no shards; the channel should be closed", r)
		}
		none := func(Row) bool { return false }
		if r, ok := <-Scan([][]Row{{{1, "a"}}, {{2, "b"}}}, none); ok {
			t.Fatalf("received %v when nothing matches; the channel should be closed", r)
		}
	})
}
