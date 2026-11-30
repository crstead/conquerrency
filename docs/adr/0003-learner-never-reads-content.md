# The learner never reads exercise content in advance

The only user is also the learner, so reviewing exercises would reveal their answers and ruin them as tests. Exercises are therefore written by the assistant and verified mechanically: `conq selftest` checks that every Reference solution passes, every starter fails, and every "this races/leaks/deadlocks" claim actually reproduces; `conq selftest --tutor` replays scripted Tutor chats to catch drift in Verdicts. Mistakes that get through are caught during practice and reported to the assistant, not by up-front review. (A `/flag` command that logged them was dropped: nothing read the log.)

## Consequences

- Don't ask the user to review `exercises/`; content correctness has to be provable by self-tests.
- Any claim in a Rubric that can be checked by running code must be checked by running code.
- Drills are the exception by design: their spec is meant to be known and repeated, and their Canonical version is shown after your first pass. Their hidden tests still stay hidden.
