Read `main.go` in your workspace.

1. What does it print? Explain what each `select` in `render` does.
2. The real page server calls `render` for every page view and runs for weeks. What happens to the goroutines that `render` starts?
3. The author meant every backend to get up to 100ms to answer before its widget shows "loading". How should `render` be written to do that, leaving nothing behind?

Answer in your own words in the chat. Once you've answered, `/run` shows what it really does.
