package ping

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestPingAllReturnsEveryHost(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		ping := func(string) time.Duration { return time.Millisecond }
		var got []string
		for r := range PingAll([]string{"a", "b", "c"}, ping) {
			got = append(got, r.Host)
		}
		slices.Sort(got)
		if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
			t.Errorf("got results for %q, want %q", got, want)
		}
	})
}
