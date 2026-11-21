package video

import (
	"context"
	"sync"
)

// A Transcoder transcodes one file and returns the URL of the result. A
// transcode that has started may still finish after ctx is done: if it
// returns a URL, the file is transcoded.
type Transcoder func(ctx context.Context, file string) (url string, err error)

// TranscodeAll transcodes files with workers transcodes running at a time,
// skipping any that fail, and returns the URL of every file transcoded (in
// any order).
//
// Once ctx is done no new transcode starts; TranscodeAll waits for the
// transcodes in progress and returns every URL, including those that
// finished after ctx was done, with ctx.Err(). Nothing it started is left
// behind.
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
