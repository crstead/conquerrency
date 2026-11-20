package links

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestCheckAllReportsEveryLink(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging, and makes
	// time.Sleep take fake time.
	synctest.Test(t, func(t *testing.T) {
		check := func(string) int {
			time.Sleep(time.Second)
			return 200
		}
		urls := []string{"/about", "/blog", "/contact", "/docs", "/pricing"}
		var got []string
		for s := range CheckAll(urls, 2, check) {
			got = append(got, s.URL)
		}
		slices.Sort(got)
		if !slices.Equal(got, urls) {
			t.Errorf("got statuses for %q, want %q", got, urls)
		}
	})
}
