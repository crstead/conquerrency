# LLM Tutor delivers Verdicts against written Rubrics, judging Independence

Each Attempt ends in a Verdict from an LLM Tutor, not a purely mechanical check, because the goal is internalised reasoning: a Verdict weighs correctness *and* Independence (how much of the thinking was yours rather than the Tutor's), which no test can measure. To keep this trustworthy, the Tutor only judges against a written Rubric item by item with schema-validated output, never deciding correctness on its own. Construction exercises additionally require passing tests as a hard gate. The Tutor runs through a locally installed agent CLI (`codex exec`, `claude -p` or Gemini CLI, chosen by the user) in a read-only sandbox, or a model run locally by Ollama, with all context supplied in the prompt, using the user's subscription, a free tier or their own machine, and not metered API tokens. If none is available, the app falls back to self-grading.

## Considered Options

- **Purely machine-checked answers** (multiple choice / structured forms): objective, but can't assess reasoning or Independence, and invites guessing.
- **Anthropic API directly**: rejected for token cost; the agent CLIs use the existing subscription.
- **Capped Socratic "why step"**: rejected; an LLM always finds gaps, so a cap just means you always hit it. A free Tutor chat with Verdicts you request, plus an Independence penalty, replaced it.

## Consequences

- Grading drift is a real risk, so scripted Tutor chats (`conq selftest --tutor`) are kept as a regression suite for Verdicts.
- Self-graded Verdicts (fallback) are less trustworthy than Tutor Verdicts.
- Backends differ in how well they grade; a small local model may misjudge where a frontier one wouldn't. `conq selftest --tutor -backend <name>` shows how a backend does.
- Cursor's and GitHub Copilot's CLIs were considered in Dec 2026 and left out: Copilot's docs don't say how to continue a conversation, what its JSON output holds or how to turn tools off, and Cursor's CLI docs were moving to another site.
