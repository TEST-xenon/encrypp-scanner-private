# Encrypp — Final approved terminal UI

## Use this package

1. Extract this ZIP into a reference folder next to or inside your Encrypp repository.
2. Open `reference.html` in a browser. The four preview tabs switch between the approved main menu, GitHub input, scanning and scan complete views. Click Run scan demo to see the button label rotate in place and the cat animate.
3. Give Codex access to this extracted folder and your existing repository. Copy the entire contents of `INTEGRATION_PROMPT.md` into Codex (or instruct it to read that file and implement it). The prompt explicitly locks all approved visual and animation details.
4. Review the actual terminal implementation against the reference and the acceptance checks in the prompt.

## Contents

- `reference.html` — standalone interactive design reference, with embedded frames.
- `reference-fragment.html` — exact final editable mockup source.
- `encrypp-cat.py` — original, unchanged cat asset and standalone Python animation; no external Python packages required.
- `theme.json` — approved color and timing constants, including all five padded verbs.
- `INTEGRATION_PROMPT.md` — implementation prompt plus verification checklist.
- `SHA256SUMS.txt` — hashes of the reference, original script, prompt, and theme.

Standalone cat preview: `python encrypp-cat.py --mode block --fps 11.7`. Press Ctrl+C to exit. Its standalone terminal background is black; the integration must use its frame generation inside the application's #171717 canvas.

The interactive reference simulates a scan using sample data; it does NOT perform a real repository scan. All actual scanner and reporting logic must remain in the existing Encrypp project. Browser font rendering and real terminal fonts/cell geometry can differ, so compare the real TUI against the approved reference before deployment.
