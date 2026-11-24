## The program
An online shop shows stock levels that a `Syncer` fetches from the warehouse every five minutes. The program itself runs fine; the question is about its test, `TestSyncsEveryFiveMinutes` in `syncer_test.go`, which a developer wrote with `testing/synctest` so that twelve minutes take no real time. Run it with `go test` in the workspace.

## Questions
1. What happens when you run the test? Do its two checks hold?
2. Why does the test fail, when the same `Syncer` works in the program? Say which goroutine is involved, where it is, and what `synctest` requires of it.
3. How would you fix the test? Would `defer s.Close()` work placed in `TestSyncsEveryFiveMinutes` before the `synctest.Test` call, rather than inside the function passed to it?
