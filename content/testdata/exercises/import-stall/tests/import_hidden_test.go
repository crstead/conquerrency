package ingest

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// upload sends n records, waiting gap before each, then closes the channel
// if finish is set (otherwise it just stops, like a hung connection).
func upload(n int, gap time.Duration, finish bool) <-chan Record {
	records := make(chan Record)
	go func() {
		for i := range n {
			time.Sleep(gap)
			records <- Record{ID: i}
		}
		if finish {
			close(records)
		}
	}()
	return records
}

type result struct {
	n    int
	err  error
	took time.Duration
}

func run(records <-chan Record, idle time.Duration, save func(Record)) result {
	start := time.Now()
	n, err := Import(records, idle, save)
	return result{n, err, time.Since(start)}
}

func TestLongImportKeepsGoing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := run(upload(1000, time.Second, true), 3*time.Second, func(Record) {})
		if got.n != 1000 || got.err != nil {
			t.Fatalf("1000 records 1s apart, idle 3s: Import = %d, %v after %v; want 1000, nil", got.n, got.err, got.took)
		}
		if got.took != 1000*time.Second {
			t.Errorf("took %v, want 1000s", got.took)
		}
	})
}

func TestStallAfterSomeRecords(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := run(upload(5, time.Second, false), 3*time.Second, func(Record) {})
		if got.n != 5 || !errors.Is(got.err, ErrStalled) {
			t.Fatalf("5 records 1s apart, then nothing: Import = %d, %v; want 5, ErrStalled", got.n, got.err)
		}
		if got.took != 8*time.Second {
			t.Errorf("gave up after %v, want 8s (3s after the last record at 5s)", got.took)
		}
	})
}

func TestNothingSent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := run(upload(0, 0, false), 4*time.Second, func(Record) {})
		if got.n != 0 || !errors.Is(got.err, ErrStalled) || got.took != 4*time.Second {
			t.Errorf("nothing sent, idle 4s: got %d, %v after %v; want 0, ErrStalled after 4s", got.n, got.err, got.took)
		}
	})
}

func TestEmptyImport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := run(upload(0, 0, true), 4*time.Second, func(Record) {})
		if got.n != 0 || got.err != nil || got.took != 0 {
			t.Errorf("closed at once: got %d, %v after %v; want 0, nil at once", got.n, got.err, got.took)
		}
	})
}

// The database is busy and every save takes 5s, longer than idle. The
// uploader is always ready with the next record, so it never stalls.
func TestSlowSaveIsNotAStall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		saved := 0
		got := run(upload(30, 0, true), 3*time.Second, func(Record) {
			time.Sleep(5 * time.Second)
			saved++
		})
		if got.n != 30 || got.err != nil || saved != 30 {
			t.Fatalf("30 records ready at once, 5s saves, idle 3s: got %d, %v with %d saved; want 30, nil", got.n, got.err, saved)
		}
		if got.took != 150*time.Second {
			t.Errorf("took %v, want 150s", got.took)
		}
	})
}

// The idle time after a slow save counts from when the save finished.
func TestStallAfterSlowSave(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := run(upload(2, 0, false), 3*time.Second, func(Record) {
			time.Sleep(10 * time.Second)
		})
		if got.n != 2 || !errors.Is(got.err, ErrStalled) || got.took != 23*time.Second {
			t.Errorf("2 records, 10s saves, then nothing: got %d, %v after %v; want 2, ErrStalled after 23s", got.n, got.err, got.took)
		}
	})
}
