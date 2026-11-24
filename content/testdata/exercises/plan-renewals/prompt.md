## The program
A subscription service renews plans with `Renewals`: each renewal charges the card, a declined charge is retried a day later, and after three declined charges the subscription is cancelled. The program runs a plan with very short durations. Its test, `TestDeclinedCardIsRetriedThenCancelled` in `renewals_test.go`, was moved into `synctest` to stop it being flaky, yet it still fails now and then in CI, where tests run with `-race`. Run it with `go test` (try `-count=50`) and `go test -race` in the workspace.

## Questions
1. At what fake times does each charge happen, and at what fake times does the test check?
2. With exact fake times, why can a check still see too few charges? What does `runtime.Gosched()` do for it?
3. What does `go test -race` report, and why?
4. How would you fix the test, and why is your version deterministic?
