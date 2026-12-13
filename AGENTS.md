# AGENTS.md

This is the `docs` branch of pressly/goose. It has a separate history from `main`.
It contains the documentation site and the Go module that supplies the CLI with the same pages.

## Stack

- [Astro](https://docs.astro.build) with [Starlight](https://starlight.astro.build) as the engine:
  Markdown, search, sitemap.
- Blog: [starlight-blog](https://github.com/HiDeoo/starlight-blog). Posts live in
  `src/content/docs/blog/<year>/<slug>.md`, so URLs match the old site.
- The site is served under the `/goose` base path. Write internal links with the base, for example
  `/goose/installation/`.

## Design

The design is named Marker. It replaces every visible part of Starlight. Read `design/README.md`
before you change the look. Ledger, the recorded alternative, is also described there.

- `src/styles/marker.css`: all styles. It is not in a cascade layer, so it wins over Starlight.
- `src/components/`: Starlight component overrides (page frame, sidebar, "On this page", title,
  pagination). They are registered in `astro.config.mjs`.
- `src/code-themes.mjs`: code block colors. Shell blocks are dark, all other blocks are light.
- There is one color scheme. There is no dark mode.
- Set `steps: true` in the frontmatter of a tutorial page to number its sections.
- The sidebar structure is in `src/sidebar.mjs`.

### Client-side navigation

`src/components/Head.astro` adds the Astro `ClientRouter`. A click on an internal link replaces
the page content with no page load. The head bar and the docs sidebar stay in the page
(`data-astro-transition-persist` in `PageFrame.astro`).

- A `<script>` in a component runs one time, not one time for each page. Do the setup for a page
  in an `astro:page-load` listener, or put one listener on `document`.
- Do not keep a reference to an element of the page content. Find the element again when you use it.
- Add `data-astro-reload` to a link to a file that is not an HTML page, for example a `.md` file.
- Search works only in a production build. Test it with `npm run build` and `npx astro preview`.

## Output for agents and LLMs

The build also writes a Markdown version of the docs. `src/lib/markdown.ts` holds the logic.

- `/goose/<page>.md` for each page, `/goose/llms.txt` (index), and `/goose/llms-full.txt` (all
  docs pages in one file). The routes are in `src/pages/`.
- `src/sidebar.mjs` is the one source for the sidebar and for the order of `llms.txt`. Add each
  new page there.
- Give each page a `description` in its frontmatter. `llms.txt` shows it.
- Keep pages in plain Markdown (`.md`). The Markdown output reads the source file, so components
  in `.mdx` files would not be converted.

## Offline CLI documentation

The Go module in `src/content` embeds the Markdown files in `docs` and its direct subdirectories.
Keep blog posts in year directories. Run `go test ./...` in `src/content` after edits.
If you add new site syntax, check its offline rendering in `bundle.go`.

## Content

Run each command that a page shows, and copy the real output. Build goose from the `main` branch
for this. Do not write output from memory. If you cannot run something, show no output for it.

The sidebar groups follow the tasks of a reader: Start, Write migrations, Run
migrations, Databases, Reference, Guides. A task page explains one task. A Reference page lists
facts. Link to a page that has the detail; do not repeat it.

Writing rules:

- Write in Simplified Technical English: short sentences (20 words for an instruction, 25 for a
  description), active voice, and one term for one thing.
- Use plain ASCII punctuation. No em dashes, no emoji, and no icons.
- Start a page with one short paragraph that says what the page is for.
- Name each section for the task or the question that it answers.
- Use `shell` blocks for commands. Put output in a separate block:
  ` ```text frame="terminal" title="Output" `.
- Give a file its path as the block title: ` ```sql title="migrations/00001_create_users.sql" `.
- Use `:::note`, `:::caution`, and `:::danger` only where a reader can lose data or time.
- End a page with a `## Related pages` list.
- Use generic names and connection strings in examples. Do not show paths or names from your
  computer.

## Development

Start the dev server in background mode:

```
npx astro dev --background
```

Manage it with `npx astro dev stop`, `npx astro dev status`, and `npx astro dev logs`.

Run `npm run build` before you commit. It must pass.

The dev server and the build share one content cache in `.astro/`. After a build, or after a
change to `astro.config.mjs` or `src/code-themes.mjs`, stop the dev server, delete `.astro/`, and
start the dev server again. If you do not, code blocks lose their styles or keep old colors.

## Deploy

`.github/workflows/deploy.yaml` builds on every push to `docs` and deploys with GitHub Pages
(source: GitHub Actions). Pull requests into `docs` build but do not deploy.

## Branches

Work on `mf/` branches and merge them into `docs`. Never merge `docs` into `main` or the reverse.
