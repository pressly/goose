#!/usr/bin/env bash
# Stage the complete CLI export before replacing any generated Markdown.
set -euo pipefail

dist=${1:?usage: sync-docs.sh DOCS_DIST}
out=cmd/goose/docs
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go run ./scripts/syncdocs "$dist/cli-docs.json" "$tmp"
mkdir -p "$out"
rsync -r --delete --include='*/' --include='*.md' --exclude='*' "$tmp/" "$out/"
