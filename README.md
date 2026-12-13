# goose docs

Source for https://pressly.github.io/goose/, built with Astro Starlight.

```shell
npm ci
npm run dev    # http://localhost:4321/goose/
npm run build  # output in dist/
```

Pushes to the `docs` branch deploy automatically.

## Offline CLI documentation

The build writes `dist/cli-docs.json` for `make sync-docs` in the Go worktree.
The export contains the sidebar topics and their Markdown with local CLI commands for internal links.
Keep the export format independent of `llms.txt`. Change the format version if the CLI must read it differently.
