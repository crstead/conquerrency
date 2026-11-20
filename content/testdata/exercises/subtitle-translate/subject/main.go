package main

import (
	"fmt"
	"sync"
	"time"
)

// french is what the translation service knows.
var french = map[string]string{
	"Where were you last night?": "Où étais-tu hier soir ?",
	"Out.":                       "Dehors.",
	"Out with who?":              "Dehors avec qui ?",
	"Does it matter now?":        "Est-ce que ça compte ?",
}

// translate asks the translation service for one subtitle line. Longer
// lines take longer.
func translate(line string) string {
	time.Sleep(time.Duration(len(line)) * 10 * time.Millisecond)
	return french[line]
}

// translateAll translates every line of a scene at the same time and
// returns the translations.
func translateAll(lines []string) []string {
	out := make(chan string)
	var wg sync.WaitGroup
	for _, l := range lines {
		wg.Go(func() {
			out <- translate(l)
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()

	var translated []string
	for t := range out {
		translated = append(translated, t)
	}
	return translated
}

func run() []string {
	return translateAll([]string{
		"Where were you last night?",
		"Out.",
		"Out with who?",
		"Does it matter now?",
	})
}

func main() {
	for i, t := range run() {
		fmt.Printf("%d %s\n", i+1, t)
	}
}
