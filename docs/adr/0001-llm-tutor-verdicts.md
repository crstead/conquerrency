# LLM Tutor delivers Verdicts against written Rubrics, judging Independence

Each Attempt ends in a Verdict from an LLM Tutor, not a purely mechanical check, because the goal is internalised reasoning: a Verdict weighs correctness *and* Independence (how much of the thinking was yours rather than the Tutor's), which no test can measure. To keep this trustworthy, the Tutor only judges against a written Rubric item by item with schema-validated output, never deciding correctness on its own. Construction exercises additionally require passing tests as a hard gate. The Tutor runs through a locally installed agent CLI (`codex exec` or `claude -p`, chosen by the user) in a read-only sandbox, with all context supplied in the prompt, using the user's subscription and not metered API tokens. If neither CLI is available, the app falls back to self-grading.

## Considered Options

- **Purely machine-checked answers** (multiple choice / structured forms): objective, but can't assess reasoning or Independence, and invites guessing.
- **Anthropic API directly**: rejected for token cost; the agent CLIs use the existing subscription.
- **Capped Socratic "why step"**: rejected; an LLM always finds gaps, so a cap just means you always hit it. A free Tutor chat with Verdicts you request, plus an Independence penalty, replaced it.

## Consequences

- Grading drift is a real risk, so scripted Tutor chats (`conq selftest --tutor`) are kept as a regression suite for Verdicts.
- Self-graded Verdicts (fallback) are less trustworthy than Tutor Verdicts.
