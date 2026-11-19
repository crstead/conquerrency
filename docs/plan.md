# Build plan (v1)

Builds the design in [design.md](design.md). The order is chosen so that there's a **usable end-to-end loop as early as possible** (self-graded, no LLM), the Tutor is added on top of it, and content grows alongside the engine from the start, not at the end.

Each phase ends with something runnable and committed. Pure logic (scheduling, log replay, Rubric/Verdict parsing) is built test-first.

## Package layout

```
cmd/conq/            entry point
internal/exercise/   exercise model, loading from the embedded files, validation
internal/check/      Standard checks + Bespoke tests runner (go test -json → results)
internal/workspace/  creating and deleting ./workspace/<id>/, copying into a temp directory for checks
internal/attempts/   append-only JSONL Attempt log, replay
internal/schedule/   Mastery, due Reviews, exercise rotation, curriculum order
internal/tutor/      prompts, context assembly, Verdict schema and gates; backend/: codex + claude adapters
internal/shell/      session shell, /commands, splash screen
internal/selftest/   content and Tutor self-tests
exercises/           embed.go (package exercises); content in testdata/ (curriculum.toml + one dir per exercise)
```

## Phases

Status: phases 0–7 done, first batch written and verified (M4): 24 exercises, then 12 more (an Analysis at Difficulty 1 and a Construction at Difficulty 3 per Concept), 36 in all. Phase 8: the engine is done (loader, selftest, Reps and Kata state, shell) with the first 3 Katas; the other 32 of the first batch are still to be written. Phase 9 (the full-screen shell) is done.

### 0. Skeleton
Go module, `cmd/conq` that prints the splash screen, a `Makefile` (`build`, `test`, `selftest`), a `.gitignore` for `workspace/`.

### 1. Exercise model + `conq selftest` (content pipeline first)
- `exercise.toml` schema, the layout of `explanation.md` + Rubric, `curriculum.toml` (Topics → Concepts in prerequisite order).
- Loader with validation: required files exist, the Concept is in the curriculum, the Rubric has 2–4 numbered key points.
- `conq selftest`: Reference solutions pass, starters and `wrong/` fixes fail, and claimed races, leaks and deadlocks really happen (via the checker from phase 2, so selftest grows alongside it). A buggy starter must fail on *every* one of several separate selftest runs at the exercise's repetition settings, or the exercise is rejected.
- **Two seed exercises** (one Construction, one Analysis) for Concept #1, to drive the format.

ADR 0003 depends on selftest, so it comes before any real content.

### 2. Checker
- Copy the workspace code and the hidden Bespoke tests into a temp directory, then run `go test -json -race -count=N -timeout=T`.
- Leak check injected into every check run using `go.uber.org/goleak`, vendored so checks work offline.
- Default repetition: `-race -cpu=1,2,4 -count=5` (15 runs, varying GOMAXPROCS to change scheduling); exercises may override `count` when their bug is rare. Default timeout 10 s per check run, also overridable.
- Parse the results into a structured outcome: passed / failed tests, race reports, leaked goroutines, timeout/deadlock, compile errors.
- `/run` for Analysis: run the subject code with `-race` or many iterations and stream the output.

### 3. Attempt log + scheduling
- The JSONL Attempt record (exercise, Concept, outcome, self-graded flag, transcript, final code, timestamps).
- Replay → Mastery per Concept; due Reviews; rotation (not seen recently, preferring higher Difficulty at higher Mastery); next new Concept by curriculum order.
- Fully test-first, with a fake clock.

### 4. Session shell, self-graded (**first end-to-end milestone**)
- Workspace lifecycle: `/next`, `/practice`, `/skip`, `/giveup`, with the directory deleted when the Attempt ends.
- `/check`, `/run`, `/stats`.
- Input via Bubble Tea v2 running inline (no full-screen takeover): Enter sends, Shift+Enter inserts a new line (kitty keyboard protocol), Alt+Enter as a fallback on other terminals, `/edit` opens `$EDITOR` for long messages. (Superseded by the full-screen shell, phase 9.)
- Config at `~/.config/conquerrency/config.toml`: Tutor backend, model override, default check repetition and timeout.
- `/verdict` in self-graded mode: show the explanation + Rubric, you choose pass / partly correct / fail.
- From here on the app is usable every day, even before the Tutor exists.

### 5. Tutor
- **Spike first**: confirm `codex exec` + `resume` + `--output-schema` + `-s read-only` in an empty directory, and `claude -p` with `--system-prompt`, `--resume`, JSON output and tools disabled. Measure the token cost per turn.
- `Tutor` interface: `Say(msg) → reply`, `Verdict() → VerdictJSON`; codex and claude adapters; backend picked in config.
- Versioned prompt templates (`internal/tutor/prompts/`): context assembly (exercise, Rubric, Reference solution, current workspace code, latest check results), Tutor behaviour rules, Verdict rules (Rubric items matched/missed/wrong, Independence, the stated-reasoning requirement).
- Plain text in the shell goes to the Tutor; `/verdict` asks for a Tutor Verdict; fall back to self-grading if no backend is available.
- Transcripts saved in the Attempt.

### 6. `conq selftest --tutor`
Scripted chats for each exercise kind (strong/independent, leaned on the Tutor, confidently wrong, demanded the answer), replayed against the configured backend; checks that each Verdict falls within its expected range. On demand only.

### 7. First batch of content (in parallel from phase 2 onward)
6 Concepts × 4 exercises = 24, in curriculum order:
1. buffered vs unbuffered blocking
2. closing and ranging over channels
3. `select` with `default` and nil channels
4. WaitGroup fan-in with close
5. goroutine leak on an abandoned send
6. data race on a shared map or counter

Each Concept is finished and passing `selftest` before the next one is started. Content can't be reviewed by you (ADR 0003), so every claim that can be checked by running code gets checked that way.

### 8. Katas
See design.md, "Katas".
- Kata model and loader (`katas.toml`, per-Kata directories), with `conq selftest` covering them: the Canonical version passes, the starter fails.
- Reps in the log; Fluency, in-play and maintenance state derived from it.
- Shell: `/warmup`, `/reference`, Kata-aware `/check`, `/skip`, `/giveup`, the first-session suggestion, the `/stats` line, and `/next` holding back Concepts whose Katas aren't fluent.
- Content: the 35 Katas of the first batch, in order.

### 9. Full-screen shell (done)
See [ADR 0005](adr/0005-full-screen-shell.md).
- `conq` runs in the alternate screen: a header (exercise or Kata, Concept and Mastery, last `/check`; what's due when idle), one scrolling transcript and the input, menus and key hints pinned at the bottom. Re-laid out and re-wrapped on resize.
- All output, the splash included, goes into the transcript, which follows new output unless you've scrolled up ("↓ new output"). PgUp/PgDn, the wheel, Ctrl+Home/Ctrl+End, and Home/End while the input is empty.
- `/show` and Ctrl+E open the card as a full-screen overlay; Esc closes it. The card appears in the transcript once, when the exercise or Rep starts or resumes.
- Mouse capture on by default, `[shell] mouse = false` turns it off. On quit, a 2–3 line summary on the normal screen. Non-terminal output stays plain.

## Under discussion

### Full-screen shell

Requested 2026-11-18: when `conq` starts, the terminal's earlier content should disappear until it exits, as with Neovim, and the app should show only its own content; `/show` shouldn't print the whole exercise again.

This reverses part of ADR 0004 (a line-based, inline shell rather than a full-screen TUI), so settling it means a new ADR superseding that part.

**What changes**
- Run in the terminal's alternate screen. On exit the previous content returns and the session's output is gone, so print a short summary on quit (the exercise in progress, the next due Review).
- The app owns the screen: a transcript viewport plus the input and menu, which stay pinned at the bottom. The transcript needs its own scrolling (PgUp/PgDn, the mouse wheel, Home/End to jump), since the terminal's scrollback no longer applies.
- The exercise is shown once, not repeated: `/show` scrolls back to it or opens it in a pane, rather than printing it again.

**Options**
- **A. One transcript**: a single scrolling viewport, the same flow as today. `/show` jumps to the exercise card; a slim header line keeps the exercise title and the Concept's Mastery in view. The least work and closest to today.
- **B. Split panes**: the exercise in a top or side pane that can be collapsed, with the chat and check output in a pane below it. The exercise is always to hand, but narrow terminal panes beside an editor leave little room for two panes.
- **C. Stay inline**, with `/show` printing a compact summary (the title and Your task) instead of the full card. This fixes only the repetition.

Leaning: A, with B's exercise pane as a toggle (say, `/show` or a key opens it over the transcript) if A feels thin.

**Open questions**
- Copying text: with mouse capture, selecting text needs Shift held in most terminals. Capture the mouse for wheel scrolling, or not?
- Should scrolling or a search through the transcript (like `/` in less) be needed?
- Is the transcript kept across a `/quit` and a resumed Attempt, or does a resumed Attempt start a fresh screen with the card?
- Long output such as `/check` failures: shown in full in the transcript, or folded with a key to expand?
- Should `--inline` keep today's behaviour for scripts and tests? (Non-interactive use already prints plain text and would stay as it is.)

### Exercise section headings

Requested 2026-11-19: the Construction headings "What it should do" and "What goes wrong" are confusing and don't match their text well. To discuss: what each section really holds (the contract the code must honour; the symptom you observe), better names for them, and whether Analysis prompts need the same treatment. Renaming touches every prompt, the loader's checks and the How to finish generation.

## Milestones

| Milestone | After phase | You can… |
|---|---|---|
| M1 | 1–2 | run `conq selftest` on seed exercises |
| M2 | 4 + Concepts 1–2 | practise daily, self-graded |
| M3 | 5 | practise with the Tutor |
| M4 | 6–7 | full first batch, with grading guarded by regression tests |

## Settled during planning

- Leak check: vendored `go.uber.org/goleak`.
- Chat input: Enter sends, Shift+Enter / Alt+Enter insert a new line, `/edit` opens `$EDITOR`.
- Config file: `~/.config/conquerrency/config.toml`.
- Repetition: `-cpu=1,2,4 -count=5` by default, overridable per exercise; selftest proves each buggy starter fails reliably at its settings.
