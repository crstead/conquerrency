Every action in a banking back office goes onto an audit trail. `Tee` splits the trail in two: one copy goes to the store that archives it, the other to a security monitor watching for suspicious patterns. The trail is a long-lived channel that may stay open forever; the service cancels `ctx` when it shuts down.

## Your task
There is a bug in `Tee`. Fix it so it meets the requirements below.

## Requirements
- Both channels `Tee` returns carry every event from `in`, in order.
- Each event is offered to both outputs at once, so whichever reader is ready takes it first; `Tee` moves on to the next event once both have taken it.
- Both outputs are closed once `in` is closed.
- **Once `ctx` is done, both outputs are closed straight away**, even if `in` stays open, whether or not it has more events, and whether or not anyone still reads the outputs.
- Once the outputs are closed, nothing `Tee` started is left behind.
