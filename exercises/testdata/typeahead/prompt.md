A search box shows suggestions as you type. `Suggest` asks every source (history, contacts, a dictionary and so on) at once and returns the first `n` suggestions to arrive, **as soon as** it has them, or what it has so far when the caller's deadline passes. Once the sources have finished, nothing `Suggest` started may be left behind.

As written, the example test fails, even though `Suggest` returns the right suggestions at the right time. Fix it, keeping the sources running at the same time.

Your workspace has `suggest.go` and an example test. `/check` runs it with the race detector, many times across GOMAXPROCS 1, 2 and 4, with leak detection and a deadlock timeout, plus hidden tests.
