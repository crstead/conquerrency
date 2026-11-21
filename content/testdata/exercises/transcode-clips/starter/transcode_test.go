package video

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestTranscodeAllCancelled(t *testing.T) {
	// synctest runs time on a fake clock, and fails if anything the test
	// started is still stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		transcode := func(ctx context.Context, file string) (string, error) {
			time.Sleep(time.Second) // once started, a transcode always completes
			return "https://cdn.example.com/" + file, nil
		}
		var files []string
		for i := range 6 {
			files = append(files, fmt.Sprintf("clip_%d.mov", i))
		}
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(1500*time.Millisecond, cancel) // an editor presses Cancel
		got, err := TranscodeAll(ctx, files, 2, transcode)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
		// Two finished at 1s, and the two started then finish at 2s.
		slices.Sort(got)
		want := []string{
			"https://cdn.example.com/clip_0.mov", "https://cdn.example.com/clip_1.mov",
			"https://cdn.example.com/clip_2.mov", "https://cdn.example.com/clip_3.mov",
		}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}
