---
title: AI agents and LLMs
description: Give a coding agent the goose docs and rules for writing migrations.
---

Give a coding agent the migration rules and examples that come with your installed version of goose.
Run `goose -h` to check for [offline help](/goose/reference/commands/#offline-help).

## Use the skill from the binary

If your agent reads `AGENTS.md` or `CLAUDE.md`, add a short instruction to that file.

```markdown title="AGENTS.md"
Before you edit database migrations, run `goose skill`.
Follow the project conventions in the migrations directory.
```

The agent gets the current skill each time it runs the command.
It can read individual pages without internet access.

```shell
goose docs reference/annotations
goose docs databases/postgres
```

## Install a project skill

If your agent discovers skills in `.agents/skills`, you can install a copy instead.
Run this command from the project root.

```shell
goose skill install
```

Goose leaves an existing skill unchanged. After an upgrade, compare `goose skill` with
`.agents/skills/goose-migrations/SKILL.md`. Keep any project rules when you update the file.

## Use the website without the CLI

Each page has a Markdown version. Add `.md` to the page path:

```text
Page:      https://pressly.github.io/goose/first-migration/
Markdown:  https://pressly.github.io/goose/first-migration.md
```

The **Copy page** button at the top of each page copies that Markdown, so you can paste it into a
chat.

There are also two files that follow the [llms.txt](https://llmstxt.org) convention:

| File | Contents |
| --- | --- |
| [`llms.txt`](https://pressly.github.io/goose/llms.txt) | An index: each page with a one-line description and a link to its Markdown version. |
| [`llms-full.txt`](https://pressly.github.io/goose/llms-full.txt) | All docs pages in one file. |

An agent that can read URLs needs only the first file. Use the second file when you want to put the
full docs into the context of a model.

## Let the agent check its work

`validate` reads the migration files and reports the first problem. It does not connect to a
database, so an agent can run it at any time.

```shell
goose -dir migrations validate
```

If the files pass, `validate` prints nothing and exits with code `0`.
If a file fails, it prints the cause and exits with code `1`.
Test the SQL on a disposable database. Validation checks the migration format only.

## Run goose without flags

Set the [CLI environment variables](/goose/reference/environment-variables/) once for a local
test database. The agent can then run `goose status` without connection arguments.

## Related pages

- [SQL file annotations](/goose/reference/annotations/)
- [Test your migrations](/goose/run/testing/)
