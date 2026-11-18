## What it should do
A search box shows suggestions as you type. `Suggest` asks every source (history, contacts, a dictionary and so on) at once and returns the first `n` suggestions to arrive, **as soon as** it has them, or what it has so far when the caller's deadline passes.

Once the sources have finished, nothing `Suggest` started may be left behind.

## What goes wrong
The example test fails, even though `Suggest` returns the right suggestions at the right time.

## Your task
Fix `Suggest`, keeping the sources running at the same time.
