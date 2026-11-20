package ocr

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestReadInPageOrder(t *testing.T) {
	// synctest reports a deadlock immediately instead of hanging, and makes
	// time.Sleep take fake time.
	synctest.Test(t, func(t *testing.T) {
		pages := []Page{{1, nil}, {2, nil}, {3, nil}, {4, nil}}
		read := func(p Page) string {
			time.Sleep(time.Duration(5-p.Number) * time.Second) // later pages are quicker
			return fmt.Sprintf("text of page %d", p.Number)
		}
		var got []string
		for text := range Read(pages, 2, read) {
			got = append(got, text)
		}
		want := []string{"text of page 1", "text of page 2", "text of page 3", "text of page 4"}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
