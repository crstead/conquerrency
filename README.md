<p align="center">
  <img src="docs/logo.png" alt="conquerrency: a knight gopher with sword and fan-in shield" width="320">
</p>

<h3 align="center">Practice Go concurrency until it's second nature.</h3>

**Conquerrency** (`conq`) is a command-line tool for practising Go concurrency. Concurrent code that looks right often isn't, and an ordinary test run rarely shows it. `conq` gives you problems where the bugs are real, checks your answers by running them hard, and brings each idea back just before you'd forget it.

## What you get

- **Checks that catch real bugs.** Your code runs under `-race`, many times over on 1, 2 and 4 CPUs, with goroutine-leak and deadlock detection and hidden tests that reject the tempting wrong fix.
- **Two ways to practise.** *Exercises* are new problems each time: code to write or fix, and programs to analyse (will it deadlock? where's the race?). *Drills* are short, fixed forms (a worker pool, a `sync.Once` setup, a select loop) that you repeat until you write them without thinking.
- **A Tutor that asks for your reasoning.** An LLM (the Codex or Claude CLI you already use) gives hints, never the fix, and grades your explanation as well as your code. You can also run without one and grade yourself.
- **Spaced repetition.** Each Concept has a Mastery from 1 to 5. A pass pushes its next Review further out (1, 3, 7, 16, 35 days), and a fail brings it back tomorrow.
- **A path you can see.** `/map` shows the roadmap and what each Concept builds on. `/stats` shows your progress, streak and weak spots.
- **Runs locally, works offline.** It's a single binary with the content embedded. Your work stays in your own editor.

## The curriculum

150 Exercises across 25 Concepts, plus 63 Drills.

| Level | Concepts |
|---|---|
| 1 · Primitives | buffered vs unbuffered blocking · closing and ranging over channels · `select` with `default` and nil channels · WaitGroup fan-in · goroutine leaks · data races |
| 2 · Patterns | cancellation through every blocking step · pipelines that shut down cleanly · worker pools · keeping input order · first error cancels the rest · an owner goroutine · one-time setup with `sync.Once` · timer and ticker lifetimes · atomics and happens-before · deadlock from lock order · livelock and starvation |
| 3 · Composition | rate limiting · retry with backoff · circuit breakers · pub-sub · single-flight · batching · graceful shutdown · testing time with `testing/synctest` |

## Install

You need **Go 1.26+** and a C toolchain for `-race` (on Linux, `gcc`). The Tutor is optional: the [Codex CLI](https://github.com/openai/codex) or [Claude Code](https://claude.com/claude-code), logged in.

```sh
git clone git@github.com:crstead/conquerrency.git   # private repo: use SSH
cd conquerrency && go install ./cmd/conq
conq selftest                                        # optional: checks every Exercise and Drill here (a few minutes)
```

## Usage

Start it in a practice directory, ideally in a terminal pane beside your editor:

```sh
mkdir -p ~/go-practice && cd ~/go-practice && conq
```

A typical session:

1. `/drill` to warm up with a few Drills (suggested once a day).
2. `/next` for the next Exercise: a due Review, or a new Concept once its prerequisites are passed.
3. Edit the files in `./workspace/<id>/` in your editor, and run `/check` (or `/run` to watch what the program does).
4. Explain your reasoning to the Tutor in the chat, then `/verdict`. On an exercise you've done before, the Tutor first asks one What-if (one thing about the setup changed: what happens now, and why?); answer it, then `/verdict` again. A Review doesn't name its Concept until the Verdict.

| | |
|---|---|
| Start | `/next` · `/practice <topic\|concept>` · `/drill [drill]` |
| During a task | `/check` · `/run` · `/verdict` · `/skip` · `/giveup` |
| Any time | `/map` · `/stats` · `/reset <concept>` · `/reference` · `/tutor [codex\|claude\|none]` · `/help` · `/quit` |

Type text to talk to the Tutor, **/** to list commands, or **Tab** for what makes sense right now. **Esc** returns to the task, and **Ctrl+G** writes a long message in `$EDITOR`. If you quit mid-task, it resumes next time. `/reset <concept>` starts a Concept over; your history is kept.

## Configuration

Everything works without a config. The optional `~/.config/conquerrency/config.toml` sets the Tutor and model, check defaults and mouse capture, and `conq config` prints an example. Your history is an append-only log in `~/.local/share/conquerrency/`.

## Development

```sh
make test       # go test -race ./...
make vet
make selftest   # every Exercise and Drill: broken code fails, answers pass
```

The content lives in `content/testdata/`. See [GLOSSARY.md](GLOSSARY.md) for terms, [docs/design.md](docs/design.md) for the full design, and [docs/adr/](docs/adr/) for the decisions behind it.
