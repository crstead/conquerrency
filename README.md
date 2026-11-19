<p align="center">
  <img src="docs/logo.png" alt="conquerrency: a knight gopher with sword and fan-in shield" width="320">
</p>

<h3 align="center">Practice for Go concurrency, until it's in long-term memory.</h3>

**Conquerrency** is a terminal tool for practising Go concurrency; its command is `conq`. It checks your work by running it, and brings each thing back at growing intervals so it sticks.

- **Katas** drill the primitives and patterns (wait for N goroutines, a mutex-guarded map, a worker pool…) until writing them is automatic. Same spec every time; judged by the checks alone.
- **Exercises** combine those parts into harder problems: bugs to fix, code to write, programs to analyse, growing towards real business systems. The Tutor judges your reasoning as well as your code.

Today: 35 Katas, and 36 exercises across six Concepts (6 each, at three Difficulties), all about failure modes: buffered vs unbuffered blocking, closing and ranging over channels, `select` with `default` and nil channels, WaitGroup fan-in, goroutine leaks on an abandoned send, and data races. More of both are planned.

## Install

Needs **Go 1.26+** with a working C toolchain (checks run `go test -race`; on Linux, install `gcc`). For the Tutor, optionally the [Codex CLI](https://github.com/openai/codex) or [Claude Code](https://claude.com/claude-code), logged in; without one you grade yourself.

```sh
git clone git@github.com:crstead/conquerrency.git   # private: use SSH
cd conquerrency && go install ./cmd/conq             # or: make build → ./bin/conq
conq selftest                                        # verify everything on your machine (a few minutes)
```

Exercises are embedded and the leak checker is vendored, so it works offline.

## Use

```sh
mkdir -p ~/go-practice && cd ~/go-practice && conq
```

Type `/next` (or press **Tab** for a menu of what makes sense now). The task appears as a card and its files go in `./workspace/<id>/`: open them in your editor. Plain text goes to the Tutor; Enter sends, Shift+Enter adds a line. Typing **/** lists commands, and after `/practice ` or `/tutor ` the choices, filtered fuzzily (`/practice wgfan` finds *WaitGroup fan-in with close*).

`conq` takes over the terminal while it runs, as Neovim does, and gives it back on exit with a short note of what's in progress and what's due. The header shows the exercise, its Mastery and your last `/check`. **PgUp/PgDn** or the mouse wheel scroll the output, **Ctrl+Home/Ctrl+End** (or Home/End with an empty input) jump to the top or bottom, and `/show` or **Ctrl+E** opens the task full-screen; **Esc** closes it. Hold **Shift** to select text with the mouse, or set `mouse = false` under `[shell]` in the config.

### Exercises

- **Construction**: fix or write code. `/check` runs it with the race detector, many times on 1, 2 and 4 CPUs, with leak and deadlock checks and hidden tests that reject tempting wrong fixes.
- **Analysis**: answer questions about a program; afterwards `/run` shows what it really does.

Explain your reasoning in the chat; the Tutor gives hints, never the fix. `/verdict` ends the Attempt: the Tutor grades it against a Rubric, then you see the Reference solution. A pass needs passing checks **and** reasoning you stated yourself; leaning on hints caps it at partly correct.

The result sets the Concept's **Mastery** (1–5), and Mastery sets when it's next due: after 1, 3, 7, 16 or 35 days.

| Result | Mastery |
|---|---|
| Pass | up one |
| Partly correct | unchanged |
| Fail or give up | back to 1 |
| Skip | unchanged, schedule untouched |

`/next` gives a due Review first, else the next Concept you haven't started.

### Katas

`conq` tells you when Katas are ready; `/warmup` starts a **Warm-up**: 2 **Reps**, one Kata you're learning and one due for maintenance. It's never forced.

- You get stubs and a fixed spec, but no tests: your first `/check` is the real test, and a pass ends the Rep. No Verdict, no timer, no effect on Mastery.
- A **Clean rep** passes on the first `/check` without asking the Tutor. A Kata is **Fluent** after Clean reps on three different days, or at once if your first Rep is clean.
- At most 2 non-fluent Katas are in play at a time, in a fixed order. Fluent ones return for maintenance after 7, 21, then every 60 days; a Rep that isn't clean puts it back in play.
- The **Canonical version** (the idiomatic form, with notes) appears after your first pass, on `/giveup`, and with `/reference` after that.
- A Concept tagged with Katas waits for them to be Fluent before `/next` starts it.

### Commands

| Command | |
|---|---|
| `/next` | next exercise: a due Review, else a new Concept |
| `/practice <topic\|concept>` | practise something outside the schedule |
| `/warmup` | 2 Kata Reps |
| `/check` | run the checks (a Kata pass ends the Rep) |
| `/run` | run the code to see what it does |
| `/verdict` | end the Attempt and get the Verdict |
| `/skip` | leave without penalty |
| `/giveup` | show the answer: a fail, or for a Kata a Rep that isn't clean |
| `/reference` | the Canonical version of the current or last Kata, once seen |
| `/map` | roadmap: Katas, then Concepts by level with Mastery and what each waits on |
| `/stats` | Mastery, upcoming Reviews, most missed, Katas |
| `/show` | open the current task full-screen (Ctrl+E; Esc closes) |
| `/edit` | write a long message in `$EDITOR` |
| `/tutor [codex\|claude\|none]` | show or switch the Tutor (saved) |
| `/quit` | leave; unfinished work resumes next time |

## Tutor and configuration

The Tutor is the `codex` or `claude` CLI you already use, on your own subscription: `codex` by default, else `claude`. Switching with `/tutor` mid-Attempt is fine. With `none`, you see the Rubric and grade yourself. Per turn, codex takes 5–7 s (about 15k mostly cached tokens), claude about 3 s (about 1k).

`~/.config/conquerrency/config.toml` is optional (`conq config` prints an example):

```toml
[tutor]
# backend = "codex"   # codex | claude | none
# model = ""          # empty: the CLI's default

[check]               # an exercise's own settings win
# cpu = "1,2,4"
# count = 5
# timeout = "10s"

[shell]
# mouse = true        # false: don't capture the mouse (no wheel scrolling)
```

Your history is an append-only log in `~/.local/share/conquerrency/` (or `$XDG_DATA_HOME`). Tutor sessions run in `~/.cache/conquerrency/tutor`.

## Development

```sh
make test       # go test -race ./...
make vet
make selftest   # verify every exercise and Kata: buggy code really fails, answers pass
conq selftest -tutor [-backend codex|claude]   # check Tutor Verdicts against scripted chats
```

Exercises live in `exercises/testdata/<id>/`, Katas in `exercises/testdata/katas/<id>/` (ordered in `katas.toml`). See [docs/design.md](docs/design.md) for the formats, [docs/plan.md](docs/plan.md) for the build order, [GLOSSARY.md](GLOSSARY.md) for terms and [docs/adr/](docs/adr/) for decisions.
