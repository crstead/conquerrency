# Conquerrency design

The agreed design for v1. Terms in **bold** are defined in [GLOSSARY.md](../GLOSSARY.md); key decisions are recorded in [docs/adr/](adr/).

## Purpose and audience

A personal, local tool for someone who already uses goroutines, channels, `sync` and `context` but wants mastery: spotting subtle bugs, understanding the memory model, and writing idiomatic concurrent code. The goal is getting patterns and failure modes into long-term memory, not practising syntax. No accounts, no hosting.

## Content

- Two kinds of **Exercise**:
  - **Construction exercise**: implement, fix or refactor concurrent code.
  - **Analysis exercise**: examine given code and predict outputs, locate races, decide whether it can deadlock or leak, or name the pattern.
- Each exercise belongs to one **Concept**; Concepts are grouped into **Topics**. Every exercise has a **Difficulty** of 1–3.
- Target: 6 exercises per Concept, one Construction and one Analysis at each Difficulty 1–3, each in a different setting. Two per Difficulty mean that relearning after a fail, which goes back to Difficulty 1, doesn't replay the exercise just seen; beyond about 8 per Concept, extra exercises add little, since Reviews at the top Mastery are 35 days apart. Reaching ~30–40 Concepts means ~200 exercises.
- In scope: goroutines, channels (buffered/unbuffered, closing, nil channels), `select`, `sync.Mutex`/`RWMutex`/`WaitGroup`/`Once`/`Cond`, `sync/atomic`, `context`, `errgroup`, semaphores; pipelines, fan-out/fan-in, worker pools, rate limiting, pub/sub, graceful shutdown; data races, deadlocks, goroutine leaks, livelock/starvation, closed-channel misuse; the Go memory model. Out of scope: distributed systems, other languages.
- The assistant writes all content and the learner never reads it in advance (ADR 0003). A wrong exercise is reported in conversation with the assistant, who fixes it.
- First batch: 6 Concepts (36 exercises; 24 at first, then 12 more to fill Difficulties 1 and 3) covering buffered vs unbuffered blocking, closing and ranging over channels, `select` with `default` and nil channels, WaitGroup fan-in with close, a goroutine leak on an abandoned send, and a data race on a shared map or counter.
- Second batch, level 2 (Patterns): 8 Concepts, 48 exercises, in docs/plan.md phase 10.
- Third batch, level 3 (Composition): 8 Concepts, 48 exercises, in docs/plan.md phase 11. A Concept here must bring a mistake none of the earlier ones covers, not an earlier one in a new setting. Topics may come back in later blocks of `curriculum.toml` so each level follows the one before.

### Exercise format

One directory per exercise under `content/testdata/exercises/` (`testdata/` is a directory the go tool ignores, since starters are deliberately broken), embedded in the binary with `go:embed`. The Topic comes from `curriculum.toml`, which lists Topics and Concepts in curriculum order. A Topic may come back in a later block (the blocks merge), so that each roadmap level's Concepts follow all of the level before.

- `exercise.toml`: id, title, kind, Concept, Difficulty, the problems the starter or subject code really has (`claims`: race, leak, deadlock), and optional `[check]` overrides (cpu, count, timeout)
- `prompt.md`: the statement shown to the learner, in fixed sections so it's clear what's asked. Construction: a setting paragraph with no heading (what the code is for), then `## Your task` (one or two sentences, phrased like a ticket; at Difficulty 1 and 2 it reports the symptom, at Difficulty 3 it says only that there's a bug; it never names the cause or hints at the fix), then `## Requirements` (the bullets the code must honour). Analysis: an optional `## The program` (context), then `## Questions` (a numbered list). The app shows it as a lesson card with a title box and a generated `How to finish` checklist (which files to edit and where: the workspace relative to the current directory when it's under it, else with `~` for home; the checks, that a pass needs your reasoning in the chat, `/verdict`), so prompts don't repeat that boilerplate; the loader enforces this.
- Construction: `starter/` (copied to the workspace, including visible example tests), `tests/` (hidden **Bespoke tests**), `solution/` (the **Reference solution**, overlaid on the starter) and optional `wrong/<name>/` (tempting wrong fixes the hidden tests must reject)
- Analysis: `subject/` (copied to the workspace) and `probe/` (hidden tests that demonstrate the claims; required when there are claims, and optional otherwise, when it must pass and checks other behavioural claims); optionally `output` in `exercise.toml`, the exact output of running the subject, which selftest checks
- `explanation.md`: notes, the **Rubric** under `## Rubric` (2–4 numbered key points) and, for Analysis exercises, the exact expected answer under `## Answer`

`conq selftest` verifies every exercise: Reference solutions pass, starters and wrong fixes fail, and claimed races, leaks and deadlocks really happen. A buggy starter must fail reliably at the exercise's repetition settings, so the repetition count is measured, not guessed.

## Checking

- **Construction**: your code must pass the **Standard checks** (`-race`, repeated runs across GOMAXPROCS 1, 2 and 4 — by default `-cpu=1,2,4 -count=5` — a goroutine-leak check, a deadlock timeout) plus the exercise's Bespoke tests. Tests that depend on timing use `testing/synctest`. Passing is a hard gate for a pass Verdict.
- **Analysis**: you give your answer in your own words in the **Tutor chat**. At Verdict time the Tutor matches it against the Rubric item by item (matched, missed or wrong). Nothing outside the Rubric can count against you; it's recorded as "outside the Rubric" for review. After answering, `/run` lets you see the behaviour for real.

## Tutor

- Each **Attempt** has one **Tutor chat**, with the exercise already in context. You may ask anything.
- Backend: `codex exec` (multi-turn via `codex exec resume`) or `claude -p` (`--resume`, no tools, no MCP servers, no user settings), chosen in config; unset means codex, else claude, whichever is on PATH. It runs read-only in an empty directory (`~/.cache/conquerrency/tutor`); all context goes in the prompt. The exercise statement and files, explanation with Rubric and expected answer, Reference solution and hidden tests go in the instructions once. Each message carries your current workspace code, the latest check results and `/run` output, but only when they've changed since they were last sent. The model defaults to the CLI's own config.
- The conversation id is saved with the Attempt in progress, so a resumed Attempt continues the same chat. If the backend can't continue it (or the backend changed), a fresh conversation starts with the chat so far replayed.
- Measured cost per turn (Nov 2026): codex about 15k input tokens (mostly cached), claude about 1k.
- The Tutor answers Go semantics truthfully but doesn't solve the exercise; it points you towards the relevant Concept. If you explicitly demand the answer it gives it, and that means a fail on **Independence**.
- You request the **Verdict** with `/verdict`. The Tutor returns schema-validated JSON:
  - **pass**: correct and mostly your own reasoning
  - **partly correct**: correct but with significant help, or gaps in your reasoning
  - **fail**: wrong, or the Tutor did most of the work
  
  Independence counts against you only at Verdict time, with an explanation. A Verdict requires that you stated your reasoning in the chat; without that, the best possible result is partly correct. The Tutor judges each Rubric point as matched, missed or wrong, and the app then enforces the rules regardless of what the Tutor concluded: failing checks or no stated reasoning cap the outcome at partly correct; "helped" Independence or a missed point caps it at partly correct; "tutor-led" Independence or a wrong point means fail. The Attempt records the backend and prompt version (e.g. `codex/v1`).
- If the Tutor can't reply, your message is kept and still counts as stated reasoning. If it can't give a Verdict, you grade yourself for that Attempt (or `/cancel` and try again).
- Verdict prompts are versioned in the repo. `conq selftest --tutor` replays scripted chats (strong and independent, leaned on the Tutor then restated, confidently wrong, demanded the answer; one set per exercise kind, in `internal/selftest/tutorcases.toml`) against the configured backend, or `-backend`, and checks each Verdict lands in its expected outcome. The checks gate passes only when the script's final code is the Reference solution. Sessions are kept in a separate cache directory (`tutor-selftest`). It runs on demand only: a full run is 8 chats, about 1–2 minutes on claude and up to several on codex.
- If neither CLI is available, you grade yourself, and the Attempt is marked as self-graded.

See ADR 0001.

## Learning loop

- Each Concept has a **Mastery** from 1 to 5 (its Leitner box), shown as a meter like ●●○○○; intervals are about 1, 3, 7, 16 and 35 days (ADR 0002).
- pass → Mastery up one; partly correct → stays; fail or **Give up** → Mastery 1. **Skip** is recorded but has no effect.
- A **Review** picks an exercise for the due Concept that you haven't seen recently, preferring higher Difficulty at higher Mastery.
- A Concept's first graded Attempt starts it at Mastery 1 and then applies the outcome, so a first-time pass lands at Mastery 2. Mastery 5 is the ceiling. Due dates are calendar days.
- Rotation: the exercises used in the Concept's last ⌊n/2⌋ Attempts (Skips included) are left out; of the rest, the Difficulty closest to the Mastery's target wins (Mastery 1 → 1, 2–3 → 2, 4–5 → 3), then the least recently seen.
- What comes next: due Reviews (most overdue first), then the first new Concept in curriculum order whose **Prerequisites** (its `requires`) have all had a pass Verdict since their latest Reset; there's no daily cap on new Concepts. If no new Concept qualifies and nothing is due, `/next` offers the first unmet Prerequisite again (ADR 0007). When nothing is due and every Concept has been started, `/next` says so and shows the next due date. `/practice <topic|concept>` overrides this.
- **Reset**: `/reset <concept>` starts a started Concept over, after a long break or when its Mastery feels inflated. It asks first (showing the Mastery that goes, `[y]es / [n]o`; anything but `y` cancels) and is refused while an exercise or Rep is active. It appends a reset marker to the log, which is never rewritten. From the latest marker on the Concept is not started: Attempts before it count for neither Mastery nor due dates, so `/next` brings it back as a new Concept in curriculum order, and its next graded Attempt starts it at Mastery 1 again. Exercise rotation still sees the whole history, so the restart gets exercises you haven't seen recently. Drills aren't affected. `/stats` and `/map` show Mastery as it is after the reset, but the history-based "most missed" still counts Attempts from before it.

## Drills

Exercises combine primitives and patterns into increasingly complex problems, eventually resembling real business systems; **Drills** drill those parts until writing them is automatic, so an exercise's difficulty stays in the reasoning.

- A Drill is a fixed spec plus stubs (signatures and doc comments, empty bodies), identical every time. No visible tests: the first `/check` is the real test. It's judged by the full Standard checks plus hidden Bespoke tests alone: no Tutor Verdict, no stated reasoning, no effect on Mastery. Reps aren't timed.
- A **Rep** ends when the checks pass, on `/skip` (nothing shown, not counted) or on `/giveup` (the Canonical version is shown; the Rep isn't clean). `/run` is free. You may ask the Tutor anything, but doing so means the Rep isn't clean.
- A **Clean rep** passes on the first `/check`. A Drill is **Fluent** after Clean reps on three different days, or at once if its very first Rep is clean (testing out).
- The **Canonical version**, with brief notes, is shown after your first-ever pass of a Drill, on Give up, and on request with `/reference` (only for Drills you've passed or given up, ADR 0003; looking at it during a Rep means the Rep isn't clean).
- There's no limit on how many Drills are learning at once and no daily cap on new ones. Fluent Drills come back for maintenance 7, 21 and then 60 days after becoming fluent (or after their last maintenance Rep); a maintenance Rep that isn't clean returns the Drill to play.
- A **Drill session** (`/drill`) is open-ended: it keeps offering Reps until you do something else (`/next`, `/practice`, `/quit`). Order: Drills due for maintenance, then learning Drills with no Rep yet today, then new Drills (those tagged with the next new Concept first, then list order). A Drill already done today isn't offered again, since a second Rep the same day doesn't help Fluency, and nor is one skipped today, so the session never hands back the Drill just skipped. The shell suggests `/drill` at the start of each day's first session but never forces it, and refuses it while an Attempt is in progress. When a Rep ends, the page stays on the Rep just done and Esc opens the next card (`/skip` opens it straight away). When a `/skip` leaves no Drill to offer today, the Rep ends as a skip, the session ends, and one line says that's every Drill for today and `/next` gives an exercise. A later `/drill` that day offers the skipped Drills again, in the same order, so you're never locked out; when every Drill has already had its Rep today, `/drill` says so. `/next` and `/practice` during a Rep leave the session: the Rep ends as a skip (logged, counting for nothing), one line says the Drill session ended and the Rep counted as skipped, and the command does as usual. `/drill` during a Rep says you're in one already.
- Drills may be tagged with Concepts. Tags lock nothing (ADR 0007): when the next new Concept has tagged Drills that aren't fluent, `/next` mentions them and suggests `/drill`.
- `/stats` has one Drill line: fluent, learning, not started, due for maintenance; before any Rep, just how many there are and `/drill`.

### Drill format

One directory per Drill under `content/testdata/katas/`, listed in order in `katas.toml`: `kata.toml` (id, title, Concept tags, check overrides), `spec.md` (what to write), `starter/` (stubs only), `tests/` (hidden), `canonical/` (the Canonical version) and `notes.md`. `conq selftest` verifies each: the Canonical version passes and the starter fails. Wherever the app shows a Drill's title (its card, the Tutor popup, Rep results, `/reference`, `/next`'s hint about the next Concept's Drills, the exit summary), its id follows in brackets, as in `Start N goroutines and wait for them (wait-for-all)`, so the ids `/map` lists can be matched to it.

### First batch

35 Drills. Primitives: start N goroutines and wait (WaitGroup); the same with `WaitGroup.Go`; parallel results into their own slice slots; ping-pong over an unbuffered channel; a generator that sends and closes, ranged over by its consumer; `v, ok` to detect a closed channel; a buffered channel as a bounded queue; closing a `done` channel to stop many goroutines; select with a timeout; non-blocking send and receive with `default`; a select loop over several inputs plus quit; a nil channel to disable a select case; a mutex-guarded counter; a mutex-guarded map; a read-mostly cache with `RWMutex`; `sync.Once` / `sync.OnceValue` lazy initialisation; an `atomic.Int64` counter; a one-at-a-time flag with `CompareAndSwap`; a blocking bounded queue with `sync.Cond`; a loop that stops on `ctx.Done()`; a slow call under `context.WithTimeout`; cancelling a parent stops its children; a ticker loop with a clean stop. Patterns: a semaphore from a buffered channel; fan-out to N workers; fan-in merging N channels; a bounded worker pool with results; parallel map in input order; an owner goroutine behind request/reply channels; errgroup where the first error cancels the rest; errgroup with `SetLimit`; a rate limiter; retry with backoff that respects `ctx`; pub/sub with unsubscribe; single-flight.

### Second batch

25 more, inserted next to the Drills they build on (60 in all). Primitives: collect every error with `errors.Join`; release all waiters by closing a channel; a send that gives up when the context is done; prefer a high-priority channel in `select`; `sync.Map` with `LoadOrStore`; `sync.OnceValues` with its error; an idempotent `Close` with `sync.Once`; hot-swap a config with `atomic.Pointer`; reuse buffers with `sync.Pool`; a future (one result on a buffered channel); wait for a WaitGroup with a timeout; cancel with a cause and report `context.Cause`; interrupt a blocking call with `context.AfterFunc`; one reusable timer for an idle timeout; heartbeats from a worker; debounce. Patterns: a lossy queue that drops the oldest; per-key locking; a reusable barrier; a three-stage pipeline cancelled by a context; or-done; tee; the or-channel; request/response with a reply channel; a circuit breaker.

### Level-3 Drills

3 more (63 in all) for level-3 Concepts the earlier Drills don't drill: a batcher that flushes on size or after a delay (after debounce); shutting down a worker pool: stop intake, drain, then a deadline (after errgroup with `SetLimit`); and testing a timeout exactly on `testing/synctest`'s fake clock (last). The level-3 Concepts on rate limiting, retry, circuit breakers, pub-sub and single-flight are tagged with the existing Drills for them.

## Interface

`conq` is a session shell kept in a terminal pane beside your editor (ADR 0004). It runs full-screen in the terminal's alternate screen, as Neovim and `less` do (ADR 0005), showing one page at a time (ADR 0006): the card or the last command's output, and below a thin rule the input and the action bar (or slash menu) pinned at the bottom. The ASCII logo opens the transcript. Plain text goes to the Tutor; commands:

| Command | Effect |
|---|---|
| `/next` | start the next exercise (refused while one is active; during a Rep, ends the Drill session, the Rep counting as skipped) |
| `/practice <topic\|concept>` | start an exercise from a specific Topic or Concept (during a Rep, as `/next`, ends the Drill session first) |
| `/drill` | start a Drill session (refused while an Attempt is active; during a Rep, says you're in one already) |
| `/check` | run the Standard checks and Bespoke tests (Construction; for a Drill, a pass ends the Rep) |
| `/run` | run the code to see its behaviour |
| `/verdict` | end the Attempt and get the Verdict |
| `/skip` | abandon without penalty (a Rep doesn't count either way) |
| `/giveup` | show the Reference solution, which counts as a fail; for a Drill, the Canonical version |
| `/reference` | the Canonical version of the active or last Drill, once you've passed it or given up |
| `/map` | the roadmap by level, to choose from: ↑/↓ (or j/k) move a `▸` highlight that starts on the current Concept (marked ◆), and Enter practises the highlighted Concept (as `/practice`, so a locked one too). Each row is a Concept marked ✔ top Mastery, ● started, ◆ current, ○ in line, or 🔒 locked (a Prerequisite without a pass Verdict yet). The highlighted Concept's details sit on a fixed panel below the list, never between rows, so rows don't move: its status (`Mastery 1/5 · review tomorrow`, or not started) and, if it has Prerequisites, `Needs: <Concept title> ✓ · <Concept title> ✗`; every name there is a row of the map (ADR 0007). A level not reached yet is just its heading until the highlight enters it. The Drills bar on top points to `/drill`, once |
| `/stats` | an overview (Concepts started, overall and per level; Drills; exercises seen of all), activity (a 14-day strip of days practised, the streak, this week's Attempts, Reps and time spent, each capped at 2 h; skips don't count), outcomes (graded Attempts by outcome in the last 30 days and in all, and how many Tutor Verdicts found the work independent), Concepts by Mastery, Drills learning with their clean days toward Fluency and Fluent ones due for maintenance, upcoming Reviews, and the most missed Concepts with each one's last outcome; a section with nothing to show is left out, and before any Attempt a line says so and points to `/next` |
| `/reset <concept>` | start a Concept over, after confirming; your history is kept |
| `/edit` | write a long message in `$EDITOR` |
| `/quit` | leave; an active Attempt resumes next time |

- `/run` for Analysis runs the program twice: first without `-race`, because the race detector stops the runtime from reporting deadlocks, then with `-race` if the first run finished. Each run shows the program's own output, then a line saying how it ended (ran to the end, a deadlock, a panic, data races, or still running after 10s), then the goroutine stacks trimmed to the program's own frames; one still running is stopped with SIGQUIT, so its stacks show where each goroutine was blocked. It's only available once you've answered in the chat. For Construction it runs your visible tests once. With tests, the summary line names what failed: the test that panicked and its message, the tests a timeout caught, a deadlock in a synctest bubble, the count of data races and of goroutines left running.
- `/check` says in plain words what it runs (race detector, runs per CPU count, time limit). A failure shows the ✗ summary first, then a condensed report of at most 40 lines: each failing test with its first five distinct messages (messages that differ only in numbers count as one, with a count of the rest), goroutine stacks cut to their state and the frames in your code and the tests, and the first data race report, with a count of any others. Hex arguments, offsets and library frames are dropped; compile errors show as they are. The full output of every `/check` is saved to `.conq/last-check.log` in the workspace, named when lines were left out; as a hidden file it's never treated as your code. The Tutor gets the same condensed report.
- Construction `/verdict` doesn't repeat a failure: if the code is unchanged since a failing `/check`, it says the checks still fail without rerunning them; otherwise it runs them and shows only the summary line.
- Self-grading (no Tutor): `/verdict` shows the Rubric (and for Analysis the expected answer) and you choose. A pass needs the checks to pass (Construction) and your reasoning stated in the chat, as with the Tutor.
- Input: Enter sends, Shift+Enter inserts a new line (Alt+Enter on terminals without the kitty keyboard protocol), `/edit` or Ctrl+G opens `$EDITOR` on the message for long ones. A paste of more than 5 lines goes in as a chip (`[pasted 42 lines]`, `[paste 2 · 42 lines]`) you can type around; on sending, each chip still there is replaced by the paste as pasted (tabs kept), in a fenced Go code block when it looks like Go and isn't fenced already. The transcript echoes the chip; the Tutor and the saved transcript get the full text, and the chat shows code blocks as code. Shorter pastes go in as they are, tabs as spaces. While the chat is open the input can grow to a third of the screen. Under the input sits an action menu of what makes sense now (Tab to focus, ←/→, Enter); typing `/` lists matching commands, what's likely next first (`/next`, `/drill` when idle; `/check`, `/run` while working) and what would only refuse right now (`/verdict` in a Rep, say) last. The placeholder in the empty input says what typing does there: message the Tutor, notes for your reasoning when there's no Tutor, or the grades on offer at the grade prompt.
- Bottom of the screen: a thin rule, the input, and the action bar with a short hint of the keys that matter now at its right end (`tab menu` and `ctrl+t chat` with an exercise or Rep active, `pgup/pgdn scroll`; `esc close` while the chat is open). When it's narrow, the action items give way first. While a command runs, the input becomes a busy line: a spinner, what's happening (running checks, running your code, preparing the workspace, Tutor is thinking), the seconds elapsed and `ctrl+c cancels`. The other keys are in `/help`.
- Screen: one page at a time (ADR 0006). Each command replaces the page, headed by what you typed, and Esc goes back to the card; messages go to the chat popup and leave the page alone. Cards, Verdicts and the map are drawn again when the width changes. A long page follows the newest output unless you've scrolled up (then a "↓ new output" hint shows on the rule above the input). PgUp/PgDn and the mouse wheel scroll it; Ctrl+Home/Ctrl+End jump to the top or bottom, and so do Home/End while the input is empty. Up/Down stay with the input. The mouse is captured for the wheel, so selecting text needs Shift; `mouse = false` under `[shell]` in the config turns capture off. There's no folding and no search.
- The Tutor chat is a popup: a centred box with a margin, titled with the exercise or Drill, over the transcript's area, with the input still below it so you reply as usual. It holds your messages, the Tutor's replies (as markdown, spaced as turns) and one-line markers for `/check` results and the Verdict or Rep outcome. Sending a message to the Tutor opens it; Ctrl+T toggles it, Esc closes it, and the scroll keys scroll it rather than the transcript. Notes about a message (no Tutor, couldn't reply, the Rep won't be clean) are markers in the popup too; the Verdict gets a page of its own. After an Attempt or Rep ends, the popup still shows its chat until the next one starts. On resume it's rebuilt from the saved conversation; the markers aren't saved. Off a terminal, replies are printed in full.
- The card is the page when the exercise or Rep starts or resumes, and Esc brings it back after a command. `/map`, `/stats` and `/help` open full-screen over whatever is showing, since they only look things up (scrollable; when one is taller than the screen, the hint bar below says which lines are in view, like `12–34 of 80`); Esc returns to the page as it was. There's no key to open the card full-screen: it's already the page.
- Pages aren't kept: on `/quit` (or Ctrl+D, Ctrl+C on an empty input) the normal terminal comes back with a 2–3 line summary (what's in progress and resumes next time, the next Review and Drill session), and resuming starts a fresh screen with the card. When stdout isn't a terminal, output is plain text, line by line.
- A one-line overview (Reviews due, Concepts not started) also follows startup and every recorded Attempt.
- Settings live in `~/.config/conquerrency/config.toml`: Tutor backend, model override, default check repetition and timeout, mouse capture.
- One active exercise at a time, written to `./workspace/<exercise-id>/`, which is a Go module. Construction exercises get starter code plus visible example tests; `/check` copies your code into a temp directory together with the hidden Bespoke tests. Analysis exercises get the subject code as a `.go` file for reading in your editor.
- When an Attempt ends, its workspace directory is deleted.

## Storage

An append-only JSONL Attempt log in `~/.local/share/conquerrency/`. Drill Reps are logged alongside Attempts (Drill, date, clean or not, how it ended); Fluency is derived the same way. Each Attempt records the exercise, Concept, Verdict and justification, whether it was self-graded, the full Tutor chat transcript and, for Construction exercises, your final code. Mastery is derived by replaying the log. A Reset is a record among the Attempts with outcome `reset`, the Concept and the time, and no exercise; everything that reads Attempts skips it, except the Mastery replay.

## Implementation

Go 1.26, as a single binary with the exercises embedded.
