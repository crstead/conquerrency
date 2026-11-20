package ship

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestCompressKeepsOrder(t *testing.T) {
	// synctest uses a fake clock, reports a deadlock immediately instead of
	// hanging, and fails with "blocked goroutines remain" if anything the
	// test started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		chunks := [][]byte{[]byte("aaaaaaaa"), []byte("bb"), []byte("cccc")}
		compress := func(_ context.Context, c []byte) []byte {
			time.Sleep(time.Duration(len(c)) * time.Second) // longer chunks take longer
			return c[:1]
		}
		var got []string
		for c := range Compress(context.Background(), chunks, 2, compress) {
			got = append(got, string(bytes.Clone(c)))
		}
		if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
