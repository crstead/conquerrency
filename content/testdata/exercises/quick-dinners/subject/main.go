package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type recipe struct {
	name string
	time time.Duration // time to cook it
}

var cookbook = []recipe{
	{"Omelette", 10 * time.Minute},
	{"Lasagne", 90 * time.Minute},
	{"Stir-fry", 20 * time.Minute},
	{"Risotto", 45 * time.Minute},
	{"Salad", 5 * time.Minute},
}

// recipes is the first stage: it reads the cookbook one recipe at a time,
// which takes 50ms a recipe, and stops when ctx is done.
func recipes(ctx context.Context) <-chan recipe {
	out := make(chan recipe)
	go func() {
		for _, r := range cookbook {
			select {
			case <-time.After(50 * time.Millisecond): // reading the next entry
			case <-ctx.Done():
				return
			}
			select {
			case out <- r:
			case <-ctx.Done():
				return
			}
		}
		close(out)
	}()
	return out
}

// onlyQuick is the second stage: it passes on the recipes under half an
// hour.
func onlyQuick(ctx context.Context, in <-chan recipe) <-chan recipe {
	out := make(chan recipe)
	go func() {
		defer close(out)
		for r := range in {
			if r.time >= 30*time.Minute {
				continue
			}
			select {
			case out <- r:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// run lists whatever the pipeline finds within 175ms.
func run() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 175*time.Millisecond)
	defer cancel()
	var names []string
	for r := range onlyQuick(ctx, recipes(ctx)) {
		names = append(names, r.name)
	}
	return names
}

func main() {
	fmt.Println("tonight:", strings.Join(run(), ", "))
}
