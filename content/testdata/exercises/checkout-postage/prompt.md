## The program
At checkout, a shop asks a carrier's API for the shipping rate, and shows a flat fallback rate if the carrier takes longer than `RateTimeout` (2s). The program shows that working against a slow stand-in carrier. A developer has wrapped the old test, `TestSlowCarrierGetsFallback` in `rate_test.go`, in `synctest.Test`, so that it no longer takes real seconds and can check the timeout exactly. Run it with `go test` in the workspace.

## Questions
1. What happens when you run the test? How does that compare with running the program?
2. Why does it behave that way, given that `time.After`, `context.WithTimeout` and `time.Sleep` all use the fake clock in a bubble? Say which goroutines are involved and what they are blocked on.
3. How would you rewrite the test so that it runs in a bubble, takes no real time and checks that `Rate` gives up after exactly 2s?
