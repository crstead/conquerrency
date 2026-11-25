## The program
An ad network's servers choose which ad to show each visitor from targeting rules that the marketing team publishes. The servers start answering at once, showing the house ad until the first rules have loaded in the background, and new rules can be published at any time. The program runs one start-up and one change of rules, then prints how many of each ad it served.

## Questions
1. Run it with `go run -race`. What does the race detector report, and between which lines?
2. The first `Load` also writes `version` and `ads` with plain assignments while the servers are calling `AdFor`. Why is the first `Load` safe, when the second isn't?
3. A colleague suggests that `Load` should call `t.loaded.Store(false)` first, then set the fields, then call `t.loaded.Store(true)`. Does that fix it? Why or why not?
4. How would you fix `Targeting`?
