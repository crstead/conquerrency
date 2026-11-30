# One page at a time, not a transcript

Supersedes the "one scrolling transcript" part of [ADR 0005](0005-full-screen-shell.md); the full-screen shell, the overlays and the chat popup stay.

The screen above the input shows one page: the card, or the output of the last command. Each command replaces the page rather than adding to it, headed by what you typed; Esc goes back to the card. A command that starts an exercise or a Rep (`/next`, `/practice`, `/drill`, or `/skip` moving a Drill session on to its next Rep) opens straight on its card instead, with no echo or preamble above it, and the card's page always opens at its top. `/giveup` and a passing `/check` in a Drill session keep their page on the Rep just done (the check results, the Canonical version) and end with "Next: Rep n of m. Esc opens it."; the next card isn't added below them, so a card always opens the same way, at the top of its own page. Messages to the Tutor (or notes, without one) never touch the page: they open the chat popup, which also shows anything said about them ("no Tutor", "couldn't reply", "this Rep won't be clean"). Short notices from keys (Ctrl+T with no chat, say) get a page of their own too. `/map`, `/stats` and `/help` stay overlays over the page. (The card had an overlay too, on Ctrl+E; it was dropped on 2026-11-23, since the card page already looks the same.)

A growing transcript mixed the card, check results, maps and chat into one scroll, and you had to find the part you wanted; a page holds one thing, and the card is one key away.

- A page longer than the screen scrolls as before (PgUp/PgDn, the wheel), and follows streaming output such as `/run`.
- Earlier pages aren't kept: the Tutor chat is the record of the conversation, and the attempts log of what happened.
- Off a terminal, output is still plain and line by line.

## Considered Options

- **Keep the transcript, open more commands as overlays**: tried for `/map`, `/stats` and `/help`; everything else still piled up.
- **A page history** (back/forward between earlier pages): not needed yet; the chat and the card cover what you go back for.
