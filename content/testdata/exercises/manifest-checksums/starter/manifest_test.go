package manifest

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
)

func TestChecksumsOfEveryFile(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		sum := func(f string) string { return "sha:" + strings.ToUpper(f) }
		got := Checksums([]string{"a.txt", "b.txt", "c.txt"}, 2, sum)
		want := []string{"sha:A.TXT", "sha:B.TXT", "sha:C.TXT"}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("got checksums %q, want %q", got, want)
		}
	})
}
