package render

import (
	"errors"
	"testing"
	"testing/synctest"
)

func TestAcquireRelease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBudget(8)
		if err := b.Acquire(9); !errors.Is(err, ErrTooBig) {
			t.Fatalf("Acquire(9) on an 8 GB farm: got %v, want ErrTooBig", err)
		}
		if err := b.Acquire(6); err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() {
			b.Acquire(4)
			close(done)
		}()
		synctest.Wait()
		select {
		case <-done:
			t.Fatal("Acquire(4) went ahead with only 2 GB free")
		default:
		}
		b.Release(6)
		<-done
		b.Release(4)
	})
}
