<p align="center">
  <img src="docs/logo.png" alt="conquerrency: a knight gopher with sword and fan-in shield" width="320">
</p>

<h3 align="center">Practice for Go concurrency, until it's in long-term memory.</h3>

**Conquerrency** is a terminal tool for practising Go concurrency; its command is `conq`. It checks your work by actually running it, and brings things back at growing intervals so you remember them long term. There are two kinds of practice:

- **Katas** drill the primitives and patterns (start N goroutines and wait, a mutex-guarded counter, a worker pool…) until writing them is automatic. A Kata is a short form, identical every time, judged by the checks alone.
- **Exercises** combine those parts into increasingly complex problems: bugs to fix, code to write or refactor, programs to analyse, eventually resembling real business systems. The Tutor judges your reasoning as well as your code.

Today there are 3 Katas and 36 exercises. The exercises cover six Concepts, all about failure modes, in this order:

1. Buffered vs unbuffered blocking
2. Closing and ranging over channels
3. `select` with `default` and nil channels
4. WaitGroup fan-in with close
5. Goroutine leak on an abandoned send
6. Data race on a shared map or counter

Each Concept has 6 exercises at three Difficulties, so a Review gives you different code from last time. More of both are planned: a first batch of 35 Katas, and later Concepts that build on these.

## How it works

1. Run `conq` in a directory you work in and type `/next` (or press Tab and pick *Next exercise*).
2. The exercise appears as a card: what the code should do, what goes wrong, **your task**, and a checklist for finishing. Its files go in `./workspace/<exercise-id>/`; open them in your editor.
3. Do the exercise. There are two kinds:
   - **Construction**: fix or write concurrent code. `/check` runs it with the race detector, many times over on 1, 2 and 4 CPUs, with a goroutine-leak check, a deadlock timeout and hidden tests that reject the tempting wrong fixes.
   - **Analysis**: read a program and answer numbered questions about what it does. Once you've answered, `/run` shows what it really does.
4. Explain your reasoning in the chat. A Tutor (the `codex` or `claude` CLI, if you have one) answers questions with hints, never the fix.
5. `/verdict` ends the Attempt. The Tutor grades it against a Rubric (without a Tutor, you grade yourself against the Rubric). Then you see the Reference solution and an explanation.

The result moves the Concept's **Mastery** (1 to 5), which sets when it comes back: at Mastery 1, 2, 3, 4 or 5 it's due again after 1, 3, 7, 16 or 35 days.

| Result | Mastery |
|---|---|
| Pass | up one (max 5) |
| Partly correct | unchanged |
| Fail or give up | back to 1 |
| Skip | unchanged; no effect on when it comes back |

A pass needs passing checks (Construction) **and** reasoning you stated yourself. Leaning on the Tutor's hints caps the result at partly correct. The app enforces this whatever the Tutor says.

`/next` always gives you a due Review first; when nothing is due, it starts the next Concept you haven't started yet.

### Katas

A **Warm-up** is a few Reps of different Katas before your main practice. At the start of the day's first session `conq` says how many Katas are ready; `/warmup` starts it. It's never forced, and it's refused while an exercise is in progress.

- A Warm-up is 2 **Reps**, one after the other: a Kata you're learning, and one you already know that's due for maintenance (or a second one you're learning, if none is due).
- Each Rep gives you stubs (signatures and doc comments, empty bodies) in `./workspace/<kata-id>/` and a fixed spec. There are no visible tests: your first `/check` is the real test, the same Standard checks plus hidden tests. A passing `/check` ends the Rep; there's no Verdict and no effect on Mastery. Reps aren't timed.
- A **Clean rep** passes on the first `/check`, without asking the Tutor. You may ask the Tutor anything; the Rep just isn't clean then.
- A Kata is **Fluent** after Clean reps on three different days, or at once if your very first Rep of it is clean.
- At most 2 Katas that aren't Fluent are in play at once, introduced in a fixed order.
- The **Canonical version**, the idiomatic way to write the Kata with brief notes, shows after your first pass, when you give up, and with `/reference` for Katas you've passed or given up.

| Rep | What happens |
|---|---|
| Clean | counts towards Fluent; for a Fluent Kata, maintenance moves further out |
| Passed, not clean | in play as before; a Fluent Kata goes back into play |
| Give up | shows the Canonical version; not clean, so the same as above |
| Skip | nothing is shown, and it doesn't count either way |

Fluent Katas come back for maintenance 7, 21 and then every 60 days after becoming Fluent (or after their last maintenance Rep). Katas may be tagged with Concepts: `/next` doesn't start a Concept until the Katas tagged with it are Fluent, and offers `/warmup` instead (`/practice` ignores this).

## What to expect

- **Time:** one exercise is one sitting. Most days you'll have zero to two Reviews due. A Warm-up takes a few minutes.
- **One Concept, passed every time:** you do it on day 0, 3, 10 and 26, reaching Mastery 5, then about every five weeks.
- **All six:** starting another Concept every other day or so and keeping up with Reviews, you'll have started all six within two weeks and, if you pass each time, reach Mastery 5 on all of them in about five weeks. After that, keeping them takes around five exercises a month.
- **Fails reset a Concept to Mastery 1,** so in practice the weak spots get more repetitions. `/stats` shows each Concept's Mastery, upcoming Reviews, the Concepts you miss most, and where your Katas stand.
- **A Kata you write cleanly on your first try is Fluent at once;** otherwise it takes clean Reps on three days, then a maintenance Rep after a week, three weeks, and every two months.
- **The aim:** to write the common concurrency patterns without thinking, recognise the failure modes on sight in code review, explain why they happen, and know the fix that works rather than one that hides the symptom.

Every exercise and Kata is verified by running it (`conq selftest`): the buggy code really races, leaks or deadlocks on every run, the Reference solutions and Canonical versions pass, and the tempting wrong fixes and Kata stubs fail.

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
conq config      # shows the config and Attempt log locations
conq selftest    # verifies every exercise and Kata on your machine (a few minutes)
```

## Usage

Start a session from any directory you like to work in:

```sh
mkdir -p ~/go-practice && cd ~/go-practice
conq
```

`conq` writes the active exercise to `./workspace/<exercise-id>/` (a Kata to `./workspace/<kata-id>/`). Open it in your editor, then talk to the Tutor and run commands in the `conq` prompt.

- Plain text goes to the Tutor. Enter sends; Shift+Enter (or Alt+Enter) inserts a new line.
- **Tab** opens the action menu under the input, which lists only what makes sense right now. Use ←/→ and Enter to run an action.
- Typing **/** lists the matching commands. Use ↑/↓, then Tab to complete or Enter to run. After `/practice ` or `/tutor ` it lists the choices instead, filtered fuzzily as you type: `/practice wgfan` finds *WaitGroup fan-in with close*.

| Command | |
|---|---|
| `/next` | start the next exercise: a due Review, or else the next unstarted Concept |
| `/practice <topic\|concept>` | practise a chosen Topic or Concept outside the schedule |
| `/warmup` | start a Warm-up: 2 Kata Reps, one after the other |
| `/check` | run the checks and hidden tests (Construction, Kata); for a Kata, a pass ends the Rep |
| `/run` | run the code to see its behaviour (for a Kata: build it and run any tests you wrote) |
| `/verdict` | end the Attempt and get the Verdict (not for Katas) |
| `/skip` | abandon without penalty; a skipped Rep doesn't count either way |
| `/giveup` | show the Reference solution, which counts as a fail; for a Kata, the Canonical version, and the Rep isn't clean |
| `/reference` | show the Canonical version of the active or last Kata, once you've passed it or given up |
| `/map` | the roadmap: Katas, then each level of Concepts (Primitives → Patterns → Composition → Systems) with Mastery, when each is due and what it waits on |
| `/stats` | Concepts by Mastery, upcoming Reviews, most missed Concepts, Katas |
| `/show` | show the active exercise or Kata again |
| `/edit` | write a long message in `$EDITOR` |
| `/tutor [codex\|claude\|none]` | show or switch the Tutor; the choice is saved |
| `/quit` | leave; an unfinished Attempt or Rep resumes next time |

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

The Attempt log (append-only JSONL, with Kata Reps alongside Attempts) is kept in `~/.local/share/conquerrency/` (or `$XDG_DATA_HOME/conquerrency/`). Tutor sessions run in `~/.cache/conquerrency/tutor`, so they also appear in that CLI's own session history.

## Development

```sh
make test        # go test -race ./...
make vet
make selftest    # build, then verify every exercise and Kata
conq selftest -tutor [-backend codex|claude] [-v]
                 # replay scripted chats against the Tutor and check its Verdicts land in range
```

Exercises live in `exercises/testdata/<id>/` and Katas in `exercises/testdata/katas/<id>/`, listed in order in `katas/katas.toml`; [docs/design.md](docs/design.md) describes both formats. `conq selftest` covers Katas too: each Kata's stubs must build and fail its hidden tests, and its Canonical version must pass them. The build order is in [docs/plan.md](docs/plan.md), domain terms are in [GLOSSARY.md](GLOSSARY.md), and key decisions are recorded in [docs/adr/](docs/adr/).
