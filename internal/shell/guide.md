## What it's for

Conquerrency gets Go concurrency into your long-term memory: the patterns, and above all the ways they go wrong (races, leaks, deadlocks). You practise by writing concurrent code and by reading it, a little each day. The app brings each idea back just before you'd forget it.

## A session

1. `/drill` (optional) warms you up with Drills, one after another: after each, `/drill` again starts the next, and `/next` ends the session when you're ready to move on.
2. `/next` gives what's due. That's a Review if one is due, and otherwise the next new Concept.
3. The exercise's files are in `workspace/<id>/`. Open them in your own editor.
4. `/check` runs the checks, and `/run` runs your code. On an exercise, type in the chat to give your reasoning or ask a question: a pass needs your own reasoning. Drills need none, since only the checks judge them.
5. `/verdict` ends the Attempt. The Tutor judges it, and the schedule moves on.

`/map` shows where you are, and `/stats` shows how it's going.

## Concepts

A **Concept** is one idea or failure mode, such as "fan-in closes the output once every sender is done". Concepts are grouped by **Topic** (channels, cancellation and so on), and they climb four levels: Primitives, Patterns, Composition and Systems. Progress is tracked per Concept, not per exercise.

A Concept's **Prerequisites** each need a pass before `/next` offers it. Until then it's locked (🔒), but `/practice` can start it anyway.

## Exercises

Each Concept has several exercises, each in a different setting, so you learn the idea rather than the answer.

- **Construction:** implement, fix or refactor code.
- **Analysis:** read code and judge it. You might predict its output, find the race, or say whether it can deadlock or leak.

Each exercise has a **Difficulty** from 1 to 3. Construction code must pass the **Standard checks** (the race detector, many repeated runs, leak detection and a deadlock timeout), plus hidden tests written for that exercise.

## The Tutor and Verdicts

The **Tutor** is an LLM (Codex or Claude). It discusses the exercise with you and gives the **Verdict** when you ask for it: pass, partly correct or fail. It judges against the exercise's **Rubric**, the written ground truth, not its own opinion. The Verdict also notes your **Independence**: how much of the reasoning was yours.

On an exercise you've seen before, the Tutor asks a **What-if**: it changes one thing about the setup and asks what happens now. A miss caps the Verdict at partly correct.

With `/tutor none`, you grade yourself against the Rubric.

## Mastery and Reviews

Each Concept has a **Mastery** from 1 to 5. A pass moves it up one, partly correct leaves it where it is, and a fail or Give up sends it back to 1. The higher the Mastery, the longer the wait until its next **Review**: about 1, 3, 7, 16 and 35 days.

A Review uses an exercise you haven't seen recently, a harder one as Mastery grows. It also hides its Concept until the Verdict, so you have to work out what's going on rather than remember it.

## Drills

A **Drill** is one primitive or pattern that you write from the same short spec each time, until writing it is automatic. Drills train the parts that exercises combine. Only the checks judge them, with no Tutor involved, and they don't affect Mastery or lock anything.

A **Clean rep** passes on the first `/check`. A Drill is **Fluent** after Clean reps on three different days, or straight away if your first Rep is clean. Fluent Drills come back for maintenance after 7, 21 and 60 days, and a Rep that isn't clean puts the Drill back into learning.

## Skip, Give up, Reset

- Picking something else from `/map` while an exercise `/next` gave you is open **pauses** it: nothing is recorded, your code and chat are kept, and `/next` comes back to it first. One you picked yourself is skipped instead.
- `/skip` moves on without penalty. On an exercise it asks first, because your code is deleted and there's no undo.
- `/giveup` shows the answer and counts as a fail. On a Drill, it means the Rep isn't clean.
- `/reset <concept>` starts a Concept over from scratch, without replaying exercises you saw recently.

## Where things live

Your work goes in `workspace/`, inside the folder you start `conq` from. Started inside `workspace/` itself, `conq` uses that one. Your history goes in `~/.local/share/conquerrency/`, as a log that's only ever added to. An Attempt in progress resumes next time.
