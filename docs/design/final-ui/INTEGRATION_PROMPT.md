# Codex implementation prompt — Encrypp final terminal UI

You are a senior software engineer and terminal UI specialist. Integrate the **approved Encrypp design** into the existing Encrypp repository. This is an implementation task, not a redesign. Inspect the existing repository first (including its project instructions, current TUI framework, scan lifecycle, commands, report generation, and tests), then implement the changes end-to-end.

## Authoritative design assets

- `reference.html`: the approved interactive reference. Open it in a browser and inspect **Main menu**, **GitHub input**, **Scanning**, and **Scan complete**. Click **Run scan demo** to inspect the live state and transition.
- `reference-fragment.html`: the exact approved source. Use its styles, hierarchy, copy, sizes, logo, animation frames, and interaction behavior as the source of truth, rather than inventing a new layout.
- `encrypp-cat.py`: the approved original, complete, solid-block cat animation source. Preserve its packed bitmap data, raster algorithm, frame order, and default frame rate; do not redraw or regenerate it. Its SHA-256 is recorded in `SHA256SUMS.txt`.
- `theme.json`: exact visual tokens and animation timing. In a conflict, the final interactive reference wins.

The reference is a mockup, not a real cryptographic scanner. Its tabs are **preview navigation only**; do not add a browser-style tab strip to the actual terminal product. Use the existing real scanner, GitHub input, authentication, and report-generation logic. Never copy demo counters, demo durations, or example file paths into production logic.

## Non-negotiable appearance

1. Preserve the chosen dark terminal aesthetic: square/rectangular controls, minimal thin dividers, generous breathing room, no gradients, glossy effects, cards, shadows, rounded action buttons, or extraneous decorations.
2. Use the reference's monospace hierarchy, alignment, relative spacing, columns, and header/footer treatment. Keep text readable and paths wrapped or scrolled appropriately on narrow terminals. Do not flatten the reference into a generic menu.
3. Main canvas is exactly `#171717`; header/footer `#1D1D1C`; secondary track `#232323`; divider `#3A3A36`. Primary text is `#F0EFE3` and muted text `#A3A39A`.
4. **Primary action fill: muted blue `#92A9D8`; primary action label: `#171717`.** Where hover is supported, use `#A7B9DF`. Never substitute the previous bright cobalt primary button or make all text blue.
5. Navigation, brand, and small accents retain `#6E93FF` (soft selection surface `#1E2947`). Repository recognition is specifically green `#85C9A5` for the full “[ok] Repository URL recognized” message. An invalid URL must not be green. The progress fill and cat use `#F0EFE3` against the dark base.
6. Use true-color terminal styles when supported (RGB values exactly as above). If the terminal cannot render true-color, provide the closest safe fallback while documenting this limitation. Do not use graphics or web UI frameworks to replace the native terminal interface.
7. Do not introduce additional ASCII illustrations. Preserve the exact approved ENCRYPP pixel logo on the main menu and solid-block cat on the scanning screen. Ordinary terminal text, repo hierarchy and keyboard hints are allowed.

## Screen requirements

### Main menu

Reproduce the approved pixel logo, tagline “Find where cryptography is used in your code.”, and vertical menu: Scan, History, About, Settings, Quit. Keep the active item treatment and reference header/footer; preserve existing arrow navigation, Enter selection and q quit. Preserve the existing scan-source selection and any existing screens not represented in the reference; theme those consistently without changing their function.

### Scan GitHub

Match the reference header `encrypp / scan github` and `[ input ]`, URL label, thin blue-bordered input, green recognition line, two-column layout (repo/branch/source at left, report directory and credentials note at right), primary `[ Scan repository ]` and Back. Preserve keyboard hints: Enter scan, Ctrl+U clear, Esc back.

Resolve the actual repository and branch with the existing input parser. Show the actual output directory and existing Git/GitHub CLI authentication behavior. Do not leak credentials or tokens. Keep the input editable and keep long links and paths legible.

### Scanning

Match the reference scan heading, target path, left-side cat and right-side elapsed/files-read/found metrics and phase line, horizontal white loading bar, primary action slot and Cancel. Keep the bottom keyboard hints and existing cancellation semantics.

**The animation is an exact asset, not a suggestion:**
- Use the original Unicode solid-block ` `, `▀`, `▄`, `█` mode. No Braille, grayscale ramp, SVG, bitmap rendering, new cat illustration, glow, or alternate mascot.
- Call/import the original module's `frame(index, columns, mode="block")` or `frames(columns, mode="block")` and preserve the original `SEQUENCE` (26 frames, 12 unique poses), using the equivalent of its existing width-adaptive logic. If the current codebase uses another implementation language, port the exact frame data and raster logic or use byte-identical frames generated from this script. Verify equivalence; do not approximate.
- Animate at **11.7 FPS** (nominal interval 85.4700854701 ms). Use a monotonic clock, cache frames per size, and render in-place. Do not block scanner progress or introduce flickering; do not clear the full terminal on every frame. Preserve the fixed character-cell aspect ratio and do not crop the cat.
- The supplied standalone Python script uses its own ANSI alternate screen and black background. For integration, reuse the frame generation functions/data, not its standalone `main()` loop, so the surrounding TUI stays in control and the cat renders on `#171717`. Do not modify the original asset file.

**Rotating thoughts — approved final behavior:**

Initially, in demo/preview mode, the button says `[ Run scan demo ]`. Starting the demo (or starting a real scan in production) replaces that button's label with the following strings **in the same primary-action slot**, not in a floating thought bubble, status line, or above the cat:

```python
VERBS = [
    "Ciphering...     ",
    "Fingerprinting...",
    "Unsealing...     ",
    "Handshaking...   ",
    "Nonce-hunting... ",
]
assert all(len(v) == 17 for v in VERBS)
```

- Use this exact order. Start with `Ciphering...     ` immediately when the scan begins. Cycle every **1.6 seconds** (1600 ms) and repeat throughout the scan.
- Keep the trailing spaces. Keep the inner label width fixed to 17 monospace columns, left-aligned, with the same padding and muted blue background. Do not wrap in square brackets during scanning, trim/pad to a different size, change the fill, fade the button, move Cancel, or change the slot width. The label is a non-clickable running indicator while scanning: no duplicate scan can start.
- Cancel remains independently interactive. Stop the rotating verbs and animation work on actual completion, cancellation, or error; restore the idle action where appropriate. Cancellation must cancel real work, not just hide the UI; maintain terminal cleanup and cursor restoration.
- Do not place the thoughts anywhere else on the screen. Do not add a second copy of the verb in the scan phase line.
- Demo duration is 9.2 seconds strictly for the reference simulation; the production scan must use real scan events. Maintain live actual elapsed time and actual counters. Use determinate progress when the real scan has a known denominator and an honest indeterminate state otherwise; never fake percentages or findings.

### Scan complete

Match the reference success line, folder/date/time fields, summary metrics row (Found, Code that uses it, Names in code, Leads, Files read), saved reports directory and four report entries, muted blue primary `[ See full report ]`, Menu action and keyboard hints. Preserve correct real counts, actual reports and the actual supported format paths. No fabricated reports, hard-coded example data, or changes to cryptography detection.

## Implementation approach

- Inspect and reuse existing components/styles and state/event APIs; centralize the theme tokens in the current codebase. Keep this a targeted UI change; do not rewrite the scanner, CLI commands, report schema, or authentication unnecessarily.
- Keep the user-visible UI aligned with the supplied reference at a suitable desktop terminal size (recommend testing at 120x40 and 100x32); adapt to smaller dimensions without clipping, overlapping, or changing the approved visual hierarchy. Use existing accessibility and reduced-motion support where applicable.
- Keep scan work async/nonblocking relative to presentation. Use the existing application lifecycle to clean up all timers/tasks, cancellation handlers and renderer state.
- Keep production behavior and simulated preview behavior separate. In production, the existing scan action must start real scanning; don't add a fake demo to the main product unless it already has a demo mode.

## Required verification and acceptance criteria

1. Compare renderings of all four screens against `reference.html` at matching terminal width. Open the browser reference and capture side-by-side actual terminal screenshots or text snapshots to check alignment, label placement, typography, colors and spacing. Include the active scanning state with the changing button text.
2. Assert the exact RGB style tokens in tests. In particular primary `#92A9D8`, button text `#171717`, repository OK `#85C9A5`, and background `#171717`. Do not change other palette roles.
3. Byte-compare sample cat frames (52, 80 and 120 columns) to the supplied script; verify all unique poses and full sequence. Test at 11.7 FPS without altering its original frame order.
4. Assert exactly five 17-character strings including trailing spaces and the exact ordered rotation at 1600 ms. Verify the button's width and Cancel position stay constant at every transition and no thoughts appear above the cat. Test start, completion, cancellation and error cleanup.
5. Verify input validation, long URLs, branch selection, keyboard navigation, authentication behavior, real progress/counters, actual report opening/menu, window resizing and terminal cleanup. Run existing tests and add focused regression tests for new visual and state behavior.
6. Clearly report which files were changed, tests run and results, any unavoidable terminal-specific limitations, and any remaining differences from the approved design. Do not declare visual parity without comparing actual renders. If exact parity is blocked by the framework, explain the blocker and seek approval before making a visible design compromise.

Do the work in the existing repository. Do not simply provide a plan or redesign proposal. Treat every visual detail in the supplied final reference as approved and locked.
