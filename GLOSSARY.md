# Conquerrency

A personal practice tool for mastering Go concurrency: you write concurrent code, and you read and analyse it, until the patterns and failure modes are in long-term memory.

## Language

### Practice

**Exercise**:
A practice task on one Concept that you haven't seen before, in a setting that varies, usually combining several primitives and patterns, and judged by the Tutor; written in advance with a verified correct answer. Exercises grow from small puzzles to problems resembling real business systems.
_Avoid_: Problem, question, challenge, drill, scenario

**Construction exercise**:
An exercise where you produce concurrent code by implementing, fixing, or refactoring it.
_Avoid_: Drill, coding exercise

**Analysis exercise**:
An exercise where you examine given code and judge it: predict outputs, locate races, decide whether it can deadlock or leak, or name the pattern.
_Avoid_: Reasoning exercise, reading exercise, quiz

**Concept**:
One specific idea, pattern, or failure mode to internalise (e.g. "fan-in closes the output once all senders finish"), or a composition of earlier Concepts (e.g. "drain a pipeline on shutdown without losing work"); progress is tracked per concept, and several varied exercises cover each one.
_Avoid_: Skill, pattern, card

**Prerequisite**:
A Concept that must have had a pass Verdict before `/next` offers a Concept that requires it; the only thing that locks a Concept (ADR 0007).
_Avoid_: Requirement, dependency

**Topic**:
A broad area of Go concurrency that groups concepts (e.g. channels, the memory model, goroutine leaks).
_Avoid_: Category, chapter, module

**Attempt**:
One recorded try at an exercise, along with its outcome.
_Avoid_: Submission, try, run

**Reference solution**:
The carefully written, verified answer to an exercise, shown with explanatory notes only after you pass or give up.
_Avoid_: Answer key, model solution

**Rubric**:
The written ground truth for an exercise (the expected answer plus the key points a correct explanation contains) that the Tutor judges against.
_Avoid_: Answer key, grading criteria

**Difficulty**:
A 1–3 rating on each exercise; reviews of a well-learned concept favour harder exercises.
_Avoid_: Level, tier

**Standard checks**:
The checks every Construction exercise must survive: race detection, many repeated runs, goroutine-leak detection, and a deadlock timeout.
_Avoid_: Default tests, harness

**Bespoke test**:
A hidden test written for one exercise that checks its specific criteria (e.g. "at most 3 in flight").
_Avoid_: Custom test, hidden test

### Drills

**Drill**:
A short practice form, identical every time, in which you write one concurrency primitive or pattern from given signatures to a fixed spec, judged by the checks alone; repeated until writing it is automatic. Drills train the parts that Exercises combine. They lock nothing (ADR 0007).
_Avoid_: Primitive (that's a kind of Drill, and a batch of Concepts), gym

**Rep**:
One go at a Drill, from start until the checks pass or you Skip or Give up.
_Avoid_: Run (that's `/run`), attempt (that's for exercises), round

**Clean rep**:
A Rep whose checks pass the first time. Reps aren't timed.
_Avoid_: Clean run, perfect run

**Fluent**:
Said of a Drill you've had a Clean rep of on three different days, or whose very first Rep was clean: writing it has become automatic.
_Avoid_: Mastered (Mastery belongs to Concepts), learned

**Canonical version**:
The idiomatic way to write a Drill, with brief notes on why it's shaped that way and how it usually goes wrong.
_Avoid_: Reference solution (that's for exercises), model answer

**Drill session**:
Reps of different Drills, one after another, started with `/drill`; it goes on until you do something else.
_Avoid_: Gym session, drill set

### Tutoring

**Tutor**:
The LLM role that discusses an exercise with you and delivers the Verdict; it judges against the Rubric, never its own view of what's correct.
_Avoid_: Assistant, coach, grader, AI

**Tutor chat**:
The conversation with the Tutor that belongs to a single Attempt, with the exercise already in context.
_Avoid_: Why step, session, conversation

**Verdict**:
The final judgement of an Attempt, which you request yourself: pass, partly correct, or fail, with a short justification. Normally delivered by the Tutor; self-graded only when no Tutor is available.
_Avoid_: Grade, score, result

**Independence**:
How much of the reasoning in an Attempt was yours rather than the Tutor's; part of every Verdict.
_Avoid_: Effort, autonomy, help level

**What-if**:
On an exercise you've seen before, one question from the Tutor that changes a single thing about the setup and asks what happens now and why. It's judged like a Rubric point, and a miss caps the Verdict at partly correct (ADR 0008).
_Avoid_: Variant, follow-up, twist

### Scheduling

**Mastery**:
How well a Concept is held in memory, from 1 to 5, as tracked by the review schedule; the higher the Mastery, the longer the gap until its next Review.
_Avoid_: Box, level, stage, bucket, strength

**Review**:
Practising a concept again when it falls due, using an exercise you haven't seen recently.
_Avoid_: Repetition, revision

**Reset**:
Starting a Concept over: from a Reset on, the Concept counts as not started and its Mastery is rebuilt from scratch, while its earlier Attempts stay in the history.
_Avoid_: Clear, wipe, forget

**Paused exercise**:
An exercise `/next` offered that you left for something picked from the map; nothing is recorded, your code and chat are kept, and `/next` comes back to it before anything else.
_Avoid_: Suspended, parked

**Skip**:
Abandoning the active Exercise or Drill without penalty; recorded but not counted as a fail.
_Avoid_: Abandon, pass (in the card-game sense)

**Give up**:
Ending the active Exercise by revealing the Reference solution, which counts as a fail; or the active Drill by revealing the Canonical version, so the Rep isn't clean.
_Avoid_: Forfeit, reveal
