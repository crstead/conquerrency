package sales

import (
	"errors"
	"sync"
	"testing"
)

func TestUploadsInBatches(t *testing.T) {
	var mu sync.Mutex
	var batches [][]Sale
	r := New(3, func(b []Sale) error {
		mu.Lock()
		defer mu.Unlock()
		batches = append(batches, b)
		return nil
	})
	for _, item := range []string{"cola", "crisps", "water", "gum"} {
		if err := r.Add(Sale{Item: item, Cents: 150}); err != nil {
			t.Fatalf("Add(%s) = %v", item, err)
		}
	}
	if err := r.Close(); err != nil {
		t.Fatalf("Close = %v", err)
	}
	if len(batches) != 2 || len(batches[0]) != 3 || len(batches[1]) != 1 {
		t.Errorf("uploaded %v, want a batch of 3 then the last 1 at Close", batches)
	}
	if err := r.Add(Sale{Item: "cola", Cents: 150}); !errors.Is(err, ErrClosed) {
		t.Errorf("Add after Close = %v, want ErrClosed", err)
	}
}
