# Reviews test the logic, not the memory of an answer

Each Concept has 6 exercises, and Reviews come back at 1, 3, 7, 16 and 35 days, so within about two months every Review is an exercise you've seen before. Two things let a remembered answer pass for understanding. The card names the Concept, so you know what to look for before reading any code. And a distinctive exercise can bring back its answer, explanation included. This ADR closes both gaps. It keeps 6 exercises per Concept: varying the questions is cheaper than writing more exercises, and it targets the risk directly.

## 1. Reviews don't name their Concept until the Verdict

- **When:** on a Review (an exercise `/next` offers for a started Concept), the card leaves out the Concept line. It says `Review · Concept revealed at the Verdict`, and the Difficulty is still shown. Spotting what kind of problem it is becomes part of the exercise.
- **What stays as now:** a first Attempt on a Concept keeps its Concept line, since that's when you're learning it. So does `/practice`, because you chose the Concept yourself.
- **Hidden everywhere until the Verdict:** the `/map` Now line says `Now: a Review · 2 Reviews due · Esc returns to it`, and no Concept row is marked as in progress. Which Concepts have Reviews due would narrow it down, so until the Verdict only counts are shown: no `/map` row or panel says when its Review is due, `/stats` Reviews ahead gives the counts by day without naming Concepts, and Needs work gives only how many Concepts it would list, since one that failed lately comes back for Review soon. The Tutor is told not to name or hint at the Concept. The Verdict and Rubric then show the Concept as usual.
- **Already safe:** exercise ids are scenario names, so the prompt and workspace path give nothing away.

## 2. Repeats get a "what if" question

- **When:** on an exercise you've had a graded Attempt of before (counting the whole history, Resets included), the Tutor asks one **What-if** before it gives a Verdict.
- **The question:** it changes one thing about the setup, such as a buffer size, the order of two calls, a missing `close` or one more goroutine, and asks what happens now and why. It has to follow from the code and Reference solution in the prompt. The Tutor must be able to justify its expected answer from them, and otherwise picks a different change.
- **Flow:** the first `/verdict` on a repeat doesn't grade. The Tutor poses the What-if, you answer in the chat, and the next `/verdict` grades. If you've already stated your reasoning, the What-if comes straight after it, so it doesn't cost an extra step.
- **Grading:** the What-if is judged like a Rubric point: matched, missed or wrong. A missed or wrong What-if caps the Verdict at partly correct.
- **No Tutor:** self-grading has no What-if, since nothing can pose or judge it. The card says so on repeats.
- **Testing:** `conq selftest --tutor` gets scripted repeats: a strong answer that passes the What-if, a recalled answer that fails it, and a demand for the answer.

## Considered options

- **More exercises per Concept:** declined on 2026-11-23, when 6 per Concept was kept. It only delays repeats.
- **Randomised surface details** (names, numbers): every variant would need its own verification in `conq selftest`, and it changes too little to stop recall of the logic.
- **Capping the Mastery a repeat can earn:** kept in reserve. The What-if gate covers most of it.
