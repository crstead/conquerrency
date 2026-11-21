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
	// The feeder is the stage that stops on cancel: it closes todo, and
	// the close carries the shutdown down the pipeline.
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
				// A worker can receive a file at the moment of the cancel,
				// when the feeder's select had both cases ready.
				if ctx.Err() != nil {
					return
				}
				url, err := transcode(ctx, f)
				if err != nil {
					continue
				}
				// The collector reads until urls is closed, so this send
				// always completes: no transcode's result is lost.
				urls <- url
			}
		})
	}
	go func() {
		wg.Wait()
		close(urls)
	}()

	// Drain: keep collecting until every worker has finished, rather than
	// returning on the cancel and abandoning the transcodes in progress.
	var got []string
	for url := range urls {
		got = append(got, url)
	}
	return got, ctx.Err()
}
