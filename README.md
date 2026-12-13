# goose docs

Source for https://pressly.github.io/goose/, built with Astro Starlight.

```shell
npm ci
npm run dev    # http://localhost:4321/goose/
npm run build  # output in dist/
```

Pushes to the `docs` branch deploy automatically.

## Offline CLI documentation

The Go module in `src/content` embeds the same Markdown sources as the website.
It converts internal links into `goose docs` commands and excludes historical blog posts.
Run `go test ./...` from `src/content` to check the pages and their links.

The Goose CLI pins a commit of this module. Updating the website does not change an installed binary.
