An animation studio's render farm shares its GPU memory between render jobs through a `Budget`. Each job takes the gigabytes it needs before it starts and gives them back when it's done. Most jobs are previews that need a gigabyte or two and finish in moments; a final-quality frame can need most of the farm.

## Your task
There is a bug in `Budget`. Fix it so it meets the requirements below.

## Requirements
- **The jobs running at any moment never hold more than the farm's memory between them.**
- `Acquire(n)` takes `n` GB at once if they are free and no other job is waiting; otherwise it waits, without using CPU, until it can have them. A job that needs more than the whole farm gets `ErrTooBig` at once.
- **However busy the farm is, a job that asks for memory gets it as soon as the jobs that were running or waiting when it asked have released theirs.**
- When memory is released, every waiting job that the rules above now let go ahead does so, without waiting for a further release.
