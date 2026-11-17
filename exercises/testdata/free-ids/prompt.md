`FirstFree` and `Free` find unused IDs in a range by ranging over a generator, `candidates`, that sends every ID in the range in order. Ranges can be huge (up to the whole `int` range), so they must stop as soon as they have their answer, and must not leave anything running when they return.

As written, the example test fails, even though `FirstFree` returns the right ID. Fix it, keeping the generator.

Your workspace has `ids.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
