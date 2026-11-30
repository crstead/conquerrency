package stock

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBackorder(t *testing.T) {
	s := New(map[string]int{"PAL-EUR-1200": 4})
	ctx := context.Background()
	if err := s.Reserve(ctx, "PAL-EUR-1200", 3); err != nil {
		t.Fatalf("Reserve 3 of 4 = %v", err)
	}
	done := make(chan error)
	go func() { done <- s.Reserve(ctx, "PAL-EUR-1200", 5) }()
	time.Sleep(10 * time.Millisecond)
	s.Receive("PAL-EUR-1200", 10)
	if err := <-done; err != nil {
		t.Fatalf("backordered Reserve = %v", err)
	}
	if n := s.Available("PAL-EUR-1200"); n != 6 {
		t.Errorf("Available = %d, want 6", n)
	}
	if err := s.Reserve(ctx, "PAL-US-48", 1); !errors.Is(err, ErrUnknownSKU) {
		t.Errorf("Reserve of an unknown SKU = %v, want ErrUnknownSKU", err)
	}
}
