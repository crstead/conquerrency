## What it should do
`Merge` combines two feeds of readings into one channel. It passes on every value from both inputs, keeps each input's values in their order, and closes its output once **both** inputs are closed.

While it waits for more values it blocks, and doesn't burn CPU.

## What goes wrong
The example test fails: some values never arrive.

## Your task
Fix `Merge` so it does everything described above, keeping a single goroutine with a `select`.
