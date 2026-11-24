## The program
A warehouse's operations dashboard shows its robots' battery levels in panels that operators open and close all day. `Telemetry` passes each reading from the robots on to every open panel. In `run`, three panels are opened, some readings arrive, and then all three panels are closed.

## Questions
1. What does it print? Explain the number, and say where each goroutine is.
2. The comment in `unsubscribe` says the channel mustn't be closed because `Publish` might be sending to it. Is that right here? When would closing in `unsubscribe` be unsafe?
3. How would you fix it? Make sure your fix is safe when an operator's panel calls its `Close` twice.
