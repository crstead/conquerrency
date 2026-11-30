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
internal/shell/      session shell, /commands
internal/selftest/   content and Tutor self-tests
content/             embed.go (package content); in testdata/ (curriculum.toml, exercises/<id>/, drills/)
```

## Phases

Status: phases 0–7 done, first batch written and verified (M4): 24 exercises, then 12 more (an Analysis at Difficulty 1 and a Construction at Difficulty 3 per Concept), 36 in all. Phase 8: the engine is done (loader, selftest, Reps and Drill state, shell) with the first 3 Drills; the other 32 of the first batch are still to be written. Phase 9 (the full-screen shell) is done. Phase 10: the 48 level-2 exercises are written and verified, 84 in all. Phase 11: the 48 level-3 exercises and 3 Drills are written and verified, 132 exercises and 63 Drills in all. Phases 12–13 are done. 13b: three more level-2 Concepts, 150 exercises across 25 Concepts. Phase 14 is done.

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

### 8. Drills
See design.md, "Drills".
- Drill model and loader (`drills.toml`, per-Drill directories), with `conq selftest` covering them: the Canonical version passes, the starter fails.
- Reps in the log; Fluency, in-play and maintenance state derived from it.
- Shell: `/drill`, `/reference`, Drill-aware `/check`, `/skip`, `/giveup`, the first-session suggestion, the `/stats` line, and `/next` holding back Concepts whose Drills aren't fluent.
- Content: the 35 Drills of the first batch, in order; then a second batch of 25 (60 in all), inserted next to related ones.

### 9. Full-screen shell (done)
See [ADR 0005](adr/0005-full-screen-shell.md). The Tutor chat popup (design.md, "Shell") is done too.
- `conq` runs in the alternate screen: one page at a time (ADR 0006: the card or the last command's output) and the input, menus and key hints pinned at the bottom. On resize, cards, Verdicts, Tutor replies and the map are drawn again at the new width (after the running command, if any); other output is re-wrapped.
- Each command replaces the page, Esc goes back to the card, and messages go to the chat popup. A long page follows new output unless you've scrolled up ("↓ new output"). PgUp/PgDn, the wheel, Ctrl+Home/Ctrl+End, and Home/End while the input is empty.
- `/map`, `/stats` and `/help` open as full-screen overlays; Esc closes them. The card is the page when the exercise or Rep starts or resumes (Ctrl+E, which opened it full-screen, was dropped as redundant).
- Pasting and long messages: a paste of more than 5 lines is a chip in the input, sent in full (code in a fenced Go block); Ctrl+G opens `$EDITOR`; the input grows to a third of the screen while the chat is open.
- Mouse capture on by default, `[shell] mouse = false` turns it off. On quit, a 2–3 line summary on the normal screen. Non-terminal output stays plain.

### 10. Level 2 content, Patterns (done)
8 Concepts × 6 exercises = 48, in curriculum order, each holding back on one tagged Drill:
1. propagating cancellation through every blocking step (new Topic, Cancellation; Drill ctx-done-loop)
2. pipeline stages that shut down cleanly on cancel (pipeline)
3. bounded worker pool with fan-in of results (semaphore)
4. keeping input order in parallel work (results-in-slots)
5. first error cancels the rest (error-collect)
6. confining state to one owner goroutine (reply-channel)
7. timers and tickers that stop and reset correctly (ticker-stop)
8. deadlock from lock order, or a lock held across a blocking call (keyed-mutex)

Left for level 3: rate limiter, retry with backoff, circuit breaker, pub-sub, single-flight, debounce, tee.

### 11. Level 3 content, Composition (done)
8 Concepts × 6 exercises = 48, each holding back on one tagged Drill (3 of them new):
1. rate limiting that waits instead of bursting (new Topic, Resilience; Drill rate-limiter)
2. retry with backoff and jitter that stops on cancel (retry-backoff)
3. circuit breaker state changes without check-then-act races (circuit-breaker)
4. pub-sub where a slow or departing subscriber can't block the rest (pub-sub; tee folded in)
5. single-flight: duplicate calls share one result, including errors and cancels (single-flight)
6. batching that flushes on size or timeout and never loses the tail (new Drill batcher)
7. graceful shutdown: stop intake, drain in-flight work, enforce a deadline (new Drill graceful-shutdown)
8. testing time-dependent code deterministically with `testing/synctest` (new Topic, Testing; new Drill synctest-timeout)

Dropped: debounce/throttle, which repeats timer-lifetimes. After phase 12, a smaller primitives batch: Once and lazy setup, atomics and the memory model, sync.Cond, RWMutex/sync.Map, closed-channel misuse, livelock/starvation.

### 12. Prerequisites are Concepts; Drills lock nothing (ADR 0007) (done, except 7)
1. Drill sessions (`/drill`) for practising Drills.
2. Prerequisites: `/next` offers a new Concept only once every `requires` Concept has had a pass Verdict since its latest Reset; otherwise the next one that qualifies, or the first unmet Prerequisite. Drill tags stop holding Concepts back; `/next` mentions a next Concept's non-fluent tagged Drills and suggests `/drill`.
3. `/map`: 🔒 means an unmet Prerequisite; the highlighted Concept's details move to a fixed panel below the list (status, `Needs: … ✓ · … ✗`), so rows never shift.
4. Drill sessions are open-ended (maintenance due, then learning not done today, then new: tagged with the next Concept first, then list order); no limit of two learning Drills.
5. `/stats` rebuilt in seven sections (Progress, By Topic, How you're doing, Activity, Reviews ahead, Needs work, Drills); green only for passes; no "clean days".
6. Polish: one palette (teal accent, wheat headings, gold for what needs you); `/check` and `/run` output in sections with one line per frame; `/tutor` marks the current Tutor and every card ends with the Tutor in use; Map on the action bar during tasks; "in line" became "ready".
7. In progress: `/map` gets a Now line, a Drills tab (with `/drill <id>`), every level unfolded, and green only for passed Concepts.

Settled (2026-11-25): Fluency stays as designed. It locks nothing, but it is what spaces Drills out (learning daily, then maintenance at 7, 21 and 60 days). One thing to watch in use: a single slip on a fluent Drill sends it back to learning; if that proves tedious, drop it one maintenance step instead.

### 13. Concepts for Drills that had none (done, 2026-11-30)
2 Concepts × 6 exercises = 12, each with tagged Drills that fitted no Concept before:
1. waiting on a condition with `sync.Cond` (Level 2, Coordination; Drills cond-queue and barrier)
2. first response wins: race replicas, take the first success, cancel and drain the rest (Level 3, Coordination; Drill first-done)

Every Drill now has a Concept: sync-pool is tagged with race-shared-state. Still floated: RWMutex/sync.Map and closed-channel misuse as Concepts of their own.

### 13. Reviews test the logic (ADR 0008), after the map work (built; the new `conq selftest --tutor` cases still to be run against a backend)
1. Review cards hide the Concept until the Verdict (also in the `/map` Now line, and from the Tutor); first Attempts and `/practice` keep it.
   Follow-up: while a hidden Review is open, `/map` and `/stats` give only counts of Reviews due, naming no Concept.
2. Repeats get a What-if: the Tutor changes one thing about the setup and asks what happens; a missed or wrong one caps the Verdict at partly correct. Tutor prompt and Verdict schema change; `conq selftest --tutor` gets scripted repeats.

### 13b. Three more level-2 Concepts (done)
once-lazy-setup (Coordination), atomics-happens-before and livelock-starvation (Failure modes), all requiring race-shared-state (livelock-starvation also deadlock-lock-order and select-default-nil); 6 exercises each and no new Drill, tagging lazy-once, once-value, close-once, atomic-counter, atomic-pointer-swap, cas-flag and select-priority. 150 exercises, 63 Drills, 25 Concepts; the full selftest verifies 213/213.

### 14. Full names in the map, never cut short (done: 13 Concept and 25 Drill titles shortened to at most 40 characters; Drill ids moved to the panel; shorter row notes; a test fails on any title over 40 or any cut on the map at 80 columns)
At 80 columns the map cuts names with "…": about 11 Concept titles (the longest is 77 characters) and most Drill names (title plus `(id)`, up to 80). Goals:
1. Every Concept and Drill name shows in full on the map at 80 columns.
2. Shorten the titles to do it, keeping each one distinct and informative. Detail that won't fit moves into the exercise or Drill itself: a Concept's detail goes in its card and description, and a Drill's in its spec, where agents edit it without relaying content.
3. Check the layout before renaming. For example, the Drills tab could drop the `(id)` from the row and show it in the panel, if ids still match up elsewhere.
4. A test fails if any name on the map would be cut at 80 columns, so new content keeps to the limit.

## Under discussion

Nothing at the moment.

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
