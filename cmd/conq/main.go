// Command conq is a practice tool for Go concurrency.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/crstead/conquerrency/content"
	"github.com/crstead/conquerrency/internal/attempts"
	"github.com/crstead/conquerrency/internal/config"
	"github.com/crstead/conquerrency/internal/exercise"
	"github.com/crstead/conquerrency/internal/selftest"
	"github.com/crstead/conquerrency/internal/shell"
	"github.com/crstead/conquerrency/internal/tutor"
	"github.com/crstead/conquerrency/internal/tutor/backend"
	"github.com/crstead/conquerrency/internal/workspace"
)

const usage = `usage:
  conq                          start a practice session (workspace in ./workspace)
  conq config                   show the config and data file locations
  conq selftest [-runs N] [-j N] [id...]
                                verify exercises and Drills (all by default;
                                name a Drill as drill/<id> or <id>)
  conq selftest -tutor [-backend codex|claude|gemini|ollama] [-j N] [-v] [case...]
                                replay scripted chats against the Tutor and
                                check its Verdicts (cases: exercise or exercise/name)
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if len(os.Args) < 2 {
		if err := runShell(ctx); errors.Is(err, attempts.ErrLocked) {
			fmt.Fprintln(os.Stderr, err) // it names conq itself
			os.Exit(1)
		} else if err != nil {
			fmt.Fprintln(os.Stderr, "conq:", err)
			os.Exit(1)
		}
		return
	}
	var err error
	switch os.Args[1] {
	case "config":
		err = showConfig()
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

func runShell(ctx context.Context) error {
	cat, err := exercise.Load(content.FS)
	if err != nil {
		return fmt.Errorf("loading exercises:\n%w", err)
	}
	cfgPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}
	checks, err := cfg.CheckDefaults()
	if err != nil {
		return err
	}
	logPath, err := attempts.DefaultPath()
	if err != nil {
		return err
	}
	log, err := attempts.Open(logPath)
	if err != nil {
		return err
	}
	// Held until the process exits, so no second session can grade the
	// same Attempt. selftest and config never take it.
	release, err := log.Lock()
	if err != nil {
		return err
	}
	defer release()
	t, err := newTutor(cfg, "tutor")
	if err != nil {
		return err
	}
	root, err := workspaceRoot()
	if err != nil {
		return err
	}
	s, err := shell.NewSession(shell.Options{
		Catalog:       cat,
		Log:           log,
		WorkspaceRoot: root,
		Checks:        checks,
		Tutor:         t,
		Tutors:        tutorChoices(cfg),
		SessionStamp:  filepath.Join(filepath.Dir(logPath), "last-session"),
		SwitchTutor: func(name string) (*tutor.Tutor, error) {
			c := cfg
			c.Tutor.Backend = name
			t, err := newTutor(c, "tutor")
			if err != nil {
				return nil, err
			}
			return t, config.SetTutorBackend(cfgPath, name)
		},
	})
	if err != nil {
		return err
	}
	return shell.Run(ctx, s, os.Stdin, os.Stdout, shell.RunOptions{
		Interactive: isTerminal(os.Stdin) && isTerminal(os.Stdout),
		Mouse:       cfg.Mouse(),
	})
}

// newTutor picks the configured Tutor backend: with none configured, the
// first backend.Kinds marked Auto that's available. It returns nil
// (self-grading) for "none" or when none is available.
func newTutor(cfg config.Config, dir string) (*tutor.Tutor, error) {
	var kind backend.Kind
	switch name := cfg.Tutor.Backend; name {
	case "none":
		return nil, nil
	case "":
		for _, k := range backend.Kinds {
			if k.Auto && k.Available() {
				kind = k
				break
			}
		}
		if kind.New == nil {
			return nil, nil
		}
	default:
		k, ok := backend.Lookup(name)
		switch {
		case !ok:
			return nil, fmt.Errorf("unknown Tutor backend %q", name)
		case !k.Available():
			fmt.Fprintf(os.Stderr, "conq: tutor.backend is %q but %s isn't installed; Verdicts will be self-graded.\n", name, name)
			return nil, nil
		case k.NeedsModel && cfg.Tutor.Model == "":
			fmt.Fprintf(os.Stderr, "conq: tutor.backend is %q but tutor.model is empty; name a model in the config. Verdicts will be self-graded.\n", name)
			return nil, nil
		}
		kind = k
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	o := backend.Options{Model: cfg.Tutor.Model, Dir: filepath.Join(cache, "conquerrency", dir)}
	return tutor.New(kind.New(o)), nil
}

// tutorChoices is the Tutor backends available, then "none". One that
// needs a model is left out until the config names one.
func tutorChoices(cfg config.Config) []string {
	var out []string
	for _, k := range backend.Kinds {
		if k.Available() && (!k.NeedsModel || cfg.Tutor.Model != "") {
			out = append(out, k.Name)
		}
	}
	return append(out, "none")
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func showConfig() error {
	cfgPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	logPath, err := attempts.DefaultPath()
	if err != nil {
		return err
	}
	if _, err := config.Load(cfgPath); err != nil {
		return err
	}
	exists := "not created yet; defaults apply"
	if _, err := os.Stat(cfgPath); err == nil {
		exists = "found"
	}
	fmt.Printf("config:   %s (%s)\nattempts: %s\n\nExample config:\n\n%s",
		cfgPath, exists, logPath, config.Example)
	return nil
}

func runSelftest(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	runs := fs.Int("runs", selftest.DefaultRuns, "separate check runs each verification must succeed on")
	jobs := fs.Int("j", 2, "exercises (or Tutor cases) verified in parallel")
	withTutor := fs.Bool("tutor", false, "replay the scripted Tutor chats instead")
	backendName := fs.String("backend", "", "with -tutor: the backend to use instead of the configured one")
	verbose := fs.Bool("v", false, "with -tutor: print every transcript and Verdict")
	fs.Parse(args)

	cat, err := exercise.Load(content.FS)
	if err != nil {
		return fmt.Errorf("loading exercises:\n%w", err)
	}
	if *withTutor {
		return runTutorSelftest(ctx, cat, *backendName, *jobs, *verbose, fs.Args())
	}
	// A job verifies one exercise or Drill.
	type job struct {
		id  string
		run func() selftest.Result
	}
	var todo []job
	addExercise := func(e *exercise.Exercise) {
		todo = append(todo, job{e.ID, func() selftest.Result { return selftest.Exercise(ctx, e, *runs) }})
	}
	addDrill := func(k *exercise.Drill) {
		todo = append(todo, job{"drill/" + k.ID, func() selftest.Result { return selftest.Drill(ctx, k, *runs) }})
	}
	if ids := fs.Args(); len(ids) > 0 {
		for _, id := range ids {
			if e, ok := cat.Exercise(id); ok {
				addExercise(e)
			} else if k, ok := cat.Drill(strings.TrimPrefix(id, "drill/")); ok {
				addDrill(k)
			} else {
				return fmt.Errorf("no exercise or Drill %q", id)
			}
		}
	} else {
		for _, e := range cat.Exercises {
			addExercise(e)
		}
		for _, k := range cat.Drills {
			addDrill(k)
		}
	}
	fmt.Printf("loaded %d exercises across %d concepts and %d Drills; verifying %d (%d runs each)\n",
		len(cat.Exercises), len(cat.Concepts), len(cat.Drills), len(todo), *runs)

	start := time.Now()
	results := make([]selftest.Result, len(todo))
	sem := make(chan struct{}, max(*jobs, 1))
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i, j := range todo {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			r := j.run()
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
		return fmt.Errorf("%d exercise(s) or Drill(s) failed selftest", failed)
	}
	return nil
}

// workspaceRoot is the workspace for this run: the one conq was started in
// or under, else ./workspace. An existing one is marked, so a workspace made
// before the marker is found from inside it from now on.
func workspaceRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root := workspace.Find(cwd)
	if _, err := os.Stat(root); err == nil {
		if err := workspace.Mark(root); err != nil {
			return "", err
		}
	}
	return root, nil
}
