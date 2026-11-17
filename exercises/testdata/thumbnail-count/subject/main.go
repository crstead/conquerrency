package main

import (
	"fmt"
	"strings"
	"sync"
)

// thumbnail makes a thumbnail of one image and returns its file name.
func thumbnail(image string) string {
	return strings.TrimSuffix(image, ".jpg") + "-thumb.jpg"
}

// thumbnails makes a thumbnail of every image at the same time and sends
// each thumbnail's name on the returned channel. The channel is closed once
// every thumbnail is done.
func thumbnails(images []string) <-chan string {
	names := make(chan string)
	var wg sync.WaitGroup
	for _, img := range images {
		go func() {
			wg.Add(1)
			defer wg.Done()
			names <- thumbnail(img)
		}()
	}
	go func() {
		wg.Wait()
		close(names)
	}()
	return names
}

func run() int {
	n := 0
	for range thumbnails([]string{"beach.jpg", "cat.jpg", "dog.jpg", "hill.jpg"}) {
		n++
	}
	return n
}

func main() {
	fmt.Printf("made %d thumbnails\n", run())
}
