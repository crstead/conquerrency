Write `Run(tasks)`: it runs every task in its own goroutine, all at the same time, waits for all of them, and returns every error they returned, joined with `errors.Join`.

- Keep going when a task fails: every task runs to the end, and `Run` returns only once all of them have returned.
- The joined errors are in task order (the error of `tasks[1]` before that of `tasks[3]`), not in the order the tasks finished. Leave out tasks that returned `nil`.
- If no task failed, or `tasks` is empty, return `nil` itself (not an empty joined error).
- Each goroutine writes only its own slot; no mutex and no channels.
