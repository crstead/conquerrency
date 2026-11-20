package main

import (
	"strings"
	"testing"
	"testing/synctest"
)

func catalog() *Catalog {
	return &Catalog{
		skus:   []string{"mug", "teapot"},
		prices: map[string]int{"mug": 899, "teapot": 2450},
	}
}

// With no writer around, the nested read locks never wait.
func TestExportAlone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b strings.Builder
		if err := catalog().Export(upload{&b}); err != nil {
			t.Fatal(err)
		}
		if want := "mug,8.99\nteapot,24.50\n"; b.String() != want {
			t.Errorf("got %q, want %q", b.String(), want)
		}
	})
}

// SetPrice's Lock arrives at 15ms, while Export holds its outer read lock
// and is writing the second row. At 20ms Export's nested RLock (in Price)
// waits behind the pending writer, which waits for Export's outer read
// lock. RWMutex waits don't count as durably blocked for synctest, so the
// bubble just hangs and the test binary hits its timeout.
func TestExportDuringPriceChangeDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b strings.Builder
		run(&b)
	})
}
