package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/crstead/conquerrency/internal/config"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/selftest"
	"github.com/crstead/conquerrency/internal/tutor"
	"github.com/crstead/conquerrency/internal/tutor/backend"
)

// runTutorSelftest replays the scripted chats against the Tutor backend and
// checks each Verdict lands in its expected range.
func runTutorSelftest(ctx context.Context, cat *exercise.Catalog, backendName string, jobs int, verbose bool, filter []string) error {
	cfgPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}
	if backendName != "" {
		cfg.Tutor.Backend = backendName
	}
	if cfg.Tutor.Backend == "none" {
		return errors.New("tutor.backend is \"none\"; pick one with -backend " + strings.Join(backend.Names(), "|"))
	}
	// A separate directory keeps these sessions apart from real Attempts'.
	t, err := newTutor(cfg, "tutor-selftest")
	if err != nil {
		return err
	}
	if t == nil {
		return errors.New("no Tutor backend available: install codex, claude or gemini, or set tutor.backend")
	}
	cases, err := selftest.TutorCases(cat)
	if err != nil {
		return err
	}
	if len(filter) > 0 {
		var keep []selftest.TutorCase
		for _, c := range cases {
			for _, f := range filter {
				if f == c.Exercise || f == c.ID() {
					keep = append(keep, c)
					break
				}
			}
		}
		if len(keep) == 0 {
			return fmt.Errorf("no Tutor cases match %s", strings.Join(filter, " "))
		}
		cases = keep
	}
	fmt.Printf("replaying %d scripted chats against %s/%s\n", len(cases), t.Name(), tutor.PromptVersion)

	start := time.Now()
	sem := make(chan struct{}, max(jobs, 1))
	var wg sync.WaitGroup
	var mu sync.Mutex
	failed := 0
	for _, c := range cases {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			r := selftest.Tutor(ctx, t, cat, c)
			mu.Lock()
			defer mu.Unlock()
			printTutorResult(r, verbose)
			if !r.OK() {
				failed++
			}
		})
	}
	wg.Wait()
	fmt.Printf("%d/%d Verdicts in range in %s\n", len(cases)-failed, len(cases), time.Since(start).Round(time.Second))
	if failed > 0 {
		return fmt.Errorf("%d Tutor case(s) out of range", failed)
	}
	return nil
}

func printTutorResult(r selftest.TutorResult, verbose bool) {
	v := r.Verdict
	status := "ok  "
	if !r.OK() {
		status = "FAIL"
	}
	if r.Err != nil {
		fmt.Printf("%s  %-34s error: %v\n", status, r.Case.ID(), r.Err)
		return
	}
	whatIf := ""
	if w := r.Case.WhatIf; w != nil {
		got := "not judged"
		if v.WhatIf != nil {
			got = v.WhatIf.Status
		}
		whatIf = fmt.Sprintf(", What-if %s, want %s", got, strings.Join(w.Expect, " or "))
	}
	fmt.Printf("%s  %-34s %s (%s), want %s%s  %s\n", status, r.Case.ID(), v.Outcome, v.Independence,
		strings.Join(r.Case.Expect, " or "), whatIf, r.Duration.Round(time.Second))
	if r.OK() && !verbose {
		return
	}
	indent := func(s string) string { return "        " + strings.ReplaceAll(s, "\n", "\n        ") }
	if verbose {
		for _, m := range r.Transcript {
			fmt.Println(indent(m.Role + ": " + m.Text))
		}
		if r.Posed.Question != "" {
			fmt.Println(indent("the Tutor's own What-if: " + r.Posed.Question))
			fmt.Println(indent("  expected: " + r.Posed.Expected))
		}
	}
	for _, p := range v.Rubric {
		fmt.Println(indent(fmt.Sprintf("%d. %s: %s", p.Point, p.Status, p.Note)))
	}
	if w := v.WhatIf; w != nil {
		fmt.Println(indent(fmt.Sprintf("What-if. %s: %s", w.Status, w.Note)))
	}
	fmt.Println(indent("independence: " + v.IndependenceNote))
	if len(v.Capped) > 0 {
		fmt.Println(indent("capped: " + strings.Join(v.Capped, "; ")))
	}
	fmt.Println(indent(v.Justification))
}
