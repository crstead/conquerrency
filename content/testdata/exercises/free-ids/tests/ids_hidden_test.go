package ids

import (
	"math"
	"slices"
	"testing"
	"testing/synctest"
)

func TestFirstFreeAllTaken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		used := map[int]bool{10: true, 11: true, 12: true}
		if id, ok := FirstFree(used, 10, 13); ok {
			t.Errorf("FirstFree = %d, true, want false: every ID is taken", id)
		}
	})
}

func TestFirstFreeEmptyRange(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if id, ok := FirstFree(nil, 5, 5); ok {
			t.Errorf("FirstFree on an empty range = %d, true, want false", id)
		}
	})
}

func TestFirstFreeHugeRange(t *testing.T) {
	// The whole rest of the int range: only stopping the generator early
	// can work here.
	synctest.Test(t, func(t *testing.T) {
		used := map[int]bool{0: true, 1: true}
		if id, ok := FirstFree(used, 0, math.MaxInt); id != 2 || !ok {
			t.Errorf("FirstFree = %d, %v, want 2, true", id, ok)
		}
	})
}

func TestFreeStopsEarly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		used := map[int]bool{1: true, 3: true}
		got := Free(used, 0, math.MaxInt, 4)
		if want := []int{0, 2, 4, 5}; !slices.Equal(got, want) {
			t.Errorf("Free with 1 and 3 used, range [0, MaxInt), n 4 = %v, want %v", got, want)
		}
	})
}

func TestFreeRunsOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		used := map[int]bool{1: true}
		got := Free(used, 0, 3, 5)
		if want := []int{0, 2}; !slices.Equal(got, want) {
			t.Errorf("Free with 1 used, range [0, 3), n 5 = %v, want %v", got, want)
		}
	})
}

func TestManyLookupsLeaveNothingRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		used := map[int]bool{}
		for i := range 20 {
			id, ok := FirstFree(used, 0, math.MaxInt)
			if id != i || !ok {
				t.Fatalf("lookup %d: FirstFree = %d, %v, want %d, true", i, id, ok, i)
			}
			used[id] = true
		}
	})
}
