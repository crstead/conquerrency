package video

import (
	"context"
	"sync"
)

type Transcoder func(ctx context.Context, file string) (url string, err error)

// With room for every URL, the workers never block, but TranscodeAll still
// returns at the cancel: the transcodes in progress are lost, and the workers
// carry on transcoding the rest of the files after it has returned.
func TranscodeAll(ctx context.Context, files []string, workers int, transcode Transcoder) ([]string, error) {
	todo := make(chan string)
	go func() {
		defer close(todo)
		for _, f := range files {
			todo <- f
		}
	}()

	urls := make(chan string, len(files))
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
	for {
		select {
		case url, ok := <-urls:
			if !ok {
				return got, nil
			}
			got = append(got, url)
		case <-ctx.Done():
			return got, ctx.Err()
		}
	}
}
