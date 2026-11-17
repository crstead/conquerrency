Read `main.go` in your workspace. The backend is down for the first 100 lookups, and then comes back.

1. What does it print? Explain both numbers.
2. The comment above `runtime.GC()` says the garbage collector cleans up whatever the timed-out lookups left behind. Is that right? What happens to each lookup's goroutine once the backend is back?
3. How would you fix `lookup`, and what would the program print then?

Answer in your own words in the chat. Once you've answered, `/run` shows what it really does.
