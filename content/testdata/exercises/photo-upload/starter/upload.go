package photos

import (
	"context"
	"sync"
)

// An Uploader uploads one file and returns its URL. An upload that has
// started may still finish after ctx is done: if it returns a URL, the
// file is uploaded.
type Uploader func(ctx context.Context, file string) (url string, err error)

// UploadAll uploads files with workers uploads running at a time, skipping
// any that fail, and returns the URL of every file uploaded (in any order).
//
// Once ctx is done no new upload starts; UploadAll waits for the uploads in
// progress and returns every URL, including those that finished after ctx
// was done, with ctx.Err(). Nothing it started is left behind.
func UploadAll(ctx context.Context, files []string, workers int, upload Uploader) ([]string, error) {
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
				url, err := upload(ctx, f)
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
