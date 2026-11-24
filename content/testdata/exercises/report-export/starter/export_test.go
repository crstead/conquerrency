package reports

import (
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestManagersShareOneRender(t *testing.T) {
	// synctest runs this on a fake clock, so the slow render takes no real
	// time.
	synctest.Test(t, func(t *testing.T) {
		var renders atomic.Int32
		e := NewExporter(func(month string) ([]byte, error) {
			renders.Add(1)
			time.Sleep(3 * time.Second)
			return []byte("%PDF sales " + month), nil
		})
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				pdf, err := e.Export("2026-10")
				if string(pdf) != "%PDF sales 2026-10" || err != nil {
					t.Errorf("Export = %q, %v; want the October report", pdf, err)
				}
			})
		}
		wg.Wait()
		if n := renders.Load(); n != 1 {
			t.Errorf("8 managers exporting October at once rendered it %d times, want once", n)
		}
	})
}
