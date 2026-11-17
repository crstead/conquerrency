// Command conq is a practice tool for Go concurrency.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/crstead/conquerrency/exercises"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/selftest"
	"github.com/crstead/conquerrency/internal/shell"
)

const usage = `usage:
  conq                          start a practice session
  conq selftest [-runs N] [-j N] [id...]
                                verify exercises (all by default)
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if len(os.Args) < 2 {
		shell.PrintSplash(os.Stdout)
		return
	}
	var err error
	switch os.Args[1] {
	case "selftest":
		err = runSelftest(ctx, os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "conq: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "conq:", err)
		os.Exit(1)
	}
}

func runSelftest(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	runs := fs.Int("runs", selftest.DefaultRuns, "separate check runs each verification must succeed on")
	jobs := fs.Int("j", 2, "exercises verified in parallel")
	fs.Parse(args)

	cat, err := exercise.Load(exercises.FS)
	if err != nil {
		return fmt.Errorf("loading exercises:\n%w", err)
	}
	todo := cat.Exercises
	if ids := fs.Args(); len(ids) > 0 {
		todo = nil
		for _, id := range ids {
			e, ok := cat.Exercise(id)
			if !ok {
				return fmt.Errorf("no exercise %q", id)
			}
			todo = append(todo, e)
		}
	}
	fmt.Printf("loaded %d exercises across %d concepts; verifying %d (%d runs each)\n",
		len(cat.Exercises), len(cat.Concepts), len(todo), *runs)

	start := time.Now()
	results := make([]selftest.Result, len(todo))
	sem := make(chan struct{}, max(*jobs, 1))
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i, e := range todo {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			r := selftest.Exercise(ctx, e, *runs)
			results[i] = r
			mu.Lock()
			defer mu.Unlock()
			if r.OK() {
				fmt.Printf("ok    %-30s %s\n", r.ID, r.Duration.Round(100*time.Millisecond))
			} else {
				fmt.Printf("FAIL  %-30s\n      %s\n", r.ID, strings.ReplaceAll(strings.Join(r.Problems, "\n"), "\n", "\n      "))
			}
		})
	}
	wg.Wait()

	failed := 0
	for _, r := range results {
		if !r.OK() {
			failed++
		}
	}
	fmt.Printf("%d/%d verified in %s\n", len(todo)-failed, len(todo), time.Since(start).Round(time.Second))
	if failed > 0 {
		return fmt.Errorf("%d exercise(s) failed selftest", failed)
	}
	return nil
}
