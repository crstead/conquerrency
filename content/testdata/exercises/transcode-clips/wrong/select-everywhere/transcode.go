package video

import (
	"context"
	"sync"
)

type Transcoder func(ctx context.Context, file string) (url string, err error)

// Every send watches ctx, so nothing is left blocked, but the collector
// still returns at the cancel, and a worker that finishes a transcode after
// it drops the URL: the file is transcoded but not reported.
func TranscodeAll(ctx context.Context, files []string, workers int, transcode Transcoder) ([]string, error) {
	todo := make(chan string)
	go func() {
		defer close(todo)
		for _, f := range files {
			select {
			case todo <- f:
			case <-ctx.Done():
				return
			}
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
				select {
				case urls <- url:
				case <-ctx.Done():
					return
				}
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
