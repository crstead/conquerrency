package stock

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestReserve(t *testing.T) {
	// synctest uses a fake clock, and reports a deadlock at once instead
	// of hanging.
	synctest.Test(t, func(t *testing.T) {
		journal := func(sku string, left int) { time.Sleep(5 * time.Millisecond) }
		s := New(map[string]int{"mug": 3, "kettle": 1}, journal)
		defer s.Close()
		ctx := context.Background()
		if left, err := s.Reserve(ctx, "mug", 2); left != 1 || err != nil {
			t.Errorf("Reserve(mug, 2) = %d, %v, want 1, nil", left, err)
		}
		if _, err := s.Reserve(ctx, "mug", 2); !errors.Is(err, ErrOutOfStock) {
			t.Errorf("Reserve(mug, 2) with 1 left = %v, want ErrOutOfStock", err)
		}
		if left, err := s.Left(ctx, "kettle"); left != 1 || err != nil {
			t.Errorf("Left(kettle) = %d, %v, want 1, nil", left, err)
		}
	})
}
