# A line-based session shell beside your own editor, not a TUI or web app

`conq` is a line-based session shell (plain text goes to the Tutor, `/commands` do everything else) that you keep in a terminal pane next to your usual editor; exercises are written into a workspace directory as ordinary Go files. Construction exercises should feel like real Go work, with gopls, your keybindings and `go test`, which no embedded editor would match. A line-based shell suits a scrolling chat with multi-line input better than a full-screen TUI and is much less work.

## Considered Options

- **Full-screen TUI** (panes for exercise, chat, checks): nicer looking, but harder chat input and more to build. May be added later for `/stats` and choosing exercises.
- **Local web app with an in-browser editor**: worse editing experience than your own editor.
