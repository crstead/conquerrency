Read `main.go` in your workspace. `run` calls `fastest` twice: once with two replicas and once with three.

1. What does it print?
2. The comment on `fastest` says the buffer stops a late replica from getting stuck. Is that true for each of the two calls? If any goroutine is left behind, say which one, where it is blocked and why.
3. How would you change `fastest` so no replica is ever left behind, however many there are?

Answer in your own words in the chat. Once you've answered, `/run` shows what it really does.
