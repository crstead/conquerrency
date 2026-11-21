package video

import (
	"context"
	"sync"
)

type Transcoder func(ctx context.Context, file string) (url string, err error)

// Draining keeps every URL, but nothing stops the feeder on the cancel, so
// the workers go on to transcode every remaining file.
func TranscodeAll(ctx context.Context, files []string, workers int, transcode Transcoder) ([]string, error) {
	todo := make(chan string)
	go func() {
		defer close(todo)
		for _, f := range files {
			todo <- f
		}
	}()

	urls := make(chan string)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for f := range todo {
				url, err := transcode(ctx, f)
				if err != nil {
					continue
				}
				urls <- url
			}
		})
	}
	go func() {
		wg.Wait()
		close(urls)
	}()

	var got []string
	for url := range urls {
		got = append(got, url)
	}
	return got, ctx.Err()
}
