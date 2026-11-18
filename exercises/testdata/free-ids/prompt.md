## What it should do
`FirstFree` and `Free` find unused IDs in a range by ranging over a generator, `candidates`, that sends every ID in the range in order.

Ranges can be huge (up to the whole `int` range), so they **stop as soon as they have their answer**, and **leave nothing running** when they return.

## What goes wrong
The example test fails, even though `FirstFree` returns the right ID.

## Your task
Fix the code so it does everything described above, keeping the generator.
