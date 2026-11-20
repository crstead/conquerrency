package photos

import (
	"context"
	"sync"
)

type Uploader func(ctx context.Context, file string) (url string, err error)

// With room for every URL, the workers never block, but UploadAll still
// returns at the cancel: the uploads in progress are lost, and the workers
// carry on uploading the rest of the files after it has returned.
func UploadAll(ctx context.Context, files []string, workers int, upload Uploader) ([]string, error) {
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
