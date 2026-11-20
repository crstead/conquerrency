package main

import (
	"fmt"
	"time"
)

// renderTile draws one tile of the map. Some tiles take longer than others.
func renderTile(i int) string {
	time.Sleep(time.Duration(5-i%3) * time.Millisecond)
	return fmt.Sprintf("tile-%d.png", i)
}

// streamTiles renders n tiles at the same time and shows them in order, each
// as soon as it and every tile before it are ready, so the map fills in from
// the top.
func streamTiles(n int, show func(string)) {
	tiles := make([]string, n)
	for i := range n {
		go func() {
			tiles[i] = renderTile(i)
		}()
	}

	for next := 0; next < n; {
		if t := tiles[next]; t != "" {
			show(t)
			next++
			continue
		}
		time.Sleep(time.Millisecond) // not ready yet: look again shortly
	}
}

func run() []string {
	var shown []string
	streamTiles(6, func(t string) { shown = append(shown, t) })
	return shown
}

func main() {
	for _, t := range run() {
		fmt.Println(t)
	}
}
