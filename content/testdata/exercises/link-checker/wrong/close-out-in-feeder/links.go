package links

import "sync"

type Status struct {
	URL  string
	Code int
}

// The feeder closes out once it has handed out the last link, but the
// workers are still checking: their sends then panic on the closed channel,
// and the caller's range ends without the last statuses.
func CheckAll(urls []string, workers int, check func(url string) int) <-chan Status {
	jobs := make(chan string)
	out := make(chan Status)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for u := range jobs {
				out <- Status{u, check(u)}
			}
		})
	}
	go func() {
		for _, u := range urls {
			jobs <- u
		}
		close(jobs)
		close(out)
	}()
	return out
}
