package main

import (
	"fmt"
	"sync"
	"time"
)

// downloads counts the downloads running at once, and the most seen.
var downloads struct {
	sync.Mutex
	now, most int
}

// download fetches one track and returns its file name. Some tracks are
// bigger than others.
func download(track string) string {
	downloads.Lock()
	downloads.now++
	downloads.most = max(downloads.most, downloads.now)
	downloads.Unlock()

	time.Sleep(time.Duration(len(track)) * 10 * time.Millisecond)

	downloads.Lock()
	downloads.now--
	downloads.Unlock()
	return track + ".mp3"
}

// prefetch downloads the tracks of a playlist ahead of the player and sends
// their files in playlist order. pending holds at most `ahead` tracks, so at
// most `ahead` downloads run at once.
func prefetch(tracks []string, ahead int) <-chan string {
	pending := make(chan chan string, ahead)
	go func() {
		defer close(pending)
		for _, t := range tracks {
			file := make(chan string, 1)
			go func() { file <- download(t) }()
			pending <- file
		}
	}()

	out := make(chan string)
	go func() {
		defer close(out)
		for file := range pending {
			out <- <-file
		}
	}()
	return out
}

func run() (played []string, most int) {
	tracks := []string{"intro", "overture", "aria", "march", "finale", "encore"}
	for f := range prefetch(tracks, 2) {
		played = append(played, f)
	}
	return played, downloads.most
}

func main() {
	played, most := run()
	fmt.Println(played)
	fmt.Printf("at most %d downloads at once\n", most)
}
