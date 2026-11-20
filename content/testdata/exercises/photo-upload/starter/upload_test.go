package photos

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestUploadAllCancelled(t *testing.T) {
	// synctest runs time on a fake clock, and fails if anything the test
	// started is still stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		upload := func(ctx context.Context, file string) (string, error) {
			time.Sleep(time.Second) // once started, an upload always completes
			return "https://cdn.example.com/" + file, nil
		}
		var files []string
		for i := range 6 {
			files = append(files, fmt.Sprintf("IMG_%d.jpg", i))
		}
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(1500*time.Millisecond, cancel) // the user taps Cancel
		got, err := UploadAll(ctx, files, 2, upload)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
		// Two finished at 1s, and the two started then finish at 2s.
		slices.Sort(got)
		want := []string{
			"https://cdn.example.com/IMG_0.jpg", "https://cdn.example.com/IMG_1.jpg",
			"https://cdn.example.com/IMG_2.jpg", "https://cdn.example.com/IMG_3.jpg",
		}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
