package ingest

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestImportStalls(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		records := make(chan Record)
		go func() {
			records <- Record{1, "978-0-14-118776-1"}
			records <- Record{2, "978-0-261-10221-7"}
			// The uploader's connection hangs: no more records, no close.
		}()
		start := time.Now()
		n, err := Import(records, 5*time.Second, func(Record) {})
		if n != 2 || !errors.Is(err, ErrStalled) {
			t.Fatalf("Import = %d, %v; want 2, ErrStalled", n, err)
		}
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("gave up after %v, want 5s", d)
		}
	})
}
