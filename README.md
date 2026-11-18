<p align="center">
  <img src="docs/logo.png" alt="conquerrency: a knight gopher with sword and fan-in shield" width="320">
</p>

<h3 align="center">Spaced-repetition practice for Go concurrency bugs.</h3>

`conq` is a terminal tool that gives you short Go concurrency exercises, checks your work by actually running it, and brings each topic back for review at growing intervals so you remember it long term.

It covers six Concepts, in this order:

1. Buffered vs unbuffered blocking
2. Closing and ranging over channels
3. `select` with `default` and nil channels
4. WaitGroup fan-in with close
5. Goroutine leak on an abandoned send
6. Data race on a shared map or counter

Each Concept has 6 exercises (36 in all) at three Difficulties, so a Review gives you different code from last time.

## How it works

1. Run `conq` in a directory you work in and type `/next` (or press Tab and pick *Next exercise*).
2. The exercise appears as a card: what the code should do, what goes wrong, **your task**, and a checklist for finishing. Its files go in `./workspace/<exercise-id>/`; open them in your editor.
3. Do the exercise. There are two kinds:
   - **Construction**: fix or write concurrent code. `/check` runs it with the race detector, many times over on 1, 2 and 4 CPUs, with a goroutine-leak check, a deadlock timeout and hidden tests that reject the tempting wrong fixes.
   - **Analysis**: read a program and answer numbered questions about what it does. Once you've answered, `/run` shows what it really does.
4. Explain your reasoning in the chat. A Tutor (the `codex` or `claude` CLI, if you have one) answers questions with hints, never the fix.
5. `/verdict` ends the Attempt. The Tutor grades it against a Rubric (without a Tutor, you grade yourself against the Rubric). Then you see the Reference solution and an explanation.

The result moves the Concept's **Strength** (1 to 5), which sets when it comes back: at Strength 1, 2, 3, 4 or 5 it's due again after 1, 3, 7, 16 or 35 days.

| Result | Strength |
|---|---|
| Pass | up one (max 5) |
| Partly correct | unchanged |
| Fail or give up | back to 1 |
| Skip | unchanged; no effect on when it comes back |

A pass needs passing checks (Construction) **and** reasoning you stated yourself. Leaning on the Tutor's hints caps the result at partly correct. The app enforces this whatever the Tutor says.

`/next` always gives you a due Review first; when nothing is due, it starts the next new Concept.

## What to expect

- **Time:** one exercise is one sitting. Most days you'll have zero to two Reviews due.
- **One Concept, passed every time:** you do it on day 0, 3, 10 and 26, reaching Strength 5, then about every five weeks.
- **All six:** starting a new Concept every other day or so and keeping up with Reviews, you'll have started all six within two weeks and, if you pass each time, reach Strength 5 on all of them in about five weeks. After that, keeping them takes around five exercises a month.
- **Fails reset a Concept to Strength 1,** so in practice the weak spots get more repetitions. `/stats` shows each Concept's Strength, upcoming Reviews and the Concepts you miss most.
- **The aim:** to recognise these six bug patterns on sight in code review, explain why they happen, and know the fix that works rather than one that hides the symptom.

Every exercise is verified by running it (`conq selftest`): the buggy code really races, leaks or deadlocks on every run, the Reference solutions pass, and the tempting wrong fixes fail.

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
| `/tutor [codex\|claude\|none]` | show or switch the Tutor; the choice is saved |
| `/quit` | leave; an unfinished Attempt resumes next time |

## The Tutor

`conq` uses the [Codex CLI](https://github.com/openai/codex) or [Claude Code](https://claude.com/claude-code) you already have, logged in, on your existing subscription. By default it picks `codex`, else `claude`, whichever is on your `PATH`.

- `/tutor` shows the current Tutor and the ones installed; `/tutor claude`, `/tutor codex` or `/tutor none` switches and saves the choice to the config file. Switching mid-Attempt is fine: the new Tutor gets the chat so far.
- With `none` (or neither CLI installed), Verdicts are self-graded: you see the Rubric (and, for Analysis, the expected answer), then pick the result.
- Codex uses about 15k input tokens per turn (mostly cached) and takes 5–7 s. Claude uses about 1k tokens and takes about 3 s.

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
