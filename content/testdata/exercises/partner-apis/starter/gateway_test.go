package gateway

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestBreakerOpens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := New(func(string) Settings {
			time.Sleep(200 * time.Millisecond) // the config service
			return Settings{Threshold: 3, CoolDown: 10 * time.Second}
		})
		down := errors.New("502 bad gateway")
		for range 3 {
			if err := g.Do("payments", func() error { return down }); err != down {
				t.Fatalf("Do = %v, want the upstream's error", err)
			}
		}
		if got := g.State("payments"); got != "open" {
			t.Errorf("after 3 failures, State = %q, want open", got)
		}
		if err := g.Do("payments", func() error { return nil }); !errors.Is(err, ErrOpen) {
			t.Errorf("Do while open = %v, want ErrOpen", err)
		}
		if got := g.State("shipping"); got != "closed" {
			t.Errorf("State of an unused upstream = %q, want closed", got)
		}
	})
}
