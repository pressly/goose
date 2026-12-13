# Design record

`directions.html` holds the three directions from 2026-12-12. Open the file in a browser and press
`1`, `2`, or `3`. The site uses **Marker**. **Ledger** is the recorded alternative.

## Ledger (recorded, not in use)

To see it: open `directions.html#ledger`. All Ledger rules are in the `[data-theme="ledger"]` block
of that file.

- Layout: no top bar. A full-height sidebar (292px) holds the logo, version, search, and all
  navigation. Content column is 43rem. The "On this page" list is on the right.
- Colors: paper `#ffffff`, wash `#f5f5f9`, ink `#1a0033`, slate `#5d5770`, rule `#e3e1ec`,
  sky `#08c8f0` (fills only), link `#08708f`.
- Fonts: Atkinson Hyperlegible Next (text and headings, 400/600/700) and Atkinson Hyperlegible
  Mono (code). Chosen because similar characters stay easy to tell apart.
- Sidebar: group titles 14px bold. Links hang on a 1px rail. The current page has a 2px ink bar.
- Code: terminal blocks are dark ink with a sky prompt. File blocks are white with a 1px border
  and a file name strip.
- Notes: 3px sky bar on the left, `#eefafe` fill.
- Tutorial pages: step numbers in a 28px outlined circle in the left margin.
- "On this page": a dot rail. Dots fill with ink when a section is passed, like `goose status`.

## Marker (in use)

Derived from the logo: one thick ink outline, flat color, hard offset shadows.

- Colors (sampled from the logo): ink `#1a0033`, blue `#08c8f0`, beak `#f07858`, yolk `#f8c820`,
  mist `#e6f9fe`.
- Fonts: Bricolage Grotesque (all text; headings at 80 to 85 width, weight 800) and DM Mono (code).

## Night flight (not in use)

Dark violet, section tabs on top, Martian Mono headings. See `directions.html#night`.
