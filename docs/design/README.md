# Approved terminal design

`final-ui/` is the design package the app's screens follow (kept unchanged; `SHA256SUMS.txt` lists its hashes):

- `reference-fragment.html`: the approved mock-up. Open it in a browser to see the menu, GitHub input, scanning and scan-complete screens.
- `theme.json`: colours and timings. `internal/tui/style.go` holds the same values; a test compares them.
- `encrypp-cat.py`: the block-character cat. `internal/tui/cat` is a port; a test compares every pose at five widths, byte for byte, with hashes made by this script.
- `INTEGRATION_PROMPT.md`: the brief the design came with.

## Where it lives in the code

| Part | File |
|---|---|
| colours, buttons, bars | `internal/tui/style.go` |
| screens | `internal/tui/view.go` |
| pixel logo (copied from the mock-up) | `internal/tui/logo.go` |
| cat frames and raster | `internal/tui/cat/` |
| rotating button label | `Verbs`, `VerbAt` in `view.go` |

## How it differs from the mock-up, and why

- **No header, no margin (user request, 2026-12-21).** The screen is exactly the terminal: every row is as wide as the window and the body starts at column 0. The header bar of the mock-up is gone; each screen names itself in its first line. Only the one-row key bar at the bottom stays. The window size is read a few times a second (`tui.WatchSize`), because Bubble Tea does not report a resize on Windows.
- **Large numbers** (Found and the rest) are bold, not larger: a terminal has one text size.
- **Live numbers while scanning.** The scanner reports no counts until it ends, so the screen shows the real elapsed time and the phase, and "-" for Files read and Found. The bar is a sweeping block with "working...", not a percentage. Nothing is made up.
- **Scanning hint** says "enter or esc cancel": there is no demo to start.
- **Invalid link** shows the exact reason ("only github.com links are accepted") in muted text, never green.
- **Disabled main button** (no valid link yet) is drawn on the divider colour.
- **Errors** use one extra colour, amber `#D9A55B`; the design has none for them.
- **The cat** is sized to the room it has (the widest frame that fits the column and the rows) using the asset's own fit rule, so it is not limited to 52, 80 and 120 columns.
- **Other screens** (what to scan, folder picker, history, about, settings, report viewer, token box) are not in the mock-up; they use the same bars, colours and selection style.

## Terminals

Colours are RGB. Terminals without true colour get the nearest colour the style library can show. One approved colour, `#1E2947`, is written one step low by that library (30;40;71 instead of 30;41;71); `exact` in `style.go` corrects it.
