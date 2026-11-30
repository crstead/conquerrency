# Prerequisites are Concepts; Katas become Drills, which lock nothing

Until now there were two kinds of prerequisite. A Concept's `requires` in `curriculum.toml` only set the curriculum order, while Katas tagged with a Concept held it back from `/next` until they were fluent. Only the second was a real lock, and `/map` explained it with Kata names that appear nowhere in the map, so the map said a Concept was locked by things you couldn't find in it.

There is now one kind of prerequisite: a Concept's `requires`. Every prerequisite is a Concept, so every name `/map` gives as a reason is a row in the map.

- A prerequisite is **met** once that Concept has had a pass Verdict (counting from its latest Reset). Started isn't enough.
- `/next` offers due Reviews first, then the first new Concept in curriculum order whose prerequisites are all met. If no new Concept qualifies and nothing is due, it offers the first unmet prerequisite again. `/practice` still overrides all of this.
- `/map` marks a Concept with unmet prerequisites with 🔒. The highlighted Concept's details are shown on a fixed panel at the bottom of the map, never between rows, so the rows don't move: its status (Mastery and next Review, or not started), and `Needs: <Concept title> ✓ · <Concept title> ✗` if it has prerequisites.

Katas are renamed **Drills**, and Warm-ups are now **Drill sessions** (`/drill`, which replaces `/warmup`). The old name suggested a short opener before the real work, but a beginner might do nothing but Drills for a while. Drills lock nothing.

- A Drill session is open-ended. It goes on offering Reps until you do something else (`/next`, `/practice`, `/quit`): Drills due for maintenance first, then learning Drills with no Rep yet today, then new Drills (those tagged with the next new Concept first, then in list order). A second Rep of the same Drill on the same day doesn't help Fluency, so it isn't offered.
- The limit of two learning Drills at a time is gone, and there's no daily cap on new ones.
- A Drill's Concept tags are only hints now. When the next new Concept has tagged Drills that aren't fluent, `/next` mentions them and suggests `/drill`.
- "Kata" was replaced everywhere the learner reads it. In content paths (`content/testdata/katas/`) and stored log fields it stays as it was, so existing history still reads.
  - Update (2026-11-30): those went too. The content is in `content/testdata/drills/` (`drills.toml`, and a `drill.toml` per Drill), and the attempt log and workspace state store the id as `drill`. Records written before still read, because `kata` is still accepted when reading.

"Primitives" was considered and rejected as the new name: half the Drills are patterns, and "primitives" already names a batch of Concepts.
