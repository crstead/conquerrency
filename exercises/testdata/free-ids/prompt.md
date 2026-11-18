## What it should do
`FirstFree` and `Free` find unused IDs in the range `[lo, hi)` by ranging over a generator, `candidates`, which sends every ID in the range in order from its own goroutine.

- `FirstFree` returns the smallest ID in the range that isn't in `used`, and `true`; or `false` if every ID is taken or the range is empty.
- `Free` returns the `n` smallest unused IDs, in order, or fewer if the range runs out first.
- Ranges can be huge (up to `math.MaxInt`), so both stop as soon as they have their answer.
- **When either function returns, nothing it started is still running**, however many times it is called.

## What goes wrong
The example test fails, even though `FirstFree` returns the right ID.

## Your task
Fix the code so it does everything described above, keeping the generator.
