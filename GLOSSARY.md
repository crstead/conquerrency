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
