<p align="center">
  <img src="docs/logo.png" alt="conquerrency: a knight gopher with sword and fan-in shield" width="320">
</p>

<h3 align="center">Practise Go concurrency until the bugs jump out at you.</h3>

You know what a goroutine leak is. You've read the blog posts about closing channels, and you know `-race` exists. But a code review at the end of a long day still lets through a send nobody will ever receive, a `select` that spins on a closed channel, or a map written from two goroutines. *Knowing* the rule isn't the same as *seeing* the bug.

**conquerrency** closes that gap. It's a local practice tool that drills the subtle failure modes of Go concurrency (deadlocks, leaks, data races, misused closes) with spaced repetition, so they stay with you for months, not just until the end of the week.

## Why it sticks

- **You retrieve, you don't reread.** Every exercise makes you produce the reasoning: fix the code, or explain in your own words what a program does and why. Recall is what builds long-term memory.
- **Reality is the judge.** Your code runs under the race detector, many times over at GOMAXPROCS 1, 2 and 4, with a goroutine-leak check and a deadlock timeout. Analysis answers are checked against what the program really does.
- **Spaced, not crammed.** Each Concept has a Strength from 1 to 5 (●●○○○). Get it right and it comes back after longer and longer gaps: 1, 3, 7, 16, then 35 days. Get it wrong and its Strength drops back to 1, so it's back tomorrow.
- **Same idea, different code.** Each Review uses a different exercise in a new setting, so you learn the pattern, not one snippet.
- **A Tutor that won't spoil it.** An LLM Tutor answers your questions with a question or a hint, never the fix, and records how much of the reasoning was yours.

## How it works

You work through short exercises in your own editor, while `conq` runs beside it in a terminal:

```text
conq> /next
New Concept.

Enqueue every job up front · construction exercise · Difficulty 1
Concept: Buffered vs unbuffered blocking

Enqueue should hand its caller a channel that already holds every job, in order,
and is closed. Callers then receive as many jobs as they like, or none at all,
without blocking and without leaving anything running.

As written, any call to Enqueue with at least one job never returns. Fix it.
```

- **Construction exercises**: write or fix concurrent code. `/check` runs it through the checks above, plus hidden tests that reject the tempting wrong fixes.
- **Analysis exercises**: read a program and explain what it does and what's wrong with it. Only once you've answered does `/run` show what it really does.

The Tutor (through the `codex` or `claude` CLI you already have) grades each Attempt against a Rubric. A pass needs reasoning you stated yourself. Leaning on hints caps it at "partly correct", which leaves the Concept's Strength where it is. A fail drops it back to 1.

Every exercise is verified by running it (`conq selftest`). The buggy code really races, leaks or deadlocks, and does so on every run. The Reference solutions pass, and the tempting wrong fixes fail.

## Curriculum

There are 36 exercises: 6 Concepts with 6 exercises each, 3 Construction and 3 Analysis per Concept, one of each kind at every Difficulty from 1 to 3. Concepts are introduced in this order:

1. Buffered vs unbuffered blocking
2. Closing and ranging over channels
3. `select` with `default` and nil channels
4. WaitGroup fan-in with close
5. Goroutine leak on an abandoned send
6. Data race on a shared map or counter

## Installation

Requirements:

- **Go 1.26 or newer** on your `PATH`. Besides building `conq`, the toolchain runs your code: checks use `go test -race`, so cgo and a C toolchain must work. On Linux that usually means `gcc` is installed.
- **Optional, for the Tutor:** [Codex CLI](https://github.com/openai/codex) or [Claude Code](https://claude.com/claude-code), installed and logged in. Without either, Verdicts are self-graded: you see the explanation and Rubric, then pick the outcome yourself.

Build from a clone (the repository is private, so use your SSH access):

```sh
git clone git@github.com:crstead/conquerrency.git
cd conquerrency
go install ./cmd/conq      # installs conq into $(go env GOPATH)/bin
```

Alternatively, run `make build` to get `./bin/conq`. Exercises are embedded in the binary, and the leak checker is vendored, so checks work offline.

Check that it all works:

```sh
conq config      # shows the config, Attempt log and flags file locations
conq selftest    # verifies every exercise on your machine (a minute or two)
```

## Usage

Start a session from any directory you like to work in:

```sh
mkdir -p ~/go-practice && cd ~/go-practice
conq
```

`conq` writes the active exercise to `./workspace/<exercise-id>/`. Open it in your editor, then talk to the Tutor and run commands in the `conq` prompt.

Each exercise opens as a lesson card. *What it should do* and *What goes wrong* set the scene, *Your task* (or *Questions*) says exactly what's asked of you, and *How to finish* lists what a pass needs.

- Plain text goes to the Tutor. Enter sends; Shift+Enter (or Alt+Enter) inserts a new line.
- **Tab** opens the action menu under the input, which lists only what makes sense right now. Use ←/→ and Enter to run an action.
- Typing **/** lists the matching commands. Use ↑/↓, then Tab to complete or Enter to run.

| Command | |
|---|---|
| `/next` | start the next exercise: a due Review, or else a new Concept |
| `/practice <topic\|concept>` | practise a chosen Topic or Concept outside the schedule |
| `/check` | run the checks and hidden tests (Construction) |
| `/run` | run the code to see its behaviour |
| `/verdict` | end the Attempt and get the Verdict |
| `/skip` | abandon without penalty |
| `/giveup` | show the Reference solution; counts as a fail |
| `/flag <note>` | report the exercise as possibly wrong |
| `/stats` | Concepts by Strength, upcoming Reviews, most missed Concepts |
| `/show` | show the active exercise again |
| `/edit` | write a long message in `$EDITOR` |
| `/quit` | leave; an unfinished Attempt resumes next time |

A pass requires passing checks (for Construction exercises) and reasoning you stated yourself in the chat. Leaning on the Tutor's hints caps you at "partly correct". Demanding the answer makes the Attempt a fail. The app enforces these rules itself, whatever the Tutor says.

## Configuration

`~/.config/conquerrency/config.toml` is optional; `conq config` prints this example:

```toml
[tutor]
# backend = "codex" # codex | claude | none; unset: codex, else claude, if on PATH
# model = ""        # empty: the CLI's own default

[check]
# Defaults for the Standard checks; an exercise's own settings win.
# cpu = "1,2,4"
# count = 5
# timeout = "10s"
```

Codex uses about 15k input tokens per Tutor turn (mostly cached) and takes 5–7 s. Claude uses about 1k tokens and takes about 3 s. Both run on your existing CLI subscription.

The Attempt log (append-only JSONL) and flags are kept in `~/.local/share/conquerrency/` (or `$XDG_DATA_HOME/conquerrency/`). Tutor sessions run in `~/.cache/conquerrency/tutor`, so they also appear in that CLI's own session history.

## Development

```sh
make test        # go test -race ./...
make vet
make selftest    # build, then verify every exercise
conq selftest -tutor [-backend codex|claude] [-v]
                 # replay scripted chats against the Tutor and check its Verdicts land in range
```

Exercises live in `exercises/testdata/<id>/`; [docs/design.md](docs/design.md) describes the format. The build order is in [docs/plan.md](docs/plan.md), domain terms are in [GLOSSARY.md](GLOSSARY.md), and key decisions are recorded in [docs/adr/](docs/adr/).
