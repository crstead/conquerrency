package main

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestSyncsEveryFiveMinutes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var fetches atomic.Int32
		s := NewSyncer(5*time.Minute, func() map[string]int {
			n := fetches.Add(1)
			return map[string]int{"mug-blue": 100 - int(n)}
		})

		time.Sleep(12 * time.Minute)
		if n := fetches.Load(); n != 3 {
			t.Errorf("after 12 minutes: %d fetches, want 3 (at 0, 5 and 10 minutes)", n)
		}
		if got := s.Level("mug-blue"); got != 97 {
			t.Errorf("Level = %d, want 97, from the fetch at 10 minutes", got)
		}
	})
}
