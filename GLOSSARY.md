# Conquerrency

A personal practice tool for mastering Go concurrency: you write concurrent code, and you read and analyse it, until the patterns and failure modes are in long-term memory.

## Language

### Practice

**Exercise**:
A single, self-contained practice task about Go concurrency, carefully written in advance with a verified correct answer.
_Avoid_: Problem, question, challenge, drill

**Construction exercise**:
An exercise where you produce concurrent code by implementing, fixing, or refactoring it.
_Avoid_: Drill, coding exercise, kata

**Analysis exercise**:
An exercise where you examine given code and judge it: predict outputs, locate races, decide whether it can deadlock or leak, or name the pattern.
_Avoid_: Reasoning exercise, reading exercise, quiz

**Kata**:
A short practice form, identical every time, in which you write one fundamental concurrency pattern from given signatures to a fixed spec, judged by the checks alone; repeated until writing it is automatic. Not an exercise: it isn't varied, rotated or graded by the Tutor.
_Avoid_: Drill, gym, warm-up exercise

**Clean run**:
A Kata done with the checks passing first time. Katas aren't timed.
_Avoid_: Perfect run, good run

**Fluent**:
Said of a Kata you've had a Clean run of on three different days: writing it has become automatic.
_Avoid_: Mastered (Mastery belongs to Concepts), learned

**Warm-up**:
A few Katas done before your main practice.
_Avoid_: Gym session, drill set

**Concept**:
One specific idea, pattern, or failure mode to internalise (e.g. "fan-in closes the output once all senders finish"); progress is tracked per concept, and several varied exercises cover each one.
_Avoid_: Skill, pattern, card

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

### Scheduling

**Mastery**:
How well a Concept is held in memory, from 1 to 5, as tracked by the review schedule; the higher the Mastery, the longer the gap until its next Review.
_Avoid_: Box, level, stage, bucket, strength

**Review**:
Practising a concept again when it falls due, using an exercise you haven't seen recently.
_Avoid_: Repetition, revision

**Skip**:
Abandoning the active exercise without penalty; recorded but not counted as a fail.
_Avoid_: Abandon, pass (in the card-game sense)

**Give up**:
Ending the active exercise by revealing the Reference solution; counts as a fail.
_Avoid_: Forfeit, reveal
