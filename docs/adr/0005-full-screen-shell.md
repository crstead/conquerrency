# A full-screen shell in the alternate screen

The scrolling transcript described here is replaced by one page at a time: [ADR 0006](0006-one-page-at-a-time.md).

Supersedes the "line-based, inline" part of [ADR 0004](0004-session-shell-beside-own-editor.md); `conq` still runs in a terminal pane beside your own editor, and exercises are still ordinary Go files in a workspace.

`conq` runs in the terminal's alternate screen, as Neovim and `less` do: the terminal's earlier content disappears while it runs and comes back on exit. The app owns the screen: one scrolling transcript, and the input with the action bar or slash menu pinned at the bottom, under a thin rule. The few keys that matter in the moment sit at the right end of the action bar; the rest are in `/help`. Printing inline meant the exercise card was printed again on every `/show`, and the session's output mixed with the shell's.

- Ctrl+E opens the card as a full-screen overlay (dropped 2026-11-23: with one page at a time, ADR 0006, the card page already looks the same) (there was a `/show` too, dropped since the card is already on screen); Esc returns to the transcript where you left it. The card appears once in the transcript when the exercise starts, and is never printed twice. `/map`, `/stats` and `/help` open as overlays too, so looking something up doesn't push the work off the screen.
- The mouse is captured so the wheel scrolls the transcript; selecting text needs Shift held. `mouse = false` in the config turns capture off.
- Scrolling: PgUp/PgDn, the wheel, Home/End. No folding of long output and no transcript search for now.
- The Tutor chat is a popup over the transcript's area (Ctrl+T, and it opens when you message the Tutor), with the input still below it; the transcript only notes each reply. Replies inline were crammed between check output and commands, and a conversation was hard to follow.
- Long pastes collapse into a chip in the input (`[pasted 42 lines]`) and are sent in full, code fenced as Go; the transcript echoes the chip. Ctrl+G opens `$EDITOR` on the message, as `/edit` does. The input grows to a third of the screen while the chat is open.
- The transcript isn't kept: on `/quit` a 2–3 line summary is printed to the normal terminal (what's in progress, what's due next), and resuming starts a fresh screen with the card. The Tutor's own session keeps the chat context.
- When stdout isn't a terminal, output stays plain and line by line. There is no flag to keep the inline shell interactively.

## Considered Options

- **A header line** pinned at the top (exercise, Concept, Mastery, last `/check`): built, then removed, as it repeated the card.
- **Split panes** (exercise beside or above the chat): the exercise always in view, but a pane beside an editor is too narrow to split again.
- **Stay inline** with a compact `/show`: fixes the repetition only.
- **Keep inline behind `--inline`**: two renderers to maintain for no user.
