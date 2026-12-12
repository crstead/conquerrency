<p align="center">
  <img src="docs/logo.png" alt="conquerrency: a knight gopher with sword and fan-in shield" width="320">
</p>

<h3 align="center">Practise Go concurrency until it's second nature.</h3>

**Conquerrency** (`conq`) is a terminal app for practising Go concurrency: the patterns, and above all the ways they go wrong (races, leaks, deadlocks). It checks your code with hidden tests written for each exercise, plus race, leak and deadlock detection across multiple runs. And it brings each idea back just before you'd forget it.

## What you get

- **Checks that catch real bugs.** Your code runs under the race detector, many times over on 1, 2 and 4 CPUs, with leak and deadlock detection. Hidden tests reject the tempting wrong fix.
- **Two ways to practise.**
  - *Exercises* are a new problem each time. Some ask you to write or fix code, others to read a program and judge it: will it deadlock, and where's the race?
  - *Drills* are short, fixed forms (a worker pool, a `sync.Once` setup, a select loop, etc.) that you repeat until you write them without thinking.
- **A Tutor that asks for your reasoning.** An LLM, through the Codex, Claude or Gemini CLI you already use, or a local model in Ollama, gives hints but never the fix. It grades your explanation as well as your code. You can also run without one and grade yourself.
- **Spaced repetition.** Each Concept has a Mastery from 1 to 5. A pass pushes its next Review further out (about 1, 3, 7, 16 and 35 days), and a fail brings it back tomorrow.
- **A path you can see.** `/map` shows the roadmap and what each Concept builds on. `/stats` shows your progress, streak and weak spots.
- **Local and offline.** It's a single binary with the content built in, and you work in your own editor. Only the Tutor needs the network.

## The curriculum

162 Exercises across 27 Concepts, plus 63 Drills.

| Level | Concepts |
|---|---|
| 1 · Primitives | buffered vs unbuffered blocking · closing and ranging over channels · `default` and nil channels with `select` · WaitGroup fan-in · goroutine leaks · data races |
| 2 · Patterns | cancellation through every blocking step · pipelines that shut down cleanly · worker pools · keeping input order · first error cancels the rest · an owner goroutine · one-time setup with `sync.Once` · waiting on a condition with `sync.Cond` · timer and ticker lifetimes · atomics and happens-before · deadlock from lock order · livelock and starvation |
| 3 · Composition | rate limiting · retry with backoff · circuit breakers · pub-sub · single-flight · first response wins · batching · graceful shutdown · testing time with `testing/synctest` |
| 4 · Systems | planned |

## Install

You need:

- **Go 1.26 or later**
- **a C toolchain** for the race detector (on Linux, `gcc`)
- optionally, for the Tutor, one of:
  - the [Codex CLI](https://github.com/openai/codex), [Claude Code](https://claude.com/claude-code) or [Gemini CLI](https://github.com/google-gemini/gemini-cli), logged in
  - [Ollama](https://ollama.com), with a model pulled and named as `model` under `[tutor]` in the config

```sh
git clone git@github.com:crstead/conquerrency.git   # a private repo, so use SSH
cd conquerrency
go install ./cmd/conq                                # installs to ~/go/bin: put it on your PATH
```

To check that every Exercise and Drill works on your machine, run `conq selftest`. It's optional and takes about 10 minutes.

## Quick start

Start `conq` in a folder for your practice, in a terminal beside your editor:

```sh
mkdir -p ~/go-practice && cd ~/go-practice && conq
```

Your code goes in `workspace/` inside that folder. You can also start `conq` from inside `workspace/` or one of its exercise folders, and it uses the same workspace.

A typical day:

1. **Warm up (optional).** `/drill` starts a Drill session: short Drills, one after another. After each one, `/drill` again (Next in the menu) starts the next. When you've had enough, `/next` moves on to an exercise.
2. **Get an exercise.** `/next` gives what's due: a Review if there is one, otherwise the next new Concept.
3. **Work on it** in your editor, in `workspace/<id>/`. `/check` runs the checks, and `/run` runs your code so you can watch it.
4. **Explain your reasoning** to the Tutor. Anything you type that isn't a command goes to the Tutor.
5. **Finish** with `/verdict`. The Tutor grades your code and your reasoning, and the schedule moves on.

Two things to know about Reviews:

- **What-ifs.** On an exercise you've done before, the Tutor first asks one What-if: it changes one thing about the setup and asks what happens now, and why. Answer it, then run `/verdict` again.
- **Hidden Concepts.** A Review doesn't name its Concept until the Verdict, so you have to work out what's going on.

If you quit partway through, `conq` picks up where you left off next time.

## Commands

| When | Command | What it does |
|---|---|---|
| Start | `/next` | the next exercise: a due Review, or a new Concept |
| | `/practice <topic\|concept>` | an exercise from a Topic or Concept you choose |
| | `/drill [drill]` | a Drill session, starting at the Drill you name if you name one; after a Drill, the next one |
| While working | `/resume` | back to the exercise's card |
| | `/check` | the checks and hidden tests |
| | `/run` | run your code |
| | `/verdict` | end the Attempt and get the Verdict |
| | `/skip` | move on, with no penalty |
| | `/giveup` | see the answer (counts as a fail) |
| | `/reference` | the last Drill's Canonical version, once you've seen it |
| Progress | `/map` | the roadmap: where you are and what's left |
| | `/stats` | progress, Topics, trends, Reviews ahead, Drills |
| | `/reset <concept>` | start a Concept over; your history is kept |
| Other | `/tutor [codex\|claude\|gemini\|ollama\|none]` | show or switch the Tutor |
| | `/edit` | write a longer message in `$EDITOR` |
| | `/help` | a guide to how it works, and every command and key |
| | `/quit` | leave; your work resumes next time |

### Keys

| Key | What it does |
|---|---|
| **/** | list the commands |
| **Tab** | a menu of what makes sense right now |
| **Esc** | go back, for example to the exercise's card |
| **Ctrl+T** | open or close the chat with the Tutor |
| **Ctrl+G** | write a longer message in `$EDITOR` |

On `/map`, **←/→** switch tabs, **/** finds a Concept or Drill by name, and **d** shows the Drills that help with a Concept.

## Configuration

`conq` works without a config file. The optional `~/.config/conquerrency/config.toml` sets:

- the Tutor and its model
- the check defaults
- whether the mouse is captured

To print an example config, run `conq config`. Your history is an append-only log in `~/.local/share/conquerrency/`.

## Development

```sh
make test       # go test -race ./...
make vet
make selftest   # every Exercise and Drill: broken code fails, answers pass
```

The content lives in `content/testdata/`. For more:

- [GLOSSARY.md](GLOSSARY.md) defines the terms.
- [docs/design.md](docs/design.md) is the full design.
- [docs/adr/](docs/adr/) records the decisions behind it.
