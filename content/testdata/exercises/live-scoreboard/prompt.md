At a pub quiz night, the quizmasters enter points on tablets while a screen behind the bar shows the standings. A `Board` keeps the scores in one owner goroutine, so it needs no locks.

## Your task
The example test fails under the race detector, even though only the owner goroutine ever writes the scores. Fix `Board` so it meets the requirements below, keeping the owner goroutine.

## Requirements
- `Add` and `Standings` are called from many goroutines at once.
- `Standings` returns every team's points at one moment. The map is the caller's to keep: later points don't change it, and the caller may change it without affecting the board.
- Only the owner goroutine reads or writes the board's scores. No locks or atomics.
- `Close` stops the owner goroutine. No method is called after `Close`.
