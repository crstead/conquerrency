package main

import (
	"fmt"
	"time"
)

// fetch asks a backend service for one widget's content. Each call is a
// network round trip of about 20ms.
func fetch(widget string) string {
	time.Sleep(20 * time.Millisecond)
	return widget + ": ok"
}

// render builds the dashboard page. All the backends are asked at once, and
// the page must never be held up by a slow one: a widget whose backend hasn't
// answered shows "loading" instead.
func render(widgets []string) []string {
	results := make([]chan string, len(widgets))
	for i, w := range widgets {
		results[i] = make(chan string)
		go func() { results[i] <- fetch(w) }()
	}

	lines := make([]string, len(widgets))
	for i, w := range widgets {
		select {
		case s := <-results[i]:
			lines[i] = s
		default:
			lines[i] = w + ": loading"
		}
	}
	return lines
}

func main() {
	fmt.Println(render([]string{"weather", "trains", "news"}))
}
