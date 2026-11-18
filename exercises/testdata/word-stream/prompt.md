## What it should do
`Words` streams the words of a text on a channel, and `Longest` uses it to find the longest word.

- Words are the pieces of text separated by whitespace (spaces, tabs, newlines), and `Words` sends them in order.
- **The channel `Words` returns is closed after the last word**, so any caller can `range` over it; text with no words gives a closed, empty channel.
- `Longest` returns the longest word, the first one if several tie, and `""` for text with no words.

## What goes wrong
`Longest` never returns.

## Your task
Fix the code so that `Longest` works and `Words` does what its comment says.
