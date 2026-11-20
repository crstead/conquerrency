package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type song struct {
	title  string
	length time.Duration
}

var library = []song{
	{"Intro", 90 * time.Second},
	{"Long Jam", 9 * time.Minute},
	{"Hook", 3 * time.Minute},
	{"Ballad", 5 * time.Minute},
	{"Outro", 2 * time.Minute},
}

// songs is the first stage: it reads the library one song at a time, which
// takes 50ms a song, and stops when ctx is done.
func songs(ctx context.Context) <-chan song {
	out := make(chan song)
	go func() {
		for _, s := range library {
			select {
			case <-time.After(50 * time.Millisecond): // reading the next entry
			case <-ctx.Done():
				return
			}
			select {
			case out <- s:
			case <-ctx.Done():
				return
			}
		}
		close(out)
	}()
	return out
}

// onlyShort is the second stage: it passes on the songs under four minutes.
func onlyShort(ctx context.Context, in <-chan song) <-chan song {
	out := make(chan song)
	go func() {
		defer close(out)
		for s := range in {
			if s.length >= 4*time.Minute {
				continue
			}
			select {
			case out <- s:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// run builds a playlist from whatever the pipeline finds within 175ms.
func run() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 175*time.Millisecond)
	defer cancel()
	var titles []string
	for s := range onlyShort(ctx, songs(ctx)) {
		titles = append(titles, s.title)
	}
	return titles
}

func main() {
	fmt.Println("playlist:", strings.Join(run(), ", "))
}
