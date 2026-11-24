<p align="center">
  <img src="docs/logo.png" alt="conquerrency: a knight gopher with sword and fan-in shield" width="320">
</p>

<h3 align="center">Practice for Go concurrency, until it's in long-term memory.</h3>

**Conquerrency** (command `conq`) is a terminal tool for practising Go concurrency. It checks your work by running it, and brings what you've practised back at growing intervals so it sticks.

- **Drills** drill the parts: one primitive or pattern (wait for N goroutines, a mutex-guarded map, a worker pool…) to the same spec every time, until writing it is automatic.
- **Exercises** combine the parts into harder problems: bugs to fix, code to write, programs to analyse. A Tutor (an LLM) judges your reasoning as well as your code.

Today there are 63 Drills and 132 Exercises across 22 Concepts. Level 1, Primitives: buffered vs unbuffered blocking, closing and ranging over channels, `select` with `default` and nil channels, WaitGroup fan-in with close, a goroutine leak on an abandoned send, and a data race on a shared map or counter. Level 2, Patterns: propagating cancellation, pipelines that shut down on cancel, worker pools, keeping input order, first error cancels the rest, an owner goroutine, timer and ticker lifetimes, and deadlock from lock order. Level 3, Composition: rate limiting, retry with backoff, circuit breakers, pub-sub, single-flight, batching, graceful shutdown, and testing time-dependent code with `testing/synctest`. Level 4 is planned.

## Install

Needs **Go 1.26+** and a C toolchain for `go test -race` (on Linux, `gcc`). For the Tutor, optionally the [Codex CLI](https://github.com/openai/codex) or [Claude Code](https://claude.com/claude-code), logged in; without one, you grade yourself.

```sh
git clone git@github.com:crstead/conquerrency.git   # private: use SSH
cd conquerrency && go install ./cmd/conq             # or: make build → ./bin/conq
conq selftest                                        # optional: verify it all works here (a few minutes)
```

It works offline: the content is embedded and the leak checker is vendored.

## Quick start

```sh
mkdir -p ~/go-practice && cd ~/go-practice && conq
```

Type `/next`, or press **Tab** for a menu of what makes sense now. The task appears as a card, and its files go in `./workspace/<id>/` for your editor. Plain text goes to the Tutor; **Enter** sends, **Shift+Enter** adds a line, and typing **/** lists commands. Paste code straight in (a long paste shows as `[pasted N lines]` and is sent in full), or press **Ctrl+G** to write the message in `$EDITOR`.

`conq` takes over the terminal, as Neovim does, and on exit notes what's in progress and what's due. It shows one thing at a time: each command replaces the screen, and **Esc** brings the task back. **Ctrl+T** opens the Tutor chat (it opens by itself when you message the Tutor), and **Esc** closes them (`/map`, `/stats` and `/help` open full-screen too); **PgUp/PgDn** or the mouse wheel scroll. Hold **Shift** to select text, or set `mouse = false` in the config.

## How it works

### Exercises

- **Construction**: fix or write code. `/check` runs it under `-race`, many times on 1, 2 and 4 CPUs, with leak and deadlock checks and hidden tests that reject tempting wrong fixes.
- **Analysis**: answer questions about a program. Afterwards, `/run` shows what it really does.

Explain your reasoning in the chat; the Tutor gives hints but not the fix. `/verdict` ends the Attempt: the Tutor grades it against a Rubric, then shows the Reference solution. A pass needs passing checks **and** reasoning you stated yourself; leaning on the Tutor caps it at partly correct.

### Mastery

Each Concept has a **Mastery** from 1 to 5, which sets when its next **Review** is due: after 1, 3, 7, 16 or 35 days.

| Result | Mastery |
|---|---|
| Pass | up one |
| Partly correct | unchanged |
| Fail or give up | back to 1 |
| Skip | unchanged; schedule untouched |

`/next` gives the most overdue Review, else the next Concept you haven't started whose **Prerequisites** (the Concepts it builds on) have each had a pass. If none qualifies, it brings back a Prerequisite you haven't passed yet. `/practice` lets you pick anything.

### Drills

`/drill` starts a **Drill session**: **Reps** one after another, until you do something else (`/next` or `/practice` leave it, the Rep in progress counting as skipped). Drills due for maintenance come first, then ones you're learning, then new ones, those for your next Concept first. A Drill is offered once a day, and `/skip` moves straight on. It's suggested once a day, never forced.

- You get stubs and a spec but no tests: your first `/check` is the real test, and a pass ends the Rep. No Verdict, no timer, no effect on Mastery.
- A **Clean rep** passes on the first `/check` without the Tutor's help. A Drill is **Fluent** after Clean reps on three different days, or at once if your first Rep is clean.
- Any number of Drills can be learning. Fluent ones return after 7, 21, then every 60 days; a Rep that isn't clean puts the Drill back to learning.
- The **Canonical version** appears after your first pass or on `/giveup`; `/reference` shows it again.
- Drills lock nothing. When the next new Concept has tagged Drills that aren't Fluent, `/next` names them and suggests `/drill`.

## Commands

| | |
|---|---|
| Start | `/next`, `/practice <topic\|concept>`, `/drill` |
| During a task | `/check`, `/run`, `/verdict`, `/skip`, `/giveup`, `/edit` (long message in `$EDITOR`) |
| Any time | `/map`, `/stats`, `/reference`, `/tutor [codex\|claude\|none]`, `/help`, `/quit` (work resumes next time) |

## Tutor and configuration

The Tutor is the `codex` or `claude` CLI you already use, on your own subscription: codex if it's on your `PATH`, else claude. `/tutor` switches (and saves) at any time; with `none`, you grade yourself against the Rubric.

The optional config file, `~/.config/conquerrency/config.toml`, sets the Tutor and model, check defaults and mouse capture; `conq config` prints an example. Your history is an append-only log in `~/.local/share/conquerrency/`.

## Development

```sh
make test       # go test -race ./...
make vet
make selftest   # every Exercise and Drill: broken code fails, answers pass
conq selftest -tutor [-backend codex|claude]   # Tutor Verdicts against scripted chats
```

Exercises live in `content/testdata/exercises/`, Drills in `content/testdata/katas/` (ordered in `katas.toml`). See [GLOSSARY.md](GLOSSARY.md) for terms, [docs/design.md](docs/design.md) for the design and formats, [docs/plan.md](docs/plan.md) for the build order and [docs/adr/](docs/adr/) for decisions.
