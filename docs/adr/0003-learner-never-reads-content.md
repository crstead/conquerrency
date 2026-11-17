# The learner never reads exercise content in advance

The only user is also the learner, so reviewing exercises would reveal their answers and ruin them as tests. Exercises are therefore written by the assistant and verified mechanically: `conq selftest` checks that every Reference solution passes, every starter fails, and every "this races/leaks/deadlocks" claim actually reproduces; `conq selftest --tutor` replays scripted Tutor chats to catch drift in Verdicts. Mistakes that get through are caught by Flags raised during practice, not by up-front review.

## Consequences

- Don't ask the user to review `exercises/`; content correctness has to be provable by self-tests.
- Any claim in a Rubric that can be checked by running code must be checked by running code.
